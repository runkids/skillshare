package git

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"skillshare/internal/gitenv"
	"skillshare/internal/install"
	"skillshare/internal/sourcefs"
)

// PullResolution applies whole-file choices only to the revisions the user reviewed.
type PullResolution struct {
	LocalHash  string            `json:"localHash"`
	RemoteHash string            `json:"remoteHash"`
	Choices    map[string]string `json:"choices"`
}

type ConflictVersion struct {
	Deleted bool   `json:"deleted"`
	Content string `json:"content"`
	// Binary and large files can still be chosen, but have no text preview.
	NoPreview bool `json:"noPreview"`
}

type ConflictFile struct {
	Path   string          `json:"path"`
	Local  ConflictVersion `json:"local"`
	Remote ConflictVersion `json:"remote"`
}

// PullConflictError holds previews captured before the failed merge is aborted.
type PullConflictError struct {
	LocalHash  string         `json:"localHash"`
	RemoteHash string         `json:"remoteHash"`
	Files      []ConflictFile `json:"files"`
	RepoPath   string         `json:"-"`
	// A manual merge also needs to resolve the generated files.
	automatic []string
}

// Paths lists the conflicting files.
func (e *PullConflictError) Paths() []string {
	paths := make([]string, 0, len(e.Files))
	for _, file := range e.Files {
		paths = append(paths, file.Path)
	}
	return paths
}

func (e *PullConflictError) Error() string {
	return fmt.Sprintf("pull stopped: this machine and the remote both changed %s; the merge was undone, resolve it with git in %s", strings.Join(append(e.Paths(), e.automatic...), ", "), e.RepoPath)
}

// PullWithResolution retries a pull with the user's reviewed choices, preserving both histories.
func PullWithResolution(repoPath string, resolution *PullResolution, opts install.ParseOptions) (*UpdateInfo, error) {
	return pullWithResolution(repoPath, AuthEnvForRepo(repoPath, opts), nil, resolution)
}

func conflictVersion(dir, path string, stage int) ConflictVersion {
	ref := fmt.Sprintf(":%d:%s", stage, path)
	size := gitenv.Command("cat-file", "-s", ref)
	size.Dir = dir
	out, err := size.Output()
	if err != nil {
		return ConflictVersion{Deleted: true}
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || n > 16*1024 {
		return ConflictVersion{NoPreview: true}
	}
	show := gitenv.Command("show", ref)
	show.Dir = dir
	out, err = show.Output()
	if err != nil || bytes.IndexByte(out, 0) >= 0 || !utf8.Valid(out) {
		return ConflictVersion{NoPreview: true}
	}
	return ConflictVersion{Content: string(out)}
}

func resolvePullConflicts(dir string, paths []string, resolution *PullResolution) error {
	generated := make(map[string][]byte)
	conflict := &PullConflictError{RepoPath: dir}
	conflict.LocalHash, _ = GetCurrentFullHash(dir)
	remote := gitenv.Command("rev-parse", "MERGE_HEAD")
	remote.Dir = dir
	out, _ := remote.Output()
	conflict.RemoteHash = strings.TrimSpace(string(out))
	for _, path := range paths {
		if data, ok := mergeGeneratedFile(dir, path); ok {
			generated[path] = data
			conflict.automatic = append(conflict.automatic, path)
			continue
		}
		conflict.Files = append(conflict.Files, ConflictFile{
			Path: path, Local: conflictVersion(dir, path, 2), Remote: conflictVersion(dir, path, 3),
		})
	}
	if len(conflict.Files) > 0 {
		if resolution == nil || resolution.LocalHash != conflict.LocalHash || resolution.RemoteHash != conflict.RemoteHash || len(resolution.Choices) != len(conflict.Files) {
			return conflict
		}
		// Validate every choice before touching the index or working tree.
		for _, file := range conflict.Files {
			if side := resolution.Choices[file.Path]; side != "local" && side != "remote" {
				return conflict
			}
		}
		for _, file := range conflict.Files {
			version, side := file.Local, "--ours"
			if resolution.Choices[file.Path] == "remote" {
				version, side = file.Remote, "--theirs"
			}
			args := []string{"checkout", side, "--", file.Path}
			if version.Deleted {
				args = []string{"rm", "--", file.Path}
			}
			cmd := gitenv.Command(args...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("resolve %s: %w: %s", file.Path, err, out)
			}
			if !version.Deleted {
				add := gitenv.Command("add", "--", file.Path)
				add.Dir = dir
				if err := add.Run(); err != nil {
					return err
				}
			}
		}
	}
	if len(generated) > 0 {
		root, err := sourcefs.Open(dir)
		if err != nil {
			return err
		}
		defer root.Close()
		for _, path := range conflict.automatic {
			if err := root.WriteFile(path, generated[path], 0644); err != nil {
				return err
			}
			add := gitenv.Command("add", "--", ":(literal)"+path)
			add.Dir = dir
			if err := add.Run(); err != nil {
				return err
			}
		}
	}
	commit := gitenv.Command("commit", "--no-edit")
	commit.Dir = dir
	return commit.Run()
}

// Read the index, not the conflicted worktree. Only ordinary files on
// both sides qualify. An add/add conflict has no stage 1.
func mergeGeneratedFile(dir, path string) ([]byte, bool) {
	name := filepath.Base(path)
	if name != ".gitignore" && name != install.MetadataFileName {
		return nil, false
	}
	cmd := gitenv.Command("ls-files", "--unmerged", "-z", "--", ":(literal)"+path)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	var stages [4][]byte
	for record := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		header, _, _ := strings.Cut(record, "\t")
		fields := strings.Fields(header)
		if len(fields) != 3 || fields[0] != "100644" {
			return nil, false
		}
		n, err := strconv.Atoi(fields[2])
		if err != nil || n < 1 || n > 3 {
			return nil, false
		}
		show := gitenv.Command("cat-file", "blob", fields[1])
		show.Dir = dir
		stages[n], err = show.Output()
		if err != nil {
			return nil, false
		}
	}
	if name == install.MetadataFileName {
		data, err := install.MergeMetadata(stages[1], stages[2], stages[3])
		return data, err == nil
	}
	return install.MergeManagedGitignore(stages[1], stages[2], stages[3])
}
