package hooks

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"skillshare/internal/filepreview"
)

// NativeHook is one hook as an Agent's own files hold it now, whoever wrote it: a
// handler of an event, or a file a code Agent loads.
type NativeHook struct {
	// ID identifies the row while its content and place in the file stay the same.
	ID      string `json:"id"`
	Target  string `json:"target"`
	Path    string `json:"path"`
	Project string `json:"project,omitempty"`
	// Event is empty for a code Agent's file, whose events are in its code.
	Event   string `json:"event,omitempty"`
	Matcher string `json:"matcher,omitempty"`
	// Condition is the command's own `if`, which some Agents check besides the matcher.
	Condition string `json:"condition,omitempty"`
	// Type is the handler type when it is not a command.
	Type     string   `json:"type,omitempty"`
	Commands []string `json:"commands,omitempty"`
	// Source is the Antigravity block or hook file the row was read from.
	Source string `json:"source,omitempty"`
	// Entry is the Skillshare hook that wrote it. Other marks one another Skillshare
	// config owns.
	Entry string `json:"entry,omitempty"`
	Other bool   `json:"other,omitempty"`
	// Program names who wrote an unmanaged hook, inferred from what it runs, and Rule
	// is the hooks.external or hooks.blocked rule that names this hook.
	Program string    `json:"program,omitempty"`
	Rule    *External `json:"rule,omitempty"`
	// Hidden and Blocked are the config's own rules that match it.
	Hidden  *External `json:"hidden,omitempty"`
	Blocked *External `json:"blocked,omitempty"`
	// Group is the same for the rows of one Skillshare hook, or of one program, in one scope.
	Group string `json:"group"`
	// FirstSeen is when Skillshare first recorded an unmanaged hook, and New marks one it
	// has not recorded yet. Both need a recorded list; see MarkSeen.
	FirstSeen string `json:"firstSeen,omitempty"`
	New       bool   `json:"new,omitempty"`
	// Files are the files it runs or loads that a preview may read.
	Files []HookFile `json:"files,omitempty"`
	// Editable hooks can be changed in place, Removable ones taken out, Importable ones
	// taken over.
	Editable   bool `json:"editable,omitempty"`
	Removable  bool `json:"removable,omitempty"`
	Importable bool `json:"importable,omitempty"`

	key     string // the ID before it is numbered among identical rows
	part    *nativePart
	handler handlerPlace
}

// nativePart is the piece of a file one NativeEdit replaces: an element of an event map,
// or a whole Antigravity block or Copilot file.
type nativePart struct{ events map[string]any }

// handlerPlace is where a row's handler sits in its nativePart.
type handlerPlace struct {
	event         string
	item, handler int
}

// HookFile is a file a hook refers to.
type HookFile struct {
	Path string `json:"path"`
	// Missing is set only when the command surely needs the file: it runs it directly,
	// and the file's folder tree belongs to this machine.
	Missing bool `json:"missing,omitempty"`
}

// nativeSource is one place an Agent reads hooks from.
type nativeSource struct {
	target, agent, path string
	// doc is an event map; inline is Codex's TOML one; names are files in the folder path.
	doc    *nativeDoc
	inline map[string][]any
	names  []string
	// importable sources can be taken over, native ones hold Skillshare's own output too.
	importable, native bool
}

// readLinked is safeRead for listing only: it also reads the file a link leads to, whose
// hooks run like any other. Nothing here writes through a link.
func readLinked(path string) (data []byte, linked, ok bool) {
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		linked = true
		if path, err = filepath.EvalSymlinks(path); err != nil {
			return nil, true, false
		}
	}
	data, exists, _, err := safeRead(path)
	return data, linked, err == nil && exists
}

// linkedDoc reads the settings file a link leads to, or nil.
func linkedDoc(agent, path string) *nativeDoc {
	data, linked, ok := readLinked(path)
	if !linked || !ok {
		return nil
	}
	doc, err := parseNative(agent, data)
	if err != nil {
		return nil
	}
	return doc
}

