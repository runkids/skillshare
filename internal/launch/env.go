// Package launch works out how to start a target's Agent: the program, and the environment
// that selects the target's account.
package launch

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/plugin"
	"skillshare/internal/utils"
)

// Env is a change to the caller's environment: Unset is removed first, then Set is applied.
type Env struct {
	Set   map[string]string
	Unset []string
}

// envName is a portable environment variable name.
var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// accountEnv is what selects an account in its Agent: the variables that name its folder, and
// those that would pick another one. It leaves credentials and session folders alone, which
// the user can add to unset_env. The plugin commands have their own rules (plugin.Account),
// because they must also ignore the user's own OpenCode config file.
func accountEnv(agent string, target config.TargetConfig) Env {
	dir := target.ConfigDir
	switch agent {
	case "claude":
		return Env{Set: map[string]string{"CLAUDE_CONFIG_DIR": dir}}
	case "codex":
		return Env{Set: map[string]string{"CODEX_HOME": dir}}
	case "opencode":
		return Env{Set: map[string]string{"OPENCODE_CONFIG_DIR": dir}}
	case "pi":
		set := map[string]string{"PI_CODING_AGENT_DIR": dir}
		for _, name := range plugin.PiForkEnv {
			set[name] = dir
		}
		return Env{Set: set}
	case "omp":
		// A named profile ignores PI_CODING_AGENT_DIR, and PI_CONFIG_DIR moves ~/.omp and
		// every profile in it (packages/utils/src/dirs.ts).
		if name, ok := plugin.OMPProfile(dir); ok {
			return Env{Set: map[string]string{"OMP_PROFILE": name}, Unset: []string{"PI_CONFIG_DIR"}}
		}
		return Env{Set: map[string]string{"PI_CODING_AGENT_DIR": dir}, Unset: []string{"OMP_PROFILE", "PI_PROFILE"}}
	case "muse":
		// Muse reads $XDG_CONFIG_HOME/muse and $XDG_DATA_HOME/muse, so the variables are the
		// folders above config_dir and data_dir. Skillshare and other tools' folders move with
		// them, so remove SKILLSHARE_CONFIG: a skillshare command in the Agent must stop at the
		// missing config, not sync other targets into the account's parent folder.
		set := map[string]string{"XDG_CONFIG_HOME": filepath.Dir(filepath.Clean(dir))}
		if target.DataDir != "" {
			set["XDG_DATA_HOME"] = filepath.Dir(filepath.Clean(target.DataDir))
		}
		return Env{Set: set, Unset: []string{"SKILLSHARE_CONFIG"}}
	}
	return Env{}
}

// TargetEnv is the environment change a target's config asks for: its unset_env, and for an
// account what selects it. A variable the account sets wins over unset_env.
func TargetEnv(name string, target config.TargetConfig) (Env, error) {
	env := Env{}
	if target.Agent != "" {
		env = accountEnv(config.ScanAgent(name, target), target)
	}
	for _, v := range target.UnsetEnv {
		if !envName.MatchString(v) {
			return Env{}, fmt.Errorf("targets: %s: unset_env entry %q is not a variable name", name, v)
		}
		env.Unset = append(env.Unset, v)
	}
	env.Unset = slices.DeleteFunc(env.Unset, func(v string) bool { _, set := env.Set[v]; return set })
	slices.Sort(env.Unset)
	env.Unset = slices.Compact(env.Unset)
	return env, nil
}

// leftovers names the variables in environ that still select one of the accounts in targets,
// as in a shell that account's Agent was started in. They would start another target's Agent
// there. A variable the user points at any other folder stays.
func leftovers(targets map[string]config.TargetConfig, environ map[string]string) []string {
	found := map[string]bool{}
	for name, target := range targets {
		if target.Agent == "" {
			continue
		}
		for key, want := range accountEnv(config.ScanAgent(name, target), target).Set {
			if key == "OMP_PROFILE" {
				for _, v := range []string{"OMP_PROFILE", "PI_PROFILE"} {
					if strings.TrimSpace(environ[v]) == want {
						found[v] = true
					}
				}
				// OMP also exports a named profile's folder (setProfile in dirs.ts).
				if have := environ["PI_CODING_AGENT_DIR"]; have != "" && utils.SameDir(have, target.ConfigDir) {
					found["PI_CODING_AGENT_DIR"] = true
				}
			} else if have := environ[key]; have != "" && utils.SameDir(have, want) {
				found[key] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(found))
}

// envKey is how a variable's name is compared: Windows ignores its case.
func envKey(name string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(name)
	}
	return name
}

// environMap reads KEY=value entries; the last one of a name wins, as in os/exec.
func environMap(environ []string) map[string]string {
	out := make(map[string]string, len(environ))
	for _, item := range environ {
		if key, value, ok := strings.Cut(item, "="); ok {
			out[envKey(key)] = value
		}
	}
	return out
}

// Apply returns environ with the change made.
func (e Env) Apply(environ []string) []string {
	gone := map[string]bool{}
	for _, key := range slices.AppendSeq(slices.Clone(e.Unset), maps.Keys(e.Set)) {
		gone[envKey(key)] = true
	}
	out := slices.DeleteFunc(slices.Clone(environ), func(item string) bool {
		key, _, _ := strings.Cut(item, "=")
		return gone[envKey(key)]
	})
	for _, key := range slices.Sorted(maps.Keys(e.Set)) {
		out = append(out, key+"="+e.Set[key])
	}
	return out
}
