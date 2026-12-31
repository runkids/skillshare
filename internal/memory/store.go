// Package memory manages user-owned Markdown notes independently of native agent memory.
package memory

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"skillshare/internal/config"
	syncpkg "skillshare/internal/sync"
	"skillshare/internal/utils"
)

const MaxNoteBytes = 1 << 20

var ErrConflict = errors.New("note changed on disk; reload it before saving")

type Note struct {
	SupersededBy string `json:"superseded_by,omitempty"`
	// Archived is the archive date; empty for a current note.
	Archived      string `json:"archived,omitempty"`
	ArchiveReason string `json:"archive_reason,omitempty"`
	Metadata      *Meta  `json:"metadata,omitempty"`
	Path          string `json:"path"`
	Title         string `json:"title"`
	Content       string `json:"content,omitempty"`
	Version       string `json:"version"`
	Invalid       string `json:"invalid,omitempty"`
	ModifiedAt    string `json:"modified_at,omitempty"`
	Starter       bool   `json:"starter,omitempty"`
	// Kept says Archive refuses this note, so nothing should offer it.
	Kept bool `json:"kept,omitempty"`
	LogFailure
	// text is where the Markdown starts in Content, below the frontmatter.
	text int
	// broken says the frontmatter is not valid YAML and reads as text.
	broken bool
	// Sensitive is set during discovery, before a note enters a list or search.
	Sensitive bool `json:"sensitive,omitempty"`
}

// readContent fills in what the text of a note says about it.
func (n *Note) readContent() {
	n.Metadata, n.text, n.broken = parseMeta(n.Content)
	n.Title = strings.TrimSuffix(path.Base(n.Path), path.Ext(n.Path))
	if m := n.Metadata; m != nil {
		if m.Status == StatusDeprecated {
			n.Archived, n.ArchiveReason = m.archivedAt, m.archiveReason
		}
		if m.Title != "" {
			n.Title = m.Title
			return
		}
	}
	text := n.body()
	if fm, ok := splitFrontmatter(n.Content); ok && n.broken {
		text = n.Content[fm.body:]
	}
	for line := range strings.Lines(text) {
		if title, ok := strings.CutPrefix(strings.TrimSpace(line), "# "); ok {
			n.Title = strings.TrimSpace(title)
			return
		}
	}
}

// body is the Markdown below the frontmatter; bodyLine is how many lines precede it.
func (n Note) body() string { return n.Content[min(n.text, len(n.Content)):] }

func (n Note) bodyLine() int { return strings.Count(n.Content[:min(n.text, len(n.Content))], "\n") }

// Extra reuses the existing named source, including its per-extra override.
func Extra(extras []config.ExtraConfig) (config.ExtraConfig, bool, error) {
	for _, extra := range extras {
		if strings.EqualFold(extra.Name, config.MemoryExtraName) {
			if extra.File != "" {
				return extra, true, fmt.Errorf("extra %q must be a folder to manage memory notes", extra.Name)
			}
			return extra, true, nil
		}
	}
	return config.ExtraConfig{Name: config.MemoryExtraName}, false, nil
}

func GlobalRoot(cfg *config.Config) (string, error) {
	extra, _, err := Extra(cfg.Extras)
	if err != nil {
		return "", err
	}
	return config.ResolveExtrasSourceDir(extra, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource()), nil
}

func ProjectRoot(cfg *config.ProjectConfig, root string) (string, error) {
	extra, _, err := Extra(cfg.Extras)
	if err != nil {
		return "", err
	}
	if err := config.ValidateProjectExtraSource(extra.Source); err != nil {
		return "", err
	}
	return config.ResolveExtrasSourceDirProject(extra, cfg.EffectiveExtrasSource(root), root), nil
}

var errNoteSize = errors.New("note must be UTF-8 text of at most 1 MiB")

func notePath(root, rel string) (string, error) {
	if strings.ContainsAny(rel, `\:`) || !strings.EqualFold(filepath.Ext(rel), ".md") {
		return "", fmt.Errorf("note path must be a relative Markdown filename")
	}
	for _, part := range strings.Split(rel, "/") {
		if part == "" || strings.HasPrefix(part, ".") {
			return "", fmt.Errorf("note path cannot contain hidden folders or traversal")
		}
	}
	abs, err := config.ValidateTargetFilePath(root, rel)
	if err != nil {
		return "", err
	}
	// The path is cleaned there, so " log.md" would reach log.md under a name that
	// no rule about log.md looks at.
	if abs != filepath.Join(root, filepath.FromSlash(rel)) {
		return "", fmt.Errorf("note path cannot start or end with a space")
	}
	// Notes are real source files, not links into a native memory store.
	p := root
	for _, part := range strings.Split(rel, "/") {
		p = filepath.Join(p, part)
		_, err := os.Lstat(p)
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		if err == nil && utils.IsSymlinkOrJunction(p) {
			return "", fmt.Errorf("note path cannot contain symbolic links")
		}
	}
	if info, err := os.Lstat(abs); err == nil && !info.Mode().IsRegular() {
		return "", fmt.Errorf("note is not a regular file")
	}
	return abs, nil
}

