package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/tailscale/hujson"
	"skillshare/internal/utils"
)

// Claude Code keeps a plugin's userConfig values in its user settings file under
// pluginConfigs["<plugin>@<marketplace>"].options and reads them from no other scope
// (#1249). Skillshare writes the declared values there itself: claude plugin configure
// takes values only on stdin and cannot clear a boolean or number option.

// OptionsChange names the keys a sync changes. Configured values stay private,
// including before the native schema can tell us which keys are sensitive.
type OptionsChange struct {
	Set   []string `json:"set,omitempty"`
	Unset []string `json:"unset,omitempty"`
}

// claudeConfigureVersion is the first Claude Code with plugin configure --json, the schema
// declared values are checked against before they are written.
const claudeConfigureVersion = "2.1.285"

var optionKeyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// validateOptions checks the shape of a binding's options. The plugin's own schema is
// checked when a sync writes them.
func validateOptions(name, target, agent string, options map[string]any) error {
	if len(options) == 0 {
		return nil
	}
	// An account known only by name ("") is checked when its Agent is.
	if agent != "claude" && agent != "" {
		return fmt.Errorf("plugin options are supported for Claude Code only: remove options from %s/%s", name, target)
	}
	for _, key := range slices.Sorted(maps.Keys(options)) {
		if !optionKeyPattern.MatchString(key) {
			return fmt.Errorf("invalid plugin option name %q for %s/%s", key, name, target)
		}
		if !optionValue(options[key]) {
			return fmt.Errorf("plugin option %s for %s/%s must be a boolean, a finite number, a single-line string or a list of strings", key, name, target)
		}
	}
	return nil
}

func optionValue(v any) bool {
	switch v := v.(type) {
	case bool, int, int64, uint64:
		return true
	case float64:
		return !math.IsNaN(v) && !math.IsInf(v, 0)
	case string:
		return !strings.ContainsAny(v, "\r\n")
	case []any:
		for _, item := range v {
			if s, ok := item.(string); !ok || strings.ContainsAny(s, "\r\n") {
				return false
			}
		}
		return true
	}
	return false
}

// asJSON is v as JSON decodes it, where every number is a float64 and every list an []any.
func asJSON(v any) any {
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var out any
	_ = json.Unmarshal(data, &out)
	return out
}

func (s *Service) claudeSettingsPath(target string) string {
	return filepath.Join(s.agentConfigDir(target), "settings.json")
}

// claudeSettings is Claude Code's user settings file as read: its bytes, its parsed form, and
// its pluginConfigs.
type claudeSettings struct {
	raw     []byte
	value   *hujson.Value
	configs map[string]map[string]json.RawMessage
	options map[string]any // the options stored for the plugin it was read for
}

func (s *Service) readClaudeSettings(target, id string) (*claudeSettings, error) {
	path := s.claudeSettingsPath(target)
	raw, value, _, err := readPackageConfig(filepath.Dir(path), path, "")
	if err != nil {
		return nil, fmt.Errorf("read Claude settings %s: %w", path, err)
	}
	clone := value.Clone()
	clone.Standardize()
	var body struct {
		PluginConfigs map[string]map[string]json.RawMessage `json:"pluginConfigs"`
	}
	read := &claudeSettings{raw: raw, value: value}
	err = json.Unmarshal(clone.Pack(), &body)
	if err == nil && body.PluginConfigs[id]["options"] != nil {
		err = json.Unmarshal(body.PluginConfigs[id]["options"], &read.options)
	}
	if err != nil {
		return nil, fmt.Errorf("read Claude settings %s: pluginConfigs: %w", path, err)
	}
	read.configs = body.PluginConfigs
	return read, nil
}

