// Package gitexclude keeps what sync delivers into a project checkout out of
// its git status, by listing those paths in the checkout's info/exclude (#1193).
// Each project root has its own marked block there, rewritten whole, so a
// project removed, a setting turned off, or a target dropped leaves no line
// behind. Two projects in one repository, or in its linked worktrees, share
// the file and keep separate blocks.
package gitexclude

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/gitenv"
	ssync "skillshare/internal/sync"
)

const (
	beginMarker = "# BEGIN SKILLSHARE PROJECT "
	endMarker   = "# END SKILLSHARE PROJECT "
)

// ErrNotCheckout means the folder is not inside a Git work tree.
var ErrNotCheckout = errors.New("not inside a git work tree")

// Result is what Reconcile did for one project.
type Result struct {
	Root string // as declared in config
	File string // the info/exclude file
	// Paths are the excluded paths, relative to the project folder.
	Paths []string
	// Tracked are delivered paths the repository tracks, left out.
	Tracked []string
	Changed bool
	Err     error
}

// Warning describes a failed Reconcile for the project, or is "" on success.
func (r Result) Warning() string {
	if r.Err == nil {
		return ""
	}
	return fmt.Sprintf("git exclude for %s not updated: %v", r.Root, r.Err)
}

// Warnings runs Reconcile and returns a warning for each project it could not
// update. A failure is only a warning: the files are delivered either way.
func Warnings(cfg *config.Config, roots []string) []string {
	var out []string
	for _, r := range Reconcile(cfg, roots) {
		if w := r.Warning(); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// Reconcile rewrites the block of each project in roots, or of every project
// when roots is empty. A project with git_exclude off gets no block, and a
// block left by a project no longer declared is removed from a file it visits.
// A folder that is missing or not in a Git work tree is skipped.
func Reconcile(cfg *config.Config, roots []string) []Result {
	if len(roots) == 0 {
		for root := range cfg.Projects {
			roots = append(roots, root)
		}
	}
	slices.Sort(roots)
	declared := map[string]bool{}
	for root := range cfg.Projects {
		declared[blockKey(config.ExpandPath(root))] = true
	}
	var results []Result
	for _, root := range roots {
		r, ok := reconcile(cfg, root, declared)
		if ok {
			results = append(results, r)
		}
	}
	return results
}

func reconcile(cfg *config.Config, root string, declared map[string]bool) (Result, bool) {
	r := Result{Root: root}
	abs := config.ExpandPath(root)
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return r, false
	}
	file, prefix, err := Locate(abs)
	if errors.Is(err, ErrNotCheckout) {
		return r, false
	}
	r.File = file
	if err != nil {
		r.Err = err
		return r, true
	}
	var lines []string
	if cfg.ProjectGitExclude(root) {
		r.Paths, r.Tracked, r.Err = Delivered(cfg, abs)
		if r.Err != nil {
			return r, true
		}
		for _, rel := range r.Paths {
			lines = append(lines, Pattern(prefix, rel))
		}
	}
	r.Changed, r.Err = writeBlock(file, blockKey(abs), lines, func(key string) bool { return declared[key] })
	return r, true
}

// Delivered lists what sync placed in the project folder abs, relative to it
// with forward slashes, split into paths to exclude and paths the repository
// tracks. A path with a newline cannot be written as a pattern and is dropped.
func Delivered(cfg *config.Config, abs string) (paths, tracked []string, err error) {
	var rels []string
	for _, p := range ssync.ProjectDeliveries(cfg, abs) {
		rel, err := filepath.Rel(abs, p)
		if err != nil || rel == "." || strings.ContainsAny(rel, "\r\n") {
			continue
		}
		rels = append(rels, filepath.ToSlash(rel))
	}
	known, err := Tracked(abs, rels)
	if err != nil {
		return nil, nil, err
	}
	for _, rel := range rels {
		if known[rel] {
			tracked = append(tracked, rel)
		} else {
			paths = append(paths, rel)
		}
	}
	return paths, tracked, nil
}

// Clear removes the block of the project folder abs, as when it is removed.
// A folder that is gone is looked up from its nearest existing parent.
func Clear(abs string) error {
	dir := abs
	for !lexists(dir) && filepath.Dir(dir) != dir {
		dir = filepath.Dir(dir)
	}
	file, _, err := Locate(dir)
	if errors.Is(err, ErrNotCheckout) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = writeBlock(file, blockKey(abs), nil, func(string) bool { return true })
	return err
}

// Locate returns the info/exclude file of the checkout holding dir, and dir's
// path inside that checkout with a trailing slash ("" at its top). A linked
// worktree shares the file of its main checkout.
func Locate(dir string) (file, prefix string, err error) {
	cmd := gitenv.Command("rev-parse", "--is-inside-work-tree", "--show-prefix", "--git-path", "info/exclude")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		// Outside a repository, or no git to ask: there is nothing to keep clean.
		return "", "", ErrNotCheckout
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) != 3 || lines[0] != "true" {
		return "", "", ErrNotCheckout
	}
	prefix, file = lines[1], lines[2]
	if !filepath.IsAbs(file) {
		file = filepath.Join(dir, file)
	}
	return filepath.Clean(file), prefix, nil
}

