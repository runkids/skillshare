package hooks

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// External names native hooks another tool owns, such as an installer that
// rewrites its own entries on every upgrade. Skillshare lists them apart from the
// unmanaged hooks and never offers to import them. Command matches the command of a
// hook in an Agent's settings file; File matches the name of a hook file or folder.
// In both, * matches any run of characters.
type External struct {
	Command string `yaml:"command,omitempty" json:"command,omitempty"`
	File    string `yaml:"file,omitempty" json:"file,omitempty"`
}

type externalRules []External

func decodeExternal(node *yaml.Node, where string) ([]External, error) {
	if node == nil || node.Kind == yaml.ScalarNode && node.Tag == "!!null" {
		return nil, nil
	}
	if node.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("%s must be a list", where)
	}
	var rules []External
	for i, item := range node.Content {
		at := fmt.Sprintf("%s[%d]", where, i)
		if item.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("%s must be a mapping with command or file", at)
		}
		for j := 0; j < len(item.Content); j += 2 {
			if k := item.Content[j].Value; k != "command" && k != "file" {
				return nil, fmt.Errorf("%s: unknown field %q; use command or file", at, k)
			}
		}
		var rule External
		if err := item.Decode(&rule); err != nil {
			return nil, fmt.Errorf("%s: command and file must be strings", at)
		}
		if err := rule.check(at); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

