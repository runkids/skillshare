package mcp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// CheckFinding is one result of a check. It never carries an environment value.
type CheckFinding struct {
	Level   string `json:"level"`
	Check   string `json:"check"`
	Target  string `json:"target"`
	Message string `json:"message"`
	// Subject is what the finding is about, for a client to phrase it: the variable name,
	// command, or host. Never a variable's value.
	Subject string `json:"subject,omitempty"`
}

// CheckServer holds the findings for one server; OK means none is an error.
type CheckServer struct {
	Name string `json:"name"`
	// Project is the mcp.projects root a server belongs to, as Source.Projects keys it;
	// empty for a global server.
	Project  string         `json:"project,omitempty"`
	OK       bool           `json:"ok"`
	Findings []CheckFinding `json:"findings"`
	// Live is what the server reported about itself; only CheckOptions.Live probes it.
	Live *CheckLive `json:"live,omitempty"`
}

type CheckSummary struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
}

// CheckReport answers, per server, whether it will work as synced.
type CheckReport struct {
	SourcePath string        `json:"-"`
	Servers    []CheckServer `json:"servers"`
	Summary    CheckSummary  `json:"summary"`
}

// CheckOptions selects servers and supplies the lookups, which tests replace.
type CheckOptions struct {
	Names      []string
	SkipDNS    bool
	LookupEnv  func(string) (string, bool)
	LookPath   func(string) (string, error)
	LookupHost func(context.Context, string) ([]string, error)
	// Live starts each stdio server and sends requests to each remote one, after the
	// static checks; nothing else in a check does either.
	Live bool
	// AcceptTools, with Live, records the tool definitions a probe returns as the new baseline
	// instead of reporting how they differ from the old one.
	AcceptTools bool
	// Timeout bounds each live probe; zero means DefaultLiveTimeout.
	Timeout time.Duration
	// ClientVersion is the clientInfo version a live probe sends.
	ClientVersion string
}

// dnsTimeout bounds each host lookup, the only network access a check makes.
const dnsTimeout = 3 * time.Second

