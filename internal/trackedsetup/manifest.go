package trackedsetup

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"

	"skillshare/internal/hooks"
)

// Deliberately accept a literal command grammar only. Never expand variables,
// interpret README text or evaluate a shell expression from a checkout.
var nodeCommand = regexp.MustCompile(`^node "\$\{(CLAUDE_)?PLUGIN_ROOT\}/hooks/([A-Za-z0-9_-][A-Za-z0-9_.-]*\.[cm]?js)"$`)

type group struct {
	Matcher string `json:"matcher,omitempty"`
	Hooks   []struct {
		Type    string `json:"type"`
		Command string `json:"command"`
		Timeout int    `json:"timeout"`
		Status  string `json:"statusMessage,omitempty"`
	} `json:"hooks"`
}

func readHooks(root, snapshot string) (hooks.Binding, error) {
	var b hooks.Binding
	if runtime.GOOS == "windows" {
		return b, fmt.Errorf("tracked hook commands require a POSIX shell")
	}
	data, err := os.ReadFile(filepath.Join(root, "hooks", "hooks.json"))
	if err != nil {
		return b, err
	}
	var m struct {
		Description string             `json:"description"`
		Hooks       map[string][]group `json:"hooks"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return b, err
	}
	if dec.Decode(new(any)) != io.EOF || len(m.Hooks) == 0 {
		return b, fmt.Errorf("invalid hooks/hooks.json")
	}
	for event, groups := range m.Hooks {
		if event != "PreToolUse" && event != "Stop" {
			return b, fmt.Errorf("unsupported tracked event %q", event)
		}
		for _, g := range groups {
			if _, err := regexp.Compile(g.Matcher); err != nil && g.Matcher != "*" {
				return b, err
			}
			for i, h := range g.Hooks {
				match := nodeCommand.FindStringSubmatch(h.Command)
				if h.Type != "command" || match == nil || h.Timeout <= 0 {
					return b, fmt.Errorf("unsupported %s hook: expected a plugin-relative Node command and a positive timeout", event)
				}
				rel := filepath.Join("hooks", match[2])
				info, err := os.Lstat(filepath.Join(root, rel))
				if err != nil || !info.Mode().IsRegular() {
					return b, fmt.Errorf("missing hook script %s", rel)
				}
				g.Hooks[i].Command = snapshotCommand(snapshot, match[2])
			}
		}
	}
	normalized, err := json.Marshal(m.Hooks)
	if err != nil {
		return b, err
	}
	err = json.Unmarshal(normalized, &b.Events)
	return b, err
}
