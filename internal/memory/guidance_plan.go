package memory

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"unicode/utf8"

	"skillshare/internal/instructions"
	syncpkg "skillshare/internal/sync"
)

// Memory guidance is a marked block (see Instructions) added to the
// instruction files targets already read. Connecting never changes the
// config, assignments, or links: the block goes into the file the target
// reads, and everything outside the block is kept. Status only reports what
// the files and links show; it never claims an agent read the notes.

// ErrGuidanceStale reports that a reviewed plan no longer matches the files
// or the config it was made from.
var ErrGuidanceStale = errors.New("instruction files changed since the preview; review the changes again")

// ErrGuidanceModes means a request asks for two modes in one file.
var ErrGuidanceModes = errors.New("share its guidance and must use the same mode")

// GuidanceSource is one file in a target's read chain.
type GuidanceSource struct {
	LocalOnly bool   // inspect local lines separately from embedded shared files
	Read      string // the path whose content the target gets
	Write     string // the real file to change for it; empty means Read, or its destination when Read is a link
	Shared    string // the shared instruction file it is, if any
	Live      bool   // false when the shared file is attached but not synced
}

// GuidanceReader is one target and the chain of files it reads. Sources holds
// at least one file, and Dest indexes one of them.
type GuidanceReader struct {
	Name      string
	RiderPath string // see GuidanceTarget.RiderPath
	Sources   []GuidanceSource
	Dest      int // the source that receives a new block
	MaxChars  int
}

// GuidanceInput is what the caller resolved from its config: the memory
// folder, the scope, and every target's read chain.
type GuidanceInput struct {
	Root        string   // the memory folder
	ProjectRoot string   // empty in global scope
	Remove      []string // targets whose managed block should be removed
	Reset       []string // targets whose hand-edited block goes back to the standard text, in its own mode
	Readers     []GuidanceReader
	Texts       map[string]string // InstructionsByMode, when the caller has it
	Config      any               // hashed as JSON into the plan token, so a config change makes a plan stale
}

type GuidanceTarget struct {
	Name string `json:"name"`
	// RiderPath marks a tool that is not a configured target. It is the skills folder
	// of the target that led to it, which the tool reads too.
	RiderPath string `json:"rider_path,omitempty"`
	State     string `json:"state"`            // unconfigured, configured, outdated or broken
	File      string `json:"file,omitempty"`   // where the block is, or would be written
	Detail    string `json:"detail,omitempty"` // why broken: modified, malformed, mixed_modes, not_synced, unreadable or unsupported
	Mode      string `json:"mode,omitempty"`   // passive or active, when a block is found
	// Blocks lists the files that hold a block when there are several.
	Blocks []GuidanceBlock `json:"blocks,omitempty"`
}

// GuidanceBlock is one file that holds a block, and the mode it records.
type GuidanceBlock struct {
	File string `json:"file"`
	Mode string `json:"mode"`
}

type GuidanceChange struct {
	Path    string   `json:"path"`
	Before  string   `json:"before"`
	After   string   `json:"after"`
	Targets []string `json:"targets"`
	Created bool     `json:"created"`
	Removed bool     `json:"removed,omitempty"`
	Shared  string   `json:"-"` // the shared instruction file Path is, if any
}

type GuidanceSkip struct {
	Target string `json:"target"`
	Reason string `json:"reason"`
}

type GuidanceWarning struct {
	Code    string   `json:"code"` // also_read_by or over_limit
	Path    string   `json:"path"`
	Targets []string `json:"targets,omitempty"`
	Target  string   `json:"target,omitempty"`
	Limit   int      `json:"limit,omitempty"`
	Chars   int      `json:"chars,omitempty"`
}

type GuidancePlan struct {
	Token    string            `json:"token"`
	Changes  []GuidanceChange  `json:"changes"`
	Skipped  []GuidanceSkip    `json:"skipped"`
	Warnings []GuidanceWarning `json:"warnings"`
}

// GuidanceFailure is one file that could not be written or synced. Err is
// ErrGuidanceStale when the file no longer matches its reviewed content.
type GuidanceFailure struct {
	Path string
	Err  error
}

