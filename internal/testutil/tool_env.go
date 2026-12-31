package testutil

import "os"

// ToolFolderEnv lists the variables that move a tool's own folder.
var ToolFolderEnv = []string{
	"CLAUDE_CONFIG_DIR", "CODEX_HOME", "CONTINUE_GLOBAL_DIR", "COPILOT_HOME", "FREEBUFF_CONFIG_DIR",
	"GOOSE_PATH_ROOT", "GROK_HOME",
	"HERMES_HOME", "KILO_CONFIG_DIR", "KIMI_CODE_HOME", "LETTA_CONFIG_DIR", "OPENCODE_CONFIG_DIR",
	"PI_CODING_AGENT_DIR", "VIBE_HOME",
}

// A test that sets only HOME would otherwise write to the folders these name on the
// developer's machine. Packages that need nothing else from testutil import it for this.
func init() {
	for _, env := range ToolFolderEnv {
		os.Unsetenv(env)
	}
}
