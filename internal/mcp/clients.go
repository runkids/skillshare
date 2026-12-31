package mcp

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

// Additional clients share the portable model but differ in file scope and
// native field names. Empty refPrefix means interpolation is not verified;
// envRefsOnly means the client expands references only in env.
// typeKey names the field that holds localType or remoteType; empty means "type".
type clientFormat struct {
	key, typeKey, localType, remoteType, urlKey, refPrefix string
	globalPath, projectPath                                string
	stdioOnly, envRefsOnly                                 bool
}

func (f clientFormat) typeField() string { return cmp.Or(f.typeKey, "type") }

// piAdapterPath is pi-mcp-adapter's file next to Pi's built-in mcp.json. Since 0.23.0
// Skillshare only reads it, to import from it, and removes the entries it wrote there.
func piAdapterPath(path string) string {
	return filepath.Join(filepath.Dir(path), "mcp-adapter.json")
}

var clientFormats = map[string]clientFormat{
	"pi-roam":        {key: "mcpServers", urlKey: "url", refPrefix: "${", envRefsOnly: true, globalPath: ".config/pi/mcp.json", projectPath: ".pi/mcp.json"},
	"pi":             {key: "mcpServers", typeKey: "transport", urlKey: "url", refPrefix: "${", globalPath: ".pi/agent/mcp.json", projectPath: ".pi/mcp.json"},
	"omp":            {key: "mcpServers", localType: "stdio", remoteType: "http", urlKey: "url", refPrefix: "${", globalPath: ".omp/agent/mcp.json", projectPath: ".omp/mcp.json"},
	"amp":            {key: "amp.mcpServers", urlKey: "url", refPrefix: "${", globalPath: ".config/amp/settings.json", projectPath: ".amp/settings.json"},
	"claude-desktop": {key: "mcpServers", urlKey: "url", stdioOnly: true},
	"cline":          {key: "mcpServers", localType: "stdio", remoteType: "streamableHttp", urlKey: "url", refPrefix: "${env:"},
	"copilot":        {key: "mcpServers", localType: "local", remoteType: "http", urlKey: "url", refPrefix: "${", globalPath: ".copilot/mcp-config.json", projectPath: ".github/mcp.json"},
	"factory":        {key: "mcpServers", localType: "stdio", remoteType: "http", urlKey: "url", refPrefix: "${", globalPath: ".factory/mcp.json", projectPath: ".factory/mcp.json"},
	"gemini":         {key: "mcpServers", urlKey: "httpUrl", refPrefix: "${", globalPath: ".gemini/settings.json", projectPath: ".gemini/settings.json"},
	"goose":          {key: "extensions", localType: "stdio", remoteType: "streamable_http", urlKey: "uri", globalPath: ".config/goose/config.yaml"},
	"hermes":         {key: "mcp_servers", urlKey: "url", refPrefix: "${", globalPath: ".hermes/config.yaml"},
	"junie":          {key: "mcpServers", urlKey: "url", globalPath: ".junie/mcp/mcp.json", projectPath: ".junie/mcp/mcp.json"},
	"kiro":           {key: "mcpServers", urlKey: "url", refPrefix: "${", globalPath: ".kiro/settings/mcp.json", projectPath: ".kiro/settings/mcp.json"},
	"lmstudio":       {key: "mcpServers", urlKey: "url", globalPath: ".lmstudio/mcp.json"},
	// Muse also reads a project .mcp.json, the file Claude Code uses; Skillshare writes only
	// the user settings.json. A file that still keeps servers under mcp_servers keeps them there.
	"muse":     {key: "mcpServers", localType: "stdio", remoteType: "streamable-http", urlKey: "url", refPrefix: "${", envRefsOnly: true, globalPath: ".config/muse/settings.json"},
	"openclaw": {key: "mcp/servers", urlKey: "url", refPrefix: "${", globalPath: ".openclaw/openclaw.json"},
	"warp":     {key: "mcpServers", urlKey: "url", globalPath: ".warp/.mcp.json", projectPath: ".warp/.mcp.json"},
	"windsurf": {key: "mcpServers", urlKey: "serverUrl", refPrefix: "${env:", globalPath: ".codeium/windsurf/mcp_config.json"},
}

