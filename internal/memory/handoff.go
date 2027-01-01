package memory

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"

	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/sourcewalk"
	syncpkg "skillshare/internal/sync"
	"skillshare/internal/utils"
)

var ErrHandoffActive = errors.New("complete the handoff before deleting it")

const HandoffTemplate = "## Goal\n\n## Done\n\n## Failed attempts\n\n## Next step\n\n## Verification\n"

type Handoff struct {
	Instance       string   `json:"-" yaml:"instance,omitempty"`
	BackupID       string   `json:"backup_id,omitempty" yaml:"-"`
	Project        string   `json:"project,omitempty" yaml:"project,omitempty"`
	ProjectLabel   string   `json:"project_label,omitempty" yaml:"-"` // PathLabel
	ProjectMissing bool     `json:"project_missing,omitempty" yaml:"-"`
	ID             string   `json:"id" yaml:"id"`
	Content        string   `json:"content" yaml:"-"`
	Status         string   `json:"status" yaml:"status"`
	Version        string   `json:"version" yaml:"-"`
	Owner          string   `json:"owner,omitempty" yaml:"owner,omitempty"`
	Branch         string   `json:"branch,omitempty" yaml:"branch,omitempty"`
	Commit         string   `json:"commit,omitempty" yaml:"commit,omitempty"`
	Path           string   `json:"path" yaml:"-"`
	UpdatedAt      string   `json:"updated_at" yaml:"-"`
	CurrentBranch  string   `json:"current_branch,omitempty" yaml:"-"`
	CurrentCommit  string   `json:"current_commit,omitempty" yaml:"-"`
	Warnings       []string `json:"warnings" yaml:"-"`
	Warning        string   `json:"-" yaml:"-"`
}

type HandoffDeletion struct {
	ID       string `json:"id"`
	Project  string `json:"project,omitempty"`
	Path     string `json:"path"`
	BackupID string `json:"backup_id"`
}

func (h Handoff) Deletion() HandoffDeletion {
	return HandoffDeletion{ID: h.ID, Project: h.Project, Path: h.Path, BackupID: h.BackupID}
}

type HandoffRequest struct {
	Action  string `json:"action"`
	ID      string `json:"id"`
	Content string `json:"content"`
	Version string `json:"version"`
	Owner   string `json:"owner"`
}

var handoffID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

func scopeKey(project string) string {
	if project == "" {
		return "global"
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(project)))
}

func canonicalCheckout(project string) (string, error) {
	if project == "" {
		return "", nil
	}
	checkout, err := filepath.Abs(project)
	if err != nil {
		return "", err
	}
	checkout, err = filepath.EvalSymlinks(checkout)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(checkout); err != nil || !info.IsDir() {
		return "", fmt.Errorf("handoffs require a project directory")
	}
	if runtime.GOOS == "windows" {
		checkout = strings.ToLower(checkout)
	}
	return checkout, nil
}

// HandoffRoot keeps separate worktrees distinct and resolves checkout aliases.
// An empty project selects this machine's global handoffs.
func HandoffRoot(project string) (string, error) {
	checkout, err := canonicalCheckout(project)
	if err != nil {
		return "", err
	}
	return handoffRoot(checkout)
}

func handoffRoot(checkout string) (string, error) {
	state, err := utils.ConfigWritePath(config.ProjectStateDir(), false)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(state) {
		return "", fmt.Errorf("handoff state directory must be absolute")
	}
	root := filepath.Join(state, "handoffs", scopeKey(checkout))
	// A custom extras source or memory override can point outside the config
	// directory. Check its physical destination before creating private files.
	dirs := []string{config.BaseDir(), filepath.Dir(config.ConfigPath())}
	if checkout != "" {
		dirs = append(dirs, checkout)
	}
	if _, err := os.Stat(config.ReadOnlyConfigPath()); !os.IsNotExist(err) {
		cfg, err := config.LoadReadOnly()
		if err != nil {
			return "", err
		}
		dirs = append(dirs, cfg.EffectiveGitRoot(), cfg.EffectiveExtrasSource())
		for _, extra := range cfg.Extras {
			if extra.Source != "" && extra.File == "" {
				dirs = append(dirs, extra.Source)
			}
		}
	}
	for _, dir := range dirs {
		dir, err = filepath.Abs(dir)
		if err != nil {
			return "", err
		}
		resolved, err := utils.ConfigWritePath(dir, false)
		if err != nil {
			return "", err
		}
		if rel, err := filepath.Rel(resolved, root); err == nil && filepath.IsLocal(rel) {
			return "", fmt.Errorf("handoff storage must be outside the project and shared configuration")
		}
	}
	if utils.IsSymlinkOrJunction(filepath.Dir(root)) || utils.IsSymlinkOrJunction(root) {
		return "", fmt.Errorf("handoff storage cannot be a symbolic link")
	}
	return root, nil
}

// OwnsHandoffPath restricts file history to one checkout's private store.
func OwnsHandoffPath(project, path string) bool {
	if project == "" {
		return false
	}
	root, err := HandoffRoot(project)
	return err == nil && filepath.Dir(path) == root
}

type checkoutInfo struct {
	branch, commit string
	missing        bool
}

func handoffCheckout(project string) checkoutInfo {
	if project == "" {
		return checkoutInfo{}
	}
	info, err := os.Stat(project)
	if err != nil || !info.IsDir() {
		return checkoutInfo{missing: os.IsNotExist(err) || err == nil}
	}
	branch, _ := git.GetCurrentBranch(project)
	commit, _ := git.GetCurrentFullHash(project)
	return checkoutInfo{branch: branch, commit: commit}
}

func validHandoffID(id string) bool {
	return handoffID.MatchString(id) && filepath.IsLocal(id+".md")
}

