package memory

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/gofrs/flock"
	"gopkg.in/yaml.v3"

	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

const HandoffTemplate = "## Goal\n\n## Done\n\n## Failed attempts\n\n## Next step\n\n## Verification\n"

type Handoff struct {
	ID            string   `json:"id" yaml:"id"`
	Content       string   `json:"content" yaml:"-"`
	Status        string   `json:"status" yaml:"status"`
	Version       string   `json:"version" yaml:"-"`
	Owner         string   `json:"owner,omitempty" yaml:"owner,omitempty"`
	Branch        string   `json:"branch,omitempty" yaml:"branch,omitempty"`
	Commit        string   `json:"commit,omitempty" yaml:"commit,omitempty"`
	Path          string   `json:"path" yaml:"-"`
	UpdatedAt     string   `json:"updated_at" yaml:"-"`
	CurrentBranch string   `json:"current_branch,omitempty" yaml:"-"`
	CurrentCommit string   `json:"current_commit,omitempty" yaml:"-"`
	Warnings      []string `json:"warnings" yaml:"-"`
	Warning       string   `json:"-" yaml:"-"`
}

type HandoffRequest struct {
	Action  string `json:"action"`
	ID      string `json:"id"`
	Content string `json:"content"`
	Version string `json:"version"`
	Owner   string `json:"owner"`
}

var handoffID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// HandoffRoot keeps separate worktrees distinct while sharing state across
// symlink aliases of a checkout. Resolving it never creates local state.
func HandoffRoot(project string) (string, error) {
	if project == "" {
		return "", fmt.Errorf("handoffs require a project directory")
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
	state, err := utils.ConfigWritePath(config.ProjectStateDir(), false)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(state) {
		return "", fmt.Errorf("handoff state directory must be absolute")
	}
	root := filepath.Join(state, "handoffs", fmt.Sprintf("%x", sha256.Sum256([]byte(checkout))))
	// A custom extras source or memory override can point outside the config
	// directory. Check its physical destination before creating private files.
	dirs := []string{checkout, config.BaseDir(), filepath.Dir(config.ConfigPath())}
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

func handoffCheckout(project string) (string, string) {
	branch, _ := git.GetCurrentBranch(project)
	commit, _ := git.GetCurrentFullHash(project)
	return branch, commit
}

func validHandoffID(id string) bool {
	return handoffID.MatchString(id) && filepath.IsLocal(id+".md")
}

func readHandoff(root, id, branch, commit string) (Handoff, error) {
	if !validHandoffID(id) {
		return Handoff{}, fmt.Errorf("invalid handoff ID")
	}
	note, err := Read(root, id+".md")
	if err != nil {
		return Handoff{}, err
	}
	data, ok := strings.CutPrefix(note.Content, "---\n")
	header, body, found := strings.Cut(data, "\n---\n")
	var h Handoff
	if !ok || !found || yaml.Unmarshal([]byte(header), &h) != nil || h.ID != id ||
		(h.Status != "pending" && h.Status != "claimed" && h.Status != "completed") {
		return Handoff{}, fmt.Errorf("invalid handoff %q", id)
	}
	h.Content, h.Version, h.UpdatedAt = body, note.Version, note.ModifiedAt
	h.Path = filepath.Join(root, id+".md")
	h.CurrentBranch, h.CurrentCommit = branch, commit
	h.Warnings = []string{}
	if h.Branch != "" && h.Branch != branch {
		h.Warnings = append(h.Warnings, "branch_mismatch")
	}
	if h.Commit != "" && h.Commit != commit {
		h.Warnings = append(h.Warnings, "commit_mismatch")
	}
	if len(h.Warnings) > 0 {
		h.Warning = "Saved branch or commit does not match the current checkout. Verify the working tree before resuming."
	}
	return h, nil
}

// ReadHandoff includes completed tasks when requested by ID.
func ReadHandoff(project, id string) (Handoff, error) {
	root, err := HandoffRoot(project)
	if err != nil {
		return Handoff{}, err
	}
	branch, commit := handoffCheckout(project)
	return readHandoff(root, id, branch, commit)
}

type InvalidHandoff struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

type HandoffList struct {
	Root     string           `json:"root"`
	Active   []Handoff        `json:"handoffs"`
	Invalid  []InvalidHandoff `json:"invalid"`
	Template string           `json:"template"`
}

func ListHandoffs(project string) (HandoffList, error) {
	root, err := HandoffRoot(project)
	if err != nil {
		return HandoffList{}, err
	}
	list := HandoffList{Root: root, Active: []Handoff{}, Invalid: []InvalidHandoff{}, Template: HandoffTemplate}
	entries, err := sourcewalk.ReadDir(root, sourcewalk.Options{})
	if os.IsNotExist(err) {
		return list, nil
	}
	if err != nil {
		return list, err
	}
	branch, commit := handoffCheckout(project)
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".md")
		if !ok {
			continue
		}
		h, err := readHandoff(root, id, branch, commit)
		if err != nil {
			list.Invalid = append(list.Invalid, InvalidHandoff{Path: filepath.Join(root, entry.Name()), Error: err.Error()})
			continue
		}
		if h.Status != "completed" {
			list.Active = append(list.Active, h)
		}
	}
	return list, nil
}

