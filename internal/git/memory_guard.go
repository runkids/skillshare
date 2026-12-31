package git

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/gitenv"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
)

// MemorySecretError names only safe paths. Never include blob contents or a
// raw Git error here: the error is also recorded in the operations log.
type MemorySecretError struct{ Paths []string }

func (e *MemorySecretError) Error() string {
	return "possible credential in memory or instructions: " + strings.Join(e.Paths, ", ") + ". Remove it from files and unpublished commits and revoke it before sharing."
}

var errInspectMemory = errors.New("could not check memory and instruction files for credentials")

// Bound the bytes read for one blob, including files too large for the note editor.
const inspectLimit = 8 << 20

type memoryGuard struct {
	folders []string
	files   map[string]bool
	unsafe  map[string]bool
}

func newMemoryGuard(dir string, cfg *config.Config) *memoryGuard {
	if cfg.GitRoot != "root" && cfg.GitRoot != "extras" {
		return nil
	}
	g := &memoryGuard{unsafe: map[string]bool{}, files: map[string]bool{}}
	extras := cfg.EffectiveExtrasSource()
	canonical := sourcewalk.Canonical(dir)
	add := func(base, name string, folder bool) {
		if rel, err := filepath.Rel(base, name); err == nil && filepath.IsLocal(rel) {
			key := strings.ToLower(filepath.ToSlash(rel))
			if folder {
				if !slices.Contains(g.folders, key) {
					g.folders = append(g.folders, key)
				}
			} else {
				g.files[key] = true
			}
		}
	}
	register := func(name string, folder bool) {
		add(dir, name, folder)
		add(canonical, sourcewalk.Canonical(name), folder)
	}
	for _, name := range []string{config.MemoryExtraName, config.AgentsExtraName} {
		register(filepath.Join(extras, name), true)
	}
	for name, tc := range cfg.Targets {
		if it, ok := config.TargetInstructions(name, tc, false); ok && it.Path != "" {
			register(it.Path, false)
		}
	}
	for _, extra := range cfg.Extras {
		src := config.ResolveExtrasSourceDir(extra, extras, cfg.EffectiveSkillsSource())
		if strings.EqualFold(extra.Name, config.MemoryExtraName) || strings.EqualFold(extra.Name, config.AgentsExtraName) {
			register(src, true)
		}
		if extra.File != "" {
			for _, target := range extra.Targets {
				as := target.As
				if as == "" {
					as = extra.File
				}
				rel, _ := filepath.Rel(dir, filepath.Join(target.Path, as))
				if instructionName(strings.ToLower(as)) || g.files[strings.ToLower(filepath.ToSlash(rel))] {
					register(filepath.Join(src, extra.File), false)
					break
				}
			}
		}
	}
	return g
}

func instructionName(name string) bool {
	switch name {
	case "agents.md", ".agents.md", "claude.md", ".claude.md", ".goosehints", "gemini.md", "copilot-instructions.md", "codebuddy.md", "iflow.md", "qwen.md", "readme.pochi.md", "verdent.md", "global_rules.md":
		return true
	}
	return false
}

func (g *memoryGuard) protected(name string) bool {
	lower := strings.ToLower(name)
	if g.files[lower] || instructionName(path.Base(lower)) {
		return true
	}
	if !strings.HasSuffix(lower, ".md") {
		return false
	}
	for _, folder := range g.folders {
		if folder == "." || strings.HasPrefix(lower, folder+"/") {
			return true
		}
	}
	return false
}

func (g *memoryGuard) result() error {
	if len(g.unsafe) == 0 {
		return nil
	}
	e := &MemorySecretError{}
	for name := range g.unsafe {
		if audit.AddsSecret("", name) {
			name = "[hidden]"
		}
		e.Paths = append(e.Paths, name)
	}
	slices.Sort(e.Paths)
	return e
}

