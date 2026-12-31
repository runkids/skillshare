package memory

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	syncpkg "skillshare/internal/sync"
	"skillshare/internal/utils"
)

func prepareHandoff(project, root string, req HandoffRequest) (Handoff, []byte, error) {
	if req.Action != "create" && req.Action != "claim" && req.Action != "complete" && req.Action != "delete" {
		return Handoff{}, nil, fmt.Errorf("unknown handoff action")
	}
	// What a handoff says is fixed once it is saved, so only a new one and the
	// owner a claim adds are looked at. One that is already there can be closed.
	if holdsSecret(req.Owner) || req.Action == "create" && (holdsSecret(req.ID) || holdsSecret(req.Content)) {
		return Handoff{}, nil, ErrSecret
	}
	if req.Action == "create" && holdsSecret(project) {
		return Handoff{}, nil, ErrSecretProject
	}
	info := handoffCheckout(project)
	var h Handoff
	if req.Action == "create" {
		if holdsSecret(info.branch) {
			info.branch = ""
		}
		if !validHandoffID(req.ID) {
			return Handoff{}, nil, fmt.Errorf("invalid handoff ID")
		}
		// Check the destination before parsing its potentially differently cased ID.
		path := filepath.Join(root, req.ID+".md")
		if _, err := os.Lstat(path); err == nil {
			return Handoff{}, nil, os.ErrExist
		} else if !os.IsNotExist(err) {
			return Handoff{}, nil, err
		}
		if req.Version != "" {
			return Handoff{}, nil, ErrConflict
		}
		// Leave room for frontmatter, including an owner added by a later claim.
		if req.Owner != "" || strings.TrimSpace(req.Content) == "" || !utf8.ValidString(req.Content) || len(req.Content) > MaxNoteBytes-4096 {
			return Handoff{}, nil, fmt.Errorf("create requires non-empty UTF-8 content up to %d bytes and no owner", MaxNoteBytes-4096)
		}
		// A reused ID with identical text must reject stale claims and deletions.
		h = Handoff{
			Instance: rand.Text(), Project: project, ProjectLabel: PathLabel(project, ""), ID: req.ID, Status: "pending", Content: req.Content, Path: path,
			Branch: info.branch, Commit: info.commit, CurrentBranch: info.branch, CurrentCommit: info.commit, Warnings: []string{},
		}
	} else {
		var err error
		h, err = readHandoff(root, req.ID)
		if err != nil && !os.IsNotExist(err) {
			return Handoff{}, nil, err
		}
		if err != nil || req.Version == "" || h.Version != req.Version || (h.Status == "completed" && req.Action != "delete") {
			return Handoff{}, nil, ErrConflict
		}
		h.compare(info)
		if req.Content != "" {
			return Handoff{}, nil, fmt.Errorf("handoff content cannot change after creation")
		}
		switch req.Action {
		case "delete":
			if h.Status != "completed" {
				return Handoff{}, nil, ErrHandoffActive
			}
			if req.Owner != "" {
				return Handoff{}, nil, fmt.Errorf("delete cannot change owner")
			}
			return h, nil, nil
		case "claim":
			if h.Status != "pending" {
				return Handoff{}, nil, ErrConflict
			}
			h.Owner = strings.TrimSpace(req.Owner)
			if h.Owner == "" || !utf8.ValidString(h.Owner) || len(h.Owner) > 128 || strings.ContainsAny(h.Owner, "\r\n") {
				return Handoff{}, nil, fmt.Errorf("claim requires a single-line owner up to 128 bytes")
			}
			h.Status = "claimed"
		case "complete":
			if req.Owner != "" {
				return Handoff{}, nil, fmt.Errorf("complete cannot change owner")
			}
			h.Status = "completed"
		}
	}
	header, err := yaml.Marshal(h)
	if err != nil {
		return Handoff{}, nil, err
	}
	data := []byte("---\n" + string(header) + "---\n" + h.Content)
	if len(data) > MaxNoteBytes {
		return Handoff{}, nil, fmt.Errorf("handoff exceeds 1 MiB")
	}
	h.UpdatedAt = ""
	h.Version = fmt.Sprintf("%x", sha256.Sum256(data))
	return h, data, nil
}

func PreviewHandoff(project string, req HandoffRequest) (Handoff, error) {
	project, err := canonicalCheckout(project)
	if err != nil {
		return Handoff{}, err
	}
	root, err := handoffRoot(project)
	if err != nil {
		return Handoff{}, err
	}
	h, _, err := prepareHandoff(project, root, req)
	return h, err
}

func UpdateHandoff(project string, req HandoffRequest) (Handoff, error) {
	project, err := canonicalCheckout(project)
	if err != nil {
		return Handoff{}, err
	}
	root, err := handoffRoot(project)
	if err != nil {
		return Handoff{}, err
	}
	return updateHandoff(project, root, req)
}

// UpdateListedHandoff uses only local state to verify the supplied selector.
// Do not resolve or inspect the request path before matching a stored record.
func UpdateListedHandoff(project string, req HandoffRequest) (Handoff, error) {
	if project == "" || (req.Action != "claim" && req.Action != "complete" && req.Action != "delete") {
		return Handoff{}, fmt.Errorf("invalid project selector")
	}
	global, err := HandoffRoot("")
	if err != nil {
		return Handoff{}, err
	}
	root := filepath.Join(filepath.Dir(global), scopeKey(project))
	if utils.IsSymlinkOrJunction(root) {
		return Handoff{}, fmt.Errorf("invalid project storage")
	}
	h, err := readHandoff(root, req.ID)
	// A deleted task leaves its store behind. An unknown project has no store.
	if os.IsNotExist(err) {
		if info, statErr := os.Stat(root); statErr == nil && info.IsDir() {
			return Handoff{}, err
		}
	}
	if err != nil || h.Project != project {
		return Handoff{}, fmt.Errorf("unknown project handoff")
	}
	return updateHandoff(h.Project, root, req)
}

func updateHandoff(project, root string, req HandoffRequest) (Handoff, error) {
	dir, err := syncpkg.OpenHandoffStore(root, req.Action == "create")
	if err != nil {
		return Handoff{}, err
	}
	defer dir.Close()
	lock, err := syncpkg.LockHandoffStore(dir)
	if err != nil {
		return Handoff{}, err
	}
	defer lock.Unlock()
	h, data, err := prepareHandoff(project, root, req)
	if err != nil {
		return Handoff{}, err
	}
	if req.Action == "delete" {
		if err := syncpkg.BackupFile(h.Path, syncpkg.BackupReasonDelete); err != nil {
			return Handoff{}, err
		}
		id, err := syncpkg.VerifiedFileBackupID(h.Path, h.Version)
		if err != nil {
			return Handoff{}, err
		}
		current, err := readHandoff(root, h.ID)
		if err != nil || current.Version != h.Version {
			return Handoff{}, ErrConflict
		}
		if err := dir.Remove(h.ID + ".md"); err != nil {
			return Handoff{}, err
		}
		h.BackupID = id
		return h, nil
	}
	if err := dir.WriteFileAtomic(h.ID+".md", data, 0600); err != nil {
		return Handoff{}, err
	}
	saved, err := readHandoff(root, h.ID)
	if err == nil {
		saved.compare(checkoutInfo{branch: h.CurrentBranch, commit: h.CurrentCommit, missing: h.ProjectMissing})
	}
	return saved, err
}
