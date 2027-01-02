// Package toggle enables and disables skills and agents for the CLI, the list
// TUI and the dashboard: which discovered items a name refers to, which ignore
// lines to write or remove, and whether each item ended in the requested state.
// Another rule (a glob, a folder rule, a "!" rule in the .local file, a tracked
// repo's own .skillignore) can decide that state instead of the line a toggle
// wrote or removed, so the outcome comes from discovery, or for a preview from
// the same ignore files read as discovery reads them.
package toggle

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/install"
	"skillshare/internal/resource"
	"skillshare/internal/skillignore"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/utils"
)

// Source is a skills or agents source and how to walk it.
type Source struct {
	Agent bool
	Root  string
	Walk  sourcewalk.Options // skills only
}

// IgnorePath is the ignore file a toggle writes.
func (src Source) IgnorePath() string {
	return filepath.Join(src.Root, src.ignoreFile())
}

func (src Source) ignoreFile() string {
	if src.Agent {
		return ".agentignore"
	}
	return ".skillignore"
}

// Item is one discovered skill or agent.
type Item struct {
	RelPath  string
	Disabled bool
	// Repo is the tracked repo holding a skill; its own .skillignore also applies.
	Repo string
}

// Set is one discovery of every skill or agent in a source, disabled ones included.
type Set struct {
	src       Source
	agents    []resource.DiscoveredResource
	byRelPath map[string]Item
	byFlat    map[string]Item     // skills
	byBase    map[string][]Item   // by folder (skills) or file (agents) name, in discovery order
	byPart    map[string][]string // relPaths by each name in them
}

func (s *Set) add(it Item) {
	s.byRelPath[it.RelPath] = it
	parts := strings.Split(it.RelPath, "/")
	base := parts[len(parts)-1]
	s.byBase[base] = append(s.byBase[base], it)
	for i, part := range parts {
		if !slices.Contains(parts[:i], part) {
			s.byPart[part] = append(s.byPart[part], it.RelPath)
		}
	}
}

// Discover lists every skill (or agent) in src with the discovery sync and the
// dashboard use, including agents inside folders .agentignore ignores.
func (src Source) Discover() (*Set, error) {
	s := &Set{src: src, byRelPath: map[string]Item{}, byBase: map[string][]Item{}, byPart: map[string][]string{}}
	if src.Agent {
		found, err := resource.AgentKind{}.DiscoverAll(src.Root)
		if err != nil {
			return nil, fmt.Errorf("failed to discover agents: %w", err)
		}
		s.agents = found
		for _, d := range found {
			s.add(Item{RelPath: d.RelPath, Disabled: d.Disabled})
		}
		return s, nil
	}
	found, err := ssync.DiscoverSourceSkillsAll(src.Root, src.Walk)
	if err != nil {
		return nil, fmt.Errorf("failed to discover skills: %w", err)
	}
	s.byFlat = map[string]Item{}
	for _, d := range found {
		it := Item{RelPath: d.RelPath, Disabled: d.Disabled, Repo: d.RepoRelPath}
		s.add(it)
		s.byFlat[d.FlatName] = it
	}
	return s, nil
}

func agentFilename(name string) string {
	if strings.EqualFold(path.Ext(name), ".md") {
		return name
	}
	return name + ".md"
}

// ValidateName rejects ambiguous CLI agent aliases before any rules are edited.
// Exact selectors take precedence, and a shared filename is a group only when no
// other file declares that name.
func (s *Set) ValidateName(name string) error {
	if _, ok := resource.FindExactAgent(s.agents, name); ok {
		return nil
	}
	base := agentFilename(name)
	var paths []string
	otherFile := false
	for _, a := range s.agents {
		file := path.Base(a.RelPath) == base
		declared := a.Name == name && utils.ParseFrontmatterField(a.SourcePath, "name") == name
		otherFile = otherFile || declared && !file
		if declared || file {
			paths = append(paths, a.RelPath)
		}
	}
	if otherFile && len(paths) > 1 {
		return fmt.Errorf("ambiguous agent name %q, specify a path: %s", name, strings.Join(paths, ", "))
	}
	return nil
}