// Check verifies the source's servers, including those under each mcp.projects root, without
// starting them or sending requests: referenced variables are set, commands resolve, hosts
// resolve, and the plan has each entry in sync. Only opts.Live then probes the servers.
func (s *Service) Check(opts CheckOptions) (*CheckReport, error) {
	if opts.LookupEnv == nil {
		opts.LookupEnv = os.LookupEnv
	}
	if opts.LookPath == nil {
		opts.LookPath = exec.LookPath
	}
	if opts.LookupHost == nil {
		opts.LookupHost = net.DefaultResolver.LookupHost
	}
	source, err := LoadSource(s.ConfigPath)
	if err != nil {
		return nil, err
	}
	// Every server the plan covers: the global list, then each mcp.projects root.
	var all []checkKey
	for _, name := range sortedKeys(source.Servers) {
		all = append(all, checkKey{name: name})
	}
	for _, root := range sortedKeys(source.Projects) {
		for _, name := range sortedKeys(source.Projects[root].Servers) {
			all = append(all, checkKey{root: root, name: name})
		}
	}
	selected := all
	if len(opts.Names) > 0 {
		selected = nil
		for _, name := range opts.Names {
			found := false
			for _, k := range all {
				if k.name == name {
					found = true
					if !slices.Contains(selected, k) {
						selected = append(selected, k)
					}
				}
			}
			if !found {
				return nil, fmt.Errorf("unknown MCP server %q; known servers: %s", name, knownNames(all))
			}
		}
	}
	report := &CheckReport{SourcePath: source.Path, Servers: []CheckServer{}}
	// Every server's client rules count, selected or not: the plan below covers them all.
	preflight := map[checkKey][]CheckFinding{}
	// refused holds the targets whose rules refuse a server; an empty name means all of them.
	refused := map[checkKey][]string{}
	for _, k := range all {
		preflight[k] = s.checkClientRules(source, k.root, k.name, k.server(source))
		for _, f := range preflight[k] {
			if f.Check == "client-rule" && f.Level == "error" {
				refused[k] = append(refused[k], f.Target)
			}
		}
	}
	for _, k := range selected {
		server := k.server(source)
		result := CheckServer{Name: k.name, Project: k.root, Findings: []CheckFinding{}}
		result.Findings = append(result.Findings, checkEnv(server, opts.LookupEnv)...)
		if !server.Disabled {
			result.Findings = append(result.Findings, checkLaunch(server, k.launchDirs(source), opts)...)
			result.Findings = append(result.Findings, checkPin(server)...)
		}
		result.Findings = append(result.Findings, preflight[k]...)
		result.Findings = append(result.Findings, checkToolPolicy(source, k.root, k.name, server)...)
		report.Servers = append(report.Servers, result)
	}
	byKey := map[checkKey]*CheckServer{}
	for i := range report.Servers {
		byKey[checkKey{report.Servers[i].Project, report.Servers[i].Name}] = &report.Servers[i]
	}
	// Plan only what the Agents accept, so one refused entry does not hide the rest.
	accept := func(root string, servers map[string]Server, defaults []string) map[string]Server {
		out := map[string]Server{}
		for name, server := range servers {
			k := checkKey{root, name}
			if len(refused[k]) > 0 {
				if slices.Contains(refused[k], "") {
					continue
				}
				server.Targets = slices.DeleteFunc(slices.Clone(server.Targets.orDefault(defaults)), func(target string) bool {
					return slices.Contains(refused[k], target)
				})
			}
			out[name] = server
		}
		return out
	}
	accepted := *source
	accepted.Servers = accept("", source.Servers, source.Targets)
	// A shared server that names no targets follows each using project's. Once an Agent
	// refuses it, it becomes each project's own entry here, so every project keeps its targets.
	var inherited []string
	for name, server := range source.Servers {
		if k := (checkKey{name: name}); server.Shared() && server.Targets == nil && len(refused[k]) > 0 && !slices.Contains(refused[k], "") {
			inherited = append(inherited, name)
			delete(accepted.Servers, name)
		}
	}
	if source.Projects != nil {
		accepted.Projects = map[string]Project{}
		for root, project := range source.Projects {
			project.Servers = accept(root, project.Servers, project.defaults(source))
			for _, name := range inherited {
				if !slices.Contains(project.Use, name) {
					continue
				}
				server := source.inRoot(root, name, source.Servers[name])
				server.Global = nil
				server.Targets = slices.DeleteFunc(server.Targets, func(target string) bool {
					return slices.Contains(refused[checkKey{name: name}], target)
				})
				project.Servers[name] = server
			}
			// A root's override no longer sends a shared server where an Agent refused it.
			for name, override := range project.Overrides {
				if no := refused[checkKey{name: name}]; override.Targets != nil && len(no) > 0 {
					override.Targets = slices.DeleteFunc(slices.Clone(override.Targets), func(target string) bool {
						return slices.Contains(no, target)
					})
					project.Overrides = setOverride(project.Overrides, name, override)
				}
			}
			// A shared server left out above cannot stay in use.
			project.Use = slices.DeleteFunc(slices.Clone(project.Use), func(name string) bool {
				_, ok := accepted.Servers[name]
				return !ok
			})
			for name := range project.Overrides {
				if _, global := accepted.globalServer(name); !global && !slices.Contains(project.Use, name) {
					project.Overrides = setOverride(project.Overrides, name, Override{})
				}
			}
			accepted.Projects[root] = project
		}
	}
	p, err := s.previewSource(&accepted)
	if err != nil {
		return nil, err
	}
	// A shared server is checked once, in the global list, though each project that uses
	// it has its own entries. So is a global server a project overrides for Pi.
	keyOf := func(c Change) checkKey {
		if source.declaredGlobally(c.Root, c.Name) {
			return checkKey{name: c.Name}
		}
		return checkKey{c.Root, c.Name}
	}
	var synced []Change
	for _, c := range p.Changes {
		k := keyOf(c)
		if byKey[k] != nil && !slices.Contains(refused[k], c.Target) {
			synced = append(synced, c)
		}
	}
	slices.SortStableFunc(synced, func(a, b Change) int { return strings.Compare(a.Target, b.Target) })
	for _, c := range synced {
		k := keyOf(c)
		f := syncFinding(c)
		if k.root != c.Root {
			// One entry stands for every project that uses it; say which one this is.
			f.Message += " (" + c.Root + ")"
		}
		result := byKey[k]
		result.Findings = append(result.Findings, f)
	}
	if opts.Live {
		s.checkLive(source, report, opts)
	}
	for i := range report.Servers {
		result := &report.Servers[i]
		result.OK = true
		for _, f := range result.Findings {
			switch f.Level {
			case "error":
				result.OK = false
				report.Summary.Errors++
			case "warning":
				report.Summary.Warnings++
			}
		}
	}
	return report, nil
}

