package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/tailscale/hujson"
)

// List reads the source, ownership and native files without writing. A plan that
// cannot be computed, or an entry sync refuses, is reported in PreviewError so the
// rest stays visible.
func (s *Service) List() (*Inventory, error) {
	s = s.memoProbe()
	source, err := s.readSource()
	if err != nil {
		return nil, err
	}
	inv := &Inventory{
		ProjectGit:     map[string]*GitInfo{},
		Source:         SourceInfo{Path: source.ConfigPath, ConfigPath: source.ConfigPath, Entries: source.Entries, Projects: source.Projects, Problems: source.Problems, External: source.External, Blocked: source.Blocked},
		Targets:        s.targetDefs(),
		Paths:          s.Paths(),
		Unmanaged:      []Unmanaged{},
		External:       []Unmanaged{},
		ProjectConfigs: []string{},
		ProjectPaths:   map[string]map[string]string{},
	}
	if err := source.problem(); err != nil {
		inv.PreviewError = err.Error()
	} else if inv.Plan, err = s.previewSource(source, nil, nil); err != nil {
		inv.Plan, inv.PreviewError = nil, err.Error()
	}
	if inv.Backups, err = s.Backups(); err != nil {
		return nil, err
	}
	state, _, err := s.loadLedger()
	if err != nil {
		return nil, err
	}
	unmanaged, external := s.sortNative(source, state, externalRules(source.External))
	inv.Unmanaged, inv.External = append(inv.Unmanaged, unmanaged...), append(inv.External, external...)
	inv.Git = s.gitInventory("", state)
	for _, root := range sortedKeys(source.Projects) {
		if ownConfig(root) {
			inv.ProjectConfigs = append(inv.ProjectConfigs, root)
			continue
		}
		scoped := s.scoped(root)
		inv.ProjectGit[root] = scoped.gitInventory(root, state)
		inv.ProjectPaths[root] = scoped.Paths()
	}
	return inv, nil
}

// sortNative lists the native hooks no Skillshare config owns in this scope and in
// each hooks.projects root, those ext names apart in external.
func (s *Service) sortNative(source *Source, state ledger, ext externalRules) (unmanaged, external []Unmanaged) {
	unmanaged, external = s.unmanaged(state, ext)
	for _, root := range sortedKeys(source.Projects) {
		if ownConfig(root) {
			continue
		}
		plain, theirs := s.scoped(root).unmanaged(state, ext)
		// Git reads the user's own config in every repository; its hooks are not this project's.
		plain = slices.DeleteFunc(plain, func(u Unmanaged) bool {
			return u.Target == "git" && slices.ContainsFunc(unmanaged, func(g Unmanaged) bool {
				return g.Target == "git" && g.Project == "" && g.Path == u.Path
			})
		})
		for i := range plain {
			plain[i].Project = root
		}
		for i := range theirs {
			theirs[i].Project = root
		}
		unmanaged, external = append(unmanaged, plain...), append(external, theirs...)
	}
	return unmanaged, external
}