// check refuses a rule that cannot work, at is where it was written.
func (rule External) check(at string) error {
	switch {
	case (rule.Command == "") == (rule.File == ""):
		return fmt.Errorf("%s needs exactly one of command or file", at)
	case strings.Trim(rule.Command+rule.File, "*") == "":
		return fmt.Errorf("%s matches every hook; name the other tool's command or file", at)
	case rule.File != "" && strings.ContainsAny(rule.File, `/\`):
		return fmt.Errorf("%s: file matches a file or folder name, not a path", at)
	}
	return nil
}

// AddExternal appends rule to hooks.external, refusing a rule the config could not load.
// A rule already there is not added twice. The rest of the config, other rules and
// their comments included, stays as written.
func (s *Service) AddExternal(rule External) error { return s.editRules("external", rule, addRule) }

// RemoveExternal takes rule out of hooks.external, and the key with the last rule.
func (s *Service) RemoveExternal(rule External) error {
	return s.editRules("external", rule, removeRule)
}

// addRule appends rule to the rule list under key. A rule already there is kept once.
func addRule(section *yaml.Node, key string, rule External) (bool, error) {
	if err := rule.check("rule"); err != nil {
		return false, err
	}
	list := field(section, key)
	if list == nil || list.Kind != yaml.SequenceNode {
		if err := put(section, key, []External{}); err != nil {
			return false, err
		}
		list = field(section, key)
	}
	if slices.ContainsFunc(list.Content, rule.isNode) {
		return false, nil
	}
	var item yaml.Node
	if err := item.Encode(rule); err != nil {
		return false, err
	}
	list.Content = append(list.Content, &item)
	// A hand-written `external: []` is a flow list, and removing the last rule leaves
	// `hooks: {}`; written out, the rules read as a block.
	section.Style &^= yaml.FlowStyle
	blockStyle(list)
	return true, nil
}

func removeRule(section *yaml.Node, key string, rule External) (bool, error) {
	list := field(section, key)
	if list == nil || list.Kind != yaml.SequenceNode {
		return false, nil
	}
	before := len(list.Content)
	list.Content = slices.DeleteFunc(list.Content, rule.isNode)
	if len(list.Content) == 0 {
		drop(section, key)
	}
	return len(list.Content) != before, nil
}

func (rule External) isNode(item *yaml.Node) bool {
	var got External
	return item.Decode(&got) == nil && got == rule
}

// editRules changes one rule list in the config as read under the lock, so a rule
// another writer added after the dashboard loaded is kept.
func (s *Service) editRules(key string, rule External, edit func(*yaml.Node, string, External) (bool, error)) error {
	lock, err := s.lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()
	source, err := s.readSource()
	if err != nil {
		return err
	}
	section, err := source.section()
	if err != nil {
		return err
	}
	changed, err := edit(section, key, rule)
	if err != nil || !changed {
		return err
	}
	return source.write(s.ProjectRoot != "")
}

// MatchExternal lists, for each rule, the native hooks it would name as another
// tool's among those no Skillshare config owns, in every scope List reads.
func (s *Service) MatchExternal(rules []External) ([][]Unmanaged, error) {
	for i, rule := range rules {
		if err := rule.check(fmt.Sprintf("rules[%d]", i)); err != nil {
			return nil, err
		}
	}
	s = s.memoProbe()
	source, err := s.readSource()
	if err != nil {
		return nil, err
	}
	state, _, err := s.loadLedger()
	if err != nil {
		return nil, err
	}
	out := make([][]Unmanaged, len(rules))
	for i, rule := range rules {
		_, matched := s.sortNative(source, state, externalRules{rule})
		out[i] = append([]Unmanaged{}, matched...)
	}
	return out, nil
}

// wildcard reports whether s matches pattern as a whole, where * stands for any run
// of characters, path separators and spaces included.
func wildcard(pattern, s string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return s == pattern
	}
	first, last := parts[0], parts[len(parts)-1]
	if !strings.HasPrefix(s, first) || !strings.HasSuffix(s[len(first):], last) {
		return false
	}
	s = s[len(first) : len(s)-len(last)]
	for _, part := range parts[1 : len(parts)-1] {
		i := strings.Index(s, part)
		if i < 0 {
			return false
		}
		s = s[i+len(part):]
	}
	return true
}

// file reports whether a hook file or folder name belongs to another tool.
func (r externalRules) file(name string) bool {
	for _, rule := range r {
		if rule.File != "" && wildcard(rule.File, name) {
			return true
		}
	}
	return false
}

// files splits names into the ones Skillshare reports and the ones another tool owns.
func (r externalRules) files(names []string) (plain, external []string) {
	for _, name := range names {
		if r.file(name) {
			external = append(external, name)
		} else {
			plain = append(plain, name)
		}
	}
	return plain, external
}

// copilotFiles splits Copilot hooks files like files, and also names a file another
// tool's when every hook in it is one element names: a file is imported whole, so a
// file with one other hook stays unmanaged.
func (r externalRules) copilotFiles(dir string, names []string) (plain, external []string) {
	for _, name := range names {
		if r.file(name) || r.copilotFile(filepath.Join(dir, name)) {
			external = append(external, name)
		} else {
			plain = append(plain, name)
		}
	}
	return plain, external
}

func (r externalRules) copilotFile(path string) bool {
	if !slices.ContainsFunc(r, func(rule External) bool { return rule.Command != "" }) {
		return false
	}
	data, _, _, err := safeRead(path)
	if err != nil {
		return false
	}
	events, err := copilotHooks(filepath.Base(path), data)
	if err != nil || len(events) == 0 {
		return false
	}
	for _, list := range events {
		items, ok := list.([]any)
		if !ok || len(items) == 0 {
			return false
		}
		for _, item := range items {
			if !r.element(item) {
				return false
			}
		}
	}
	return true
}

// element reports whether an event's element belongs to another tool: every handler
// in it runs a command, and every command matches a rule. A matcher group or an
// Antigravity block counts as one element.
func (r externalRules) element(item any) bool {
	handlers := hookHandlers(item)
	if len(handlers) == 0 {
		return false
	}
	for _, h := range handlers {
		commands := handlerCommands(h)
		if len(commands) == 0 {
			return false
		}
		for _, command := range commands {
			if !r.command(command) {
				return false
			}
		}
	}
	return true
}

// handlerCommands lists what a command handler runs: its command, a Copilot
// handler's bash and powershell, exec followed by its args, or a Muse handler's
// Windows command and onFailure handler. Other handler types run none.
func handlerCommands(h map[string]any) []string {
	if kind, set := h["type"]; set && kind != "command" {
		return nil
	}
	var commands []string
	for _, key := range []string{"command", "bash", "powershell", "commandWindows", "command_windows"} {
		if command, ok := h[key].(string); ok {
			commands = append(commands, command)
		}
	}
	if exec, ok := h["exec"].(string); ok {
		words := []string{exec}
		args, _ := h["args"].([]any)
		for _, arg := range args {
			if word, ok := arg.(string); ok {
				words = append(words, word)
			}
		}
		commands = append(commands, strings.Join(words, " "))
	}
	if next, ok := h["onFailure"].(map[string]any); ok {
		commands = append(commands, handlerCommands(next)...)
	}
	return commands
}

func (r externalRules) command(command string) bool {
	for _, rule := range r {
		if rule.Command != "" && wildcard(rule.Command, command) {
			return true
		}
	}
	return false
}

// hookHandlers lists the handlers in an element: the element itself, the hooks of a
// matcher group, or those under each event of an Antigravity block, in event order
// so the commands listed for it do not depend on map order.
func hookHandlers(item any) []map[string]any {
	obj, ok := item.(map[string]any)
	if !ok {
		return nil
	}
	if group, ok := obj["hooks"].([]any); ok {
		var out []map[string]any
		for _, h := range group {
			if handler, ok := h.(map[string]any); ok {
				out = append(out, handler)
			}
		}
		return out
	}
	for _, key := range []string{"type", "command", "bash", "powershell", "exec", "prompt", "url"} {
		if _, set := obj[key]; set {
			return []map[string]any{obj}
		}
	}
	var out []map[string]any
	for _, key := range sortedKeys(obj) {
		list, ok := obj[key].([]any)
		if !ok {
			continue
		}
		for _, element := range list {
			out = append(out, hookHandlers(element)...)
		}
	}
	return out
}
