package sync

import (
	"bytes"
	"io"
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
	RelPath  string
	Action   string // "add", "modify", "delete"
	SrcSize  int64
	DstSize  int64
	SrcMtime time.Time
	DstMtime time.Time
}

// DiffFiles walks both directories and returns file-level diffs.
// src-only = add, dst-only = delete, both but different content = modify.
// Results are sorted by RelPath. If dstDir doesn't exist, all src files are "add".
// For a copy-mode target, copyIgnore holds the copy's ignore patterns, and the
// source side lists only the files sync copies.
func DiffFiles(srcDir, dstDir string, copyIgnore []string) []FileDiff {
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
		if !inDst {
			entries = append(entries, FileDiff{
				RelPath:  rel,
				Action:   "add",
				SrcSize:  srcInfo.Size(),
				SrcMtime: srcInfo.ModTime(),
			})
			continue
		}
		// Both exist — check if content differs
		if srcInfo.Size() != dstInfo.Size() || !fileContentsEqual(filepath.Join(srcDir, filepath.FromSlash(rel)), filepath.Join(dstDir, filepath.FromSlash(rel))) {
			entries = append(entries, FileDiff{
				RelPath:  rel,
				Action:   "modify",
				SrcSize:  srcInfo.Size(),
				DstSize:  dstInfo.Size(),
				SrcMtime: srcInfo.ModTime(),
				DstMtime: dstInfo.ModTime(),
			})
		}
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

	return entries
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
	for _, f := range DiffFiles(srcDir, dstDir, ignorePatterns) {
		oldPath := "" // an added file has no copy to read
		if f.Action != "add" {
			oldPath = filepath.Join(dstDir, filepath.FromSlash(f.RelPath))
		}
		newPath := filepath.Join(srcDir, filepath.FromSlash(f.RelPath))
		var diff string
		switch {
		case f.Action == "delete":
			diff = textdiff.Files(oldPath, "")
		case copyName != "" && f.RelPath == "SKILL.md":
			data, err := os.ReadFile(newPath)
			if err != nil {
				return nil, err
			}
			want, err := utils.WithFrontmatterValue(string(data), "name", copyName)
			if err != nil {
				return nil, err
			}
			old, _ := os.ReadFile(oldPath) // a missing copy reads as empty
			if string(old) == want {
				continue
			}
			diff = textdiff.Lines(string(old), want)
		default:
			diff = textdiff.Files(oldPath, newPath)
		}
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

// fileContentsEqual compares two files by streaming byte comparison.
// Returns false if either file is unreadable or contents differ.
func fileContentsEqual(pathA, pathB string) bool {
	fA, err := os.Open(pathA)
	if err != nil {
		return false
	}
	defer fA.Close()

	fB, err := os.Open(pathB)
	if err != nil {
		return false
	}
	defer fB.Close()

	const bufSize = 32 * 1024
	bufA := make([]byte, bufSize)
	bufB := make([]byte, bufSize)
	for {
		nA, errA := fA.Read(bufA)
		nB, errB := fB.Read(bufB)
		if nA != nB || !bytes.Equal(bufA[:nA], bufB[:nB]) {
			return false
		}
		if errA == io.EOF && errB == io.EOF {
			return true
		}
		if errA != nil || errB != nil {
			return false
		}
	}
}

// FileCopyChanges diffs the copy at dst against src, the file sync copies
// there, listed as rel. A link or a missing copy lists the file as added.
func FileCopyChanges(src, dst, rel string) []install.FileChange {
	if _, err := os.Lstat(dst); err != nil || utils.IsSymlinkOrJunction(dst) {
		return []install.FileChange{{Path: rel, Status: "added", Diff: textdiff.Files("", src)}}
	}
	if fileContentsEqual(src, dst) {
		return []install.FileChange{}
	}
	return []install.FileChange{{Path: rel, Status: "modified", Diff: textdiff.Files(dst, src)}}
}