func readHandoff(root, id string) (Handoff, error) {
	if !validHandoffID(id) {
		return Handoff{}, fmt.Errorf("invalid handoff ID")
	}
	note, err := Read(root, id+".md")
	if err != nil {
		return Handoff{}, err
	}
	return parseHandoff(root, id, note)
}

// HandoffBackupProject reads only the latest saved version and verifies that
// its embedded checkout and ID match this store, even after deletion.
func HandoffBackupProject(file syncpkg.FileBackup) string {
	if !syncpkg.IsHandoffPath(file.Path) {
		return ""
	}
	data, _, err := syncpkg.ReadFileBackupVersion(file.Path, file.LatestID)
	if err != nil {
		return ""
	}
	id := strings.TrimSuffix(filepath.Base(file.Path), ".md")
	h, err := parseHandoff(filepath.Dir(file.Path), id, Note{Content: string(data)})
	if err != nil {
		return ""
	}
	return h.Project
}

func parseHandoff(root, id string, note Note) (Handoff, error) {
	data, ok := strings.CutPrefix(note.Content, "---\n")
	header, body, found := strings.Cut(data, "\n---\n")
	var h Handoff
	if !ok || !found || yaml.Unmarshal([]byte(header), &h) != nil || h.ID != id || scopeKey(h.Project) != filepath.Base(root) ||
		(h.Project != "" && (!filepath.IsAbs(h.Project) || filepath.Clean(h.Project) != h.Project)) ||
		(h.Status != "pending" && h.Status != "claimed" && h.Status != "completed") {
		return Handoff{}, fmt.Errorf("invalid handoff %q", id)
	}
	h.Content, h.Version, h.UpdatedAt = body, note.Version, note.ModifiedAt
	h.Path = filepath.Join(root, id+".md")
	h.Warnings = []string{}
	h.ProjectLabel = PathLabel(h.Project, "")
	if h.Project == "" {
		h.Branch, h.Commit = "", ""
	}
	return h, nil
}

func (h *Handoff) compare(info checkoutInfo) {
	h.ProjectMissing = info.missing
	if h.Project == "" || info.missing {
		return
	}
	branch, commit := info.branch, info.commit
	h.CurrentBranch, h.CurrentCommit = branch, commit
	if h.Branch != "" && h.Branch != branch {
		h.Warnings = append(h.Warnings, "branch_mismatch")
	}
	if h.Commit != "" && h.Commit != commit {
		h.Warnings = append(h.Warnings, "commit_mismatch")
	}
	if len(h.Warnings) > 0 {
		h.Warning = "Saved branch or commit does not match the current checkout. Verify the working tree before resuming."
	}
}

// ReadHandoff includes completed tasks when requested by ID.
func ReadHandoff(project, id string) (Handoff, error) {
	root, err := HandoffRoot(project)
	if err != nil {
		return Handoff{}, err
	}
	h, err := readHandoff(root, id)
	if err == nil {
		h.compare(handoffCheckout(h.Project))
	}
	return h, err
}

type InvalidHandoff struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

type HandoffList struct {
	Root      string           `json:"root"`
	Completed []Handoff        `json:"completed"`
	Active    []Handoff        `json:"handoffs"`
	Invalid   []InvalidHandoff `json:"invalid"`
	Template  string           `json:"template"`
}

// ListHandoffs includes completed tasks for the dashboard.
func ListHandoffs(project string) (HandoffList, error) {
	return listHandoffs(project, project == "", true)
}

// SelectHandoffs returns only the requested status for the CLI.
func SelectHandoffs(project string, completed bool) (HandoffList, error) {
	list, err := listHandoffs(project, project == "", completed)
	if completed {
		list.Active = []Handoff{}
	}
	return list, err
}

func listHandoffs(project string, overview, includeCompleted bool) (HandoffList, error) {
	var list HandoffList
	root, err := HandoffRoot(project)
	if err != nil {
		return list, err
	}
	list = HandoffList{Root: root, Active: []Handoff{}, Completed: []Handoff{}, Invalid: []InvalidHandoff{}, Template: HandoffTemplate}
	collect := func(dir string) error {
		if utils.IsSymlinkOrJunction(dir) {
			return fmt.Errorf("handoff storage cannot be a symbolic link")
		}
		entries, err := sourcewalk.ReadDir(dir, sourcewalk.Options{})
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		var info checkoutInfo
		checked := false
		for _, entry := range entries {
			id, ok := strings.CutSuffix(entry.Name(), ".md")
			if !ok {
				continue
			}
			h, err := readHandoff(dir, id)
			if err != nil {
				list.Invalid = append(list.Invalid, InvalidHandoff{Path: filepath.Join(dir, entry.Name()), Error: err.Error()})
				continue
			}
			if h.Status == "completed" && !includeCompleted {
				continue
			}
			if !checked {
				info = handoffCheckout(h.Project)
				checked = true
			}
			h.compare(info)
			if h.Status == "completed" {
				list.Completed = append(list.Completed, h)
			} else {
				list.Active = append(list.Active, h)
			}
		}
		return nil
	}
	if err := collect(root); err != nil || !overview {
		return list, err
	}
	parent := filepath.Dir(root)
	entries, err := sourcewalk.ReadDir(parent, sourcewalk.Options{})
	if os.IsNotExist(err) {
		return list, nil
	}
	if err != nil {
		return list, err
	}
	for _, entry := range entries {
		if len(entry.Name()) != sha256.Size*2 {
			continue
		}
		dir := filepath.Join(parent, entry.Name())
		if err := collect(dir); err != nil {
			list.Invalid = append(list.Invalid, InvalidHandoff{Path: dir, Error: err.Error()})
		}
	}
	return list, nil
}