// GuidanceResult lists the files ApplyGuidance wrote and what failed.
type GuidanceResult struct {
	Applied  []string
	Failures []GuidanceFailure
}

// guidanceSite is a target's chain and where a new block would go.
type guidanceSite struct {
	GuidanceTarget
	sources  []GuidanceSource
	dest     int // the source that receives a new block
	blocks   []siteBlock
	shared   string // shared file of File, for syncing copies
	unclear  string // why one of its files may hold a block nobody can read, if so
	maxChars int
}

// siteBlock is a live source that holds a block with readable markers.
type siteBlock struct {
	GuidanceBlock
	shared, state string
}

// intact reports whether the block can be rewritten.
func (b siteBlock) intact() bool { return b.state != StateModified }

// reads reports whether the target gets the content of the real file path.
func (site guidanceSite) reads(path string) bool {
	return slices.ContainsFunc(site.sources, func(src GuidanceSource) bool { return src.Live && src.Write == path })
}

// localView returns the part of content, the text of path, that the target
// wrote itself when path also holds embedded copies of shared files.
func (site guidanceSite) localView(path, content string) (string, bool) {
	for _, src := range site.sources {
		if src.LocalOnly && src.Write == path {
			view, _, ok := syncpkg.SplitContentBlocks(src.Read, content)
			return view, ok
		}
	}
	return content, true
}

// Scope is ScopeProject when the input has a project root.
func (in GuidanceInput) Scope() string {
	if in.ProjectRoot != "" {
		return ScopeProject
	}
	return ScopeGlobal
}

func (in GuidanceInput) instructions(mode string) string {
	if text, ok := in.Texts[mode]; ok {
		return text
	}
	return Instructions(in.Root, in.ProjectRoot, mode)
}

// realFile returns the file a write to path changes: a link's destination.
func realFile(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return path, nil
	}
	return filepath.EvalSymlinks(path)
}

// GuidanceStatus reports the state of every reader's chain.
func GuidanceStatus(in GuidanceInput) []GuidanceTarget {
	sites := guidanceSites(in)
	out := make([]GuidanceTarget, 0, len(sites))
	for _, site := range sites {
		out = append(out, site.GuidanceTarget)
	}
	return out
}

func guidanceSites(in GuidanceInput) []guidanceSite {
	out := make([]guidanceSite, 0, len(in.Readers))
	for _, r := range in.Readers {
		site := guidanceSite{GuidanceTarget: GuidanceTarget{Name: r.Name, RiderPath: r.RiderPath}, sources: slices.Clone(r.Sources), dest: r.Dest, maxChars: r.MaxChars}
		for i, src := range site.sources {
			if src.Write != "" {
				continue
			}
			// The file may itself link elsewhere: change, preview and back up its real file.
			write, err := realFile(src.Read)
			if err != nil {
				site.State, site.Detail, site.File, site.unclear = "broken", "unreadable", src.Read, "unreadable"
			}
			site.sources[i].Write = write
		}
		out = append(out, resolveSite(site, in))
	}
	return out
}

