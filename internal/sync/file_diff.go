package sync

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"skillshare/internal/install"
	"skillshare/internal/textdiff"
	"skillshare/internal/utils"
)

// FileDiff is a single file-level difference between a skill's source and
// its copy in a target.
type FileDiff struct {
	RelPath   string
	Action    string // "add", "modify", "delete"
	SrcSize   int64
	DstSize   int64
	SrcMtime  time.Time
	DstMtime  time.Time
	rewritten *string
	srcFile   string
	dstFile   string
}

// DiffFiles walks both directories and compares files after the copy's name rewrite.
// src-only = add, dst-only = delete, both but different content = modify.
// Results are sorted by RelPath. If dstDir doesn't exist, all src files are "add".
// For a copy-mode target, copyIgnore holds the copy's ignore patterns, and the
// source side lists only the files sync copies.
func DiffFiles(srcDir, dstDir, copyName string, copyIgnore []string) ([]FileDiff, error) {
	var srcFiles map[string]os.FileInfo
	if copyIgnore != nil && srcDir != "" {
		srcFiles = copiedFiles(srcDir, copyIgnore)
	} else {
		srcFiles = walkFiles(srcDir)
	}
	dstFiles := walkFiles(dstDir)

	entries := make([]FileDiff, 0)

	// Files in source
	for rel, srcInfo := range srcFiles {
		dstInfo, inDst := dstFiles[rel]
		f := FileDiff{RelPath: rel, Action: "add", SrcSize: srcInfo.Size(), SrcMtime: srcInfo.ModTime()}
		src := filepath.Join(srcDir, filepath.FromSlash(rel))
		dst := filepath.Join(dstDir, filepath.FromSlash(rel))
		if copyName != "" && rel == "SKILL.md" {
			data, err := os.ReadFile(src)
			if err != nil {
				return nil, err
			}
			want, err := utils.WithFrontmatterValue(string(data), "name", copyName)
			if err != nil {
				return nil, err
			}
			f.rewritten = &want
			f.SrcSize = int64(len(want))
			if inDst && f.SrcSize == dstInfo.Size() {
				if old, err := os.ReadFile(dst); err == nil && string(old) == want {
					continue
				}
			}
		} else if inDst && f.SrcSize == dstInfo.Size() && contentEqual(src, dst) {
			continue
		}
		if inDst {
			f.Action = "modify"
			f.DstSize = dstInfo.Size()
			f.DstMtime = dstInfo.ModTime()
		}
		entries = append(entries, f)
	}

	// Files only in destination
	for rel, dstInfo := range dstFiles {
		if _, inSrc := srcFiles[rel]; !inSrc {
			entries = append(entries, FileDiff{
				RelPath:  rel,
				Action:   "delete",
				DstSize:  dstInfo.Size(),
				DstMtime: dstInfo.ModTime(),
			})
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].RelPath < entries[j].RelPath
	})

	return entries, nil
}

