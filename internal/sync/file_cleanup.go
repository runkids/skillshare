package sync

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
)

var (
	ErrBackupChanged  = errors.New("file history changed; preview cleanup again")
	ErrCleanupInvalid = errors.New("invalid cleanup action, path or version")
)

type CleanupRequest struct {
	Action string `json:"action"`
	Path   string `json:"path,omitempty"`
	ID     string `json:"id,omitempty"`
	Token  string `json:"token,omitempty"`
}

type CleanupItem struct {
	Path string    `json:"path"`
	ID   string    `json:"id"`
	Size int64     `json:"size"`
	Time time.Time `json:"time"`
	name string
	info os.FileInfo
}

type FileCleanup struct {
	Items []CleanupItem `json:"items"`
	Bytes int64         `json:"bytes"`
	Token string        `json:"token"`
}

// CleanupFiles previews unless the caller confirms the exact files and bytes.
// Paths and version names always come from the backup store, never a request ID.
func CleanupFiles(req CleanupRequest, allowed func(string) bool) (FileCleanup, error) {
	var plan FileCleanup
	switch req.Action {
	case "prune", "missing":
		if req.Path != "" || req.ID != "" {
			return plan, ErrCleanupInvalid
		}
	case "delete", "purge":
		if !filepath.IsAbs(req.Path) || (req.Action == "delete") != (req.ID != "") || req.ID == FileVersionOrigin {
			return plan, ErrCleanupInvalid
		}
	default:
		return plan, ErrCleanupInvalid
	}
	var policy FileRetention
	var err error
	if req.Action == "prune" {
		policy, err = ReadFileRetention()
		if err != nil {
			return plan, err
		}
	}
	items, err := cleanupCandidates(req, policy, allowed)
	if err != nil {
		return plan, err
	}
	if req.Action == "delete" && len(items) == 0 && req.Token == "" {
		return plan, ErrFileBackupNotFound
	}
	plan.Items = items
	token := req.Token
	req.Token = ""
	digest := sha256.New()
	encoder := json.NewEncoder(digest)
	if err = encoder.Encode(req); err != nil {
		return plan, err
	}
	for _, item := range items {
		plan.Bytes += item.Size
		if err = encoder.Encode(item); err != nil {
			return FileCleanup{}, err
		}
		if err = item.visit(digest); err != nil {
			return FileCleanup{}, err
		}
	}
	plan.Token = fmt.Sprintf("%x", digest.Sum(nil))
	if token == "" {
		return plan, nil
	}
	if token != plan.Token {
		return FileCleanup{}, ErrBackupChanged
	}
	return applyCleanup(req.Action, plan)
}

func applyCleanup(action string, plan FileCleanup) (FileCleanup, error) {
	var removed int64
	for i, item := range plan.Items {
		var err error
		if action == "missing" && !missingSource(item.Path) {
			err = ErrBackupChanged
		} else {
			err = item.visit(nil)
		}
		if err != nil {
			if i == 0 {
				return FileCleanup{}, err
			}
			return FileCleanup{Items: plan.Items[:i], Bytes: removed}, fmt.Errorf("removed %d of %d versions: %v", i, len(plan.Items), err)
		}
		removed += item.Size
	}
	return plan, nil
}

// A missing parent can be a disk that is offline. A dangling link is still a file.
func missingSource(path string) bool {
	if IsHandoffPath(path) {
		return false
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return false
	}
	parent, err := os.Lstat(filepath.Dir(path))
	return err == nil && parent.IsDir()
}

func cleanupCandidates(req CleanupRequest, policy FileRetention, allowed func(string) bool) ([]CleanupItem, error) {
	paths := []string{req.Path}
	if req.Path == "" {
		var err error
		paths, err = fileBackupPaths()
		if err != nil {
			return nil, err
		}
	}
	selected := make([]CleanupItem, 0)
	var older []CleanupItem
	var retained int64
	cutoff := time.Now().AddDate(0, 0, -policy.Days)
	for _, path := range paths {
		if !filepath.IsAbs(path) || allowed != nil && !allowed(path) || req.Action == "missing" && !missingSource(path) {
			continue
		}
		dir := extraBackupDir(path)
		if _, _, err := fileBackupDirFor(path); err != nil {
			if errors.Is(err, ErrFileBackupNotFound) {
				continue
			}
			return nil, err
		}
		for _, kind := range []string{"", "drift"} {
			group := filepath.Join(dir, kind)
			entries, err := sourcewalk.ReadDir(group, sourcewalk.Options{})
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return nil, err
			}
			count := 0
			// Directory entries are sorted by timestamp, oldest first.
			for i := len(entries) - 1; i >= 0; i-- {
				entry := entries[i]
				base, ok := strings.CutSuffix(entry.Name(), ".bak")
				if !ok || !fileBackupStamp.MatchString(base) {
					continue
				}
				id := base
				if kind != "" {
					id = "drift:" + id
				}
				if req.ID != "" && id != req.ID {
					continue
				}
				info, err := entry.Info()
				if err != nil {
					return nil, err
				}
				if !info.Mode().IsRegular() {
					return nil, ErrBackupChanged
				}
				item := CleanupItem{Path: path, ID: id, Time: stampedVersion("", id, base).Time.UTC(), Size: info.Size(), name: filepath.Join(group, entry.Name()), info: info}
				count++
				if req.Action != "prune" || count > 1 && (policy.Keep > 0 && count > policy.Keep || policy.Days > 0 && item.Time.Before(cutoff)) {
					selected = append(selected, item)
					continue
				}
				retained += item.Size
				if count > 1 && policy.MaxMB > 0 {
					older = append(older, item)
				}
			}
		}
	}
	// Each file's newest history and drift copies are recovery points, even
	// when just those copies exceed the budget.
	if limit := int64(policy.MaxMB) << 20; limit > 0 && retained > limit {
		sort.SliceStable(older, func(i, j int) bool { return older[i].Time.Before(older[j].Time) })
		for _, item := range older {
			if retained <= limit {
				break
			}
			selected = append(selected, item)
			retained -= item.Size
		}
	}
	return selected, nil
}

// visit hashes a version for confirmation or removes that same regular file.
// Anchor at the local state directory so a linked backup folder cannot escape it.
func (item CleanupItem) visit(digest io.Writer) error {
	state := config.StateDir()
	if IsHandoffPath(item.Path) {
		state = config.ProjectStateDir()
	}
	root, err := sourcefs.Open(state)
	if err != nil {
		return err
	}
	defer root.Close()
	rel, err := root.Rel(item.name)
	if err != nil {
		return err
	}
	if err = root.CheckNoLink(rel); err != nil {
		return err
	}
	info, err := root.Lstat(rel)
	if err != nil || !os.SameFile(info, item.info) || info.Size() != item.Size || !info.ModTime().Equal(item.info.ModTime()) {
		return ErrBackupChanged
	}
	if digest == nil {
		return root.Remove(rel)
	}
	file, err := root.OpenFile(rel, os.O_RDONLY, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(digest, file)
	return err
}
