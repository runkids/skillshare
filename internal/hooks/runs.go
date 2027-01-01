package hooks

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	gosync "sync"
	"time"
)

// runDays is how many days of runs are counted, today included.
const runDays = 7

// Run is how often a hook ran per day, oldest first, and how long it took.
type Run struct {
	Days []int `json:"days"`
	P50  int   `json:"p50"`
	P95  int   `json:"p95"`
}

// Runs counts hook runs from the session files Claude keeps. Claude records no run of a
// hook that printed nothing on some events, and other Agents keep no such record, so a
// hook without a count may still have run.
type Runs struct {
	// Dates are the counted local days, as YYYY-MM-DD.
	Dates []string `json:"dates"`
	// Hooks holds counts by NativeHook.ID, Groups by NativeHook.Group.
	Hooks  map[string]*Run `json:"hooks"`
	Groups map[string]*Run `json:"groups"`
}

type hookRun struct {
	uuid, event, value, command, cwd string // value is what the matcher saw, such as Bash
	index, ms                        int
	at                               time.Time
}

// RunCache keeps the runs read from each session file. Claude only appends to these
// files, so a later scan reads what was added. Nothing is written to disk.
type RunCache struct {
	mu    gosync.Mutex
	files map[string]*sessionFile
}

type sessionFile struct {
	offset int64
	runs   []hookRun
}

// Runs counts the runs of the hooks in Claude's settings over the last seven days.
func (s *Service) Runs(cache *RunCache, now time.Time) (*Runs, error) {
	list, err := s.NativeHooks()
	if err != nil {
		return nil, err
	}
	year, month, day := now.Date()
	since := time.Date(year, month, day-runDays+1, 0, 0, 0, 0, now.Location())
	out := &Runs{Hooks: map[string]*Run{}, Groups: map[string]*Run{}}
	dates := map[string]int{}
	for i := range runDays {
		date := since.AddDate(0, 0, i).Format(time.DateOnly)
		dates[date] = i
		out.Dates = append(out.Dates, date)
	}
	// Rows by the folder that records their runs: one Claude home holds its own sessions.
	homes := map[string][]NativeHook{}
	for _, row := range list.Hooks {
		sc, agent := s.scopedFor(row.Project).forTarget(row.Target)
		if agent != "claude" || len(row.Commands) == 0 {
			continue
		}
		global := *sc
		global.ProjectRoot = ""
		home, err := global.configDir(agent)
		if err != nil {
			continue
		}
		homes[filepath.Join(home, "projects")] = append(homes[filepath.Join(home, "projects")], row)
	}
	times := map[*Run][]int{}
	count := func(set map[string]*Run, key string, at, ms int) {
		run := set[key]
		if run == nil {
			run = &Run{Days: make([]int, runDays)}
			set[key] = run
		}
		run.Days[at]++
		times[run] = append(times[run], ms)
	}
	for _, dir := range sortedKeys(homes) {
		runs, err := cache.scan(dir, since)
		if err != nil {
			return nil, err
		}
		type place struct{ event, command string }
		rows := map[place][]NativeHook{}
		for _, row := range homes[dir] {
			at := place{row.Event, row.Commands[0]}
			rows[at] = append(rows[at], row)
		}
		for _, r := range runs {
			at, ok := dates[r.at.In(now.Location()).Format(time.DateOnly)]
			if !ok {
				continue
			}
			// Claude runs an identical command once, whichever of its matchers fit.
			var ran *NativeHook
			for _, row := range rows[place{r.event, r.command}] {
				project := row.Project
				if project == "" {
					project = s.ProjectRoot
				}
				if project != "" && r.cwd != project && !strings.HasPrefix(r.cwd, project+string(filepath.Separator)) {
					continue
				}
				if ran == nil || !matcherFits(ran.Matcher, r.value) && matcherFits(row.Matcher, r.value) {
					ran = &row
				}
			}
			if ran != nil {
				count(out.Hooks, ran.ID, at, r.ms)
				count(out.Groups, ran.Group, at, r.ms)
			}
		}
	}
	for run, ms := range times {
		slices.Sort(ms)
		run.P50, run.P95 = ms[len(ms)/2], ms[len(ms)*95/100]
	}
	return out, nil
}