func (s *Service) additionalClientPath(target string, format clientFormat) (string, error) {
	if s.ProjectRoot != "" {
		if format.projectPath == "" {
			return "", fmt.Errorf("%s supports only global MCP configuration; use global mode", target)
		}
		if target == "copilot" {
			// Copilot gives .mcp.json precedence over .github/mcp.json. It may
			// belong to Claude, so do not silently overwrite or shadow it.
			if _, err := os.Lstat(filepath.Join(s.ProjectRoot, ".mcp.json")); err == nil {
				return "", fmt.Errorf("Copilot: .mcp.json overrides .github/mcp.json; consolidate the project configuration before syncing")
			} else if !os.IsNotExist(err) {
				return "", err
			}
		}
		return filepath.Join(s.ProjectRoot, filepath.FromSlash(format.projectPath)), nil
	}
	home := s.Home
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return "", err
		}
	}
	platform := s.Platform
	if platform == "" {
		platform = runtime.GOOS
	}
	xdg := s.ConfigDirs["xdg"]
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
	}
	appdata := s.ConfigDirs["appdata"]
	if appdata == "" {
		appdata = filepath.Join(home, "AppData", "Roaming")
	}
	switch target {
	case "openclaw":
		return openClawPath(home, s.ConfigDirs)
	case "hermes":
		if dir := s.ConfigDirs["hermes"]; dir != "" {
			if !filepath.IsAbs(dir) {
				return "", fmt.Errorf("HERMES_HOME must be absolute")
			}
			return filepath.Join(dir, "config.yaml"), nil
		}
		if platform == "windows" {
			base := s.ConfigDirs["localappdata"]
			if base == "" {
				base = filepath.Join(home, "AppData", "Local")
			}
			return filepath.Join(base, "hermes", "config.yaml"), nil
		}
	case "claude-desktop":
		switch platform {
		case "darwin":
			return filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json"), nil
		case "windows":
			return filepath.Join(appdata, "Claude", "claude_desktop_config.json"), nil
		default:
			return "", fmt.Errorf("Claude Desktop MCP configuration is supported on macOS and Windows")
		}
	case "cline":
		// Same order as Cline: CLINE_MCP_SETTINGS_PATH, CLINE_DATA_DIR, then CLINE_DIR or ~/.cline.
		const file = "cline_mcp_settings.json"
		for _, key := range []string{"cline-mcp", "cline-data", "cline"} {
			if dir := s.ConfigDirs[key]; dir != "" && !filepath.IsAbs(dir) {
				return "", fmt.Errorf("Cline config paths must be absolute")
			}
		}
		if path := s.ConfigDirs["cline-mcp"]; path != "" {
			return path, nil
		}
		if dir := s.ConfigDirs["cline-data"]; dir != "" {
			return filepath.Join(dir, "settings", file), nil
		}
		if dir := s.ConfigDirs["cline"]; dir != "" {
			return filepath.Join(dir, "data", "settings", file), nil
		}
		data := filepath.Join(home, ".cline", "data")
		// The extension moves its old VS Code storage to ~/.cline once and then stops reading
		// it. Until that has happened, the old file is the one Cline reads.
		if _, err := os.Lstat(data); err != nil {
			if vscode, err := s.nativePath("vscode"); err == nil {
				legacy := filepath.Join(filepath.Dir(vscode), "globalStorage", "saoudrizwan.claude-dev", "settings", file)
				if _, err := os.Lstat(legacy); err == nil {
					return legacy, nil
				}
			}
		}
		return filepath.Join(data, "settings", file), nil
	case "pi", "omp":
		if dir, _ := s.configDir(target); dir != "" {
			if !filepath.IsAbs(dir) {
				return "", fmt.Errorf("PI_CODING_AGENT_DIR must be absolute")
			}
			return filepath.Join(dir, "mcp.json"), nil
		}
	case "copilot":
		if dir := s.ConfigDirs["copilot"]; dir != "" {
			if !filepath.IsAbs(dir) {
				return "", fmt.Errorf("copilot config directory must be absolute")
			}
			return filepath.Join(dir, "mcp-config.json"), nil
		}
	case "muse":
		// A Muse account's config_dir is what that Muse reads as $XDG_CONFIG_HOME/muse.
		if dir, _ := s.configDir(target); dir != "" {
			if !filepath.IsAbs(dir) {
				return "", fmt.Errorf("muse config directory must be absolute")
			}
			return filepath.Join(dir, "settings.json"), nil
		}
		return filepath.Join(xdg, target, "settings.json"), nil
	case "amp":
		return filepath.Join(xdg, target, "settings.json"), nil
	case "goose":
		// Goose keeps its config under an absolute GOOSE_PATH_ROOT on every platform.
		if root := s.ConfigDirs["goose"]; root != "" {
			return filepath.Join(root, "config", "config.yaml"), nil
		}
		if platform == "windows" {
			return filepath.Join(appdata, "Block", "goose", "config", "config.yaml"), nil
		}
		return filepath.Join(xdg, "goose", "config.yaml"), nil
	}
	return filepath.Join(home, filepath.FromSlash(format.globalPath)), nil
}