// nativeSources lists every place this scope's Agents read hooks from, Git aside.
// names holds only the files no record owns.
func (s *Service) nativeSources(state ledger) []nativeSource {
	var out []nativeSource
	readOnly := func(sc *Service, target, agent, path string) {
		doc, _, err := sc.readDoc(agent, path)
		if err != nil || doc == nil {
			doc = linkedDoc(agent, path)
		}
		if doc != nil {
			out = append(out, nativeSource{target: target, agent: agent, path: path, doc: doc})
		}
	}
	for _, t := range s.targetDefs() {
		if t.Kind == KindGit {
			continue
		}
		sc, agent := s.forTarget(t.Name)
		path, err := sc.nativePath(agent)
		if err != nil {
			continue
		}
		dir, _ := sc.configDir(agent)
		if agent == "codex" {
			inline := filepath.Join(dir, "config.toml")
			out = append(out, nativeSource{target: t.Name, agent: agent, path: inline, inline: codexInline(inline)})
		}
		if agent == "omp" {
			// OMP also loads hook factories from hooks/pre and hooks/post; Skillshare never writes there.
			for _, sub := range []string{"pre", "post"} {
				factories := filepath.Join(dir, "hooks", sub)
				out = append(out, nativeSource{target: t.Name, agent: agent, path: factories, names: sc.unownedFiles(agent, factories, state)})
			}
		}
		if agent == "muse" && s.ProjectRoot == "" {
			// Muse also runs the managed hooks file its settings name; Skillshare never writes it.
			if managed := museManagedHooks(path); managed != "" {
				readOnly(sc, t.Name, agent, managed)
			}
		}
		if agent == "copilot" || t.Kind == KindCode {
			out = append(out, nativeSource{target: t.Name, agent: agent, path: path, names: sc.unownedFiles(agent, path, state), importable: agent != "pi-roam", native: true})
			continue
		}
		if doc, _, err := sc.readDoc(agent, path); err == nil && doc != nil {
			out = append(out, nativeSource{target: t.Name, agent: agent, path: path, doc: doc, importable: true, native: true})
		} else if doc := linkedDoc(agent, path); doc != nil {
			out = append(out, nativeSource{target: t.Name, agent: agent, path: path, doc: doc, native: true})
		}
	}
	dir := func(target string) string { d, _ := s.configDir(target); return d }
	// Droid runs settings.json hooks only while hooks.json is absent; its legacy
	// hooks/hooks.json always loads.
	if !exists(filepath.Join(dir("droid"), "hooks.json")) {
		settings := filepath.Join(dir("droid"), "settings.json")
		if doc, _, err := s.readDoc("claude", settings); err == nil && doc != nil {
			out = append(out, nativeSource{target: "droid", agent: "droid", path: settings, doc: doc, importable: true})
		} else if doc := linkedDoc("claude", settings); doc != nil {
			out = append(out, nativeSource{target: "droid", agent: "droid", path: settings, doc: doc})
		}
	}
	legacy := filepath.Join(dir("droid"), "hooks", "hooks.json")
	readOnly(s, "droid", "droid", legacy)
	if s.ProjectRoot != "" {
		local := filepath.Join(dir("claude"), "settings.local.json")
		readOnly(s, "claude", "claude", local)
	}
	return out
}

// NativeList is every hook in the Agents' own files.
type NativeList struct {
	Hooks []NativeHook `json:"hooks"`
	// Recorded reports that MarkSeen has run, so a hook without a record is new.
	Recorded bool `json:"recorded"`
	// Modified is when each file that holds a hook last changed, whoever changed it.
	Modified map[string]string `json:"modified"`
}

// NativeHooks lists every hook in the Agents' own files, in this scope and in each
// hooks.projects root, without writing.
func (s *Service) NativeHooks() (*NativeList, error) {
	s = s.memoProbe()
	source, err := s.readSource()
	if err != nil {
		return nil, err
	}
	state, _, err := s.loadLedger()
	if err != nil {
		return nil, err
	}
	list := &NativeList{Hooks: s.nativeHooks(source, state), Modified: map[string]string{}}
	seen, recorded := s.loadSeen()[source.ConfigPath]
	list.Recorded = recorded
	for i := range list.Hooks {
		row := &list.Hooks[i]
		if info, err := os.Stat(row.Path); err == nil {
			list.Modified[row.Path] = info.ModTime().UTC().Format(time.RFC3339)
		}
		if recorded && row.Entry == "" {
			row.FirstSeen = seen[row.key]
			row.New = row.FirstSeen == ""
		}
	}
	return list, nil
}

