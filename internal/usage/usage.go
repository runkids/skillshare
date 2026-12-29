// Package usage counts how often each skill was loaded, read from the session
// logs the agents already keep on this machine. It never writes to an agent's
// files, and an unreadable or unknown log counts as no data rather than an error.
package usage

import (
	"cmp"
	"maps"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/mcp"
	"skillshare/internal/utils"
)

// Days is the window the counts cover.
const Days = 30

// Source is one agent's config directory, where its session logs live.
type Source struct {
	Agent     string // claude, codex, pi or omp
	ConfigDir string
	// SessionDir is true when ConfigDir is a folder Pi moved its session logs to.
	SessionDir bool
}

// Who says what started a skill; only Claude Code's logs tell.
const (
	ByUser  = "user"
	ByAgent = "agent"
)

// Event is one load of the skill in Dir.
type Event struct {
	Dir string    `json:"dir"`
	At  time.Time `json:"at"`
	Who string    `json:"who,omitempty"`
	ID  string    `json:"id,omitempty"` // set when one load can appear in several logs
}

// Report is what a source's logs say about the window.
type Report struct {
	Sessions int // session logs changed inside the window
	Events   []Event
}

// SourceFor names the logs that record a target's skill loads. ok is false for a
// target whose agent keeps no log this package can read.
func SourceFor(name string, target config.TargetConfig) (Source, bool) {
	agent, dir := cmp.Or(config.CanonicalTargetName(target.Agent), target.Agent), target.ConfigDir
	if agent == "" {
		agent = config.CanonicalTargetName(name)
		dir = configDir(agent, target)
	}
	if _, known := parsers[agent]; !known || dir == "" {
		return Source{}, false
	}
	return Source{Agent: agent, ConfigDir: dir}, true
}

// configDir is where a plain target's agent keeps its session logs: the folder its
// variable names, as for its skills, unless an account owns that one. An omp target on the
// default skills folder keeps the default logs too.
func configDir(agent string, target config.TargetConfig) string {
	dir := config.AgentConfigDir(agent)
	if skills := target.SkillsConfig().Path; agent == "omp" && skills != "" && utils.PathsEqual(filepath.Clean(skills), filepath.Join(dir, "skills")) {
		return dir
	}
	return target.AgentHome(agent)
}

// sourcesFor names the logs that record a target's skill loads. A target whose agent
// keeps none, such as universal, is read through the agents that scan its folder and
// do keep one (Codex, Pi and Oh My Pi read ~/.agents/skills), in their default
// directory and in each of accounts. agent is the target's own, and "" for such a
// borrowed folder.
func sourcesFor(name string, target config.TargetConfig, projectRoot string, accounts []Source) (srcs []Source, agent string) {
	if src, ok := SourceFor(name, target); ok {
		return withPiSessionDirs([]Source{src}), src.Agent
	}
	if projectRoot == "" {
		projectRoot = target.ProjectRoot()
	}
	folder := target.SkillsConfig().Path
	if folder == "" {
		return nil, ""
	}
	if projectRoot != "" && !filepath.IsAbs(folder) {
		folder = filepath.Join(projectRoot, folder)
	}
	folder = filepath.Clean(folder)
	for _, agent := range slices.Sorted(maps.Keys(parsers)) {
		if !config.ToolReadsSkills(agent, folder, projectRoot) {
			continue
		}
		dir := config.TargetConfig{}.AgentHome(agent)
		if slices.ContainsFunc(accounts, func(src Source) bool {
			// Pi and OMP read one variable, so an account of either owns the shell.
			return mcp.AccountEnv[src.Agent] == mcp.AccountEnv[agent] && utils.SameDir(src.ConfigDir, dir)
		}) {
			dir = config.AgentConfigDir(agent) // The variable is set for that account's shell.
		}
		if dir != "" {
			srcs = append(srcs, Source{Agent: agent, ConfigDir: dir})
		}
		for _, src := range accounts {
			if src.Agent == agent && !slices.Contains(srcs, src) {
				srcs = append(srcs, src)
			}
		}
	}
	return withPiSessionDirs(srcs), ""
}

// logs is the source src's logs are read as. PI_CODING_AGENT_DIR gives Pi and OMP one
// sessions folder; reading it once, as OMP's, whose parser covers Pi's logs too, keeps a
// load in it from counting twice.
func (src Source) logs() Source {
	if shared := (config.TargetConfig{}).AgentHome("omp"); !src.SessionDir && (src.Agent == "pi" || src.Agent == "omp") && utils.SameDir(src.ConfigDir, shared) {
		return Source{Agent: "omp", ConfigDir: shared}
	}
	return src
}

