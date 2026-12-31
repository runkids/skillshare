package usage

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/klauspost/compress/zstd"

	"skillshare/internal/config"
)

// cacheVersion changes whenever a parser reads logs differently.
const cacheVersion = 3

// parser reads one agent's session logs.
type parser struct {
	// globs are the session logs, relative to the config directory.
	globs []string
	// parse returns the skill loads in one log. home expands "~".
	parse func(lines *lineReader, home string) []Event
}

var parsers = map[string]parser{
	"claude": {
		globs: []string{"projects/*/*.jsonl", "projects/*/*/subagents/*.jsonl"},
		parse: parseClaude,
	},
	"codex": {
		globs: []string{"sessions/*/*/*/rollout-*.jsonl", "sessions/*/*/*/rollout-*.jsonl.zst"},
		parse: parseCodex,
	},
	"pi": {
		globs: []string{"sessions/*/*.jsonl"},
		parse: parsePi,
	},
	// Subagents keep their own logs in a folder named after the session's.
	"omp": {
		globs: []string{"sessions/*/*.jsonl", "sessions/*/*/*.jsonl"},
		parse: parseOmp,
	},
}

// piSessionDir is the folder Pi saves sessions in when it is moved, or "":
// PI_CODING_AGENT_SESSION_DIR, else an absolute or ~ sessionDir in Pi's global settings.
// --session-dir, a relative sessionDir and a project's own sessionDir name folders this
// cannot know.
func piSessionDir(configDir string) string {
	dir := os.Getenv("PI_CODING_AGENT_SESSION_DIR")
	if dir == "" {
		var settings struct {
			SessionDir string `json:"sessionDir"`
		}
		data, _ := os.ReadFile(filepath.Join(configDir, "settings.json"))
		_ = json.Unmarshal(data, &settings)
		dir = settings.SessionDir
	}
	if dir = config.ExpandPath(dir); !filepath.IsAbs(dir) {
		return ""
	}
	return filepath.Clean(dir)
}

// maxCacheAge is how old a scan may be and still answer for a command that reads
// only the cache: an older one would call skills used since then "not used".
const maxCacheAge = 7 * 24 * time.Hour

type cacheFile struct {
	Version int                  `json:"version"`
	Scanned time.Time            `json:"scanned"`
	Logs    map[string]cachedLog `json:"logs"`
}

type cachedLog struct {
	Size int64 `json:"size"`
	Mod  int64 `json:"mod"`
	// Read is false for a file that is not a session log as this package knows
	// them; it then says nothing about whether the agent was used.
	Read   bool    `json:"read"`
	Events []Event `json:"events,omitempty"`
}

// Scan reads the source's session logs changed since the given time and returns
// the skill loads inside that window. Logs unchanged since the last scan come from
// the cache in cacheDir. With cacheOnly no log is read at all, and a scan older than
// maxCacheAge is no data.
func Scan(src Source, since time.Time, cacheDir string, cacheOnly bool) Report {
	return scanAt(src, since, cacheDir, cacheOnly, time.Now())
}

func scanAt(src Source, since time.Time, cacheDir string, cacheOnly bool, now time.Time) Report {
	p, ok := parsers[src.Agent]
	if !ok {
		return Report{}
	}
	key := src.ConfigDir
	if src.SessionDir {
		// Its own cache, apart from a config directory at the same path.
		key += "\x00sessions"
	}
	sum := sha256.Sum256([]byte(key))
	cachePath := filepath.Join(cacheDir, src.Agent+"-"+hex.EncodeToString(sum[:6])+".json")
	old, scanned := readCache(cachePath)

	fresh := map[string]cachedLog{}
	if cacheOnly {
		if now.Sub(scanned) > maxCacheAge {
			return Report{}
		}
		for path, log := range old {
			if !time.Unix(0, log.Mod).Before(since) {
				fresh[path] = log
			}
		}
	} else {
		home, _ := os.UserHomeDir()
		var changed []changedLog
		globs := p.globs
		if src.SessionDir {
			// A moved Pi session folder holds the logs directly, not by working directory.
			globs = []string{"*.jsonl"}
		}
		for _, pattern := range globs {
			paths, _ := filepath.Glob(filepath.Join(src.ConfigDir, filepath.FromSlash(pattern)))
			for _, path := range paths {
				info, err := os.Stat(path)
				// A log's entries are never newer than the log, so one last changed
				// before the window holds nothing inside it.
				if err != nil || info.IsDir() || info.ModTime().Before(since) {
					continue
				}
				mod := info.ModTime().UnixNano()
				if log, hit := old[path]; hit && log.Size == info.Size() && log.Mod == mod {
					fresh[path] = log
					continue
				}
				changed = append(changed, changedLog{path, cachedLog{Size: info.Size(), Mod: mod}})
			}
		}
		parseLogs(changed, p, home)
		for _, c := range changed {
			fresh[c.path] = c.log
		}
		// Written even when nothing changed, to record that the logs were read now.
		if len(changed) > 0 || len(fresh) != len(old) || now.Sub(scanned) > time.Hour {
			writeCache(cachePath, cacheFile{Version: cacheVersion, Scanned: now, Logs: fresh})
		}
	}

	var report Report
	seen := map[string]bool{}
	for _, log := range fresh {
		if log.Read {
			report.Sessions++
		}
		for _, e := range log.Events {
			if e.At.Before(since) {
				continue
			}
			if e.ID != "" {
				if seen[e.ID] {
					continue
				}
				seen[e.ID] = true
			}
			report.Events = append(report.Events, e)
		}
	}
	return report
}