// diffOptions lists the declared options whose value differs from current, and the owned ones
// no longer declared that are still set.
func diffOptions(want, current map[string]any, owned []string) *OptionsChange {
	change := &OptionsChange{}
	for key, v := range want {
		if have, ok := current[key]; !ok || !reflect.DeepEqual(have, asJSON(v)) {
			change.Set = append(change.Set, key)
		}
	}
	for _, key := range owned {
		if _, declared := want[key]; !declared {
			if _, set := current[key]; set {
				change.Unset = append(change.Unset, key)
			}
		}
	}
	slices.Sort(change.Set)
	slices.Sort(change.Unset)
	if len(change.Set) == 0 && len(change.Unset) == 0 {
		return nil
	}
	return change
}

// ownedOptions is what Skillshare owns after a change: the owned keys still declared and
// the ones it set.
func ownedOptions(want map[string]any, owned []string, change *OptionsChange) []string {
	var next []string
	for _, key := range owned {
		if _, declared := want[key]; declared {
			next = append(next, key)
		}
	}
	if change != nil {
		for _, key := range change.Set {
			if !slices.Contains(next, key) {
				next = append(next, key)
			}
		}
	}
	slices.Sort(next)
	return next
}

type optionSpec struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Default     any      `json:"default"`
	Type        string   `json:"type"`
	Sensitive   bool     `json:"sensitive"`
	Multiple    bool     `json:"multiple"`
	Options     []string `json:"options"`
	Min         *float64 `json:"min"`
	Max         *float64 `json:"max"`
}

// optionsVersionError refuses a Claude Code version, as --version prints it, without plugin
// configure --json.
func optionsVersionError(version string) error {
	version = strings.TrimSpace(version)
	if fields := strings.Fields(version); len(fields) > 0 {
		if got := plainVersion(fields[0]); got != nil && slices.Compare(got, plainVersion(claudeConfigureVersion)) >= 0 {
			return nil
		}
	}
	return agentError{key: "plugins.error.optionsClaudeVersion", message: fmt.Sprintf("Setting plugin options needs Claude Code %s or later; this one is %s.", claudeConfigureVersion, version), args: map[string]string{"least": claudeConfigureVersion, "version": version}}
}

// checkOptions checks values against the plugin's userConfig, read from Claude Code.
func (s *Service) checkOptions(ctx context.Context, target, id, version string, want map[string]any, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	if err := optionsVersionError(version); err != nil {
		return err
	}
	data, err := s.run(ctx, target, "plugin", "configure", id, "--json")
	if err != nil {
		return err
	}
	var configured struct {
		Schema map[string]optionSpec `json:"schema"`
	}
	if err := json.Unmarshal(data, &configured); err != nil {
		return fmt.Errorf("read the options of %s: %w", id, err)
	}
	for _, key := range keys {
		spec, ok := configured.Schema[key]
		if !ok {
			known := strings.Join(slices.Sorted(maps.Keys(configured.Schema)), ", ")
			if known == "" {
				known = "none"
			}
			return agentError{key: "plugins.error.optionUnknown", message: fmt.Sprintf("%s has no option %s; its options are: %s.", id, key, known), args: map[string]string{"id": id, "option": key, "known": known}}
		}
		if spec.Sensitive {
			return agentError{key: "plugins.error.optionSensitive", message: fmt.Sprintf("Option %s of %s is sensitive; set it in Claude Code with /plugin configure, not in the Skillshare config.", key, id), args: map[string]string{"id": id, "option": key}}
		}
		if err := optionTypeProblem(spec, id, key, want[key]); err != nil {
			return err
		}
	}
	return nil
}

