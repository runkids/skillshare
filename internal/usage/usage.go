// Package usage counts how often each skill was loaded, read from the session
// logs the agents already keep on this machine. It never writes to an agent's
// files, and an unreadable or unknown log counts as no data rather than an error.
package usage

import (
	"path/filepath"
	"sync"
	"time"

	"skillshare/internal/config"
)

// Days is the window the counts cover.
const Days = 30

// Source is one agent's config directory, where its session logs live.
type Source struct {
	Agent     string // claude, codex or pi
	ConfigDir string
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
	agent, dir := target.Agent, target.ConfigDir
	if agent == "" {
		agent = config.CanonicalTargetName(name)
		dir = config.AgentConfigDir(agent)
	}
	if _, known := parsers[agent]; !known || dir == "" {
		return Source{}, false
	}
	return Source{Agent: agent, ConfigDir: dir}, true
}

// SkillUsage is one skill's use inside the window, as analyze reports it.
type SkillUsage struct {
	Count    int        `json:"count"`
	ByUser   int        `json:"by_user,omitempty"`
	ByAgent  int        `json:"by_agent,omitempty"`
	LastUsed *time.Time `json:"last_used,omitempty"`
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
}

// index answers how often the skill in a folder was loaded.
type index struct {
	who    bool
	events []Event
	byDir  map[string][]int
	real   map[string]string // a folder's parent to its real path, "" when it has none
}

func newIndex(agent string, events []Event) *index {
	ix := &index{who: agent == "claude", events: events, byDir: map[string][]int{}, real: map[string]string{}}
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

// lookup counts the loads of a skill that can be reached through any of dirs. A
// load is counted once however many of dirs it matches.
func (ix *index) lookup(dirs []string) *SkillUsage {
	seen := map[int]bool{}
	u := &SkillUsage{}
	var last time.Time
	for _, dir := range dirs {
		for _, key := range ix.dirKeys(dir) {
			for _, i := range ix.byDir[key] {
				if seen[i] {
					continue
				}
				seen[i] = true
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
	return u
}

// scanMu keeps two scans in one process from working on one cache file at once.
var scanMu sync.Mutex

// Reader reads usage for the targets of one command or request. Targets that share
// an agent's logs, as a project's target does with the global one, read them once.
type Reader struct {
	cacheOnly bool
	indexes   map[Source]*index
}

// NewReader returns a reader. With cacheOnly it answers from the last scan and
// reads no log, for commands that must stay fast.
func NewReader(cacheOnly bool) *Reader {
	return &Reader{cacheOnly: cacheOnly, indexes: map[Source]*index{}}
}

// Target is the usage of one target's skills.
type Target struct {
	ix      *index
	roots   []string
	summary TargetUsage
}

// Target returns the usage of a target, or nil when its agent keeps no readable
// log or has no session inside the window: no data must not read as "not used".
// projectRoot is the project in project mode; a managed project's target knows
// its own.
func (r *Reader) Target(name string, target config.TargetConfig, projectRoot string) *Target {
	src, ok := SourceFor(name, target)
	if !ok {
		return nil
	}
	ix, done := r.indexes[src]
	if !done {
		scanMu.Lock()
		report := Scan(src, time.Now().AddDate(0, 0, -Days), filepath.Join(config.CacheDir(), "usage"), r.cacheOnly)
		scanMu.Unlock()
		if report.Sessions > 0 {
			ix = newIndex(src.Agent, report.Events)
		}
		r.indexes[src] = ix
	}
	if ix == nil {
		return nil
	}
	return &Target{ix: ix, roots: skillRoots(src.Agent, target, projectRoot), summary: TargetUsage{Days: Days, Who: ix.who}}
}

// skillRoots lists the folders a target's agent loads skills from: the target's
// own and the others the agent scans.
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
	u := t.ix.lookup(t.dirs(skillPath, folder))
	if u.Count == 0 {
		t.summary.UnusedSkills++
		t.summary.UnusedTokens += alwaysLoadedTokens
	}
	return u
}

// Summary sums up the skills reported so far.
func (t *Target) Summary() *TargetUsage {
	s := t.summary
	return &s
}

// Summarize sums up a set of a target's skills that already carry their usage.
func Summarize(like *TargetUsage, skills []*SkillUsage, alwaysLoadedTokens []int) *TargetUsage {
	s := &TargetUsage{Days: like.Days, Who: like.Who}
	for i, u := range skills {
		if u != nil && u.Count == 0 {
			s.UnusedSkills++
			s.UnusedTokens += alwaysLoadedTokens[i]
		}
	}
	return s
}
