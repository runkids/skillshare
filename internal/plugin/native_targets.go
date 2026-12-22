package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// These clients do not yet expose a verified non-interactive lifecycle contract.
// Discovery still reports their native manifests without promising installation.
func automationProblem(target string) string {
	switch target {
	case "kimi":
		return "Kimi plugin discovery only: install with /plugins in Kimi; a non-interactive lifecycle adapter is not yet verified."
	case "hermes":
		return "Hermes plugin discovery only: native profile inventory and capability-consent handling are not yet verified. Use hermes plugins."
	case "devin":
		return "Devin plugin discovery only: local inventory, trust, and personal-cloud removal are not yet verified for automation. Use devin plugins."
	}
	return ""
}

func commandTarget(target string) bool {
	return target == "copilot" || target == "antigravity-cli" || target == "grok" || target == "muse" || target == "tern"
}

// nativeVerb is the command group a command target's CLI files its plugin commands under.
func nativeVerb(agent string) string {
	if agent == "muse" {
		return "plugins"
	}
	return "plugin"
}

// nativeRemove is the subcommand that uninstalls a plugin.
func nativeRemove(agent string) string {
	if agent == "muse" || agent == "tern" {
		return "remove"
	}
	return "uninstall"
}

func (s *Service) commandHost(ctx context.Context, target string) Host {
	h := Host{Target: target, Status: HostReady, Installed: []Installed{}, NoteKey: "plugins.note.native", Note: "Plugin registrations only; resource loading and native trust are verified in the Agent."}
	if s.ProjectRoot != "" {
		h.block("plugins.error.globalScopeOnly", "This plugin adapter supports global scope only; project operations never fall back to global.")
		return h
	}
	if name := s.museAccountStore(target); name != "" {
		h.block("plugins.error.museAccountStore", fmt.Sprintf("XDG_DATA_HOME points Muse at the plugin store of the %s account; run Skillshare from a shell without it to manage your own Muse plugins", name))
		h.ErrorArgs = map[string]string{"account": name}
		return h
	}
	version, err := s.run(ctx, target, "--version")
	h.Version = strings.TrimSpace(string(version))
	if err != nil {
		h.fail(err)
		return h
	}
	{
		agent := s.agentOf(target)
		if agent == "muse" {
			h.NoteKey = "plugins.note.muse"
			h.Note = "Muse runs a plugin's skills and commands once it is installed. Its hooks, MCP servers and agent definitions stay off until you approve them with muse plugins approve; Skillshare never approves them."
		}
		args := []string{nativeVerb(agent), "list", "--json"}
		var data []byte
		data, err = s.run(ctx, target, args...)
		if err == nil {
			h.Installed, err = parseCommandInventory(agent, data)
			h.Fingerprint = hash(data)
		}
	}
	if err != nil {
		h.fail(err)
	}
	return h
}

