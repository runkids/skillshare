package shared

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
	"skillshare/internal/audit"
	"skillshare/internal/hooks"
	"skillshare/internal/mcp"
	"skillshare/internal/plugin"
)

// Validate both publication and incoming review without resolving environment
// variables, opening hook references or reading a native plugin's state.
func checkNative(kind, name string, raw json.RawMessage) error {
	var entry map[string]any
	if json.Unmarshal(raw, &entry) == nil && entry != nil && !hasCredentials(kind, entry) {
		switch kind {
		case "mcp":
			if portableServer(name, raw) {
				return nil
			}
		case "hooks":
			hook, err := hooks.ParseEntry(raw)
			if err == nil && hook.Validate(name) == nil && matchesNative(raw, hook) {
				for _, b := range hook.Bindings {
					if b.CodeFile != "" || len(b.FilesFrom) > 0 {
						return fmt.Errorf("hooks/%s: keep file references local", name)
					}
				}
				return nil
			}
		case "plugins":
			if portablePlugin(name, entry) {
				return nil
			}
		}
	}
	// Native validators can include input in errors. Never echo a rejected value.
	return fmt.Errorf("%s/%s: invalid or non-portable declaration; keep credentials, paths and private options local and use fromEnv for MCP values", kind, name)
}

// Require the same keys and values the native writer understands. A discarded
// legacy or case-variant field must not smuggle a value past the typed checks.
func matchesNative(raw json.RawMessage, value any) bool {
	data, err := json.Marshal(value)
	return err == nil && digest(data) == digest(raw)
}

func portableServer(name string, raw json.RawMessage) bool {
	// Avoid Server.UnmarshalJSON's migration of old dashboard fields.
	type server mcp.Server
	var v server
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&v) != nil || mcp.Server(v).Validate(name) != nil || !matchesNative(raw, v) || v.Disabled || mcp.Server(v).Shared() || len(v.Options)+len(v.PiOptions) > 0 || strings.Contains(v.URL, "?") {
		return false
	}
	for _, values := range []map[string]mcp.Value{v.Env, v.Headers} {
		for _, value := range values {
			if value.FromEnv == "" {
				return false
			}
		}
	}
	for _, target := range v.Targets {
		if !slices.Contains(mcp.Targets, target) {
			return false
		}
	}
	for _, arg := range append([]string{v.Command}, v.Args...) {
		if privateArgument.MatchString(arg) {
			return false
		}
	}
	return true
}

var privateArgument = regexp.MustCompile(`(?i)(^|[\s=])(/|~/|[a-z]:[\\/]|\.\./)|(^|\s)(-[Hu]\b|--?[^=\s]*(token|auth|pass(word)?|secret|key|cookie|header|credential|session|jwt|user\b))`)
var credential = regexp.MustCompile(`(?i)(token|auth(orization)?|pass(word|wd)?|secret|api[_-]?key|cookie|credential)["']?\s*[:=]|\bbearer\s+|://[^/\s]*@|://[^\s]*\?|-----BEGIN .*PRIVATE KEY|(^|\s)--[^=\s]*(token|secret|auth|password|api[-_]?key|cookie|credential)`)

func hasCredentials(kind string, entry map[string]any) bool {
	data, err := yaml.Marshal(entry)
	if err != nil || bytes.Contains(data, []byte(`\0`)) {
		return true
	}
	for _, finding := range audit.ScanContent(data, "declaration.yaml") {
		if finding.Pattern == "hardcoded-secret" {
			return true
		}
	}
	// Structured MCP references are validated separately. Their keys are
	// frequently named TOKEN or Authorization even when no value is present.
	if kind == "mcp" {
		entry = maps.Clone(entry)
		for _, key := range []string{"env", "headers", "bearerToken"} {
			delete(entry, key)
		}
		data, err = yaml.Marshal(entry)
	}
	return err != nil || credential.Match(data)
}

func portablePlugin(name string, entry map[string]any) bool {
	bindings, ok := entry["bindings"].(map[string]any)
	if !ok || !pluginFields(entry, false) {
		return false
	}
	for _, value := range bindings {
		b, ok := value.(map[string]any)
		if !ok || !pluginFields(b, true) {
			return false
		}
	}
	data, err := yaml.Marshal(map[string]any{"plugins": map[string]any{"version": 2, "packages": map[string]any{name: entry}}})
	return err == nil && plugin.Validate(data, nil) == nil
}

func pluginFields(fields map[string]any, binding bool) bool {
	for k, v := range fields {
		text, isString := v.(string)
		switch k {
		case "bindings":
			if binding {
				return false
			}
		case "source", "marketplace":
			if !isString || !plugin.PortableSource(text, k == "marketplace") || k == "marketplace" && !binding {
				return false
			}
		case "source_ref", "plugin", "entry", "native":
			if !isString || strings.HasPrefix(text, "/") || strings.Contains(text, "..") || strings.ContainsAny(text, "~\\:") || k == "native" && !binding {
				return false
			}
		case "sync", "imported":
			if _, ok := v.(bool); !ok || !binding {
				return false
			}
		default:
			return false
		}
	}
	return true
}