// Named returns the items name refers to; the first is the one the dashboard
// toggles. An exact relPath or flat name names that item alone. Otherwise an
// agent filename (with or without .md) names the whole group before falling
// back to a frontmatter name. A skill folder name names every matching skill.
func (s *Set) Named(name string) []Item {
	if s.src.Agent {
		if d, ok := resource.FindExactAgent(s.agents, name); ok {
			return []Item{s.byRelPath[d.RelPath]}
		}
		base := agentFilename(name)
		if items := s.byBase[base]; len(items) > 0 {
			return items
		}
		if d, ok := resource.FindAgent(s.agents, name); ok {
			return []Item{s.byRelPath[d.RelPath]}
		}
		return nil
	}
	if it, ok := s.byRelPath[name]; ok {
		return []Item{it}
	}
	if it, ok := s.byFlat[name]; ok {
		return []Item{it}
	}
	return s.byBase[name]
}

// MatchingPaths returns the sorted resource paths matched by a single ignore rule.
func (s *Set) MatchingPaths(rule string) []string {
	if pattern, negated := strings.CutPrefix(rule, "!"); negated {
		rule = pattern
		if strings.HasPrefix(rule, "!") || strings.HasPrefix(rule, "#") {
			rule = "\\" + rule
		}
	}
	matcher := skillignore.Compile([]string{rule})
	var paths []string
	for rel := range s.byRelPath {
		if matcher.Match(rel, !s.src.Agent) {
			paths = append(paths, rel)
		}
	}
	slices.Sort(paths)
	return paths
}

// Lines returns the ignore lines the CLI writes (disable) or removes (enable)
// for arg, and the items arg names. A glob or a folder names no item and is
// written as typed; enable also removes the "/" form of a folder, and the .md
// forms that a removed agent leaves. A name is written as typed when that line matches the items it names;
// an agent typed without .md gets .md appended, since a line matches the file
// name. Items the typed line cannot match, such as those named by a flat or
// frontmatter name, get their relPath line instead, as the dashboard writes.
// Enable also removes each item's relPath line, which the TUI and dashboard
// write, in both forms: `move` keeps the "/" of a line it renames, and adds
// one to a path that it moves to the top level.
func (s *Set) Lines(arg string, enable bool) ([]string, []Item) {
	items := s.Named(arg)
	if len(items) == 0 {
		if enable && !strings.HasPrefix(arg, "/") && !strings.ContainsAny(arg, "*?[!") {
			lines := []string{arg, "/" + arg}
			if file := agentFilename(arg); s.src.Agent && file != arg {
				lines = append(lines, file, "/"+file)
			}
			return lines, nil
		}
		return []string{arg}, nil
	}
	line := arg
	if s.src.Agent && lineNames(items[0], agentFilename(arg)) {
		line = agentFilename(arg)
	}
	var lines []string
	if enable || slices.ContainsFunc(items, func(it Item) bool { return lineNames(it, line) }) {
		lines = append(lines, line)
	}
	for _, it := range items {
		if (enable || !lineNames(it, line)) && !slices.Contains(lines, it.RelPath) {
			lines = append(lines, it.RelPath)
		}
	}
	for i, l := range lines {
		if _, ok := s.byRelPath[l]; ok && !enable {
			lines[i] = s.line(l)
		}
	}
	if enable {
		for _, it := range items {
			if !slices.Contains(lines, "/"+it.RelPath) {
				lines = append(lines, "/"+it.RelPath)
			}
		}
	}
	return lines, items
}