// checkEnv reports each fromEnv reference whose variable is unset or empty.
func checkEnv(server Server, lookup func(string) (string, bool)) []CheckFinding {
	var out []CheckFinding
	missing := func(field string, v Value) {
		if v.FromEnv == "" {
			return
		}
		if value, ok := lookup(v.FromEnv); !ok || value == "" {
			out = append(out, CheckFinding{Level: "error", Check: "env", Subject: v.FromEnv, Message: fmt.Sprintf("%s reads %s, which is not set", field, v.FromEnv)})
		}
	}
	for _, key := range sortedKeys(server.Env) {
		missing("env "+key, server.Env[key])
	}
	for _, key := range sortedKeys(server.Headers) {
		missing("header "+key, server.Headers[key])
	}
	if server.BearerToken != nil {
		missing("bearerToken", *server.BearerToken)
	}
	return out
}

// checkLaunch resolves a stdio command on PATH, or a remote host through DNS. A command that
// is a relative path is looked up in each of dirs, the project folders the server starts in;
// nil dirs mean a server outside any project, looked up in the current folder.
func checkLaunch(server Server, dirs []string, opts CheckOptions) []CheckFinding {
	if server.Command != "" {
		command, err := expandHome(server.Command)
		if err == nil && dirs != nil && isRelativePath(command) {
			var missing []string
			for _, dir := range dirs {
				// Not filepath.Join: it would resolve a leading .. without following a linked dir.
				if _, err := opts.LookPath(dir + string(filepath.Separator) + command); err != nil {
					missing = append(missing, dir)
				}
			}
			if len(missing) > 0 {
				return []CheckFinding{{Level: "error", Check: "command", Subject: server.Command, Message: fmt.Sprintf("command %s was not found in %s", server.Command, strings.Join(missing, ", "))}}
			}
			return nil
		}
		if err == nil {
			_, err = opts.LookPath(command)
		}
		if err != nil {
			return []CheckFinding{{Level: "error", Check: "command", Subject: server.Command, Message: fmt.Sprintf("command %s was not found on PATH", server.Command)}}
		}
		return nil
	}
	u, err := url.Parse(server.URL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return []CheckFinding{{Level: "error", Check: "url", Message: "url is not a valid HTTP(S) URL"}}
	}
	host := u.Hostname()
	if opts.SkipDNS || net.ParseIP(host) != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), dnsTimeout)
	defer cancel()
	if _, err := opts.LookupHost(ctx, host); err != nil {
		return []CheckFinding{{Level: "warning", Check: "dns", Subject: host, Message: fmt.Sprintf("host %s did not resolve", host)}}
	}
	return nil
}

// isRelativePath reports a command that is found from the folder it starts in. A bare name is
// looked up on PATH; \tool and C:tool name a drive or its root on Windows, so they are excluded.
func isRelativePath(command string) bool {
	return filepath.Base(command) != command && !os.IsPathSeparator(command[0]) && filepath.VolumeName(command) == ""
}

// checkHomeCommand reports a command that starts with ~. checkLaunch expands it to find the
// program, but sync writes it as is, and an Agent that starts it without a shell cannot.
// Claude Code is known to fail; the others are not verified, so they only warn. There is no
// Subject: a client would phrase it as a command that was not found.
func checkHomeCommand(server Server, target string, accounts map[string]Account) []CheckFinding {
	if expanded, err := expandHome(server.Command); err != nil || expanded == server.Command {
		return nil
	}
	agent := target
	if account, ok := accounts[target]; ok {
		agent = account.Agent
	}
	level, reason := "warning", "this Agent may not expand ~"
	if agent == "claude" {
		level, reason = "error", "Claude Code does not expand ~"
	}
	return []CheckFinding{{
		Level: level, Check: "command", Target: target,
		Message: fmt.Sprintf("command %s is written as is, and %s; use the full path or a name on PATH", server.Command, reason),
	}}
}