// optionTypeProblem says what is wrong with v for spec, or nil.
func optionTypeProblem(spec optionSpec, id, key string, v any) error {
	args := map[string]string{"id": id, "option": key}
	problem := func(name, says string) error {
		return agentError{key: name, message: fmt.Sprintf("Option %s of %s %s.", key, id, says), args: args}
	}
	switch spec.Type {
	case "boolean":
		if _, ok := v.(bool); !ok {
			return problem("plugins.error.optionNotBoolean", "takes true or false")
		}
	case "number":
		var n float64
		switch v := v.(type) {
		case int:
			n = float64(v)
		case int64:
			n = float64(v)
		case uint64:
			n = float64(v)
		case float64:
			n = v
		default:
			return problem("plugins.error.optionNotNumber", "takes a number")
		}
		if spec.Min != nil && n < *spec.Min || spec.Max != nil && n > *spec.Max {
			return problem("plugins.error.optionOutOfRange", "is out of its range")
		}
	case "string", "directory", "file":
		values := []string{}
		if list, ok := v.([]any); ok {
			if !spec.Multiple {
				return problem("plugins.error.optionNotList", "takes one value, not a list")
			}
			for _, item := range list {
				values = append(values, item.(string))
			}
		} else if str, ok := v.(string); ok {
			values = append(values, str)
		} else {
			return problem("plugins.error.optionNotString", "takes a string")
		}
		for _, value := range values {
			if len(spec.Options) > 0 && !slices.Contains(spec.Options, value) {
				args["choices"] = strings.Join(spec.Options, ", ")
				return problem("plugins.error.optionChoice", "takes one of: "+args["choices"])
			}
		}
	default:
		args["type"] = spec.Type
		return problem("plugins.error.optionType", "has a type Skillshare does not set ("+spec.Type+")")
	}
	return nil
}

// optionsScope refuses to set options where Claude Code would not read them: in project
// mode, or on a target that is not Claude Code.
func (s *Service) optionsScope(target string) error {
	if s.ProjectRoot != "" {
		return agentError{key: "plugins.error.optionsGlobalOnly", message: "Plugin options are set in global mode only, because Claude Code reads them from its user settings."}
	}
	if s.agentOf(NormalizeTarget(target)) != "claude" {
		return fmt.Errorf("plugin options are supported for Claude Code only, not %s", target)
	}
	return nil
}

func optionsNotInstalled(name, target string) error {
	return agentError{key: "plugins.error.optionsNotInstalled", message: fmt.Sprintf("%s is not installed in %s yet; sync to install it, then set its options.", name, target), args: map[string]string{"name": name, "target": target}}
}

// normalizeOptions gives a whole number from JSON, a float64, as an integer, so config.yaml
// reads 8 and not 8.0.
func normalizeOptions(options map[string]any) map[string]any {
	out := make(map[string]any, len(options))
	for key, v := range options {
		if f, ok := v.(float64); ok && f == math.Trunc(f) && math.Abs(f) <= 1<<53 {
			v = int64(f)
		}
		out[key] = v
	}
	return out
}

