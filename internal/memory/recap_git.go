package memory

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/gitenv"
)

type recapBaseline struct {
	commit, date string
	// notes holds the scoped Markdown at the baseline, by path below the root.
	notes map[string]recapState
	// tracked names the scoped notes in HEAD.
	tracked map[string]bool
	// oversize names baseline notes too large to read; they are not compared.
	oversize []string
}

// gitBaseline reads the notes as committed at the cutoff. It uses object
// plumbing only (rev-parse, rev-list, ls-tree, cat-file): nothing touches the
// index or work tree, fetches, or runs a hook, filter, diff driver or text
// conversion. A partial clone is not read at all, since a missing object would
// be downloaded. A non-empty reason means there is no usable baseline.
func gitBaseline(root string, cutoff time.Time) (recapBaseline, string) {
	dir, err := filepath.EvalSymlinks(root)
	if err != nil {
		return recapBaseline{}, "no_git"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	git := func(stdin io.Reader, args ...string) ([]byte, error) {
		cmd := gitenv.CommandContext(ctx, append([]string{"-C", dir, "--literal-pathspecs", "--no-optional-locks"}, args...)...)
		// Belt and braces for Git 2.44 and later; older versions ignore it.
		cmd.Env = append(cmd.Env, "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0")
		cmd.Stdin = stdin
		return cmd.Output()
	}
	out, err := git(nil, "rev-parse", "--show-prefix", "--is-shallow-repository")
	if err != nil {
		return recapBaseline{}, "no_git"
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) != 2 {
		return recapBaseline{}, "git_failed"
	}
	prefix, shallow := lines[0], lines[1] == "true"
	// Exit status 1 means no such setting; any match means objects may be missing.
	out, err = git(nil, "config", "--get-regexp", `^(extensions\.partialclone|remote\..*\.(promisor|partialclonefilter))$`)
	var exit *exec.ExitError
	if err == nil && len(bytes.TrimSpace(out)) > 0 {
		return recapBaseline{}, "partial_clone"
	}
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return recapBaseline{}, "git_failed"
	}
	if _, err := git(nil, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err != nil {
		return recapBaseline{}, "untracked_root"
	}
	head, _, err := scopedBlobs(git, "HEAD", prefix)
	if err != nil {
		return recapBaseline{}, "git_failed"
	}
	// Prints "commit <id>" and the committer date, or nothing.
	out, err = git(nil, "rev-list", "-1", "--format=%cI", "--before="+strconv.FormatInt(cutoff.Unix(), 10), "HEAD")
	if err != nil {
		return recapBaseline{}, "git_failed"
	}
	base := recapBaseline{notes: map[string]recapState{}, tracked: map[string]bool{}}
	if fields := strings.Fields(string(out)); len(fields) == 3 {
		base.commit, base.date = fields[1], fields[2]
	}
	for rel := range head {
		base.tracked[rel] = true
	}
	if base.commit == "" {
		if shallow {
			return recapBaseline{}, "shallow_history"
		}
		if len(head) == 0 {
			return recapBaseline{}, "untracked_root"
		}
		return base, ""
	}
	old, oversize, err := scopedBlobs(git, base.commit, prefix)
	if err != nil {
		return recapBaseline{}, "git_failed"
	}
	if len(old) == 0 && len(oversize) == 0 && len(head) == 0 {
		return recapBaseline{}, "untracked_root"
	}
	base.oversize = oversize
	if base.notes, err = readBlobs(git, old); err != nil {
		return recapBaseline{}, "git_failed"
	}
	return base, ""
}

// scopedBlobs lists the notes below prefix in a commit, by path below it, with
// their blob IDs. It applies the rules of walkNotes: regular Markdown files
// outside hidden folders. A blob larger than a note may be is named in
// oversize instead, so it is never read into memory.
func scopedBlobs(git func(io.Reader, ...string) ([]byte, error), commit, prefix string) (blobs map[string]string, oversize []string, err error) {
	args := []string{"ls-tree", "-r", "-z", "-l", "--full-tree", commit}
	if prefix != "" {
		args = append(args, "--", strings.TrimSuffix(prefix, "/"))
	}
	out, err := git(nil, args...)
	if err != nil {
		return nil, nil, err
	}
	blobs = map[string]string{}
	for _, entry := range strings.Split(string(out), "\x00") {
		meta, name, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 4 || fields[1] != "blob" || fields[0] == "120000" || !strings.HasPrefix(name, prefix) {
			continue
		}
		rel := name[len(prefix):]
		if !strings.EqualFold(path.Ext(rel), ".md") || strings.HasPrefix(rel, ".") || strings.Contains(rel, "/.") {
			continue
		}
		if size, err := strconv.Atoi(fields[3]); err != nil || size > MaxNoteBytes {
			oversize = append(oversize, rel)
			continue
		}
		blobs[rel] = fields[2]
	}
	sort.Strings(oversize)
	return blobs, oversize, nil
}

// Limit each cat-file output to at most 32 notes, each at most MaxNoteBytes.
func readBlobs(git func(io.Reader, ...string) ([]byte, error), blobs map[string]string) (map[string]recapState, error) {
	paths := make([]string, 0, len(blobs))
	for rel := range blobs {
		paths = append(paths, rel)
	}
	notes := make(map[string]recapState, len(paths))
	for batch := range slices.Chunk(paths, 32) {
		var ids strings.Builder
		for _, rel := range batch {
			ids.WriteString(blobs[rel] + "\n")
		}
		out, err := git(strings.NewReader(ids.String()), "cat-file", "--batch")
		if err != nil {
			return nil, err
		}
		reader := bufio.NewReader(bytes.NewReader(out))
		for _, rel := range batch {
			header, err := reader.ReadString('\n')
			if err != nil {
				return nil, err
			}
			fields := strings.Fields(header)
			if len(fields) != 3 {
				return nil, errors.New("unexpected cat-file output")
			}
			size, err := strconv.Atoi(fields[2])
			if err != nil {
				return nil, err
			}
			data := make([]byte, size+1)
			if _, err := io.ReadFull(reader, data); err != nil {
				return nil, err
			}
			notes[rel] = recapSnapshot(rel, string(data[:size]))
		}
	}
	return notes, nil
}