// unmanaged lists native hooks in this scope that no Skillshare config owns, plus
// additional sources Skillshare reads but never edits. Those another tool owns, by
// ext, are listed apart in external.
func (s *Service) unmanaged(state ledger, ext externalRules) (out, external []Unmanaged) {
	addWith := func(target, path string, names, owned []string, commands map[string][]string, importable bool) {
		if len(names) > 0 {
			out = append(out, Unmanaged{Target: target, Path: path, Names: names, Importable: importable})
		}
		if len(owned) > 0 {
			external = append(external, Unmanaged{Target: target, Path: path, Names: owned, Commands: commands})
		}
	}
	add := func(target, path string, names, owned []string, importable bool) {
		addWith(target, path, names, owned, nil, importable)
	}
	addFiles := func(target, path string, names []string, importable bool) {
		plain, owned := ext.files(names)
		add(target, path, plain, owned, importable)
	}
	// Files Skillshare never writes have no owners in state.
	none := ledger{}
	addEvents := func(target, path string, doc *nativeDoc, owners ledger, importable bool) {
		plain, owned, commands := unownedEvents(doc, path, owners, ext)
		addWith(target, path, plain, owned, commands, importable)
	}
	for _, t := range s.targetDefs() {
		if t.Kind == KindGit {
			out = append(out, s.gitUnmanaged(state)...)
			continue
		}
		sc, agent := s.forTarget(t.Name)
		path, err := sc.nativePath(agent)
		if err != nil {
			continue
		}
		if agent == "codex" {
			dir, _ := sc.configDir(agent)
			inline := filepath.Join(dir, "config.toml")
			add(t.Name, inline, codexInlineEvents(inline), nil, false)
		}
		if agent == "omp" {
			// OMP also loads hook factories from hooks/pre and hooks/post; Skillshare never writes there.
			dir, _ := sc.configDir(agent)
			for _, sub := range []string{"pre", "post"} {
				factories := filepath.Join(dir, "hooks", sub)
				addFiles(t.Name, factories, sc.unownedFiles(agent, factories, state), false)
			}
		}
		if agent == "muse" && s.ProjectRoot == "" {
			// Muse also runs the managed hooks file its settings name; Skillshare never writes it.
			if managed := museManagedHooks(path); managed != "" {
				if doc, _, err := sc.readDoc(agent, managed); err == nil && doc != nil {
					addEvents(t.Name, managed, doc, none, false)
				}
			}
		}
		switch {
		case agent == "copilot":
			plain, owned := ext.copilotFiles(path, sc.unownedFiles(agent, path, state))
			add(t.Name, path, plain, owned, true)
		case t.Kind == KindCode:
			// A Pi Roam plugin can hold more than hooks, so it is listed and never taken over.
			addFiles(t.Name, path, sc.unownedFiles(agent, path, state), agent != "pi-roam")
		default:
			doc, _, err := sc.readDoc(agent, path)
			if err != nil || doc == nil {
				continue
			}
			addEvents(t.Name, path, doc, state, true)
		}
	}
	dir := func(target string) string { d, _ := s.configDir(target); return d }
	// Droid runs settings.json hooks only while hooks.json is absent; its legacy
	// hooks/hooks.json always loads.
	if !exists(filepath.Join(dir("droid"), "hooks.json")) {
		settings := filepath.Join(dir("droid"), "settings.json")
		if doc, _, err := s.readDoc("claude", settings); err == nil && doc != nil {
			addEvents("droid", settings, doc, none, true)
		}
	}
	legacy := filepath.Join(dir("droid"), "hooks", "hooks.json")
	if doc, _, err := s.readDoc("droid", legacy); err == nil && doc != nil {
		addEvents("droid", legacy, doc, none, false)
	}
	if s.ProjectRoot != "" {
		local := filepath.Join(dir("claude"), "settings.local.json")
		if doc, _, err := s.readDoc("claude", local); err == nil && doc != nil {
			addEvents("claude", local, doc, none, false)
		}
	}
	return out, external
}

// museManagedHooks is the managed hooks file a Muse settings file names, resolved
// against the settings file's folder, or "" when it names none.
func museManagedHooks(settings string) string {
	data, _, ok := readLinked(settings)
	if !ok {
		return ""
	}
	v, err := hujson.Parse(data)
	if err != nil {
		return ""
	}
	v.Standardize()
	var doc struct {
		Path string `json:"managed_hooks_path"`
	}
	if json.Unmarshal(v.Pack(), &doc) != nil || doc.Path == "" {
		return ""
	}
	if filepath.IsAbs(doc.Path) {
		return filepath.Clean(doc.Path)
	}
	return filepath.Join(filepath.Dir(settings), doc.Path)
}

func (s *Service) readDoc(target, path string) (*nativeDoc, bool, error) {
	data, exists, _, err := safeRead(path)
	if err != nil || !exists {
		return nil, exists, err
	}
	doc, err := parseNative(target, data)
	return doc, true, err
}

// unownedEvents names the events holding elements no record locates: plain ones,
// and ones holding elements another tool owns, by ext. An event can be in both.
func unownedEvents(doc *nativeDoc, path string, state ledger, ext externalRules) (plain, external []string, commands map[string][]string) {
	items := unownedItems(doc, path, state, nil)
	for _, event := range sortedKeys(items) {
		var mine, theirs bool
		for _, i := range items[event] {
			item := doc.events[event][i]
			if !ext.element(item) {
				mine = true
				continue
			}
			theirs = true
			if commands == nil {
				commands = map[string][]string{}
			}
			for _, h := range hookHandlers(item) {
				commands[event] = append(commands[event], handlerCommands(h)...)
			}
		}
		if mine {
			plain = append(plain, event)
		}
		if theirs {
			external = append(external, event)
		}
	}
	return plain, external, commands
}

