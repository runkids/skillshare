package audit

// Layers that can decide whether the rules skillshare ships run.
const (
	BuiltinSourceDefault = "default"
	BuiltinSourceGlobal  = "global"
	BuiltinSourceProject = "project"
)

// BuiltinRulesState reports whether the rules skillshare ships run and which
// layer decided it: the project audit-rules.yaml, the global one, or neither.
type BuiltinRulesState struct {
	Enabled bool   `json:"enabled"`
	Source  string `json:"source"`
	// Count is the number of built-in rules the switch turns off.
	Count int `json:"count"`
}

// rules returns the rules of a layer, nil for a missing file.
func (f *rulesFile) rules() []yamlRule {
	if f == nil {
		return nil
	}
	return f.Rules
}

// builtinState resolves the `builtin` key of the user layers. The innermost
// layer that sets it wins; without one the built-in rules run.
func builtinState(global, project *rulesFile) BuiltinRulesState {
	state := BuiltinRulesState{Enabled: true, Source: BuiltinSourceDefault, Count: switchableBuiltinCount()}
	switch {
	case project != nil && project.Builtin != nil:
		state.Enabled, state.Source = *project.Builtin, BuiltinSourceProject
	case global != nil && global.Builtin != nil:
		state.Enabled, state.Source = *global.Builtin, BuiltinSourceGlobal
	}
	return state
}

// detectorRule reports whether a built-in entry names a check that skillshare
// runs in code rather than with a line regex: the bundled-* configuration
// checks and whitespace padding. A user rule cannot take their place, so the
// switch leaves them to their own enabled setting.
func detectorRule(r yamlRule) bool {
	if r.ID == ruleWhitespacePadding {
		return true
	}
	for _, b := range bundledRules {
		if b.ID == r.ID {
			return true
		}
	}
	return false
}

// switchableBuiltinCount is the number of built-in rules the switch turns off.
func switchableBuiltinCount() int {
	n := 0
	for _, r := range builtinYAML() {
		if !detectorRule(r) {
			n++
		}
	}
	return n
}

// mergeRuleLayers merges the global and project layers (either may be nil)
// over base. When the layers turn the built-in rules off, every base rule that
// no layer replaced with its own regex is disabled and returned in
// switchedOff, except detector rules (see detectorRule). The switch covers
// every rule in base rather than a stored list of IDs, so rules a later
// release adds stay off as well. Per-rule overrides stay in the layers and
// apply again once the built-in rules are back on.
func mergeRuleLayers(base []yamlRule, global, project *rulesFile) (merged []yamlRule, switchedOff map[string]bool) {
	merged = base
	replaced := make(map[string]bool)
	for _, layer := range []*rulesFile{global, project} {
		if layer == nil {
			continue
		}
		merged = mergeYAMLRules(merged, layer.Rules)
		for _, r := range layer.Rules {
			if r.ID != "" && r.Regex != "" {
				replaced[r.ID] = true
			}
		}
	}
	if builtinState(global, project).Enabled {
		return merged, nil
	}

	// A layer sets the switch, so merged is a copy that keeps the base
	// rules at their positions and appends the user's new rules.
	off := false
	switchedOff = make(map[string]bool)
	for i := range base {
		if !replaced[merged[i].ID] && !detectorRule(merged[i]) {
			merged[i].Enabled = &off
			switchedOff[merged[i].ID] = true
		}
	}
	return merged, switchedOff
}

// loadRuleLayers reads the global audit-rules.yaml and, for a non-empty
// projectRoot, the project one.
func loadRuleLayers(projectRoot string) (global, project *rulesFile, err error) {
	if global, err = loadUserRulesFile(globalAuditRulesPath()); err != nil {
		return nil, nil, err
	}
	if projectRoot != "" {
		if project, err = loadUserRulesFile(ProjectAuditRulesPath(projectRoot)); err != nil {
			return nil, nil, err
		}
	}
	return global, project, nil
}

// BuiltinRulesFor reports whether the built-in rules run in global mode
// (empty projectRoot) or in the project at projectRoot, where the project
// audit-rules.yaml can override the global choice.
func BuiltinRulesFor(projectRoot string) (BuiltinRulesState, error) {
	global, project, err := loadRuleLayers(projectRoot)
	if err != nil {
		return BuiltinRulesState{}, err
	}
	return builtinState(global, project), nil
}

// SetBuiltinRulesFor turns the built-in rules on or off in the audit-rules.yaml
// of the mode (global for an empty projectRoot) and returns the new state. The
// file keeps its rules and records `builtin` only where it differs from what
// the outer layers decide (on for the global file, the global choice for a
// project file), so turning the rules back on in a project returns it to the
// global choice. It writes only when the key changes and resets the cached
// rules after a write. Like the other rule edits, a rewrite drops comments.
func SetBuiltinRulesFor(projectRoot string, enabled bool) (BuiltinRulesState, error) {
	global, project, err := loadRuleLayers(projectRoot)
	if err != nil {
		return BuiltinRulesState{}, err
	}
	path, file, inherited := globalAuditRulesPath(), global, true
	if projectRoot != "" {
		path, file, inherited = ProjectAuditRulesPath(projectRoot), project, builtinState(global, nil).Enabled
	}

	var want *bool
	if enabled != inherited {
		want = &enabled
	}
	var have *bool
	if file != nil {
		have = file.Builtin
	}
	if (have == nil) != (want == nil) || (have != nil && *have != *want) {
		if file == nil {
			file = &rulesFile{}
		}
		file.Builtin = want
		if err := writeRulesFile(path, file); err != nil {
			return BuiltinRulesState{}, err
		}
		ResetGlobalCache()
	}

	if projectRoot != "" {
		return builtinState(global, file), nil
	}
	return builtinState(file, nil), nil
}