// matcherFits reports whether Claude's matcher lets a value through: names between "|",
// or an expression that covers the whole value.
func matcherFits(matcher, value string) bool {
	if matcher == "" || matcher == "*" || value == "" {
		return true
	}
	re, err := regexp.Compile("^(?:" + matcher + ")$")
	return err == nil && re.MatchString(value)
}

// scan returns the runs recorded below dir since a time. A resumed session repeats
// earlier lines in a new file, so each run counts once.
func (c *RunCache) scan(dir string, since time.Time) ([]hookRun, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.files == nil {
		c.files = map[string]*sessionFile{}
	}
	var paths []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d == nil || d.IsDir() { // no sessions, or a folder that cannot be read
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && filepath.Ext(path) == ".jsonl" {
			if info, err := d.Info(); err == nil && !info.ModTime().Before(since) {
				paths = append(paths, path)
				if c.files[path] == nil || c.files[path].offset > info.Size() {
					c.files[path] = &sessionFile{}
				}
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.SkipDir) {
		return nil, err
	}
	for path := range c.files {
		if strings.HasPrefix(path, dir+string(filepath.Separator)) && !slices.Contains(paths, path) {
			delete(c.files, path)
		}
	}
	var wg gosync.WaitGroup
	slots := make(chan struct{}, max(1, runtime.NumCPU()/2))
	for _, path := range paths {
		file := c.files[path]
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			file.read(path, since)
		})
	}
	wg.Wait()
	type key struct {
		uuid  string
		index int
	}
	seen := map[key]bool{}
	var out []hookRun
	for _, path := range paths {
		for _, r := range c.files[path].runs {
			if k := (key{r.uuid, r.index}); !seen[k] && !r.at.Before(since) {
				seen[k] = true
				out = append(out, r)
			}
		}
	}
	return out, nil
}

var runMarks = [][]byte{[]byte(`"hook_`), []byte("stop_hook_summary")}

// read adds the runs in the lines written since the last read. A last line without its
// newline is still being written and waits for the next read.
func (f *sessionFile) read(path string, since time.Time) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	if _, err := file.Seek(f.offset, io.SeekStart); err != nil {
		return
	}
	reader := bufio.NewReaderSize(file, 1<<20)
	var long []byte
	for {
		part, err := reader.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			long = append(long, part...)
			continue
		}
		if err != nil {
			return
		}
		line := part
		if len(long) > 0 {
			long = append(long, part...)
			line = long
		}
		f.offset += int64(len(line))
		if bytes.Contains(line, runMarks[0]) || bytes.Contains(line, runMarks[1]) {
			for _, r := range parseRuns(line) {
				if !r.at.Before(since) {
					f.runs = append(f.runs, r)
				}
			}
		}
		long = long[:0]
	}
}

// parseRuns reads the runs one session line records. Claude writes a line per run, and
// for Stop one summary of them all beside those lines, so Stop is counted from it.
func parseRuns(line []byte) []hookRun {
	type timed struct {
		Command  string `json:"command"`
		Duration *int   `json:"durationMs"`
	}
	var d struct {
		UUID       string    `json:"uuid"`
		Timestamp  time.Time `json:"timestamp"`
		Cwd        string    `json:"cwd"`
		Subtype    string    `json:"subtype"`
		HookInfos  []timed   `json:"hookInfos"`
		Attachment struct {
			timed
			Type  string `json:"type"`
			Event string `json:"hookEvent"`
			Name  string `json:"hookName"`
		} `json:"attachment"`
	}
	if json.Unmarshal(line, &d) != nil || d.UUID == "" || d.Timestamp.IsZero() {
		return nil
	}
	run := func(event, value string, index int, t timed) []hookRun {
		if t.Command == "" || t.Duration == nil {
			return nil
		}
		return []hookRun{{uuid: d.UUID, event: event, value: strings.Clone(value), command: strings.Clone(t.Command), cwd: d.Cwd, index: index, ms: *t.Duration, at: d.Timestamp}}
	}
	if d.Subtype == "stop_hook_summary" {
		var out []hookRun
		for i, t := range d.HookInfos {
			out = append(out, run("Stop", "", i, t)...)
		}
		return out
	}
	if a := d.Attachment; strings.HasPrefix(a.Type, "hook_") && a.Event != "Stop" {
		_, value, _ := strings.Cut(a.Name, ":")
		return run(a.Event, value, 0, a.timed)
	}
	return nil
}