// scanWorkers bounds how many logs are read at once. Each reader holds a whole line, and
// lines can be tens of megabytes, so more of them cost memory rather than save time.
const scanWorkers = 6

// changedLog is a log to read again.
type changedLog struct {
	path string
	log  cachedLog
}

// parseLogs reads the logs, several at a time, and fills in what each one holds.
func parseLogs(logs []changedLog, p parser, home string) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(scanWorkers, runtime.GOMAXPROCS(0), len(logs)) {
		wg.Go(func() {
			for i := next.Add(1) - 1; i < int64(len(logs)); i = next.Add(1) - 1 {
				logs[i].log.Events, logs[i].log.Read = parseLog(logs[i].path, p, home)
			}
		})
	}
	wg.Wait()
}

// parseLog returns the loads in one log, and whether the file is a session log at
// all: every agent writes one JSON object per line.
func parseLog(path string, p parser, home string) ([]Event, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(path, ".zst") {
		dec, err := zstd.NewReader(f)
		if err != nil {
			return nil, false
		}
		defer dec.Close()
		r = dec
	}
	lines := bufio.NewReaderSize(r, 256<<10)
	if first, err := lines.Peek(1); err != nil || first[0] != '{' {
		return nil, false
	}
	return p.parse(&lineReader{r: lines}, home), true
}

// cacheMu keeps a cache-only read from holding a cache file open while a scan replaces
// it, which Windows refuses.
var cacheMu sync.RWMutex

func readCache(path string) (map[string]cachedLog, time.Time) {
	cacheMu.RLock()
	data, err := os.ReadFile(path)
	cacheMu.RUnlock()
	if err != nil {
		return nil, time.Time{}
	}
	var c cacheFile
	if json.Unmarshal(data, &c) != nil || c.Version != cacheVersion {
		return nil, time.Time{}
	}
	return c.Logs, c.Scanned
}

// writeCache is best effort: a cache that cannot be written only costs the next scan time.
func writeCache(path string, c cacheFile) {
	data, err := json.Marshal(c)
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil {
		return
	}
	// Named per process: the dashboard and a CLI run may scan at the same time.
	tmp := path + "." + strconv.Itoa(os.Getpid()) + ".tmp"
	if os.WriteFile(tmp, data, 0o600) != nil {
		return
	}
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if os.Rename(tmp, path) != nil {
		os.Remove(tmp)
	}
}

// lineReader yields whole lines however long they are; session logs hold lines of
// several megabytes.
type lineReader struct {
	r   *bufio.Reader
	buf []byte
	// skip, when set, drops a line from how it starts, before the rest is held in memory.
	skip func(start []byte) bool
}

// next returns the next line that is not skipped, without its newline, valid until the following call.
func (l *lineReader) next() ([]byte, bool) {
	l.buf = l.buf[:0]
	for {
		chunk, err := l.r.ReadSlice('\n')
		if len(l.buf) == 0 && l.skip != nil && l.skip(chunk) {
			for errors.Is(err, bufio.ErrBufferFull) {
				_, err = l.r.ReadSlice('\n')
			}
			if err != nil {
				return nil, false
			}
			continue
		}
		l.buf = append(l.buf, chunk...)
		if err == nil {
			return l.buf[:len(l.buf)-1], true
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			// End of input, or a truncated or corrupt log: keep what was read.
			return l.buf, len(l.buf) > 0
		}
	}
}