// Flags of each launcher whose value must not be mistaken for the package or image.
var (
	uvxValueFlags    = []string{"--python", "-p", "--index"}
	dockerValueFlags = []string{"-e", "--env", "-v", "--volume", "--name", "-p", "--publish", "-w", "--workdir", "--network", "--net", "-u", "--user", "--entrypoint", "--mount", "--platform", "--env-file", "-l", "--label", "-m", "--memory", "-h", "--hostname",
		"--cap-add", "--cap-drop", "--security-opt", "--pull", "--tmpfs", "--device", "--add-host", "--ulimit", "--cpus", "--shm-size", "--log-driver", "--log-opt", "--cidfile", "--ipc", "--pid", "--restart", "--runtime", "--gpus", "--dns", "--label-file", "--group-add", "--stop-signal", "--stop-timeout", "--health-cmd"}
)

// exactNpmVersion is a pinned npm version: exact semver, not a dist-tag or range (as Pi pins).
var exactNpmVersion = regexp.MustCompile(`^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

// checkPin warns when a stdio server's launcher fetches code at every start without a pinned
// version. It reads only command and args; a launcher it does not know yields nothing.
// shortcut: no support for launcher flags beyond the lists above, extend them when one shows up.
func checkPin(server Server) []CheckFinding {
	launcher := strings.TrimSuffix(strings.TrimSuffix(strings.ToLower(filepath.Base(server.Command)), ".cmd"), ".exe")
	if server.Command == "" || !slices.Contains([]string{"npx", "uvx", "pipx", "docker", "podman"}, launcher) {
		return nil
	}
	finding := func(level, name, message string) []CheckFinding {
		return []CheckFinding{{Level: level, Check: "pin", Subject: name, Message: message}}
	}
	// A local path or URL has no registry version to pin.
	remote := func(spec string) bool {
		return spec != "" && !strings.ContainsAny(spec[:1], "./") && !strings.Contains(spec, ":")
	}
	args := server.Args
	switch launcher {
	case "npx":
		// npx accepts --package more than once; each one is fetched.
		var out []CheckFinding
		pkgs, command := pinTargets(args, []string{"-p", "--package"}, nil)
		if len(pkgs) == 0 {
			pkgs = []string{command}
		}
		for _, pkg := range pkgs {
			if !remote(pkg) {
				continue
			}
			name, version := pkg, ""
			if i := strings.LastIndex(pkg, "@"); i > 0 { // i == 0 is only the scope
				name, version = pkg[:i], pkg[i+1:]
			}
			if !exactNpmVersion.MatchString(version) {
				out = append(out, finding("warning", name, fmt.Sprintf("npx runs %s without a pinned version; pin it, e.g. %s@<version>", name, name))...)
			}
		}
		return out
	case "uvx", "pipx":
		if launcher == "pipx" {
			if len(args) == 0 || args[0] != "run" {
				return nil
			}
			args = args[1:]
		}
		// The tool comes from --from or --spec, else the command; uvx --with adds more packages.
		from, with := []string{"--from", "--spec"}, []string{"--with", "-w"}
		froms, command := pinTargets(args, from, append(with, uvxValueFlags...))
		withs, _ := pinTargets(args, with, append(from, uvxValueFlags...))
		if len(froms) > 0 {
			command = froms[0]
		}
		var out []CheckFinding
		for _, spec := range append([]string{command}, withs...) {
			// Only the requirement counts: an environment marker after ';' can hold its own ==.
			requirement := strings.TrimSpace(strings.SplitN(spec, ";", 2)[0])
			// == pins unless it ends in a .* prefix match; uvx's tool@version is exact too.
			_, equal, pinned := strings.Cut(requirement, "==")
			_, at, versioned := strings.Cut(requirement, "@")
			if !remote(requirement) || pinned && !strings.Contains(equal, "*") || versioned && at != "" && at != "latest" {
				continue
			}
			name := requirement
			if i := strings.IndexAny(requirement, "=<>~!@[ "); i > 0 {
				name = requirement[:i]
			}
			out = append(out, finding("warning", name, fmt.Sprintf("%s runs %s without a pinned version; pin it, e.g. %s==<version>", launcher, name, name))...)
		}
		return out
	default: // docker, podman
		if len(args) == 0 || args[0] != "run" {
			return nil
		}
		_, image := pinTargets(args[1:], nil, dockerValueFlags)
		if image == "" || strings.Contains(image, "@") {
			return nil
		}
		name, tag := image, ""
		if i := strings.LastIndex(image, ":"); i > strings.LastIndex(image, "/") {
			name, tag = image[:i], image[i+1:]
		}
		if tag == "" || tag == "latest" {
			return finding("warning", name, fmt.Sprintf("%s runs image %s without a version tag; pin it, e.g. %s:<tag>", launcher, name, name))
		}
		return finding("info", name, fmt.Sprintf("image %s:%s uses a tag, which can move; pin a digest, e.g. %s@sha256:<digest>", name, tag, name))
	}
}

// pinTargets reads a launcher's args up to the command it runs: every value of pkgFlags, and
// that command, the first argument that is not a flag. valueFlags take a separate value, which
// is skipped.
func pinTargets(args, pkgFlags, valueFlags []string) (pkgs []string, command string) {
	for i := 0; i < len(args); i++ {
		name, value, joined := strings.Cut(args[i], "=")
		switch {
		case slices.Contains(pkgFlags, name):
			if !joined && i+1 < len(args) {
				i++
				value = args[i]
			}
			pkgs = append(pkgs, value)
		case slices.Contains(valueFlags, name) && !joined:
			i++
		case !strings.HasPrefix(args[i], "-"):
			return pkgs, args[i]
		}
	}
	return pkgs, ""
}

// checkClientRules renders the server alone, once per target, so a rule an Agent enforces
// names that Agent. A project server is rendered in its root. A server that names no targets
// is kept in Skillshare only.
func (s *Service) checkClientRules(source *Source, root, name string, server Server) []CheckFinding {
	shared := root == "" && server.Shared()
	if server.Targets != nil && len(server.Targets) == 0 && (!shared || len(source.SharedTargets(name)) == 0) {
		return []CheckFinding{{Level: "info", Check: "targets", Message: "kept in Skillshare only; no Agent receives it"}}
	}
	defaults := source.Targets
	if shared {
		if len(source.Users(name)) == 0 {
			return []CheckFinding{{Level: "info", Check: "use", Message: "not used by any project"}}
		}
		defaults = source.SharedTargets(name)
	}
	if root != "" {
		project := source.Projects[root]
		defaults = project.defaults(source)
		// Rendered alone, a switch-only entry could not see what decides its targets.
		server = followingSwitches(project.Servers, defaults, source)[name]
	}
	// render checks the server for target, or as written when target is empty.
	render := func(server Server, target string) error {
		alone := *source
		alone.Servers = map[string]Server{}
		alone.Projects = nil
		if root == "" {
			alone.Servers[name] = server
			// A shared server is written only to the projects that use it.
			if server.Shared() {
				alone.Projects = map[string]Project{}
				for _, user := range source.Users(name) {
					project := source.Projects[user]
					override := project.Overrides[name]
					if target != "" {
						// A project takes part only where it sends the server.
						if !slices.Contains(source.inRoot(user, name, source.Servers[name]).Targets, target) {
							continue
						}
						override.Targets = nil
					}
					project.Servers, project.Use = nil, []string{name}
					project.Overrides = setOverride(nil, name, override)
					alone.Projects[user] = project
				}
			}
		} else {
			project := source.Projects[root]
			// The shared servers it uses are checked on their own, under the global list.
			project.Servers, project.Use, project.Overrides = map[string]Server{name: server}, nil, nil
			alone.Projects = map[string]Project{root: project}
		}
		_, err := s.render(&alone)
		if err != nil && root != "" {
			// The finding already names its project.
			return errors.New(strings.TrimPrefix(err.Error(), root+": "))
		}
		return err
	}
	selected := server.Targets.orDefault(defaults)
	if shared {
		// A project's override may send it to targets of its own.
		selected = defaults
	}
	// A switch-only entry works out its own targets, so it is rendered as written.
	if server.Disabled || len(selected) == 0 {
		if err := render(server, ""); err != nil {
			return []CheckFinding{{Level: "error", Check: "client-rule", Message: err.Error()}}
		}
		return nil
	}
	var out []CheckFinding
	for _, target := range selected {
		one := server
		one.Targets = TargetList{target}
		if err := render(one, target); err != nil {
			out = append(out, CheckFinding{Level: "error", Check: "client-rule", Target: target, Message: err.Error()})
			continue
		}
		// Check only current recipients. The sync plan can also have conflicts
		// for former targets that no longer receive this command.
		out = append(out, checkHomeCommand(server, target, source.Accounts)...)
	}
	return out
}

// checkToolPolicy names each selected Agent that cannot hold a part of the server's tool
// policy, the same gaps the plan's notices list.
func checkToolPolicy(source *Source, root, name string, server Server) []CheckFinding {
	var loads []Server
	switch {
	case root != "":
		server.Targets = server.Targets.orDefault(source.Projects[root].defaults(source))
		loads = []Server{server}
	case server.Shared():
		// Each project that uses it may change its targets and tools.
		for _, user := range source.Users(name) {
			loads = append(loads, source.inRoot(user, name, server))
		}
	default:
		server.Targets = server.Targets.orDefault(source.Targets)
		loads = []Server{server}
	}
	var out []CheckFinding
	for _, load := range loads {
		for _, target := range load.Targets {
			agent := target
			if account, ok := source.Accounts[target]; ok {
				agent = account.Agent
			}
			if gaps := toolPolicyGaps(agent, load.Tools); len(gaps) > 0 {
				f := CheckFinding{Level: "warning", Check: "tools", Target: target, Message: toolPolicyMessage(target, gaps)}
				if !slices.Contains(out, f) {
					out = append(out, f)
				}
			}
		}
	}
	return out
}

// syncFinding says whether an Agent's entry matches what the source asks for.
func syncFinding(c Change) CheckFinding {
	f := CheckFinding{Level: "info", Check: "sync", Target: c.Target, Message: "in sync"}
	switch c.Action {
	case "unchanged":
		// Claude's local scope server of the same name wins over the synced one.
		if c.Message != "" {
			f.Level, f.Message = "warning", c.Message
		}
	case "adopt":
		f.Message = "already present; the next sync takes it over"
	case "add", "update":
		f.Level, f.Message = "warning", "not synced yet; run skillshare sync mcp"
	case "remove":
		f.Level, f.Message = "warning", "not synced yet; the next sync removes it from this Agent"
	case "conflict":
		f.Level, f.Message = "error", c.Message
	default:
		f.Level, f.Message = "warning", c.Action
	}
	return f
}

// checkKey names a server in its scope: a root under mcp.projects, or empty for the global list.
type checkKey struct{ root, name string }

func (k checkKey) server(source *Source) Server {
	if k.root == "" {
		return source.Servers[k.name]
	}
	return source.Projects[k.root].Servers[k.name]
}

// launchDirs are the project folders the server starts in: its own project, or each one sync
// writes a shared server to, without the missing folders sync skips. The list can be empty;
// it is nil only for a global server, which has no folder of its own.
func (k checkKey) launchDirs(source *Source) []string {
	server := k.server(source)
	roots := []string{k.root}
	if k.root == "" {
		if !server.Shared() {
			return nil
		}
		roots = source.Users(k.name)
	}
	dirs := []string{}
	for _, root := range roots {
		if k.root == "" && len(source.inRoot(root, k.name, server).Targets) == 0 {
			continue
		}
		if _, err := os.Stat(root); os.IsNotExist(err) {
			continue
		}
		dirs = append(dirs, root)
	}
	return dirs
}

// knownNames lists each server name once, whichever scopes declare it.
func knownNames(keys []checkKey) string {
	var names []string
	for _, k := range keys {
		if !slices.Contains(names, k.name) {
			names = append(names, k.name)
		}
	}
	if len(names) == 0 {
		return "none"
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

// defaults is the list a project's servers go to when they name none.
func (p Project) defaults(source *Source) []string {
	if p.Targets == nil {
		return source.Targets
	}
	return p.Targets
}

// orDefault is the list a server is written to: its own, or the config's default.
func (t TargetList) orDefault(defaults []string) TargetList {
	if t == nil {
		return defaults
	}
	return t
}
