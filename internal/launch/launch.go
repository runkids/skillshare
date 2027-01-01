package launch

import (
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/opencode"
	"skillshare/internal/plugin"
)

// Plan is how to start one target's Agent.
type Plan struct {
	Path string   // the program's file
	Args []string // the program's name, then its arguments
	Env  Env      // Unset also holds names that are not set at the moment
}

// Entry is a target that can be started on this machine.
type Entry struct {
	Name  string `json:"name"`
	Agent string `json:"agent"`
}

// command is the program and leading arguments of a target, and the Agent it runs. program is
// "" for a target with no terminal command.
func command(name string, target config.TargetConfig) (agent, program string, args []string) {
	agent = config.ScanAgent(name, target)
	if canonical := config.CanonicalTargetName(agent); canonical != "" {
		agent = canonical
	}
	words := config.LaunchCommand(agent)
	if len(words) == 0 {
		return agent, "", nil
	}
	program, args = words[0], words[1:]
	switch {
	case target.CLI != "":
		program = target.CLI
	case agent == "codex":
		program, _ = plugin.FindCodex()
	case agent == "opencode":
		program = opencode.FindCLI()
	}
	return agent, program, args
}

// Command is what a user types to start the account called name, or "" where run does not cover
// it: a plain target, which starts with the Agent's own command, a project's target, and a name
// that run would read as an option or that cannot be quoted for every Windows shell.
func Command(name string, target config.TargetConfig) string {
	if target.Agent == "" || target.ProjectRoot() != "" || strings.HasPrefix(name, "-") {
		return ""
	}
	if runtime.GOOS == "windows" && strings.ContainsAny(name, "\"$%`\\") {
		return ""
	}
	return "skillshare run " + QuoteArg(name)
}

// plainArg needs no quotes. A leading = does: zsh looks up a command by that name.
var plainArg = regexp.MustCompile(`^[A-Za-z0-9_@%+:,./-][A-Za-z0-9_@%+=:,./-]*$`)

// plainWindowsArg needs no quotes in PowerShell or cmd.exe. PowerShell splits at a comma.
var plainWindowsArg = regexp.MustCompile(`^[A-Za-z0-9_+=:./\\-]+$`)