// resolveSite sets the state from the chain: a current block anywhere the
// target reads wins; then a block it cannot be trusted with; then an
// outdated one. Without a block, site.dest receives it. Each block is checked
// against the text of the mode it records; blocks of different modes in one
// chain contradict each other, which naming the target with a mode settles.
// The first source that cannot be used breaks the target, but the rest are
// still read: a switch of a file it shares has to reach its other blocks.
func resolveSite(site guidanceSite, in GuidanceInput) guidanceSite {
	if site.State != "" {
		return site
	}
	rank := map[string]int{StateConfigured: 4, StateModified: 3, StateMalformed: 3, StateOutdated: 2}
	best, bestRank := -1, 0
	var blocks []siteBlock
	var embedded map[string]string
	var broken *guidanceSite
	unclear := ""
	fail := func(detail string, src GuidanceSource) {
		if detail != "not_synced" {
			unclear = cmp.Or(unclear, detail)
		}
		if broken != nil {
			return
		}
		at := site
		at.State, at.Detail, at.File, at.shared = "broken", detail, src.Write, ""
		if detail == "not_synced" {
			at.shared = src.Shared
		}
		broken = &at
	}
	for i, src := range site.sources {
		// Several project instruction paths can link to the same file.
		// Keep all paths for preview validation, but inspect its block once.
		if in.ProjectRoot != "" && slices.ContainsFunc(site.sources[:i], func(prev GuidanceSource) bool {
			return prev.Write == src.Write
		}) {
			continue
		}
		data, err := os.ReadFile(src.Read)
		if err != nil && !os.IsNotExist(err) {
			fail("unreadable", src)
			continue
		}
		// JSON previews cannot show other encodings byte for byte, so such a
		// file is never inspected or rewritten.
		if !utf8.Valid(data) {
			fail("unsupported", src)
			continue
		}
		content := string(data)
		if src.LocalOnly {
			var ok bool
			content, embedded, ok = syncpkg.SplitContentBlocks(src.Read, content)
			if !ok {
				fail(StateMalformed, src)
				continue
			}
		}
		mode := Mode(content, in.Scope())
		state := Inspect(content, in.instructions(mode))
		if !src.Live {
			// The target can still contain a previous copy after the shared
			// source removed its guidance. Do not add a second block elsewhere.
			old, exists := embedded[src.Read]
			if state != StateUnconfigured || (exists && Inspect(old, in.instructions(mode)) != StateUnconfigured) {
				fail("not_synced", src)
			}
			continue
		}
		if state != StateUnconfigured && state != StateMalformed {
			blocks = append(blocks, siteBlock{GuidanceBlock{src.Write, mode}, src.Shared, state})
		}
		if state == StateMalformed {
			unclear = cmp.Or(unclear, state)
		}
		if rank[state] > bestRank {
			best, bestRank = i, rank[state]
			site.Detail, site.Mode = state, mode
		}
	}
	if broken != nil {
		broken.blocks, broken.unclear = blocks, unclear
		return *broken
	}
	site.blocks, site.unclear = blocks, unclear
	if len(blocks) > 1 {
		for _, b := range blocks {
			site.Blocks = append(site.Blocks, b.GuidanceBlock)
		}
	}
	if best >= 0 {
		src := site.sources[best]
		site.File, site.shared = src.Write, src.Shared
		if slices.ContainsFunc(blocks, func(b siteBlock) bool { return b.Mode != blocks[0].Mode }) {
			return mixedSite(site)
		}
		switch site.Detail {
		case StateConfigured:
			site.State, site.Detail = "configured", ""
		case StateOutdated:
			site.State, site.Detail = "outdated", ""
		default:
			site.State = "broken"
		}
		return site
	}
	site.State = "unconfigured"
	dest := site.sources[site.dest]
	if !dest.Live {
		site.State, site.Detail = "broken", "not_synced"
	}
	site.File, site.shared = dest.Write, dest.Shared
	return site
}

// mixedSite marks a target whose blocks disagree on the mode. A block edited by
// hand comes first, as it has to be dealt with before the modes can be settled.
// The file named is the target's own, when that is one of them.
func mixedSite(site guidanceSite) guidanceSite {
	at := slices.IndexFunc(site.blocks, func(b siteBlock) bool { return !b.intact() })
	site.State, site.Detail, site.Mode = "broken", StateModified, ""
	if at < 0 {
		site.Detail = "mixed_modes"
		at = max(0, slices.IndexFunc(site.blocks, func(b siteBlock) bool { return b.shared == "" }))
	}
	site.File, site.shared = site.blocks[at].File, site.blocks[at].shared
	return site
}

// guidanceEdit is one file a plan is about to change.
type guidanceEdit struct {
	path, shared, mode string
	site               guidanceSite // whose view of the file is edited
	targets            []string
	remove             bool
	reset              bool // the user agreed to lose the edits in the block
	switches           bool // its readers' other blocks have to follow
}