type seenHooks map[string]map[string]string // config path -> row key -> first seen

func (s *Service) seenPath() string { return filepath.Join(s.stateDir(), "seen.json") }

// loadSeen reads what MarkSeen recorded. An unreadable record counts as none: it only
// decides what is shown as new.
func (s *Service) loadSeen() seenHooks {
	out := seenHooks{}
	if data, exists, _, err := safeRead(s.seenPath()); err == nil && exists {
		_ = json.Unmarshal(data, &out)
	}
	return out
}

// MarkSeen records the unmanaged hooks there are now, so NativeHooks can tell the ones
// another program adds later. It changes no Agent file.
func (s *Service) MarkSeen() error {
	lock, err := s.lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()
	list, err := s.NativeHooks()
	if err != nil {
		return err
	}
	now, rows := time.Now().UTC().Format(time.RFC3339), map[string]string{}
	for _, row := range list.Hooks {
		if row.Entry == "" {
			if rows[row.key] = row.FirstSeen; row.FirstSeen == "" {
				rows[row.key] = now
			}
		}
	}
	source, err := s.readSource()
	if err != nil {
		return err
	}
	all := s.loadSeen()
	all[source.ConfigPath] = rows
	return writeJSONFile(s.seenPath(), all)
}

// HookFileText reads a file a listed hook runs or loads. The row names the file, so a
// caller cannot ask for any other.
func (s *Service) HookFileText(id, path string) ([]byte, error) {
	list, err := s.NativeHooks()
	if err != nil {
		return nil, err
	}
	for _, row := range list.Hooks {
		if row.ID == id && slices.ContainsFunc(row.Files, func(f HookFile) bool { return f.Path == path && !f.Missing }) {
			return filepreview.ReadFile(path)
		}
	}
	return nil, ErrNoHookFile
}

// ErrNoHookFile reports a file no listed hook refers to.
var ErrNoHookFile = errors.New("no hook refers to this file now; reload the page")

func (s *Service) nativeHooks(source *Source, state ledger) []NativeHook {
	b := rowBuilder{source: source, state: state, seen: map[string]int{}}
	b.add(s, "")
	for _, root := range sortedKeys(source.Projects) {
		if !ownConfig(root) {
			b.add(s.scoped(root), root)
		}
	}
	nameFilePrograms(b.rows)
	for i := range b.rows {
		row := &b.rows[i]
		kind, name := "program", row.Program
		if row.Entry != "" {
			kind, name = "hook", row.Entry
			if row.Other {
				kind = "other"
			}
		} else if name == "" {
			name = row.Type
		}
		row.Group = kind + ":" + row.Project + ":" + name
	}
	if b.rows == nil {
		return []NativeHook{}
	}
	return b.rows
}

type rowBuilder struct {
	source *Source
	state  ledger
	seen   map[string]int
	rows   []NativeHook
}

