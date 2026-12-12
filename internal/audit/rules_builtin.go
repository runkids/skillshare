package audit

import (
	"path/filepath"

	"skillshare/internal/projectdir"
)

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
	// Count is the number of rules skillshare ships.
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
	state := BuiltinRulesState{Enabled: true, Source: BuiltinSourceDefault, Count: len(builtinYAML())}
	switch {
	case project != nil && project.Builtin != nil:
		state.Enabled, state.Source = *project.Builtin, BuiltinSourceProject
	case global != nil && global.Builtin != nil:
		state.Enabled, state.Source = *global.Builtin, BuiltinSourceGlobal
	}
	return state
}

// mergeRuleLayers merges the global and project layers (either may be nil)
// over base. When the layers turn the built-in rules off, every base rule that
// no layer replaced with its own regex is disabled and returned in
// switchedOff. The switch covers every rule in base rather than a stored list
// of IDs, so rules a later release adds stay off as well. Per-rule overrides
// stay in the layers and apply again once the built-in rules are back on.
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

	shipped := make(map[string]bool, len(base))
	for _, r := range base {
		shipped[r.ID] = true
	}
	merged = append([]yamlRule(nil), merged...)
	off := false
	switchedOff = make(map[string]bool)
	for i, r := range merged {
		if shipped[r.ID] && !replaced[r.ID] {
			merged[i].Enabled = &off
			switchedOff[r.ID] = true
		}
	}
	return merged, switchedOff
}

// BuiltinRules reports whether the built-in rules run in global mode.
func BuiltinRules() (BuiltinRulesState, error) {
	global, err := loadUserRulesFile(globalAuditRulesPath())
	if err != nil {
		return BuiltinRulesState{}, err
	}
	return builtinState(global, nil), nil
}

// BuiltinRulesForProject reports whether the built-in rules run in project
// mode, where the project audit-rules.yaml can override the global choice.
func BuiltinRulesForProject(projectRoot string) (BuiltinRulesState, error) {
	global, err := loadUserRulesFile(globalAuditRulesPath())
	if err != nil {
		return BuiltinRulesState{}, err
	}
	project, err := loadUserRulesFile(filepath.Join(projectdir.Resolve(projectRoot), auditRulesFileName))
	if err != nil {
		return BuiltinRulesState{}, err
	}
	return builtinState(global, project), nil
}

// SetBuiltinRules turns the built-in rules on or off in the audit-rules.yaml
// at path, keeping its rules. inherited is what the layers outside path decide
// (on for the global file, the global choice for a project file): the file
// records `builtin` only when it differs, so turning the rules back on in a
// project returns it to the global choice.
func SetBuiltinRules(path string, enabled, inherited bool) error {
	f, err := loadUserRulesFile(path)
	if err != nil {
		return err
	}
	if f == nil {
		if enabled == inherited {
			return nil
		}
		f = &rulesFile{}
	}
	f.Builtin = nil
	if enabled != inherited {
		f.Builtin = &enabled
	}
	return writeRulesFile(path, f)
}