// PlanGuidance builds the changes for the named targets, each in the mode
// modes gives it; a target left out keeps its block's mode, or gets passive.
// Targets reading one file share its block, so they must share a mode. A mode
// reaches every block a named target reads, and the other blocks of any target
// that reads a switched file, so no target is left with two modes. The
// token hashes everything the plan depends on, so ApplyGuidance can reject a
// plan whose files or config changed after review.
func PlanGuidance(in GuidanceInput, names []string, modes map[string]string) (GuidancePlan, error) {
	sites := guidanceSites(in)
	byName := map[string]guidanceSite{}
	for _, site := range sites {
		byName[site.Name] = site
	}
	remove := make(map[string]bool, len(in.Remove))
	for _, name := range in.Remove {
		if slices.Contains(names, name) {
			return GuidancePlan{}, errors.New("cannot add and remove guidance for " + name)
		}
		remove[name] = true
	}
	reset := make(map[string]bool, len(in.Reset))
	for _, name := range in.Reset {
		if remove[name] || slices.Contains(names, name) {
			return GuidancePlan{}, errors.New("cannot reset and otherwise change guidance for " + name)
		}
		reset[name] = true
	}
	names = slices.Compact(slices.Sorted(slices.Values(slices.Concat(names, in.Remove, in.Reset))))
	if len(names) == 0 {
		return GuidancePlan{}, errors.New("choose at least one target")
	}
	// Files about to lose their block have no mode left to agree on.
	cleared := map[string]bool{}
	for name := range remove {
		cleared[byName[name].File] = true
	}
	plan := GuidancePlan{Changes: []GuidanceChange{}, Skipped: []GuidanceSkip{}, Warnings: []GuidanceWarning{}}
	edits := []*guidanceEdit{}
	byPath := map[string]*guidanceEdit{}
	add := func(site guidanceSite, b siteBlock, mode string, remove, switches bool) {
		if e, ok := byPath[b.File]; ok {
			if !slices.Contains(e.targets, site.Name) {
				e.targets = append(e.targets, site.Name)
			}
			e.switches = e.switches || switches
			return
		}
		e := &guidanceEdit{path: b.File, shared: b.shared, mode: mode, site: site, targets: []string{site.Name}, remove: remove, switches: switches}
		byPath[b.File] = e
		edits = append(edits, e)
	}
	chosen, fileModes := map[string]string{}, map[string]string{}
	claim := func(file, mode string) error {
		if other, ok := fileModes[file]; ok && other != mode && file != "" {
			return fmt.Errorf("targets reading %s %w", file, ErrGuidanceModes)
		}
		fileModes[file] = mode
		return nil
	}
	for _, name := range names {
		site, ok := byName[name]
		if !ok {
			return GuidancePlan{}, errors.New("target has no instruction file: " + name)
		}
		if reset[name] {
			at := slices.IndexFunc(site.blocks, func(b siteBlock) bool { return b.File == site.File && !b.intact() })
			if at < 0 {
				plan.Skipped = append(plan.Skipped, GuidanceSkip{name, cmp.Or(site.Detail, site.State)})
				continue
			}
			b := site.blocks[at]
			if err := claim(b.File, b.Mode); err != nil {
				return GuidancePlan{}, err
			}
			add(site, b, b.Mode, false, false)
			byPath[b.File].reset = true
			continue
		}
		mode, err := ParseMode(modes[name])
		if err != nil {
			return GuidancePlan{}, err
		}
		if modes[name] == "" && site.Mode != "" {
			mode = site.Mode
		}
		if remove[name] {
			mode = "remove"
		}
		if err := claim(site.File, mode); err != nil {
			return GuidancePlan{}, err
		}
		chosen[name] = mode
		settles := site.Detail == "mixed_modes" && modes[name] != "" && !remove[name]
		switch {
		case remove[name] && site.State == "unconfigured":
			plan.Skipped = append(plan.Skipped, GuidanceSkip{name, "unconfigured"})
			continue
		case site.State == "configured" && site.Mode == mode:
			plan.Skipped = append(plan.Skipped, GuidanceSkip{name, "configured"})
			continue
		case site.State == "broken" && !settles:
			plan.Skipped = append(plan.Skipped, GuidanceSkip{name, site.Detail})
			continue
		}
		at := siteBlock{GuidanceBlock: GuidanceBlock{File: site.File}, shared: site.shared}
		if remove[name] || len(site.blocks) == 0 || site.Mode == mode {
			add(site, at, mode, remove[name], len(site.blocks) == 0)
			continue
		}
		if i := slices.IndexFunc(site.blocks, func(b siteBlock) bool { return !b.intact() }); i >= 0 {
			plan.Skipped = append(plan.Skipped, GuidanceSkip{name, site.blocks[i].state})
			continue
		}
		for _, b := range site.blocks {
			if cleared[b.File] {
				continue
			}
			if err := claim(b.File, mode); err != nil {
				return GuidancePlan{}, err
			}
			if b.Mode != mode {
				add(site, b, mode, false, true)
			}
		}
	}
	// The list grows while it is read: a file that follows can have readers of its own.
	for i := 0; i < len(edits); i++ {
		e := edits[i]
		if !e.switches {
			continue
		}
		for _, site := range sites {
			if remove[site.Name] || !site.reads(e.path) {
				continue
			}
			if site.unclear != "" {
				if skip := (GuidanceSkip{site.Name, site.unclear}); !slices.Contains(plan.Skipped, skip) {
					plan.Skipped = append(plan.Skipped, skip)
				}
			}
			for _, b := range site.blocks {
				if b.File == e.path || b.Mode == e.mode || cleared[b.File] {
					continue
				}
				if !b.intact() {
					if skip := (GuidanceSkip{site.Name, b.state}); !slices.Contains(plan.Skipped, skip) {
						plan.Skipped = append(plan.Skipped, skip)
					}
					continue
				}
				if err := claim(b.File, e.mode); err != nil {
					return GuidancePlan{}, err
				}
				add(site, b, e.mode, false, true)
			}
		}
	}
	for _, e := range edits {
		skip := func(reason string) {
			for _, name := range e.targets {
				plan.Skipped = append(plan.Skipped, GuidanceSkip{name, reason})
			}
		}
		data, readErr := os.ReadFile(e.path)
		if readErr != nil && !os.IsNotExist(readErr) {
			skip("unreadable")
			continue
		}
		if !utf8.Valid(data) {
			skip("unsupported")
			continue
		}
		before := string(data)
		view, ok := e.site.localView(e.path, before)
		if !ok {
			skip(StateMalformed)
			continue
		}
		// Whether a block was edited shows only against the text of its own mode.
		own := in.instructions(Mode(view, in.Scope()))
		edit, want := applyIn, in.instructions(e.mode)
		switch {
		case e.remove:
			edit, want = removeIn, own
		case e.reset || Inspect(view, own) == StateOutdated:
			edit = resetIn
		}
		after, err := edit(before, view, want)
		if err != nil {
			skip(Inspect(view, want))
			continue
		}
		if after == before {
			skip("configured")
			continue
		}
		plan.Changes = append(plan.Changes, GuidanceChange{Path: e.path, Before: before, After: after, Targets: e.targets, Created: os.IsNotExist(readErr), Shared: e.shared, Removed: e.remove})
	}
	// Writing a shared file syncs its copies into the files of its readers, so
	// those files have to be written first.
	slices.SortStableFunc(plan.Changes, func(a, b GuidanceChange) int {
		return cmp.Compare(min(len(a.Shared), 1), min(len(b.Shared), 1))
	})
	for _, c := range plan.Changes {
		// Every reader of the changed file is affected, selected or not.
		var others []string
		chars := utf8.RuneCountInString(c.After)
		for _, site := range sites {
			if !slices.ContainsFunc(site.sources, func(src GuidanceSource) bool { return src.Write == c.Path }) {
				continue
			}
			if !slices.Contains(c.Targets, site.Name) {
				others = append(others, site.Name)
			}
			if site.maxChars > 0 && chars > site.maxChars {
				plan.Warnings = append(plan.Warnings, GuidanceWarning{Code: "over_limit", Path: c.Path, Target: site.Name, Limit: site.maxChars, Chars: chars})
			}
		}
		if len(others) > 0 {
			sort.Strings(others)
			plan.Warnings = append(plan.Warnings, GuidanceWarning{Code: "also_read_by", Path: c.Path, Targets: others})
		}
	}
	// Bind the routing too: a mode or assignment change can leave the
	// reviewed text equal while changing which files the block reaches.
	type route struct {
		Name, State, Detail, File, Shared string
		Sources                           [][5]string
	}
	routes := make([]route, 0, len(sites))
	for _, site := range sites {
		r := route{site.Name, site.State, site.Detail, site.File, site.shared, nil}
		for _, src := range site.sources {
			r.Sources = append(r.Sources, [5]string{src.Read, src.Write, src.Shared, strconv.FormatBool(src.Live), strconv.FormatBool(src.LocalOnly)})
		}
		routes = append(routes, r)
	}
	data, err := json.Marshal(struct {
		Root   string
		Names  []string
		Modes  map[string]string
		Plan   GuidancePlan
		Routes []route
		Config any
	}{in.Root, names, chosen, plan, routes, in.Config})
	if err != nil {
		return GuidancePlan{}, err
	}
	sum := sha256.Sum256(data)
	plan.Token = hex.EncodeToString(sum[:])
	return plan, nil
}

