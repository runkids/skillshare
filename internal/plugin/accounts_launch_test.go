package plugin_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/launch"
	"skillshare/internal/plugin"
)

// Plugin commands and 'skillshare run' keep separate rules for selecting an account. Both must
// name the same folder in the same variables, for every Agent that can have accounts.
func TestPluginCommandsAndRunSelectTheSameAccount(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, agent := range config.AgentConfigDirAgents() {
		target := config.TargetConfig{Agent: agent, ConfigDir: filepath.Join(home, "work", agent)}
		switch agent {
		case "omp":
			target.ConfigDir = filepath.Join(home, ".omp", "profiles", "work", "agent")
		case "muse":
			target.DataDir = filepath.Join(home, "data", "muse")
		}
		env, err := launch.TargetEnv("work", target)
		if err != nil {
			t.Fatal(err)
		}
		var run []string
		for name, value := range env.Set {
			run = append(run, name+"="+value)
		}
		account := plugin.Account{Agent: agent, Dir: target.ConfigDir, DataDir: target.DataDir}
		// OPENCODE_CONFIG= only keeps plugin commands off the user's own config file.
		commands := slices.DeleteFunc(account.EnvForTest(), func(item string) bool { return strings.HasSuffix(item, "=") })
		slices.Sort(run)
		slices.Sort(commands)
		if len(run) == 0 || !slices.Equal(run, commands) {
			t.Errorf("%s: run sets %q, plugin commands set %q", agent, run, commands)
		}
	}
}
