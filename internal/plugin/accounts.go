package plugin

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sort"
)

// Account is a target that is another config directory of a built-in Agent, such as a
// second Claude account. Its plugins are installed by the Agent's own CLI, run against Dir.
type Account struct {
	Agent string
	Dir   string
	// CLI runs the plugin commands instead of the Agent's own executable, for a compatible
	// CLI such as omo for Pi. Empty means the Agent's.
	CLI string
	// DataDir is what a Muse account's Muse reads as $XDG_DATA_HOME/muse, where it installs
	// plugins. A Muse account without one is not a plugin target, so it never shares yours.
	DataDir string
}

// accountEnv names, for each Agent whose plugins follow its config directory, the
// environment variable that points its CLI at another one. OMP profiles use OMP_PROFILE instead.
var accountEnv = map[string]string{"claude": "CLAUDE_CONFIG_DIR", "codex": "CODEX_HOME", "opencode": "OPENCODE_CONFIG_DIR", "pi": "PI_CODING_AGENT_DIR"}

// piForkEnv are the variables Pi forks read before PI_CODING_AGENT_DIR (senpi, and omo
// built on it). One left in the user's environment would win over the account's directory.
var piForkEnv = []string{"SENPI_CODING_AGENT_DIR", "OMO_CODING_AGENT_DIR"}

// ompProfile is the named OMP profile a config_dir belongs to, if any.
func (a Account) ompProfile() (string, bool) {
	if a.Agent != "omp" {
		return "", false
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	return ompAccountProfile(home, a.Dir)
}

// env points an account's CLI at the account's directory.
func (a Account) env() []string {
	// Muse reads $XDG_CONFIG_HOME/muse and $XDG_DATA_HOME/muse, and config_dir and data_dir
	// are those folders, so the variables are the folders above them.
	if a.Agent == "muse" {
		return []string{"XDG_CONFIG_HOME=" + filepath.Dir(filepath.Clean(a.Dir)), "XDG_DATA_HOME=" + filepath.Dir(filepath.Clean(a.DataDir))}
	}
	if name, ok := a.ompProfile(); ok {
		return []string{"OMP_PROFILE=" + name}
	}
	env := []string{accountEnv[a.Agent] + "=" + a.Dir}
	if a.Agent == "pi" {
		for _, name := range piForkEnv {
			env = append(env, name+"="+a.Dir)
		}
	}
	if a.Agent == "opencode" {
		env = append(env, "OPENCODE_CONFIG=")
	}
	return env
}

// account resolves a target that is another config directory of an Agent. A project's
// plugins belong to the project rather than to one account, so accounts are global only.
func (s *Service) account(target string) (Account, bool) {
	a, ok := s.Accounts[target]
	if !ok || s.ProjectRoot != "" || a.Dir == "" {
		return Account{}, false
	}
	return a, a.plugins()
}

// plugins reports whether Skillshare can point the account's CLI at the account's own
// plugins: through its Agent's variable, or for Muse, only once data_dir names its store.
func (a Account) plugins() bool {
	if a.Agent == "muse" {
		return a.DataDir != ""
	}
	if a.Agent == "omp" {
		_, ok := a.ompProfile()
		return ok
	}
	_, ok := accountEnv[a.Agent]
	return ok
}

// agentOf is the Agent that runs a target: an account's Agent, or the target itself.
func (s *Service) agentOf(target string) string {
	if a, ok := s.account(target); ok {
		return a.Agent
	}
	return target
}

// accountNames lists this configuration's accounts, in the order they are shown.
func (s *Service) accountNames() []string {
	names := []string{}
	for name := range s.Accounts {
		if _, ok := s.account(name); ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// accountAgents maps each account to its Agent, for the checks that read config alone.
func (s *Service) accountAgents() map[string]string {
	agents := map[string]string{}
	for _, name := range s.accountNames() {
		agents[name] = s.Accounts[name].Agent
	}
	return agents
}

func (s *Service) supportsTarget(target string) bool {
	_, ok := s.account(target)
	return ok || slices.Contains(Targets, target)
}

// targets are the plugin targets of this configuration: the built-in Agents and its accounts.
func (s *Service) targets() []string {
	return append(slices.Clone(Targets), s.accountNames()...)
}

// TargetDefinitions adds this configuration's accounts to the built-in targets. An account
// takes the operations of the Agent it is another config directory of.
func (s *Service) TargetDefinitions() []TargetDefinition {
	definitions := TargetDefinitions()
	for i := range definitions {
		definitions[i].Npm = s.npmTarget(definitions[i].Target)
	}
	accounts := []TargetDefinition{}
	for _, name := range s.accountNames() {
		for _, d := range definitions {
			if d.Target == s.Accounts[name].Agent {
				d.Target, d.Label, d.Project, d.Agent = name, name, false, s.Accounts[name].Agent
				d.Npm = s.npmTarget(name)
				accounts = append(accounts, d)
				break
			}
		}
	}
	return append(definitions, accounts...)
}

// Discover resolves a source for this configuration. An account takes the entries of the
// Agent it is another config directory of, so it is offered wherever that Agent is.
func (s *Service) Discover(ctx context.Context, source, ref, entry string) (*Discovery, error) {
	if isNpmSource(source) {
		return nil, npmDiscoverError(source)
	}
	d, err := DiscoverOptions(ctx, source, ref, entry)
	if err != nil {
		return nil, err
	}
	return s.withAccounts(d), nil
}

// DiscoverManaged is Discover for the package name already manages. Its reviewed snapshot
// answers when it is of the same source, so opening the plugin does not clone it again.
func (s *Service) DiscoverManaged(ctx context.Context, name, source, ref, entry string) (*Discovery, error) {
	if d := s.discoverSnapshot(ctx, name, source, ref, entry); d != nil {
		return s.withAccounts(d), nil
	}
	return s.Discover(ctx, source, ref, entry)
}

func (s *Service) withAccounts(d *Discovery) *Discovery {
	d.TargetDefinitions = s.TargetDefinitions()
	for i := range d.Candidates {
		c := &d.Candidates[i]
		for _, name := range s.accountNames() {
			info, ok := c.TargetInfo[s.Accounts[name].Agent]
			if !ok {
				continue
			}
			c.TargetInfo[name] = info
			if info.Problem == "" && !slices.Contains(c.Targets, name) {
				c.Targets = append(c.Targets, name)
			}
		}
		slices.Sort(c.Targets)
	}
	return d
}