// ApplyGuidance applies a reviewed plan only if recomputing it gives the same
// token; otherwise it returns ErrGuidanceStale and writes nothing. Invalid
// input returns PlanGuidance's error. Each existing file is backed up before
// it is changed. written, when set, runs after each file is written, shared or
// not, so the caller can sync its copies before the next file is checked; the
// failures it returns join the result.
func ApplyGuidance(in GuidanceInput, names []string, modes map[string]string, token string, written func(GuidanceChange) []GuidanceFailure) (GuidanceResult, error) {
	plan, err := PlanGuidance(in, names, modes)
	if err != nil {
		return GuidanceResult{}, err
	}
	if token == "" || token != plan.Token {
		return GuidanceResult{}, ErrGuidanceStale
	}
	res := GuidanceResult{Applied: []string{}, Failures: []GuidanceFailure{}}
	for _, c := range plan.Changes {
		if err := writeGuidanceChange(c); err != nil {
			res.Failures = append(res.Failures, GuidanceFailure{Path: c.Path, Err: err})
			continue
		}
		res.Applied = append(res.Applied, c.Path)
		if written != nil {
			res.Failures = append(res.Failures, written(c)...)
		}
	}
	return res, nil
}

// backupGuidanceFile is replaced in tests to change a file during its backup.
var backupGuidanceFile = syncpkg.BackupFile