func (b *rowBuilder) add(s *Service, root string) {
	project := root
	if project == "" {
		project = s.ProjectRoot
	}
	for _, src := range s.nativeSources(b.state) {
		dir, err := s.base(src.target, root)
		writable := src.native && err == nil && checkPath(dir, src.path) == nil
		base := NativeHook{Target: src.target, Path: src.path, Project: root, Editable: writable && nativeEditable(src.agent), Importable: src.importable}
		switch {
		case src.doc != nil:
			b.doc(s, src, base, project)
		case src.inline != nil:
			for _, event := range sortedKeys(src.inline) {
				for _, item := range src.inline[event] {
					b.element(s, base, event, item, 0, project)
				}
			}
		case src.agent == "copilot":
			b.copilot(s, src, base, project)
		default:
			for _, name := range src.names {
				row := base
				row.Source, row.Path = name, filepath.Join(src.path, name)
				row.Rule = &External{File: name}
				if src.agent == "pi-roam" {
					row.Files = []HookFile{{Path: roamWorkerPath(row.Path)}}
				}
				if info, err := os.Stat(row.Path); err == nil && info.Mode().IsRegular() {
					row.Files = []HookFile{{Path: row.Path}}
				}
				if info, err := os.Lstat(row.Path); err == nil {
					row.Removable = writable && info.Mode().IsRegular()
				}
				b.push(row, name)
			}
		}
	}
	// The files Skillshare wrote for a code Agent hold no event of their own.
	for _, key := range sortedKeys(b.state.Records) {
		r := b.state.Records[key]
		def, _ := targetDef(s.agentOf(r.Target))
		if r.Root != root || r.Event != "" || def.Kind != KindCode || filepath.Ext(r.Path) != ".ts" || !exists(r.Path) || r.Owner != b.source.ConfigPath {
			continue
		}
		if s.agentOf(r.Target) == "pi-roam" && filepath.Base(r.Path) != roamWorker {
			continue
		}
		b.push(NativeHook{Target: r.Target, Path: r.Path, Project: root, Entry: r.Entry, Source: filepath.Base(r.Path), Files: []HookFile{{Path: r.Path}}}, r.Path)
	}
}

// doc adds the elements of one event map, with the entry that wrote each.
func (b *rowBuilder) doc(s *Service, src nativeSource, base NativeHook, project string) {
	records := map[string]record{}
	if src.native {
		for key, r := range b.state.Records {
			if r.Path == src.path && r.Event != "" {
				records[key] = r
			}
		}
	}
	owners := map[string]map[int]record{}
	for key, i := range locate(src.doc, records) {
		r := records[key]
		if owners[r.Event] == nil {
			owners[r.Event] = map[int]record{}
		}
		owners[r.Event][i] = r
	}
	for _, event := range sortedKeys(src.doc.events) {
		for i, item := range src.doc.events[event] {
			row := base
			if r, ok := owners[event][i]; ok {
				b.own(&row, r)
			}
			if src.agent != "antigravity" {
				row.part = &nativePart{map[string]any{event: []any{item}}}
				b.element(s, row, event, item, 0, project)
				continue
			}
			// A block is named after its hook and holds its own event map.
			block, _ := item.(map[string]any)
			row.Source, row.part = event, &nativePart{blockEvents(block)}
			b.events(s, row, project)
		}
	}
}

// events adds every handler of a block's or file's own event map.
func (b *rowBuilder) events(s *Service, base NativeHook, project string) {
	for _, event := range sortedKeys(base.part.events) {
		items, _ := base.part.events[event].([]any)
		for i, item := range items {
			b.element(s, base, event, item, i, project)
		}
	}
}

func (b *rowBuilder) own(row *NativeHook, r record) {
	row.Entry, row.Other = r.Entry, r.Owner != b.source.ConfigPath
	row.Editable, row.Importable = false, false
}

func (b *rowBuilder) copilot(s *Service, src nativeSource, base NativeHook, project string) {
	add := func(path string, row NativeHook) {
		data, linked, ok := readLinked(path)
		if !ok {
			return
		}
		if linked {
			row.Editable, row.Importable = false, false
		}
		events, err := copilotHooks(filepath.Base(path), data)
		if err != nil {
			return
		}
		row.Path, row.Source, row.part = path, filepath.Base(path), &nativePart{events}
		b.events(s, row, project)
	}
	for _, name := range src.names {
		add(filepath.Join(src.path, name), base)
	}
	for _, key := range sortedKeys(b.state.Records) {
		if r := b.state.Records[key]; r.Event == "" && filepath.Dir(r.Path) == src.path && filepath.Ext(r.Path) == ".json" {
			row := base
			b.own(&row, r)
			add(r.Path, row)
		}
	}
}