// ItemLines returns the ignore lines that toggling the items at relPaths
// writes (disable) or removes (enable), as the list TUI and the dashboard do.
// Enable also removes each item's folder or file name line, which
// `disable <name>` writes, unless that line also matches the path of a skill
// or agent not in relPaths, and each item's anchored "/relPath" line.
func (s *Set) ItemLines(relPaths []string, enable bool) []string {
	if !enable {
		lines := make([]string, len(relPaths))
		for i, relPath := range relPaths {
			lines[i] = s.line(relPath)
		}
		return lines
	}
	lines := slices.Clone(relPaths)
	selected := make(map[string]bool, len(relPaths))
	for _, relPath := range relPaths {
		selected[relPath] = true
	}
	named := maps.Clone(selected) // names already in lines
	for _, relPath := range relPaths {
		lines = append(lines, "/"+relPath)
		if base := path.Base(relPath); !named[base] && !s.nameMatchesOthers(base, selected) {
			named[base] = true
			lines = append(lines, base)
		}
	}
	return lines
}

// line returns the ignore line that disables the item at relPath alone. A line
// without "/" matches that name at any depth, so a top-level item whose name is
// also a folder in another item's path, such as one skill installed both at the
// top level and into a group, gets a leading "/".
func (s *Set) line(relPath string) string {
	if !strings.Contains(relPath, "/") && s.nameMatchesOthers(relPath, map[string]bool{relPath: true}) {
		return "/" + relPath
	}
	return relPath
}

// nameMatchesOthers reports whether a line of name matches the path of an
// item not in relPaths.
func (s *Set) nameMatchesOthers(name string, relPaths map[string]bool) bool {
	return slices.ContainsFunc(s.byPart[name], func(rel string) bool { return !relPaths[rel] })
}

// lineNames reports whether line, as a plain name, path or anchored path, names it.
func lineNames(it Item, line string) bool {
	return slices.Contains(namingLines(it.RelPath), line)
}

// namingLines returns every line that names the item at relPath, each once.
func namingLines(relPath string) []string {
	lines := []string{relPath, "/" + relPath}
	if base := path.Base(relPath); base != relPath {
		lines = append(lines, base)
	}
	return lines
}

// Outcome is what a toggle did for one item.
type Outcome struct {
	RelPath string
	Lines   []string // lines added or removed that name it
	Blocked string   // why it is not in the requested state; "" when it is
}

// Result is what Apply did.
type Result struct {
	Changed map[string]bool // lines actually added or removed
	Items   []Outcome       // one per relPath passed, in order
}

// Apply adds (disable) or removes (enable) each line in the ignore file, then
// discovers again and reports whether each item ended in the requested state.
// A line it added that disables none of the items it names, because a "!" rule
// keeps them enabled, is removed again.
func (src Source) Apply(enable bool, lines, relPaths []string) (Result, error) {
	write := skillignore.AddPatterns
	if enable {
		write = skillignore.RemovePatterns
	}
	changed := map[string]bool{}
	written, err := write(src.IgnorePath(), lines)
	if err != nil {
		return Result{Changed: changed}, fmt.Errorf("failed to update %s: %w", src.ignoreFile(), err)
	}
	maps.Copy(changed, written)
	after, err := src.Discover()
	if err != nil {
		return Result{Changed: changed}, err
	}
	return after.result(enable, lines, relPaths, changed, func(lines []string) error {
		if _, err := skillignore.RemovePatterns(src.IgnorePath(), lines); err != nil {
			return fmt.Errorf("failed to update %s: %w", src.ignoreFile(), err)
		}
		return nil
	})
}