// writeGuidanceChange rechecks each file as earlier writes and syncs may take
// time, and again after the backup, immediately before the write.
func writeGuidanceChange(c GuidanceChange) error {
	if err := checkGuidanceChange(c); err != nil {
		return err
	}
	if !c.Created {
		if err := backupGuidanceFile(c.Path, syncpkg.BackupReasonEdit); err != nil {
			return err
		}
		if err := checkGuidanceChange(c); err != nil {
			return err
		}
	}
	return commitGuidanceChange(c)
}

// commitGuidanceChange writes a file after its final review check. A new
// file is created exclusively, so one a competing process made is kept.
func commitGuidanceChange(c GuidanceChange) error {
	if !c.Created {
		return instructions.WriteFile(c.Path, c.After)
	}
	if err := os.MkdirAll(filepath.Dir(c.Path), 0755); err != nil {
		return err
	}
	err := createExclusive(c.Path, func(f *os.File) error {
		_, err := f.WriteString(c.After)
		return err
	})
	if os.IsExist(err) {
		return ErrGuidanceStale
	}
	return err
}

func checkGuidanceChange(c GuidanceChange) error {
	data, err := os.ReadFile(c.Path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if c.Created != os.IsNotExist(err) || string(data) != c.Before {
		return ErrGuidanceStale
	}
	return nil
}