// CheckMemoryChanges checks what add -A will read, even on a dry run.
func CheckMemoryChanges(dir string, cfg *config.Config) error {
	g := newMemoryGuard(dir, cfg)
	if g == nil {
		return nil
	}
	changes, err := LocalChanges(dir)
	if err != nil {
		return errInspectMemory
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return errInspectMemory
	}
	defer root.Close()
	for _, change := range changes {
		name := change.Path
		if !g.protected(name) {
			continue
		}
		file := filepath.FromSlash(name)
		info, err := root.Lstat(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return errInspectMemory
		}
		var content string
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			content, err = root.Readlink(file)
		case info.Mode().IsRegular():
			var f *os.File
			f, err = root.Open(file)
			if err == nil {
				var data []byte
				data, err = io.ReadAll(io.LimitReader(f, inspectLimit+1))
				f.Close()
				content = string(data)
			}
		case info.IsDir():
			continue
		default:
			return errInspectMemory
		}
		if err != nil || len(content) > inspectLimit {
			return errInspectMemory
		}
		if audit.AddsSecret("", name) || audit.AddsSecret("", content) {
			g.unsafe[name] = true
		}
	}
	return g.result()
}

// CheckMemoryIndex checks the exact staged objects after Git filters and before commit.
func CheckMemoryIndex(dir string, cfg *config.Config) error {
	g := newMemoryGuard(dir, cfg)
	if g == nil {
		return nil
	}
	cmd := gitenv.Command("--no-replace-objects", "diff", "--cached", "--no-ext-diff", "--no-renames", "--diff-filter=AMT", "--no-abbrev", "--raw", "-z")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return errInspectMemory
	}
	return g.objects(dir, out)
}

// CheckPushHistory checks root config and memory against the same remote refs.
// It includes intermediate versions even if HEAD is clean.
func CheckPushHistory(dir string, cfg *config.Config, opts install.ParseOptions) error {
	g := newMemoryGuard(dir, cfg)
	if g == nil {
		return nil
	}
	h := pushHistory{dir: dir, opts: opts}
	if cfg.GitRoot == "root" {
		if err := h.checkConfig(); err != nil {
			return err
		}
	}
	out, err := h.log([]string{"--no-replace-objects", "log", "--format=", "--full-history", "--root", "-c", "--diff-filter=AMT", "--no-renames", "--no-show-signature", "--no-abbrev", "--raw", "-z"})
	if err != nil {
		return errInspectMemory
	}
	return g.objects(dir, out)
}

// A NUL-delimited raw diff has one metadata record and one path per change.
// The last object before the status is the result, also for combined merges.
func (g *memoryGuard) objects(dir string, raw []byte) error {
	blobs := map[string][]string{}
	for len(raw) > 0 {
		meta, rest, ok := bytes.Cut(raw, []byte{0})
		if !ok {
			return errInspectMemory
		}
		fields := strings.Fields(string(meta))
		if len(fields) == 0 {
			raw = rest
			continue
		}
		p, tail, ok := bytes.Cut(rest, []byte{0})
		if !ok || len(fields) < 5 || !strings.HasPrefix(fields[0], ":") {
			return errInspectMemory
		}
		raw = tail
		name := string(p)
		if !g.protected(name) {
			continue
		}
		if audit.AddsSecret("", name) {
			g.unsafe[name] = true
		}
		id := fields[len(fields)-2]
		blobs[id] = append(blobs[id], name)
	}
	if len(blobs) == 0 {
		return g.result()
	}
	// One cat-file process for all distinct versions, consuming one blob at a time.
	var ids strings.Builder
	for id := range blobs {
		ids.WriteString(id + "\n")
	}
	cmd := gitenv.Command("--no-replace-objects", "cat-file", "--batch")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(ids.String())
	pipe, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return errInspectMemory
	}
	r := bufio.NewReader(pipe)
	for len(blobs) > 0 {
		header, err := r.ReadString('\n')
		fields := strings.Fields(header)
		if err != nil || len(fields) != 3 || fields[1] != "blob" || blobs[fields[0]] == nil {
			break
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil || size < 0 || size > inspectLimit {
			break
		}
		data := make([]byte, size+1)
		if _, err = io.ReadFull(r, data); err != nil || data[size] != '\n' {
			break
		}
		if audit.AddsSecret("", string(data[:size])) {
			for _, name := range blobs[fields[0]] {
				g.unsafe[name] = true
			}
		}
		delete(blobs, fields[0])
	}
	pipe.Close()
	if err := cmd.Wait(); err != nil || len(blobs) > 0 {
		return errInspectMemory
	}
	return g.result()
}