// withPiSessionDirs adds the folder each Pi source moved its new sessions to. Sources
// that name the same folder, as every Pi does under PI_CODING_AGENT_SESSION_DIR, share
// one entry, so a target reading several of them counts its logs once.
func withPiSessionDirs(srcs []Source) []Source {
	// A folder inside a source's sessions/ is already read as one working directory's, and
	// one a level deeper too where the logs are read as OMP's, for its subagents.
	covered := func(dir string) bool {
		return slices.ContainsFunc(srcs, func(src Source) bool {
			sessions, parent := filepath.Join(src.ConfigDir, "sessions"), filepath.Dir(dir)
			switch {
			case src.SessionDir:
				return false
			case src.logs().Agent == "omp":
				return parent == sessions || filepath.Dir(parent) == sessions
			default:
				return src.Agent == "pi" && parent == sessions
			}
		})
	}
	for _, src := range srcs {
		if src.Agent != "pi" || src.SessionDir {
			continue
		}
		if dir := piSessionDir(src.ConfigDir); dir != "" && !covered(dir) {
			if moved := (Source{Agent: "pi", ConfigDir: dir, SessionDir: true}); !slices.Contains(srcs, moved) {
				srcs = append(srcs, moved)
			}
		}
	}
	return srcs
}

// SkillUsage is one skill's use inside the window, as analyze reports it.
type SkillUsage struct {
	Count    int        `json:"count"`
	ByUser   int        `json:"by_user,omitempty"`
	ByAgent  int        `json:"by_agent,omitempty"`
	LastUsed *time.Time `json:"last_used,omitempty"`
	// Shared names the other targets that counted some of these loads too.
	Shared []string `json:"shared,omitempty"`
}

// TargetUsage sums up a target whose agent has usage data.
type TargetUsage struct {
	Days int `json:"days"`
	// Who is true when the counts tell user loads from agent loads.
	Who          bool `json:"who"`
	UnusedSkills int  `json:"unused_skills"`
	// UnusedTokens is what the unused skills' names and descriptions cost in
	// every conversation.
	UnusedTokens int `json:"unused_tokens"`
	// From names the agents whose logs were read for a target whose own agent keeps
	// none, such as universal. A skill only another agent loads reads as not used.
	From []string `json:"from,omitempty"`
	// Shared names the other targets that counted some of the same loads, such as
	// codex and universal, which both sync to ~/.agents/skills. Adding their counts
	// counts those loads twice.
	Shared []string `json:"shared,omitempty"`
}

// index answers how often the skill in a folder was loaded.
type index struct {
	who     bool
	events  []Event
	byDir   map[string][]int
	real    map[string]string // a folder's parent to its real path, "" when it has none
	counted map[int][]string  // an event to the targets that counted it
}

func newIndex(agent string, events []Event) *index {
	ix := &index{who: agent == "claude", events: events, byDir: map[string][]int{}, real: map[string]string{}, counted: map[int][]string{}}
	for i, e := range events {
		for _, key := range ix.dirKeys(e.Dir) {
			ix.byDir[key] = append(ix.byDir[key], i)
		}
	}
	return ix
}

// dirKeys is a folder as an agent names it, and the same name under its parent's
// real path. The folder's own link is left alone: every target links a skill to the
// same source, and following it would count one target's loads for all of them.
func (ix *index) dirKeys(dir string) []string {
	if dir == "" {
		return nil
	}
	clean := filepath.Clean(dir)
	keys := []string{clean}
	parent := filepath.Dir(clean)
	realParent, known := ix.real[parent]
	if !known {
		realParent, _ = filepath.EvalSymlinks(parent)
		ix.real[parent] = realParent
	}
	if realParent != "" && realParent != parent {
		keys = append(keys, filepath.Join(realParent, filepath.Base(clean)))
	}
	return keys
}