// unownedItems lists, per event, the indexes of the elements no record locates.
func unownedItems(doc *nativeDoc, path string, state ledger, replacing func(record) bool) map[string][]int {
	records := map[string]record{}
	for key, r := range state.Records {
		if r.Path == path && r.Event != "" {
			records[key] = r
		}
	}
	owned := map[string]map[int]bool{}
	for key, i := range locate(doc, records) {
		if replacing != nil && replacing(records[key]) {
			continue
		}
		event := records[key].Event
		if owned[event] == nil {
			owned[event] = map[int]bool{}
		}
		owned[event][i] = true
	}
	items := map[string][]int{}
	for event, elements := range doc.events {
		for i := range elements {
			if !owned[event][i] {
				items[event] = append(items[event], i)
			}
		}
	}
	return items
}

// unownedFiles lists hook files in a Copilot hooks folder or a code Agent's plugin
// folder that no Skillshare config owns.
func (s *Service) unownedFiles(target, dir string, state ledger) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	var packages *bool
	for _, e := range entries {
		name := e.Name()
		ext := filepath.Ext(name)
		if target == "pi-roam" {
			worker := roamWorkerPath(filepath.Join(dir, name))
			owned := func(key string) bool { return sameExistingFile(state.Records[key].Path, worker) }
			if worker != "" && !slices.ContainsFunc(sortedKeys(state.Records), owned) {
				names = append(names, name)
			}
			continue
		}
		if target == "opencode" && e.IsDir() {
			// Only OpenCode v2 loads a directory as a plugin.
			if packages == nil {
				v2, err := s.openCode2()
				v2 = v2 && err == nil
				packages = &v2
			}
			if !*packages {
				continue
			}
			owned := false
			for _, r := range state.Records {
				if strings.HasPrefix(r.Path, filepath.Join(dir, name)+string(filepath.Separator)) {
					owned = true
					break
				}
			}
			if !owned {
				names = append(names, name)
			}
			continue
		}
		if e.IsDir() || !(target == "copilot" && ext == ".json" || target != "copilot" && (ext == ".ts" || ext == ".js")) {
			continue
		}
		candPath := filepath.Join(dir, name)
		_, owned := state.Records[fileKey(candPath)]
		if !owned {
			for _, r := range state.Records {
				if r.Event == "" && sameExistingFile(r.Path, candPath) {
					owned = true
					break
				}
			}
		}
		if !owned {
			names = append(names, name)
		}
	}
	return names
}

// codexInlineEvents names the [hooks] events inline in Codex's config.toml,
// ignoring Codex's own [hooks.state] trust ledger.
func codexInlineEvents(path string) []string {
	data, exists, _, err := safeRead(path)
	if err != nil || !exists {
		return nil
	}
	var doc struct {
		Hooks map[string]any `toml:"hooks"`
	}
	if toml.Unmarshal(data, &doc) != nil {
		return nil
	}
	delete(doc.Hooks, "state")
	return sortedKeys(doc.Hooks)
}

var nonName = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// candidateName turns an event or file name into a hook name.
func candidateName(parts ...string) string {
	name := strings.Trim(nonName.ReplaceAllString(strings.Join(parts, "-"), "-"), "-.")
	if len(name) > 128 {
		name = name[:128]
	}
	return strings.ToLower(name)
}