func Read(root, rel string) (Note, error) {
	abs, err := notePath(root, rel)
	if err != nil {
		return Note{}, err
	}
	f, err := os.Open(abs)
	if err != nil {
		return Note{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Note{}, err
	}
	if !info.Mode().IsRegular() {
		return Note{}, fmt.Errorf("note is not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxNoteBytes+1))
	if err != nil {
		return Note{}, err
	}
	if len(data) > MaxNoteBytes || !utf8.Valid(data) {
		return Note{}, fmt.Errorf("note must be UTF-8 text of at most 1 MiB")
	}
	sum := sha256.Sum256(data)
	note := Note{Path: rel, Content: string(data), Version: hex.EncodeToString(sum[:])}
	note.ModifiedAt = info.ModTime().UTC().Format(time.RFC3339Nano)
	note.Starter = isStarter(rel, note.Content)
	note.readContent()
	return note, nil
}

// prepareWrite is shared by advisory previews and the locked write. A preview
// never grants permission to write against a later revision.
func prepareWrite(root, rel, content, version string) (string, Note, error) {
	if len(content) > MaxNoteBytes || !utf8.ValidString(content) {
		return "", Note{}, errNoteSize
	}
	if version == "" {
		if err := refuseSecret("", rel); err != nil {
			return "", Note{}, err
		}
	}
	abs, err := notePath(root, rel)
	if err != nil {
		return "", Note{}, err
	}
	current, err := Read(root, rel)
	if err != nil && !os.IsNotExist(err) {
		return "", Note{}, err
	}
	if err := refuseSecret(current.Content, content); err != nil {
		return "", Note{}, err
	}
	if err == nil && current.Version != version || os.IsNotExist(err) && version != "" {
		return "", Note{}, ErrConflict
	}
	if version == "" {
		if err := errors.Join(refuseSecondIndex(root, rel), refuseLogName(root, rel, content)); err != nil {
			return "", Note{}, err
		}
	}
	return abs, current, nil
}

// Write requires the last read version; an empty version creates a new note.
func Write(root, rel, content, version string) (Note, error) {
	lock, err := lockWrites()
	if err != nil {
		return Note{}, err
	}
	defer lock.Close()
	return writeLocked(root, rel, content, version)
}

func writeLocked(root, rel, content, version string) (Note, error) {
	abs, current, err := prepareWrite(root, rel, content, version)
	if err != nil {
		return Note{}, err
	}
	perm := os.FileMode(0644)
	if current.Version != "" {
		if current.Content == content {
			return current, nil
		}
		info, statErr := os.Stat(abs)
		if statErr != nil {
			return Note{}, statErr
		}
		perm = info.Mode().Perm()
		if err := syncpkg.BackupFile(abs, syncpkg.BackupReasonEdit); err != nil {
			return Note{}, err
		}
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0755); err != nil {
		return Note{}, err
	}
	if err := publish(root, rel, filepath.Dir(abs), content, version, perm); err != nil {
		return Note{}, err
	}
	saved, err := Read(root, rel)
	if err != nil {
		return Note{}, err
	}
	event := eventCreation
	switch {
	case version == "" && saved.Starter:
		// The files a folder starts with are no news.
		event = ""
	case version != "":
		event = logEvents[transition(recapStateOf(current), recapStateOf(saved))]
	}
	if event != "" {
		saved.LogFailure = logChange(root, logEvent{kind: event, path: rel})
	}
	return saved, nil
}

// publish puts content in place in one step, unless the file is no longer the
// version it was read at.
func publish(root, rel, dir, content, version string, perm os.FileMode) error {
	tmp, err := os.CreateTemp(dir, ".memory-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return commitNote(root, rel, tmp.Name(), version)
}

// Delete backs up the saved note and requires its last read version.
// The result names the note and says whether the log could follow.
func Delete(root, rel, version string) (Note, error) {
	lock, err := lockWrites()
	if err != nil {
		return Note{}, err
	}
	defer lock.Close()
	abs, err := notePath(root, rel)
	if err != nil {
		return Note{}, err
	}
	current, err := Read(root, rel)
	if err != nil {
		return Note{}, err
	}
	if version == "" || current.Version != version {
		return Note{}, ErrConflict
	}
	if err := syncpkg.BackupFile(abs, syncpkg.BackupReasonDelete); err != nil {
		return Note{}, err
	}
	if err := removeNote(root, rel, version); err != nil {
		return Note{}, err
	}
	return Note{Path: rel, LogFailure: logChange(root, logEvent{kind: eventDeletion, path: rel})}, nil
}