func prepareHandoff(project, root string, req HandoffRequest) (Handoff, []byte, error) {
	if req.Action != "create" && req.Action != "claim" && req.Action != "complete" {
		return Handoff{}, nil, fmt.Errorf("unknown handoff action")
	}
	branch, commit := handoffCheckout(project)
	var h Handoff
	if req.Action == "create" {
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
		h = Handoff{
			ID: req.ID, Status: "pending", Content: req.Content, Path: path,
			Branch: branch, Commit: commit, CurrentBranch: branch, CurrentCommit: commit, Warnings: []string{},
		}
	} else {
		var err error
		h, err = readHandoff(root, req.ID, branch, commit)
		if err != nil && !os.IsNotExist(err) {
			return Handoff{}, nil, err
		}
		if err != nil || req.Version == "" || h.Version != req.Version || h.Status == "completed" {
			return Handoff{}, nil, ErrConflict
		}
		if req.Content != "" {
			return Handoff{}, nil, fmt.Errorf("handoff content cannot change after creation")
		}
		switch req.Action {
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
	root, err := HandoffRoot(project)
	if err != nil {
		return Handoff{}, err
	}
	h, _, err := prepareHandoff(project, root, req)
	return h, err
}

func UpdateHandoff(project string, req HandoffRequest) (Handoff, error) {
	root, err := HandoffRoot(project)
	if err != nil {
		return Handoff{}, err
	}
	state, err := sourcefs.Create(filepath.Dir(filepath.Dir(root)))
	if err != nil {
		return Handoff{}, err
	}
	defer state.Close()
	if err := state.MkdirAll(filepath.Join("handoffs", filepath.Base(root)), 0700); err != nil {
		return Handoff{}, err
	}
	dir, err := sourcefs.Open(root)
	if err != nil {
		return Handoff{}, err
	}
	defer dir.Close()
	if err := dir.CheckNoLink(".lock"); err != nil {
		return Handoff{}, err
	}
	// Serialize the version check and publication across CLI and dashboard processes.
	lock := flock.New(filepath.Join(root, ".lock"))
	if err := lock.Lock(); err != nil {
		return Handoff{}, err
	}
	defer lock.Unlock()
	h, data, err := prepareHandoff(project, root, req)
	if err != nil {
		return Handoff{}, err
	}
	if err := dir.WriteFileAtomic(h.ID+".md", data, 0600); err != nil {
		return Handoff{}, err
	}
	return readHandoff(root, h.ID, h.CurrentBranch, h.CurrentCommit)
}