// DiffFile compares a single source file against a single target file.
// Either path may be empty (add or delete). displayName is used as RelPath.
func DiffFile(srcFile, dstFile, displayName string) ([]FileDiff, error) {
	var srcInfo, dstInfo os.FileInfo
	var srcErr, dstErr error
	if srcFile != "" {
		srcInfo, srcErr = os.Stat(srcFile)
	}
	if dstFile != "" {
		dstInfo, dstErr = os.Lstat(dstFile)
	}
	for _, err := range []error{srcErr, dstErr} {
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	// A target link can point outside the managed tree. Never read through it.
	if (srcInfo != nil && !srcInfo.Mode().IsRegular()) || (dstInfo != nil && !dstInfo.Mode().IsRegular()) {
		return nil, nil
	}
	hasSrc, hasDst := srcInfo != nil, dstInfo != nil

	switch {
	case hasSrc && hasDst:
		if srcInfo.Size() == dstInfo.Size() && contentEqual(srcFile, dstFile) {
			return nil, nil
		}
		return []FileDiff{{
			RelPath:  displayName,
			Action:   "modify",
			SrcSize:  srcInfo.Size(),
			DstSize:  dstInfo.Size(),
			SrcMtime: srcInfo.ModTime(),
			DstMtime: dstInfo.ModTime(),
			srcFile:  srcFile,
			dstFile:  dstFile,
		}}, nil
	case hasSrc:
		return []FileDiff{{
			RelPath:  displayName,
			Action:   "add",
			SrcSize:  srcInfo.Size(),
			SrcMtime: srcInfo.ModTime(),
			srcFile:  srcFile,
		}}, nil
	case hasDst:
		return []FileDiff{{
			RelPath:  displayName,
			Action:   "delete",
			DstSize:  dstInfo.Size(),
			DstMtime: dstInfo.ModTime(),
			dstFile:  dstFile,
		}}, nil
	default:
		return nil, nil
	}
}

// Patch renders the same source content used for comparison and sizing.
func (f FileDiff) Patch(srcDir, dstDir string) string {
	var oldPath, newPath string
	if f.Action != "add" {
		if f.dstFile != "" {
			oldPath = f.dstFile
		} else {
			oldPath = filepath.Join(dstDir, filepath.FromSlash(f.RelPath))
		}
	}
	if f.rewritten != nil {
		old, _ := os.ReadFile(oldPath) // a missing copy reads as empty
		return textdiff.Lines(string(old), *f.rewritten)
	}
	if f.Action != "delete" {
		if f.srcFile != "" {
			newPath = f.srcFile
		} else {
			newPath = filepath.Join(srcDir, filepath.FromSlash(f.RelPath))
		}
	}
	return textdiff.Files(oldPath, newPath)
}

// CopyChanges lists what a sync would change in the copy at dstDir: each file
// that differs from what sync writes from srcDir (the files copy mode copies,
// SKILL.md's name: set to copyName when it is not empty), with its line diff.
func CopyChanges(srcDir, dstDir, copyName string, ignorePatterns []string) ([]install.FileChange, error) {
	// A link (left by merge mode) is no copy: sync replaces it with a full one.
	if utils.IsSymlinkOrJunction(dstDir) {
		dstDir = ""
	}
	status := map[string]string{"add": "added", "modify": "modified", "delete": "deleted"}
	changes := make([]install.FileChange, 0)
	files, err := DiffFiles(srcDir, dstDir, copyName, ignorePatterns)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		diff := f.Patch(srcDir, dstDir)
		changes = append(changes, install.FileChange{Path: f.RelPath, Status: status[f.Action], Diff: diff})
	}
	return changes, nil
}

// walkFiles walks a directory and returns a map of relPath -> FileInfo.
// Skips .git directories and .skillshare-meta.json. Returns empty map if root doesn't exist.
func walkFiles(root string) map[string]os.FileInfo {
	result := make(map[string]os.FileInfo)
	if root == "" {
		return result
	}
	// A merge-made link stands for the folder it points to.
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return result
	}

	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Name() == install.MetaFileName {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return nil
		}
		// Normalize path separators to forward slash
		rel = strings.ReplaceAll(rel, "\\", "/")
		result[rel] = info
		return nil
	})

	return result
}

// copiedFiles lists the files copy mode copies from srcDir, by relPath, without
// the install metadata file, as walkFiles does. When the walk fails, sync
// cannot copy the skill either, so every file is listed.
func copiedFiles(srcDir string, ignorePatterns []string) map[string]os.FileInfo {
	files, err := CopiedFiles(srcDir, ignorePatterns)
	if err != nil {
		return walkFiles(srcDir)
	}
	for rel := range files {
		if path.Base(rel) == install.MetaFileName {
			delete(files, rel)
		}
	}
	return files
}

// FileCopyChanges diffs the copy at dst against src, the file sync copies
// there, listed as rel. A link or a missing copy lists the file as added.
func FileCopyChanges(src, dst, rel string) []install.FileChange {
	if _, err := os.Lstat(dst); err != nil || utils.IsSymlinkOrJunction(dst) {
		return []install.FileChange{{Path: rel, Status: "added", Diff: textdiff.Files("", src)}}
	}
	if contentEqual(src, dst) {
		return []install.FileChange{}
	}
	return []install.FileChange{{Path: rel, Status: "modified", Diff: textdiff.Files(dst, src)}}
}