// element adds a row per handler, since one matcher group may hold several programs'.
func (b *rowBuilder) element(s *Service, base NativeHook, event string, item any, index int, project string) {
	obj, _ := item.(map[string]any)
	for i, h := range hookHandlers(item) {
		row := base
		row.Event, row.handler = event, handlerPlace{event, index, i}
		row.Removable = row.Editable
		row.Matcher, _ = obj["matcher"].(string)
		row.Condition, _ = h["if"].(string)
		if kind, _ := h["type"].(string); kind != "command" {
			row.Type = kind
		}
		row.Commands = handlerCommands(h)
		home, _ := s.home()
		row.Files = commandFiles(row.Commands, home, project)
		if row.Entry == "" && len(row.Commands) > 0 {
			program, rule := programOf(row.Commands[0])
			row.Program, row.Rule = program, &rule
		}
		b.push(row, elementHash(item)+fmt.Sprint(i))
	}
}

// push names the row and marks the config's rules that match it.
func (b *rowBuilder) push(row NativeHook, content string) {
	id := digest([]byte(strings.Join([]string{row.Target, row.Path, row.Source, row.Event, content}, "\x00")))[:16]
	row.key = id
	b.seen[id]++
	if n := b.seen[id]; n > 1 {
		id = fmt.Sprintf("%s-%d", id, n)
	}
	row.ID = id
	if row.Entry == "" {
		row.Hidden, row.Blocked = matchingRule(b.source.External, row), matchingRule(b.source.Blocked, row)
	}
	b.rows = append(b.rows, row)
}

// matchingRule is the first rule that names a row: by the file it was read from, or by
// a command, which for a handler with several must match them all.
func matchingRule(rules []External, row NativeHook) *External {
	for i, rule := range rules {
		if rule.File != "" && row.Source != "" && row.Event == "" && wildcard(rule.File, row.Source) {
			return &rules[i]
		}
		if rule.File != "" && filepath.Ext(row.Source) == ".json" && wildcard(rule.File, row.Source) {
			return &rules[i]
		}
		if rule.Command != "" && len(row.Commands) > 0 && !slices.ContainsFunc(row.Commands, func(c string) bool { return !wildcard(rule.Command, c) }) {
			return &rules[i]
		}
	}
	return nil
}

// codexInline is the event map inline in Codex's config.toml, without Codex's own
// [hooks.state] trust ledger.
func codexInline(path string) map[string][]any {
	data, _, ok := readLinked(path)
	if !ok {
		return nil
	}
	var doc struct {
		Hooks map[string]any `toml:"hooks"`
	}
	if toml.Unmarshal(data, &doc) != nil {
		return nil
	}
	delete(doc.Hooks, "state")
	out := map[string][]any{}
	for event, raw := range doc.Hooks {
		items, _ := raw.([]any)
		out[event] = items
	}
	return out
}

// itemKey names one element of a native hooks file by its content.
func itemKey(path, event string, item any) string {
	return path + "\x00" + event + "\x00" + elementHash(item)
}

// pickedItems resolves native hook IDs to the elements that hold them. An element that also
// holds a hook the user did not pick is left out, because replacing it would delete that one.
func (s *Service) pickedItems(source *Source, ids []string) (map[string]bool, error) {
	state, _, err := s.loadLedger()
	if err != nil {
		return nil, err
	}
	rows := s.nativeHooks(source, state)
	items, others := map[string]bool{}, map[*nativePart]bool{}
	for _, row := range rows {
		if row.part != nil && !slices.Contains(ids, row.ID) {
			others[row.part] = true
		}
	}
	for _, id := range ids {
		i := slices.IndexFunc(rows, func(r NativeHook) bool { return r.ID == id })
		if i < 0 || rows[i].Entry != "" || rows[i].Other {
			return nil, fmt.Errorf("a hook to replace is no longer in its file; refresh and try again")
		}
		if row := rows[i]; row.part != nil && !others[row.part] {
			for event, list := range row.part.events {
				for _, item := range list.([]any) {
					items[itemKey(row.Path, event, item)] = true
				}
			}
		}
	}
	return items, nil
}