func renderAdditionalClient(target string, format clientFormat, s Server) (map[string]any, error) {
	if format.stdioOnly && s.URL != "" {
		return nil, fmt.Errorf("%s supports stdio in its config file; configure remote connectors in the client", target)
	}
	if format.refPrefix == "" || format.envRefsOnly {
		reason, checked := "native environment interpolation is not documented", []map[string]Value{s.Env, s.Headers}
		if format.envRefsOnly {
			// The header would carry the text ${NAME}.
			reason, checked = "it expands references only in env", checked[1:]
		}
		if s.BearerToken != nil {
			return nil, fmt.Errorf("%s: fromEnv is not supported because %s", target, reason)
		}
		for _, values := range checked {
			for _, v := range values {
				if v.FromEnv != "" {
					return nil, fmt.Errorf("%s: fromEnv is not supported because %s", target, reason)
				}
			}
		}
	}
	if target == "openclaw" {
		// OpenClaw substitutes only upper-case names; it would pass ${docs_key} on as text.
		for _, values := range []map[string]Value{s.Env, s.Headers} {
			for _, v := range values {
				if v.FromEnv != "" && !openClawEnvName.MatchString(v.FromEnv) {
					return nil, fmt.Errorf("OpenClaw reads only upper-case environment variables; rename %s", v.FromEnv)
				}
			}
		}
		if s.BearerToken != nil && s.BearerToken.FromEnv != "" && !openClawEnvName.MatchString(s.BearerToken.FromEnv) {
			return nil, fmt.Errorf("OpenClaw reads only upper-case environment variables; rename %s", s.BearerToken.FromEnv)
		}
	}
	resolve := func(v Value) string {
		if v.FromEnv != "" {
			return format.refPrefix + v.FromEnv + "}"
		}
		return v.Literal
	}
	values := func(src map[string]Value) map[string]string {
		out := map[string]string{}
		for k, v := range src {
			out[k] = resolve(v)
		}
		return out
	}
	typeKey := format.typeField()
	out := map[string]any{}
	if s.Command != "" {
		out["command"] = s.Command
		if format.localType != "" {
			out[typeKey] = format.localType
		}
		if len(s.Args) > 0 {
			out["args"] = s.Args
		} else if target == "copilot" || target == "warp" || target == "goose" {
			out["args"] = []string{}
		}
		if len(s.Env) > 0 {
			out["env"] = values(s.Env)
		}
	} else {
		out[format.urlKey] = s.URL
		if format.remoteType != "" {
			out[typeKey] = format.remoteType
		}
		headers := values(s.Headers)
		if s.BearerToken != nil {
			headers["Authorization"] = "Bearer " + resolve(*s.BearerToken)
		}
		if len(headers) > 0 {
			out["headers"] = headers
		}
	}
	if target == "omp" {
		for _, key := range []string{"env", "headers"} {
			values, _ := out[key].(map[string]string)
			for _, value := range values {
				if strings.HasPrefix(value, "!") {
					return nil, fmt.Errorf("OMP: a literal beginning with ! would run a command; use fromEnv instead")
				}
			}
		}
	}
	if target == "copilot" {
		// Copilot lists the tools it enables, by exact name, or "*" for all of them.
		out["tools"] = []string{"*"}
		if allow, _, _ := namedTools(s.Tools, false); allow != nil {
			out["tools"] = allow
		}
	}
	if target == "openclaw" {
		if s.URL != "" {
			out["transport"] = "streamable-http" // without it, OpenClaw connects to a url with SSE
		}
		// OpenClaw drops a tool unless include matches it, and always when exclude does, with * as
		// the only wildcard, as Skillshare's policy reads.
		filter := map[string]any{}
		if len(s.Tools.Allow) > 0 && !slices.Contains(s.Tools.Allow, "*") {
			filter["include"] = s.Tools.Allow
		}
		if len(s.Tools.Deny) > 0 {
			filter["exclude"] = s.Tools.Deny
		}
		if len(filter) > 0 {
			out["toolFilter"] = filter
		}
	}
	if target == "goose" {
		out["enabled"] = true
		out["name"] = "server" // The plan supplies the actual portable server name.
		if command, ok := out["command"]; ok {
			out["cmd"] = command
			delete(out, "command")
		}
		if env, ok := out["env"]; ok {
			out["envs"] = env
			delete(out, "env")
		}
	}
	return out, nil
}