// QuoteArg shows where an argument starts and ends, as a POSIX shell would take it, or on
// Windows with the double quotes both of its shells know.
func QuoteArg(arg string) string {
	if runtime.GOOS == "windows" {
		if plainWindowsArg.MatchString(arg) {
			return arg
		}
		return `"` + strings.ReplaceAll(arg, `"`, `\"`) + `"`
	}
	if plainArg.MatchString(arg) {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

// List returns the targets that New can start, by name.
func List(targets map[string]config.TargetConfig) []Entry {
	entries := []Entry{}
	for _, name := range slices.Sorted(maps.Keys(targets)) {
		agent, program, _ := command(name, targets[name])
		if program == "" {
			continue
		}
		if _, err := TargetEnv(name, targets[name]); err != nil {
			continue
		}
		if _, err := exec.LookPath(program); err == nil {
			entries = append(entries, Entry{Name: name, Agent: agent})
		}
	}
	return entries
}

// New plans the start of the target called name with the user's args, from a process whose
// environment is environ.
func New(targets map[string]config.TargetConfig, name string, args, environ []string) (*Plan, error) {
	name = config.ResolveTargetKey(targets, name)
	target, ok := targets[name]
	if !ok {
		return nil, fmt.Errorf("target '%s' not found; 'skillshare run' lists the targets that can be started", name)
	}
	agent, program, leading := command(name, target)
	if program == "" {
		return nil, fmt.Errorf("target '%s' cannot be started: Skillshare knows no terminal command for it", name)
	}
	path, err := exec.LookPath(program)
	if err != nil {
		if target.CLI != "" {
			return nil, fmt.Errorf("the cli of target '%s' cannot be run: %w", name, err)
		}
		return nil, fmt.Errorf("target '%s' is not installed here: %w", name, err)
	}
	argv0 := program
	if runtime.GOOS == "windows" && isBatch(path) {
		if real, first, ok := readShim(path); ok {
			path, argv0, leading = real, real, append(first, leading...)
		} else if err := batchArgsError(path, slices.Concat(leading, args)); err != nil {
			return nil, fmt.Errorf("target '%s' cannot be started: %w", name, err)
		}
	}
	env, err := TargetEnv(name, target)
	if err != nil {
		return nil, err
	}
	inherited := environMap(environ)
	for _, key := range leftovers(targets, inherited) {
		if _, set := env.Set[key]; !set && !slices.Contains(env.Unset, key) {
			env.Unset = append(env.Unset, key)
		}
	}
	slices.Sort(env.Unset)
	if agent == "opencode" && target.Agent != "" {
		private, err := openCodeServerFlag(path, args, env.Apply(environ))
		if err != nil {
			return nil, fmt.Errorf("target '%s' cannot be started: %w", name, err)
		}
		leading = append(leading, private...)
	}
	return &Plan{Path: path, Args: slices.Concat([]string{argv0}, leading, args), Env: env}, nil
}

// openCodeServerFlag makes OpenCode 2 read the account's folder. It otherwise uses one
// background server for every terminal, which keeps the folder it was started with: the
// account would open with another account's settings, or give plain opencode its own (seen
// with 2.7.0). OpenCode 1 has no such server and no such flag.
//
// The flag goes to everything but the subcommands known to reject it, because an unknown word
// can be the folder to open, and a rejected flag is better than a silently wrong account
// (packages/cli/src/commands/commands.ts, 2.7.0).
func openCodeServerFlag(path string, args, environ []string) ([]string, error) {
	version, err := opencode.Version(path, environ)
	if err != nil {
		return nil, fmt.Errorf("cannot read the OpenCode version: %w", err)
	}
	key, err := opencode.ConfigKey(version)
	if err != nil {
		return nil, err
	}
	if key != "plugins" || namesOpenCodeServer(args) {
		return nil, nil
	}
	command, sub := openCodeSubcommand(args)
	switch command {
	case "acp":
		// It then runs auth login, but takes no flag that would keep it off the shared server.
		if slices.ContainsFunc(args, func(arg string) bool { return arg == "--login" || strings.HasPrefix(arg, "--login=") }) {
			return nil, errors.New("'acp --login' uses the background server that every OpenCode account shares; use 'auth login' instead")
		}
		return nil, nil
	case "serve", "upgrade", "update", "uninstall":
		return nil, nil
	case "mcp", "plugin", "debug":
		command = strings.TrimSpace(command + " " + sub)
	}
	switch command {
	case "service", "pair", "machine", "debug heap-dump":
		return nil, fmt.Errorf("'%s' works on the background server that every OpenCode account shares; run it with OpenCode itself, as 'opencode %s'", command, command)
	case "mcp", "plugin", "debug", "mcp add", "plugin add", "plugin remove", "debug paths":
		return nil, nil
	}
	return []string{"--standalone"}, nil
}

// namesOpenCodeServer reports whether the user chose the server.
func namesOpenCodeServer(args []string) bool {
	if end := slices.Index(args, "--"); end >= 0 {
		args = args[:end]
	}
	return slices.ContainsFunc(args, func(arg string) bool {
		return arg == "--standalone" || arg == "--server" || strings.HasPrefix(arg, "--server=")
	})
}

// openCodeBooleans are the words OpenCode takes as the value of an on/off option before them.
var openCodeBooleans = []string{"true", "yes", "on", "1", "y", "false", "no", "off", "0", "n"}

// openCodeSubcommand returns the first two words of args, after the logging options that every
// subcommand takes. Any other option before a word belongs to the interactive session.
func openCodeSubcommand(args []string) (command, sub string) {
	var words []string
	for i := 0; i < len(args) && len(words) < 2; i++ {
		switch arg := args[i]; {
		case arg == "--log-level":
			i++
		case arg == "--print-logs":
			if i+1 < len(args) && slices.Contains(openCodeBooleans, args[i+1]) {
				i++
			}
		case strings.HasPrefix(arg, "--log-level="):
		case strings.HasPrefix(arg, "-"):
			i = len(args)
		default:
			words = append(words, arg)
		}
	}
	words = append(words, "", "")
	return words[0], words[1]
}