// lookup counts the loads of a skill that can be reached through any of dirs, for
// the target named by, and returns which loads they were. A load is counted once
// however many of dirs it matches.
func (ix *index) lookup(dirs []string, by string) (*SkillUsage, []int) {
	seen := map[int]bool{}
	var loads []int
	u := &SkillUsage{}
	var last time.Time
	for _, dir := range dirs {
		for _, key := range ix.dirKeys(dir) {
			for _, i := range ix.byDir[key] {
				if seen[i] {
					continue
				}
				seen[i] = true
				loads = append(loads, i)
				ix.counted[i] = append(ix.counted[i], by)
				e := ix.events[i]
				u.Count++
				switch e.Who {
				case ByUser:
					u.ByUser++
				case ByAgent:
					u.ByAgent++
				}
				if e.At.After(last) {
					last = e.At
				}
			}
		}
	}
	if !last.IsZero() {
		last = last.UTC()
		u.LastUsed = &last
	}
	return u, loads
}

// scanMu keeps two scans in one process from working on one cache file at once.
var scanMu sync.Mutex

// Reader reads usage for the targets of one command or request. Targets that share
// an agent's logs, as a project's target does with the global one, read them once.
type Reader struct {
	cacheOnly bool
	accounts  []Source // the logs of configured accounts, such as a second Codex
	indexes   map[Source]*index
}

// NewReader returns a reader. With cacheOnly it answers from the last scan and
// reads no log, for commands that must stay fast. targets are the configured ones:
// an account among them also loads skills from a folder its agent reads.
func NewReader(cacheOnly bool, targets map[string]config.TargetConfig) *Reader {
	r := &Reader{cacheOnly: cacheOnly, indexes: map[Source]*index{}}
	for _, name := range slices.Sorted(maps.Keys(targets)) {
		if t := targets[name]; t.Agent != "" {
			if src, ok := SourceFor(name, t); ok {
				r.accounts = append(r.accounts, src)
			}
		}
	}
	return r
}

// scan reads one source's loads. The cache file is replaced whole, so a cache-only
// read needs no turn and never waits for a scan in progress, which can take a minute.
func (r *Reader) scan(src Source) Report {
	if !r.cacheOnly {
		scanMu.Lock()
		defer scanMu.Unlock()
	}
	return Scan(src, time.Now().AddDate(0, 0, -Days), filepath.Join(config.CacheDir(), "usage"), r.cacheOnly)
}

// Target is the usage of one target's skills.
type Target struct {
	name    string
	ixs     []*index
	roots   []string
	summary TargetUsage
	skills  []skillLoads
}

// skillLoads is a reported skill and the loads counted for it.
type skillLoads struct {
	usage *SkillUsage
	loads []load
}

// load is one event of an index.
type load struct {
	ix *index
	i  int
}

// Target returns the usage of a target, or nil when its agent keeps no readable
// log (and no agent that has one scans its folder) or has no session inside the
// window: no data must not read as "not used". projectRoot is the project in project
// mode; a managed project's target knows its own.
func (r *Reader) Target(name string, target config.TargetConfig, projectRoot string) *Target {
	srcs, agent := sourcesFor(name, target, projectRoot, r.accounts)
	var ixs []*index
	var from []string
	who := true
	for _, src := range srcs {
		logs := src.logs()
		ix, done := r.indexes[logs]
		if !done {
			report := r.scan(logs)
			if report.Sessions > 0 {
				ix = newIndex(logs.Agent, report.Events)
			}
			r.indexes[logs] = ix
		}
		if ix != nil {
			if !slices.Contains(ixs, ix) {
				ixs = append(ixs, ix)
			}
			who = who && ix.who
			if agent == "" && !slices.Contains(from, src.Agent) {
				from = append(from, src.Agent)
			}
		}
	}
	if len(ixs) == 0 {
		return nil
	}
	return &Target{name: name, ixs: ixs, roots: skillRoots(agent, target, projectRoot), summary: TargetUsage{Days: Days, Who: who, From: from}}
}

// skillRoots lists the folders a target's agent loads skills from: the target's
// own and the others the agent scans. A target whose agent keeps no log has only its
// own: the logs it is read through are of agents that scan it, not its folders.
func skillRoots(agent string, target config.TargetConfig, projectRoot string) []string {
	var roots []string
	if path := target.SkillsConfig().Path; path != "" {
		roots = append(roots, path)
	}
	if projectRoot == "" {
		projectRoot = target.ProjectRoot()
	}
	extras := config.AlsoScansGlobal(agent)
	if projectRoot != "" {
		extras = config.AlsoScansProject(agent)
	}
	for _, extra := range extras {
		if !filepath.IsAbs(extra) {
			if projectRoot == "" {
				continue
			}
			extra = filepath.Join(projectRoot, extra)
		}
		roots = append(roots, extra)
	}
	return roots
}