func parseCommandInventory(target string, data []byte) ([]Installed, error) {
	if target == "tern" {
		return parseTernInventory(data)
	}
	if target == "muse" {
		return parseMuseInventory(data)
	}
	if target == "antigravity-cli" {
		trimmed := strings.TrimSpace(string(data))
		if trimmed == "" || trimmed == "[]" || trimmed == "No imported plugins." || trimmed == "No plugins installed." {
			return []Installed{}, nil
		}
		var envelope struct {
			Imports json.RawMessage `json:"imports"`
		}
		if err := json.Unmarshal(data, &envelope); err == nil && envelope.Imports != nil {
			data = envelope.Imports
		}
	}
	var rows []struct {
		Name        string `json:"name"`
		Marketplace string `json:"marketplace"`
		Version     string `json:"version"`
		Enabled     *bool  `json:"enabled"`
		Source      string `json:"source"`
	}
	if json.Unmarshal(data, &rows) != nil || rows == nil {
		return nil, fmt.Errorf("unrecognized %s plugin inventory", target)
	}
	result := []Installed{}
	for _, row := range rows {
		if !namePattern.MatchString(row.Name) {
			return nil, fmt.Errorf("invalid native plugin name")
		}
		id := row.Name
		if target == "copilot" && row.Marketplace != "" {
			id += "@" + row.Marketplace
		}
		if !validTargetID(target, id) {
			return nil, fmt.Errorf("invalid native plugin identifier")
		}
		item := Installed{ID: id, Name: row.Name, Version: row.Version, Installed: true, Scope: "user", EnabledKnown: row.Enabled != nil}
		if row.Enabled != nil {
			item.Enabled = *row.Enabled
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *Service) verifyNativeTarget(ctx context.Context, target, action, id string) error {
	agent := s.agentOf(target)
	if s.ProjectRoot != "" {
		return fmt.Errorf("%s project plugin operations are unsupported", target)
	}
	if !validTargetID(agent, id) {
		return fmt.Errorf("invalid plugin identifier")
	}
	if agent == "grok" && (action == "install" || action == "update") {
		return fmt.Errorf("Grok requires native trust confirmation; install or update in Grok, then import. Skillshare never supplies --trust automatically")
	}
	command := action
	if action == "remove" || action == "uninstall" {
		command = nativeRemove(agent)
	}
	// Muse updates by installing the managed snapshot again, as agy does.
	if action == "update" && (agent == "antigravity-cli" || agent == "muse") {
		command = "install"
	}
	// agy handles --help on subcommands as ordinary arguments; its parent help is safe.
	args := []string{nativeVerb(agent), command, "--help"}
	if agent == "antigravity-cli" || agent == "tern" {
		args = []string{"plugin", "--help"}
	}
	_, err := s.run(ctx, target, args...)
	return err
}

func (s *Service) applyNativeTarget(ctx context.Context, c Change, b Binding, root string) error {
	agent := s.agentOf(c.Target)
	remove := c.Action == "remove" || c.Action == "uninstall"
	args := []string{nativeVerb(agent), "install", root}
	if remove {
		args = []string{nativeVerb(agent), nativeRemove(agent), b.ID}
	}
	if !remove && root == "" {
		return fmt.Errorf("this imported plugin has no reviewed reinstall source; install in the native client and import again")
	}
	// Reinstallation may reset a disabled native plugin. Require the native client
	// to update those installations rather than silently changing enablement.
	if c.Action == "update" && agent == "tern" {
		// Tern stores disabled ids separately from the installed copy.
		args = append(args, "--force")
	} else if c.Action == "update" && agent != "muse" {
		enabled := false
		for _, item := range s.host(ctx, c.Target).Installed {
			if item.ID == b.ID && item.EnabledKnown && item.Enabled {
				enabled = true
				break
			}
		}
		if !enabled {
			return fmt.Errorf("update this plugin in the native client to preserve its native enabled state")
		}
	}
	disabled := false
	if agent == "muse" && !remove {
		var err error
		if args, disabled, err = s.museInstallArgs(ctx, c.Target, b.ID, root, args); err != nil {
			return err
		}
		disabled = disabled || c.keepDisabled
	}
	if _, err := s.run(ctx, c.Target, args...); err != nil {
		// The generic failure would point at authentication; Muse's own check says what it refused.
		var failed agentError
		if agent == "muse" && !remove && errors.As(err, &failed) && failed.key == "plugins.error.commandFailed" {
			return agentError{cause: err, key: "plugins.error.museInstall", args: map[string]string{"path": root},
				message: fmt.Sprintf("Muse did not install the plugin; run muse plugins validate %s to see why. Muse refuses a plugin with an MCP server that is not stdio or sets env", root)}
		}
		return err
	}
	if agent == "muse" && disabled {
		if _, err := s.run(ctx, c.Target, nativeVerb(agent), "disable", b.ID); err != nil {
			return fmt.Errorf("Muse updated the plugin but did not keep it disabled: %w", err)
		}
	}
	h := s.host(ctx, c.Target)
	if h.Error != "" {
		return fmt.Errorf("native operation completed but verification failed: %s", h.Error)
	}
	for _, item := range h.Installed {
		if item.ID == b.ID {
			if remove {
				return fmt.Errorf("plugin remains installed")
			}
			return nil
		}
	}
	if remove {
		return nil
	}
	return fmt.Errorf("plugin was not found after native installation")
}

// parseMuseInventory reads muse plugins list --json: each entry wraps the installed record.
func parseMuseInventory(data []byte) ([]Installed, error) {
	var envelope struct {
		Plugins []struct {
			Record struct {
				ID      string `json:"id"`
				Version string `json:"version"`
				Enabled *bool  `json:"enabled"`
				Source  struct {
					Path string `json:"path"`
				} `json:"source"`
			} `json:"record"`
		} `json:"plugins"`
	}
	if json.Unmarshal(data, &envelope) != nil || envelope.Plugins == nil {
		return nil, fmt.Errorf("unrecognized muse plugin inventory")
	}
	result := []Installed{}
	for _, row := range envelope.Plugins {
		if !validTargetID("muse", row.Record.ID) {
			return nil, fmt.Errorf("invalid native plugin identifier")
		}
		item := Installed{ID: row.Record.ID, Name: row.Record.ID, Version: row.Record.Version, Installed: true, Scope: "user", EnabledKnown: row.Record.Enabled != nil, path: row.Record.Source.Path}
		if row.Record.Enabled != nil {
			item.Enabled = *row.Record.Enabled
		}
		result = append(result, item)
	}
	return result, nil
}

// museInstallArgs checks what Muse already holds under id before installing root. Muse
// refuses an id installed from another folder unless the user scope is named, so the
// scope is added only when that folder is one of Skillshare's own snapshots; a plugin
// the user installed from their own folder is left alone. disabled reports a plugin
// Muse lists as disabled, which Skillshare disables again after the install.
func (s *Service) museInstallArgs(ctx context.Context, target, id, root string, args []string) ([]string, bool, error) {
	h := s.host(ctx, target)
	if h.Error != "" {
		return nil, false, fmt.Errorf("could not read Muse's plugins: %s", h.Error)
	}
	for _, item := range h.Installed {
		if item.ID != id {
			continue
		}
		// Muse may record the folder with its symlinks resolved, so both sides are compared that way.
		if !utils.PathsEqual(sourcewalk.Canonical(item.path), sourcewalk.Canonical(root)) {
			if !s.museSnapshot(item) {
				return nil, false, fmt.Errorf("Muse already has a plugin named %s installed from %s; remove it in Muse first", id, item.path)
			}
			args = append(args, "--scope", "user")
		}
		return args, museDisabled(h.Installed, id), nil
	}
	return args, false, nil
}

// museSnapshot reports whether Muse installed item from one of Skillshare's snapshots.
func (s *Service) museSnapshot(item Installed) bool {
	return item.path != "" && utils.PathHasPrefix(sourcewalk.Canonical(item.path), sourcewalk.Canonical(s.managedRoot())+string(filepath.Separator))
}

// museForeign reports whether Muse now holds a source-managed binding's id from a folder of
// the user's own, which Skillshare must not remove. An imported binding is that folder.
func (s *Service) museForeign(target string, b Binding, item Installed) bool {
	return s.agentOf(target) == "muse" && b.Source != "" && !s.museSnapshot(item)
}

// museDisabled reports whether Muse lists id as disabled; an unknown state is not.
func museDisabled(installed []Installed, id string) bool {
	for _, item := range installed {
		if item.ID == id {
			return item.EnabledKnown && !item.Enabled
		}
	}
	return false
}

// museAccountStore names the Muse account whose data_dir is the store the plain muse target
// would use, which happens when XDG_DATA_HOME is set as that account sets it. Each would then
// replace or remove the other's plugins.
func (s *Service) museAccountStore(target string) string {
	if _, account := s.account(target); account || target != "muse" {
		return ""
	}
	own := sourcewalk.Canonical(museDataDir())
	for _, name := range s.accountNames() {
		if a := s.Accounts[name]; a.Agent == "muse" && utils.PathsEqual(sourcewalk.Canonical(a.DataDir), own) {
			return name
		}
	}
	return ""
}

// museDataDir is where Muse keeps installed plugins: $XDG_DATA_HOME/muse, by default
// ~/.local/share/muse. A relative XDG_DATA_HOME is ignored, as the XDG spec says.
func museDataDir() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "muse")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "muse")
}