// Preview returns what Apply would, without writing. It changes the ignore
// file in memory and works out each item's state from it, the .local file and
// a tracked repo's own .skillignore, as discovery would read them.
func (src Source) Preview(set *Set, enable bool, lines, relPaths []string) Result {
	data, _ := os.ReadFile(src.IgnorePath())
	content := skillignore.FileLines(string(data))
	present := make(map[string]bool, len(content))
	for _, l := range content {
		present[strings.TrimRight(l, " \t\r")] = true
	}
	changed := map[string]bool{}
	for _, line := range lines {
		if changed[line] || present[line] != enable {
			continue
		}
		changed[line] = true
		if !enable {
			content = append(content, line)
		}
	}
	if enable {
		content = slices.DeleteFunc(content, func(l string) bool { return changed[strings.TrimRight(l, " \t\r")] })
	}
	local, _ := os.ReadFile(src.IgnorePath() + ".local")
	m := skillignore.Compile(append(content, skillignore.FileLines(string(local))...))
	after := &Set{src: src, byRelPath: map[string]Item{}}
	for _, rel := range relPaths {
		if it, ok := set.byRelPath[rel]; ok {
			it.Disabled = src.ignored(m, it)
			after.byRelPath[rel] = it
		}
	}
	res, _ := after.result(enable, lines, relPaths, changed, nil)
	return res
}

// ignored reports whether discovery would disable it, with m as the source's
// own ignore rules.
func (src Source) ignored(m *skillignore.Matcher, it Item) bool {
	if src.Agent {
		return m.HasRules() && m.Match(it.RelPath, false)
	}
	if m.Match(it.RelPath, true) {
		return true
	}
	if it.Repo == "" || it.RelPath == it.Repo {
		return false
	}
	// Discovery reads a repo's own rules only when it is a Git checkout.
	dir := filepath.Join(src.Root, filepath.FromSlash(it.Repo))
	if !install.IsGitRepo(dir) {
		return false
	}
	repo := skillignore.ReadMatcher(dir)
	return repo.Match(strings.TrimPrefix(it.RelPath, it.Repo+"/"), true)
}

// result finishes Apply and Preview once s holds each item's state after the
// lines changed. A line disable added that disables none of the items it names
// is taken back, through undo when it was written.
func (s *Set) result(enable bool, lines, relPaths []string, changed map[string]bool, undo func(lines []string) error) (Result, error) {
	res := Result{Changed: changed}
	blocked := make(map[string]string, len(relPaths))
	for _, rel := range relPaths {
		blocked[rel] = s.blocked(rel, enable)
	}
	if !enable {
		works := map[string]bool{} // by line: whether an item it names is disabled now
		for _, rel := range relPaths {
			for _, line := range namingLines(rel) {
				works[line] = works[line] || blocked[rel] == ""
			}
		}
		var useless []string
		for line := range res.Changed {
			if ok, names := works[line]; names && !ok {
				useless = append(useless, line)
			}
		}
		if len(useless) > 0 && undo != nil {
			if err := undo(useless); err != nil {
				return res, err
			}
		}
		for _, line := range useless {
			delete(res.Changed, line)
		}
	}
	at := map[string][]int{} // where each changed line is in lines
	for i, line := range lines {
		if res.Changed[line] {
			at[line] = append(at[line], i)
		}
	}
	for _, rel := range relPaths {
		out := Outcome{RelPath: rel, Blocked: blocked[rel]}
		var found []int
		for _, line := range namingLines(rel) {
			found = append(found, at[line]...)
		}
		slices.Sort(found)
		for _, i := range found {
			out.Lines = append(out.Lines, lines[i])
		}
		res.Items = append(res.Items, out)
	}
	return res, nil
}

// blocked explains why the item at relPath is not in the requested state, or
// returns "" when it is (or is no longer there).
func (s *Set) blocked(relPath string, enable bool) string {
	it, ok := s.byRelPath[relPath]
	if !ok || it.Disabled != enable {
		return ""
	}
	file := s.src.ignoreFile()
	if !enable {
		return fmt.Sprintf("still enabled: a \"!\" rule in %[1]s.local or %[1]s re-includes it — remove that rule to disable it", file)
	}
	files := fmt.Sprintf("%[1]s or %[1]s.local", file)
	if it.Repo != "" {
		files = fmt.Sprintf("%[1]s or %[2]s/%[1]s, or their .local files,", file, it.Repo)
	}
	return fmt.Sprintf("still disabled: another rule in %s matches it — remove that rule to enable it", files)
}