// dirs lists the folders the agent may name when it loads a skill: its place in
// each root, and the skill's own folder, which Codex names after following the
// target's link. A skill linked into the source from elsewhere has a real folder
// too, and Codex follows that link as well.
func (t *Target) dirs(skillPath, folder string) []string {
	dirs := []string{skillPath}
	if real, err := filepath.EvalSymlinks(skillPath); err == nil && real != filepath.Clean(skillPath) {
		dirs = append(dirs, real)
	}
	for _, root := range t.roots {
		dirs = append(dirs, filepath.Join(root, folder))
	}
	return dirs
}

// Skill reports one skill's use and counts it in the summary. folder is the name
// of its folder in the target; alwaysLoadedTokens is what its name and description
// cost in every conversation.
func (t *Target) Skill(skillPath, folder string, alwaysLoadedTokens int) *SkillUsage {
	dirs := t.dirs(skillPath, folder)
	u := &SkillUsage{}
	counted := skillLoads{usage: u}
	for _, ix := range t.ixs {
		found, loads := ix.lookup(dirs, t.name)
		for _, i := range loads {
			counted.loads = append(counted.loads, load{ix, i})
		}
		u.Count += found.Count
		u.ByUser += found.ByUser
		u.ByAgent += found.ByAgent
		if found.LastUsed != nil && (u.LastUsed == nil || found.LastUsed.After(*u.LastUsed)) {
			u.LastUsed = found.LastUsed
		}
	}
	// Only Claude Code's logs tell who loaded a skill, and the counts of the others
	// would not add up to the total.
	if !t.summary.Who {
		u.ByUser, u.ByAgent = 0, 0
	}
	if u.Count == 0 {
		t.summary.UnusedSkills++
		t.summary.UnusedTokens += alwaysLoadedTokens
	}
	t.skills = append(t.skills, counted)
	return u
}

// Summary sums up the skills reported so far. Call it after the reader's other
// targets reported theirs: it names those that counted the same loads, on the
// summary and on each skill.
func (t *Target) Summary() *TargetUsage {
	s := t.summary
	usages := make([]*SkillUsage, len(t.skills))
	for j, sk := range t.skills {
		var by []string
		for _, l := range sk.loads {
			by = append(by, l.ix.counted[l.i]...)
		}
		sk.usage.Shared = slices.DeleteFunc(names(by), func(name string) bool { return name == t.name })
		usages[j] = sk.usage
	}
	s.Shared = sharedBy(usages)
	return &s
}

// Summarize sums up a set of a target's skills that already carry their usage.
func Summarize(like *TargetUsage, skills []*SkillUsage, alwaysLoadedTokens []int) *TargetUsage {
	s := &TargetUsage{Days: like.Days, Who: like.Who, From: like.From, Shared: sharedBy(skills)}
	for i, u := range skills {
		if u != nil && u.Count == 0 {
			s.UnusedSkills++
			s.UnusedTokens += alwaysLoadedTokens[i]
		}
	}
	return s
}

// sharedBy is every target that counted a load of one of skills too, sorted.
func sharedBy(skills []*SkillUsage) []string {
	var shared []string
	for _, u := range skills {
		if u != nil {
			shared = append(shared, u.Shared...)
		}
	}
	return names(shared)
}

// names sorts a list of target names and drops repeats; nil when it is empty.
func names(list []string) []string {
	slices.Sort(list)
	if list = slices.Compact(list); len(list) == 0 {
		return nil
	}
	return list
}

// SharingLogs names the targets that read a log the named target's loads come
// from, the named one among them: only they can count one of its loads too.
func SharingLogs(name string, targets map[string]config.TargetConfig, projectRoot string) []string {
	accounts := NewReader(true, targets).accounts
	mine, _ := sourcesFor(name, targets[name], projectRoot, accounts)
	var sharing []string
	for _, other := range slices.Sorted(maps.Keys(targets)) {
		srcs, _ := sourcesFor(other, targets[other], projectRoot, accounts)
		if slices.ContainsFunc(srcs, func(src Source) bool {
			return slices.ContainsFunc(mine, func(own Source) bool { return own.logs() == src.logs() })
		}) {
			sharing = append(sharing, other)
		}
	}
	return sharing
}