// museSpelled spells a Muse entry for the key that holds it: mcpServers names the transport in
// type, mcp_servers in transport, with streamable_http. Muse turns MCP off for an entry with a
// legacy field beside its canonical one, so required replaces mode.
func museSpelled(entry map[string]any, legacy bool) map[string]any {
	if entry == nil {
		return nil
	}
	out := maps.Clone(entry)
	from, to, remote := "transport", "type", "streamable-http"
	if legacy {
		from, to, remote = "type", "transport", "streamable_http"
	}
	if kind, ok := out[from]; ok {
		delete(out, from)
		if kind == "streamable-http" || kind == "streamable_http" {
			kind = remote
		}
		out[to] = kind
	}
	if _, ok := out["required"]; ok {
		delete(out, "mode")
	}
	return out
}

func additionalManagedFields(target string) []string {
	// Muse's transport is the legacy spelling of type: managing both keeps the hash of an entry
	// Skillshare wrote with it, and a rewrite never carries both.
	if target == "hermes" || target == "muse" {
		return []string{"type", "transport", "command", "args", "env", "url", "headers", "enabled", "disabled"}
	}
	if target == "openclaw" {
		return []string{"type", "transport", "command", "args", "env", "url", "headers", "toolFilter", "enabled", "disabled"}
	}
	if target == "pi" {
		return []string{"type", "command", "args", "env", "url", "headers", "transport", "disabled", "enabled"}
	}
	format, ok := clientFormats[target]
	if !ok {
		return managedFields[target]
	}
	if target == "goose" {
		return []string{"type", "name", "cmd", "args", "envs", "env_keys", "uri", "headers", "enabled", "disabled"}
	}
	return []string{"type", format.typeField(), "command", "args", "env", "url", format.urlKey, "headers", "enabled", "disabled"}
}

var openClawEnvName = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

// openClawRejected are names OpenClaw refuses in a server entry, so its Gateway would not start.
var openClawRejected = []string{"timeout", "connectTimeout", "connect_timeout", "workingDirectory", "supports_parallel_tool_calls", "ssl_verify", "client_cert", "client_key"}

// openClawPath resolves openclaw.json as OpenClaw does: OPENCLAW_CONFIG_PATH names the file,
// OPENCLAW_STATE_DIR its folder, OPENCLAW_PROFILE a ~/.openclaw-<profile> folder, and
// OPENCLAW_HOME the home they sit in.
func openClawPath(home string, dirs map[string]string) (string, error) {
	if file := dirs["openclaw-config"]; file != "" {
		if !filepath.IsAbs(file) {
			return "", fmt.Errorf("OPENCLAW_CONFIG_PATH must be absolute")
		}
		return file, nil
	}
	if state := dirs["openclaw-state"]; state != "" {
		if !filepath.IsAbs(state) {
			return "", fmt.Errorf("OPENCLAW_STATE_DIR must be absolute")
		}
		return filepath.Join(state, "openclaw.json"), nil
	}
	if dir := dirs["openclaw-home"]; dir != "" {
		if !filepath.IsAbs(dir) {
			return "", fmt.Errorf("OPENCLAW_HOME must be absolute")
		}
		home = dir
	}
	folder := ".openclaw"
	if profile := dirs["openclaw-profile"]; profile != "" && profile != "default" {
		folder += "-" + profile
	}
	return filepath.Join(home, folder, "openclaw.json"), nil
}