// Tracked reports which of rels, paths relative to dir with forward slashes,
// the repository tracks: the path itself, or a file below it.
func Tracked(dir string, rels []string) (map[string]bool, error) {
	found := map[string]bool{}
	want := map[string]bool{}
	for _, rel := range rels {
		want[rel] = true
	}
	// Batches keep hundreds of paths under the Windows command line limit.
	for rest := rels; len(rest) > 0; {
		args, size := []string{"ls-files", "-z", "--"}, 0
		for len(rest) > 0 && (size == 0 || size+len(rest[0]) < 16<<10) {
			args = append(args, ":(literal)"+rest[0])
			size += len(rest[0]) + 12
			rest = rest[1:]
		}
		cmd := gitenv.Command(args...)
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("git ls-files in %s: %w", dir, err)
		}
		// A tracked file marks its own path and every folder above it.
		for _, f := range strings.Split(string(out), "\x00") {
			for p := f; p != "" && p != "."; p = path.Dir(p) {
				if want[p] {
					found[p] = true
				}
			}
		}
	}
	return found, nil
}

// Pattern is the info/exclude line that matches exactly the path prefix+rel
// from the top of the checkout. It has no trailing slash, which would not
// match a link, and escapes the characters Git reads as a pattern.
func Pattern(prefix, rel string) string {
	var b strings.Builder
	b.WriteByte('/')
	path := prefix + rel
	trimmed := strings.TrimRight(path, " ")
	for _, r := range trimmed {
		if strings.ContainsRune(`\*?[`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	for range len(path) - len(trimmed) {
		b.WriteString(`\ `)
	}
	return b.String()
}

func lexists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// blockKey names a project's block: its folder with forward slashes.
func blockKey(abs string) string {
	return filepath.ToSlash(filepath.Clean(abs))
}

// writeBlock replaces the block named key with lines, dropping it when lines is
// empty, and drops any other skillshare block keep rejects. It reports whether
// the file changed. A file whose skillshare blocks would stay as they are is
// not written, so the user's own lines keep their exact bytes.
func writeBlock(file, key string, lines []string, keep func(string) bool) (bool, error) {
	if real, err := filepath.EvalSymlinks(file); err == nil {
		file = real // a linked file stays a link
	}
	old, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	var out, existing []string
	dropped := false
	src := strings.Split(strings.ReplaceAll(string(old), "\r\n", "\n"), "\n")
	if len(old) == 0 {
		src = nil
	}
	for i := 0; i < len(src); i++ {
		name, ok := strings.CutPrefix(src[i], beginMarker)
		end := -1
		if ok {
			end = slices.Index(src[i+1:], endMarker+name)
		}
		if end < 0 {
			out = append(out, src[i])
			continue
		}
		switch {
		case name == key:
			existing = slices.Clone(src[i+1 : i+1+end])
		case keep(name):
			out = append(out, src[i:i+end+2]...)
			i += end + 1
			continue
		default:
			dropped = true
		}
		if len(out) > 0 && out[len(out)-1] == "" {
			out = out[:len(out)-1] // the blank line that separated the block
		}
		i += end + 1
	}
	if !dropped && slices.Equal(existing, lines) {
		return false, nil
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	if len(lines) > 0 {
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, beginMarker+key)
		out = append(out, lines...)
		out = append(out, endMarker+key)
	}
	next := strings.Join(out, "\n")
	if next != "" {
		next += "\n"
	}
	if next == string(old) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".exclude-skillshare-*")
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(next); err != nil {
		tmp.Close()
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return false, err
	}
	if err := os.Rename(tmp.Name(), file); err != nil {
		return false, err
	}
	return true, nil
}