// Import reads native hooks without executing them. Without Content it reads the
// Agent's files in scope and offers only hooks no Skillshare config owns. A Name that
// matches a candidate picks that one. Other names group the events unless a
// native import requires an exact candidate.
func (s *Service) Import(req ImportRequest) ([]Candidate, error) {
	s = s.memoProbe()
	target := canonicalTarget(req.From)
	if target == "git" {
		return nil, fmt.Errorf("Git hooks import is not supported yet; define commands explicitly")
	}
	scope, agent := s.forTarget(target)
	def, ok := targetDef(agent)
	if !ok {
		return nil, fmt.Errorf("unsupported hooks Agent %q", req.From)
	}
	if req.Root != "" && agent != target {
		return nil, fmt.Errorf("hooks.projects roots are read by every account; import --from %s", agent)
	}
	if req.Root != "" {
		if s.ProjectRoot != "" {
			return nil, fmt.Errorf("hooks.projects belongs in the global config")
		}
		source, err := s.loadSource()
		if err != nil {
			return nil, err
		}
		root, err := projectRoot(req.Root)
		if err != nil {
			return nil, err
		}
		if _, ok := source.Projects[root]; !ok {
			return nil, fmt.Errorf("%w: %s", ErrUnknownProject, req.Root)
		}
		scope = s.scoped(root)
	}
	state, _, err := s.loadLedger()
	if err != nil {
		return nil, err
	}
	// Hooks another tool owns are not offered unless named. Pasted content has no
	// owner; in a file-based Agent a name picks exactly one file, and importShared
	// checks a name against each event's candidate.
	shared := def.Kind == KindCommand && target != "copilot"
	var ext externalRules
	var replacing func(record) bool
	if req.Content == "" && (req.Name == "" || shared) {
		source, err := s.readSource()
		if err != nil {
			return nil, err
		}
		ext = source.External
		// Keep unchanged siblings in their native order when replacing a named
		// entry. Omitting them would assign an edited hook a sibling's ordinal.
		if shared && req.Replace && req.Name != "" {
			replacing = func(r record) bool {
				return r.Owner == source.ConfigPath && r.Root == req.Root && r.Entry == req.Name && r.Target == target
			}
		}
	}
	found := []Candidate{}
	switch {
	case def.Kind == KindCode:
		found, err = scope.importCode(agent, req, state, ext)
	case target == "copilot":
		found, err = scope.importCopilot(req, state, ext)
	default:
		found, err = scope.importShared(agent, req, state, ext, replacing)
	}
	if err != nil {
		return nil, err
	}
	picked := []Candidate{}
	for _, c := range found {
		if c.Name == req.Name {
			picked = append(picked, c)
		}
	}
	if req.Name != "" && (len(picked) > 0 || req.Content == "" && (!shared || req.RequireCandidate)) {
		// Candidates are per event or per file; a name picks one of them.
		found = picked
	} else if req.Name != "" && len(found) > 1 {
		merged := Entry{Bindings: map[string]Binding{}}
		var warnings []string
		for _, c := range found {
			b := c.Entry.Bindings[target]
			m := merged.Bindings[target]
			if m.Events == nil {
				m.Events = map[string]any{}
			}
			for event, items := range b.Events {
				existing, _ := m.Events[event].([]any)
				m.Events[event] = append(existing, items.([]any)...)
			}
			merged.Bindings[target] = m
			warnings = append(warnings, c.Warnings...)
		}
		found = []Candidate{{Name: req.Name, Entry: merged, Warnings: dedupe(warnings)}}
	} else if req.Name != "" && len(found) == 1 {
		found[0].Name = req.Name
	}
	for i := range found {
		if found[i].Problems == nil {
			found[i].Problems = []string{}
		}
		if found[i].Warnings == nil {
			found[i].Warnings = []string{}
		}
		if err := s.validateEntry(found[i].Name, found[i].Entry, req.Root); err != nil {
			found[i].Problems = append(found[i].Problems, err.Error())
		}
	}
	return found, nil
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func dedupe(items []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

const (
	adoptWarning     = "saving the import takes over the existing registrations in place; sync leaves them as they are instead of adding duplicates"
	adoptFileWarning = "saving the import adopts %s; the next sync writes Skillshare's file and deletes the original after taking a backup"
)

func sameExistingFile(a, b string) bool {
	if a == b {
		return true
	}
	ia, err := os.Lstat(a)
	if err != nil {
		return false
	}
	ib, err := os.Lstat(b)
	return err == nil && os.SameFile(ia, ib)
}

func (s *Service) fileAdoptWarning(agent, name, path string) string {
	if out, err := s.codePath(agent, name); err == nil && sameExistingFile(out, path) {
		if agent == "opencode" {
			if v2, err := s.openCode2(); err == nil && v2 {
				return fmt.Sprintf(adoptFileWarning, path)
			}
		}
		return adoptWarning
	}
	return fmt.Sprintf(adoptFileWarning, path)
}

func (s *Service) importShared(target string, req ImportRequest, state ledger, ext externalRules, replacing func(record) bool) ([]Candidate, error) {
	path, err := s.nativePath(target)
	if err != nil {
		return nil, err
	}
	var doc *nativeDoc
	var warnings []string
	if req.Content != "" {
		if doc, err = parseNative(target, []byte(req.Content)); err != nil && target == "droid" {
			// Pasted from settings.json, where Droid's hooks sit under "hooks".
			doc, err = parseNative("claude", []byte(req.Content))
		}
		if err != nil {
			return nil, err
		}
		state = ledger{Records: map[string]record{}} // pasted content has no owners
	} else if settings := filepath.Join(filepath.Dir(path), "settings.json"); target == "droid" && !exists(path) {
		// Without hooks.json, the hooks Droid runs are the inline ones in settings.json.
		if err := checkPath(s.baseOrDir(target), settings); err != nil {
			return nil, err
		}
		if doc, _, err = s.readDoc("claude", settings); err != nil {
			return nil, fmt.Errorf("%s: %w", settings, err)
		}
		if doc == nil {
			return []Candidate{}, nil
		}
		state = ledger{Records: map[string]record{}}
		warnings = []string{"Droid runs these from " + settings + " only while hooks.json is absent; after saving, remove the hooks key from " + settings + " and sync to move them into hooks.json"}
	} else {
		if err := checkPath(s.baseOrDir(target), path); err != nil {
			return nil, err
		}
		if doc, _, err = s.readDoc(target, path); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if doc == nil {
			return []Candidate{}, nil
		}
	}
	unowned := unownedItems(doc, path, state, replacing)
	out := []Candidate{}
	for _, event := range sortedKeys(unowned) {
		var items, theirs []any
		for _, i := range unowned[event] {
			if item := doc.events[event][i]; ext.element(item) {
				theirs = append(theirs, item)
			} else {
				items = append(items, item)
			}
		}
		// Naming an event that holds only another tool's hooks imports them. An event
		// with other hooks is offered under that name, so naming it never takes them.
		named := req.Name != "" && (req.Name == candidateName(s.targetKey(target), event) ||
			target == "antigravity" && (req.Name == event || req.Name == candidateName(event)))
		if len(items) == 0 && named {
			items = theirs
		}
		if len(items) == 0 {
			continue
		}
		c := Candidate{Name: candidateName(s.targetKey(target), event), Entry: Entry{Bindings: map[string]Binding{s.targetKey(target): {Events: map[string]any{event: items}}}}}
		switch {
		case warnings != nil:
			c.Warnings = warnings
		case req.Content == "":
			c.Warnings = []string{adoptWarning}
			c.Editable = nativeEditable(target)
		}
		if target == "antigravity" {
			c = antigravityCandidate(event, items[0].(map[string]any), c.Warnings)
			if req.Content == "" {
				c.Editable, c.Source = true, event
			}
		}
		out = append(out, c)
	}
	return out, nil
}

// antigravityCandidate offers one named block. The hook keeps the block's name, so
// saving the import takes that block over in place.
func antigravityCandidate(name string, block map[string]any, warnings []string) Candidate {
	c := Candidate{Name: name, Entry: Entry{Bindings: map[string]Binding{"antigravity": {Events: blockEvents(block)}}}, Warnings: warnings}
	if !entryName.MatchString(name) {
		c.Name = candidateName(name)
		c.Warnings = []string{fmt.Sprintf("%q is not a valid hook name, so the import is written as %q next to it; remove the original afterwards", name, c.Name)}
	}
	if _, disabled := block["enabled"]; disabled {
		c.Problems = []string{"this hook is disabled in Antigravity (enabled: false); enable it there to import it"}
	}
	return c
}

// blockEvents is an Antigravity block without its enabled switch: the hook's events.
func blockEvents(block map[string]any) map[string]any {
	events := map[string]any{}
	for event, value := range block {
		if event != "enabled" {
			events[event] = value
		}
	}
	return events
}

// copilotHooks reads a Copilot hooks file's event map.
func copilotHooks(name string, data []byte) (map[string]any, error) {
	var doc struct {
		Version any            `json:"version"`
		Hooks   map[string]any `json:"hooks"`
	}
	if err := json.Unmarshal(data, &doc); err != nil || doc.Version != float64(1) {
		return nil, fmt.Errorf("%s: Copilot hooks files need version 1 and a hooks object", name)
	}
	// Native edits and adoption can delete the whole file. Do not let
	// encoding/json merge duplicate keys or case variants into the snapshot.
	v, err := hujson.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := uniqueJSON(&v); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	for _, m := range v.Value.(*hujson.Object).Members {
		key := literalString(m.Name)
		if key != "hooks" && strings.EqualFold(key, "hooks") {
			return nil, fmt.Errorf("%s: expected %q instead of %q", name, "hooks", key)
		}
	}
	return doc.Hooks, nil
}

func (s *Service) baseOrDir(target string) string {
	if s.ProjectRoot != "" {
		return s.ProjectRoot
	}
	dir, _ := s.configDir(target)
	return dir
}

func (s *Service) importCopilot(req ImportRequest, state ledger, ext externalRules) ([]Candidate, error) {
	parse := func(name string, data []byte) (Candidate, error) {
		hooks, err := copilotHooks(name, data)
		return Candidate{Name: name, Entry: Entry{Bindings: map[string]Binding{"copilot": {Events: hooks}}}}, err
	}
	if req.Content != "" {
		c, err := parse("copilot-hooks", []byte(req.Content))
		if err != nil {
			return nil, err
		}
		return []Candidate{c}, nil
	}
	dir, err := s.nativePath("copilot")
	if err != nil {
		return nil, err
	}
	out := []Candidate{}
	files, _ := ext.copilotFiles(dir, s.unownedFiles("copilot", dir, state))
	for _, file := range files {
		path := filepath.Join(dir, file)
		if err := checkPath(s.baseOrDir("copilot"), path); err != nil {
			return nil, err
		}
		data, _, _, err := safeRead(path)
		if err != nil {
			return nil, err
		}
		c, err := parse(candidateName(strings.TrimSuffix(strings.TrimPrefix(file, "skillshare-"), ".json")), data)
		if err != nil {
			out = append(out, Candidate{Name: candidateName(strings.TrimSuffix(file, ".json")), Entry: Entry{Bindings: map[string]Binding{}}, Problems: []string{err.Error()}})
			continue
		}
		c.Warnings = []string{s.fileAdoptWarning("copilot", c.Name, path)}
		// A file without hooks has nothing NativeEdit could name.
		c.Editable, c.Source = len(c.Entry.Bindings["copilot"].Events) > 0, file
		out = append(out, c)
	}
	return out, nil
}

func (s *Service) importCode(target string, req ImportRequest, state ledger, ext externalRules) ([]Candidate, error) {
	if req.Content != "" {
		name := req.Name
		if name == "" {
			name = candidateName(s.targetKey(target), "plugin")
		}
		return []Candidate{{Name: name, Entry: Entry{Bindings: map[string]Binding{s.targetKey(target): {Code: req.Content}}}}}, nil
	}
	dir, err := s.nativePath(target)
	if err != nil {
		return nil, err
	}
	out := []Candidate{}
	if target == "pi-roam" {
		return out, nil
	}
	files, _ := ext.files(s.unownedFiles(target, dir, state))
	for _, file := range files {
		path := filepath.Join(dir, file)
		if info, err := os.Lstat(path); err == nil && info.IsDir() {
			continue
		}
		if err := checkPath(s.baseOrDir(target), path); err != nil {
			return nil, err
		}
		data, _, _, err := safeRead(path)
		if err != nil {
			return nil, err
		}
		name := candidateName(strings.TrimSuffix(strings.TrimPrefix(file, "skillshare-"), filepath.Ext(file)))
		c := Candidate{Name: name, Source: file, Entry: Entry{Bindings: map[string]Binding{s.targetKey(target): {Code: string(data)}}}}
		c.Warnings = []string{s.fileAdoptWarning(target, name, path)}
		if filepath.Ext(file) == ".js" {
			c.Warnings = append(c.Warnings, "Skillshare writes code as a .ts file; plain JavaScript is valid TypeScript for the loader, but check any CommonJS syntax")
		}
		out = append(out, c)
	}
	if target == "opencode" {
		v2, err := s.openCode2()
		if err != nil {
			return nil, err
		}
		if v2 {
			packages, err := s.importOpenCodePackages(state, ext)
			if err != nil {
				return nil, err
			}
			out = append(out, packages...)
		}
	}
	return out, nil
}