// optionsSaveChange is the options action's change: config gets the values once they pass
// the plugin's own schema, and the next sync writes them to Claude Code.
func (s *Service) optionsSaveChange(ctx context.Context, r Request, c Change, decl declaration, declared, exists bool, h Host) (Change, error) {
	if !declared {
		return c, fmt.Errorf("%s has no %s binding in config", c.Name, c.Target)
	}
	if !exists {
		return c, optionsNotInstalled(c.Name, c.Target)
	}
	want := normalizeOptions(r.Options)
	keys := slices.Sorted(maps.Keys(want))
	if err := s.checkOptions(ctx, c.Target, c.ID, h.Version, want, keys); err != nil {
		return c, err
	}
	change := &OptionsChange{}
	for _, key := range keys {
		if old, ok := decl.Options[key]; !ok || !reflect.DeepEqual(asJSON(old), asJSON(want[key])) {
			change.Set = append(change.Set, key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(decl.Options)) {
		if _, ok := want[key]; !ok {
			change.Unset = append(change.Unset, key)
		}
	}
	if len(change.Set) == 0 && len(change.Unset) == 0 {
		c.Action = "noop"
		return c, nil
	}
	c.Action, c.Options = "options", change
	c.Message, c.MessageKey = "Save options only. Run sync to write them to Claude Code.", "plugins.note.optionsSaved"
	return c, nil
}

// OptionField is one option of a Claude plugin as the dashboard edits it. A sensitive
// option never carries a value.
type OptionField struct {
	Key         string   `json:"key"`
	Type        string   `json:"type"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Default     any      `json:"default,omitempty"`
	Min         *float64 `json:"min,omitempty"`
	Max         *float64 `json:"max,omitempty"`
	Choices     []string `json:"choices,omitempty"`
	Multiple    bool     `json:"multiple,omitempty"`
	Sensitive   bool     `json:"sensitive,omitempty"`
	// Declared is the value config.yaml holds, nil when Skillshare leaves the option alone.
	Declared any `json:"declared"`
	// Current is the value in Claude Code's user settings, nil when it has none.
	Current any `json:"current"`
	// Configured is Claude Code's own answer: it has a value, a sensitive one included.
	Configured bool `json:"configured"`
}

// OptionsForm is a Claude binding's options in the order the plugin lists them.
type OptionsForm struct {
	ID      string        `json:"id"`
	Options []OptionField `json:"options"`
}

// OptionsForm reads a Claude binding's options from Claude Code and config.
func (s *Service) OptionsForm(ctx context.Context, name, target string) (*OptionsForm, error) {
	target = NormalizeTarget(target)
	if !namePattern.MatchString(name) {
		return nil, fmt.Errorf("invalid package name")
	}
	if err := s.optionsScope(target); err != nil {
		return nil, err
	}
	d, err := s.load()
	if err != nil {
		return nil, err
	}
	hosts := map[string]Host{}
	host := func(t string) Host {
		if h, ok := hosts[t]; ok {
			return h
		}
		hosts[t] = s.sharedHost(ctx, t)
		return hosts[t]
	}
	s.adoptLegacy(d, host, name)
	decl, declared := d.intent[name].Bindings[target]
	if !declared {
		return nil, fmt.Errorf("%s has no %s binding in config", name, target)
	}
	h := host(target)
	if h.Error != "" {
		return nil, agentError{key: h.ErrorKey, message: h.Error, args: h.ErrorArgs}
	}
	id := d.packages[name].Bindings[target].ID
	if id == "" || !slices.ContainsFunc(h.Installed, func(i Installed) bool { return i.ID == id }) {
		return nil, optionsNotInstalled(name, target)
	}
	if err := optionsVersionError(h.Version); err != nil {
		return nil, err
	}
	data, err := s.run(ctx, target, "plugin", "configure", id, "--json")
	if err != nil {
		return nil, err
	}
	var answer struct {
		Schema     json.RawMessage `json:"schema"`
		Configured []string        `json:"configured"`
	}
	var specs map[string]optionSpec
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, fmt.Errorf("read the options of %s: %w", id, err)
	}
	keys, err := objectKeys(answer.Schema)
	if err == nil {
		err = json.Unmarshal(answer.Schema, &specs)
	}
	if err != nil {
		return nil, fmt.Errorf("read the options of %s: %w", id, err)
	}
	read, err := s.readClaudeSettings(target, id)
	if err != nil {
		return nil, err
	}
	form := &OptionsForm{ID: id, Options: []OptionField{}}
	for _, key := range keys {
		spec := specs[key]
		f := OptionField{Key: key, Type: spec.Type, Title: spec.Title, Description: spec.Description, Default: spec.Default, Min: spec.Min, Max: spec.Max, Choices: spec.Options, Multiple: spec.Multiple, Sensitive: spec.Sensitive, Configured: slices.Contains(answer.Configured, key)}
		if spec.Sensitive {
			f.Default = nil
		} else {
			if v, ok := decl.Options[key]; ok {
				f.Declared = asJSON(v)
			}
			f.Current = read.options[key]
		}
		form.Options = append(form.Options, f)
	}
	return form, nil
}

// objectKeys lists a JSON object's keys in the order it gives them.
func objectKeys(raw json.RawMessage) ([]string, error) {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, fmt.Errorf("schema is not an object")
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

// planOptions gives a sync or check change for a Claude plugin what it does to its options:
// an installed plugin whose only difference is its options gets the configure action. An
// install or update writes them once Claude Code has the release, and checks them then.
func (s *Service) planOptions(ctx context.Context, r Request, d *document, host func(string) Host, c *Change) {
	if r.Action != "sync" && r.Action != "check" || c.Target == "" || c.ID == "" || c.Failed || c.Guidance || c.Binding.Cleanup || !c.Binding.Selected() || s.agentOf(c.Target) != "claude" {
		return
	}
	want := d.intent[c.Name].Bindings[c.Target].Options
	local := d.state.Bindings[c.Name][c.Target]
	receipt := local.Applied
	if receipt == nil {
		receipt = local.Pending
	}
	var owned []string
	if receipt != nil && receipt.Binding.ID == c.ID {
		owned = local.Options
	}
	if len(want) == 0 && len(owned) == 0 {
		return
	}
	refuse := func(err error) {
		key, args := ErrorKey(err)
		c.Action, c.Failed, c.Message, c.MessageKey, c.MessageArgs = "skip", true, err.Error(), key, args
	}
	switch c.Action {
	case "install":
		// Claude Code gives the plugin's schema once it has the plugin; its version is known now.
		if len(want) == 0 {
			// A new installation has no options, so none stay Skillshare's.
			c.reownOptions = true
			return
		}
		if err := optionsVersionError(host(c.Target).Version); err != nil {
			refuse(err)
			return
		}
		c.Options = &OptionsChange{Set: slices.Sorted(maps.Keys(want))}
		return
	case "noop", "import", "update", "update-available", "native-check":
	default:
		return
	}
	read, err := s.readClaudeSettings(c.Target, c.ID)
	switch {
	case err != nil && (c.Action == "noop" || c.Action == "import"):
		refuse(err)
		return
	case err != nil && c.Action == "update":
		// The update reports what is wrong with the settings when it writes the options.
		if len(want) > 0 {
			c.Options = &OptionsChange{Set: slices.Sorted(maps.Keys(want))}
		}
		return
	case err != nil:
		return
	}
	change := diffOptions(want, read.options, owned)
	if change == nil {
		// Owned options no longer declared are already gone, as after Claude Code reinstalled
		// the plugin: they are no longer Skillshare's, and one the user sets later stays.
		c.reownOptions = true
		return
	}
	if c.Action == "noop" || c.Action == "import" {
		if err := s.checkOptions(ctx, c.Target, c.ID, host(c.Target).Version, want, change.Set); err != nil {
			refuse(err)
			return
		}
	}
	// Check a new release's schema only after Claude Code has that release.
	c.Options = change
	if c.Action == "noop" {
		c.Action = "configure"
		c.Message, c.MessageKey, c.MessageArgs = optionsMessage(change)
		return
	}
	if c.Message == "" {
		c.Message, c.MessageKey, c.MessageArgs = optionsMessage(change)
	}
}

// OptionsNote says what a change does to a Claude plugin's options.
func OptionsNote(change *OptionsChange) string {
	message, _, _ := optionsMessage(change)
	return message
}

func optionsMessage(change *OptionsChange) (string, string, map[string]string) {
	set := strings.Join(change.Set, ", ")
	unset := strings.Join(change.Unset, ", ")
	args := map[string]string{"set": set, "unset": unset}
	switch {
	case unset == "":
		return "Set plugin options in Claude Code's user settings: " + set + ".", "plugins.note.optionsSet", args
	case set == "":
		return "Remove plugin options Skillshare set from Claude Code's user settings: " + unset + ".", "plugins.note.optionsUnset", args
	}
	return "Set plugin options in Claude Code's user settings: " + set + "; remove: " + unset + ".", "plugins.note.optionsSetUnset", args
}

// applyOptions writes want into the settings of an installed plugin and removes the owned options
// no longer declared. version is what claude --version printed. It returns the options
// Skillshare owns afterwards.
func (s *Service) applyOptions(ctx context.Context, target, id, version string, want map[string]any, owned []string) ([]string, error) {
	if len(want) == 0 && len(owned) == 0 {
		return nil, nil
	}
	path := s.claudeSettingsPath(target)
	if err := noSymlink(filepath.Dir(path), path); err != nil {
		return owned, err
	}
	unlock, err := utils.LockClaudeSettings(path)
	if err != nil {
		return owned, err
	}
	defer unlock()
	read, err := s.readClaudeSettings(target, id)
	if err != nil {
		return owned, err
	}
	change := diffOptions(want, read.options, owned)
	if change == nil {
		return ownedOptions(want, owned, nil), nil
	}
	if err := s.checkOptions(ctx, target, id, version, want, change.Set); err != nil {
		return owned, err
	}
	configs := read.configs
	if configs == nil {
		configs = map[string]map[string]json.RawMessage{}
	}
	entry := configs[id]
	if entry == nil {
		entry = map[string]json.RawMessage{}
	}
	// Keep the other values as written: a large number would not survive a float64.
	options := map[string]json.RawMessage{}
	if entry["options"] != nil {
		if err := json.Unmarshal(entry["options"], &options); err != nil {
			return owned, err
		}
	}
	for _, key := range change.Set {
		data, err := json.Marshal(want[key])
		if err != nil {
			return owned, err
		}
		options[key] = data
	}
	for _, key := range change.Unset {
		delete(options, key)
	}
	if len(options) == 0 {
		delete(entry, "options")
	} else {
		data, err := json.Marshal(options)
		if err != nil {
			return owned, err
		}
		entry["options"] = data
	}
	if len(entry) == 0 {
		delete(configs, id)
	} else {
		configs[id] = entry
	}
	data, err := json.Marshal(configs)
	if err != nil {
		return owned, err
	}
	patch, _ := json.Marshal([]map[string]any{{"op": "add", "path": "/pluginConfigs", "value": json.RawMessage(data)}})
	value := read.value
	if err := value.Patch(patch); err != nil {
		return owned, err
	}
	// Claude Code writes this file as two-space JSON, so keep its key order and layout.
	value.Standardize()
	var out bytes.Buffer
	if err := json.Indent(&out, value.Pack(), "", "  "); err != nil {
		return owned, err
	}
	out.WriteByte('\n')
	latest, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return owned, err
	}
	if !bytes.Equal(latest, read.raw) {
		return owned, fmt.Errorf("Claude settings changed while plugin options were written; sync again")
	}
	mode := os.FileMode(0600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := s.checkApplyIntent(); err != nil {
		return owned, err
	}
	if err := atomicNativeWrite(filepath.Dir(path), path, out.Bytes(), mode); err != nil {
		return owned, err
	}
	return ownedOptions(want, owned, change), nil
}

// markChangedOptions flags each Claude plugin whose options in Claude Code's user settings
// are not what config declares, so the plugin list and inspect show what sync would set.
func (s *Service) markChangedOptions(d *document) {
	for name, pack := range d.packages {
		for target, b := range pack.Bindings {
			want := d.intent[name].Bindings[target].Options
			owned := d.state.Bindings[name][target].Options
			if b.ID == "" || !b.Selected() || b.Cleanup || b.ContextChanged || len(want) == 0 && len(owned) == 0 || s.agentOf(target) != "claude" {
				continue
			}
			if read, err := s.readClaudeSettings(target, b.ID); err != nil || diffOptions(want, read.options, owned) == nil {
				continue
			}
			b.OptionsChanged = true
			pack.Bindings = maps.Clone(pack.Bindings)
			pack.Bindings[target] = b
			d.packages[name] = pack
		}
	}
}
