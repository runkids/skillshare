// Package sourcelink creates and removes the first-level links under the
// skills source that follow_source_links follows. The CLI and the dashboard
// both call it, so a link is refused for the same reasons a walk would skip it.
package sourcelink

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/text/unicode/norm"

	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/sync"
	"skillshare/internal/trash"
	"skillshare/internal/utils"
)

// Result describes a created link.
type Result struct {
	Path    string // the link, <source>/<name>
	Target  string // absolute path the link points at
	Kind    string // "symlink" or "junction"
	Warning string // non-empty when the target is not a git checkout
}

// DefaultName is the link name used when none is given: "_" and the target's
// base name.
func DefaultName(target string) string {
	return "_" + filepath.Base(filepath.Clean(target))
}

// Create links <source>/<name> to target, a directory. targets are the skills
// paths of the active sync targets. An empty name means DefaultName. It
// refuses a target a walk would not follow (see sourcewalk.Follow.Allow) and
// a name that already exists. On Windows it makes a junction, or a directory
// symlink when a junction cannot be made; elsewhere an absolute symlink.
func Create(source string, targets []string, target, name string) (Result, error) {
	abs, err := filepath.Abs(target)
	if err != nil {
		return Result{}, err
	}
	if name == "" {
		name = DefaultName(abs)
	}
	if err := checkName(name); err != nil {
		return Result{}, err
	}
	link := filepath.Join(source, name)
	if _, err := os.Lstat(link); err == nil {
		return Result{}, fmt.Errorf("%s already exists", name)
	} else if !os.IsNotExist(err) {
		return Result{}, err
	}
	if err := sourcewalk.NewFollow(source, targets).Allow(abs); err != nil {
		return Result{}, err
	}
	// A fresh checkout may have no skills directory. Create it only after
	// the name and target checks, so a refused link leaves no directory.
	root, err := sourcefs.Create(source)
	if err != nil {
		return Result{}, err
	}
	defer root.Close()
	if err := sync.CreateSymlink(link, abs, ""); err != nil {
		return Result{}, err
	}
	res := Result{Path: link, Target: abs, Kind: "junction"}
	if info, err := root.Lstat(name); err == nil && info.Mode()&os.ModeSymlink != 0 {
		res.Kind = "symlink"
	}
	if _, err := os.Stat(filepath.Join(abs, ".git")); err != nil {
		res.Warning = "target is not a git checkout"
	}
	return res, nil
}

// RemoveExact never substitutes a different link for a dashboard selection.
func RemoveExact(source, trashDir, name string) (stored, trashPath string, err error) {
	return remove(source, trashDir, name, false)
}

// Remove moves the link <source>/<name> to trashDir, the way uninstall
// removes a first-level link: only the link entry moves, its target stays.
// When name does not exist and has no leading "_", a first-level link named
// "_"+name is matched instead; an exact entry always takes precedence.
// It returns the link's name as the source stores it and the moved entry's
// trash path, and refuses a non-first-level link.
func Remove(source, trashDir, name string) (stored, trashPath string, err error) {
	return remove(source, trashDir, name, true)
}

func remove(source, trashDir, name string, allowShortName bool) (stored, trashPath string, err error) {
	name = strings.TrimRight(name, `/\`)
	if err := checkName(name); err != nil {
		return "", "", err
	}
	entries, err := sourcewalk.ReadDir(source, sourcewalk.Options{})
	if err != nil && !os.IsNotExist(err) {
		return "", "", err
	}
	entry := findEntry(entries, name)
	if entry == nil && allowShortName && !strings.HasPrefix(name, "_") {
		if candidate := findEntry(entries, "_"+name); candidate != nil {
			if info, infoErr := candidate.Info(); infoErr == nil && utils.IsLinkMode(filepath.Join(source, candidate.Name()), info.Mode()) {
				entry = candidate
			}
		}
	}
	if entry == nil {
		return "", "", fmt.Errorf("%s not found in source", name)
	}
	info, err := entry.Info()
	if err != nil {
		return "", "", err
	}
	name = entry.Name()
	link := filepath.Join(source, name)
	if !utils.IsLinkMode(link, info.Mode()) {
		return "", "", fmt.Errorf("%s is not a link", name)
	}
	if err := sourcefs.CheckMoveOut(source, link); err != nil {
		return "", "", err
	}
	trashPath, err = trash.MoveToTrash(link, name, trashDir)
	if err != nil {
		return "", "", fmt.Errorf("failed to move to trash: %w", err)
	}
	return name, trashPath, nil
}

// findEntry returns the entry called name, or nil. Metadata keys are
// case-sensitive even when filesystem lookups are not, so another case is not a
// match. The same name in another Unicode form is: macOS may store an accent
// apart from its letter, unlike the way it is typed.
func findEntry(entries []os.DirEntry, name string) os.DirEntry {
	var match os.DirEntry
	for _, entry := range entries {
		if entry.Name() == name {
			return entry
		}
		if norm.NFC.String(entry.Name()) == norm.NFC.String(name) {
			match = entry
		}
	}
	return match
}

// Check reports a request that fails wherever the source is: a name that is
// not first-level, or a target that is missing or not a folder. Create checks
// these again along with the source's own rules; Check lets a caller reject the
// request before it sets anything up.
func Check(target, name string) error {
	abs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if name == "" {
		name = DefaultName(abs)
	}
	if err := checkName(name); err != nil {
		return err
	}
	info, err := os.Stat(abs)
	switch {
	case err != nil:
		return errors.New(sourcewalk.UnavailableReason(err))
	case !info.IsDir():
		return errors.New("target is not a directory")
	}
	return nil
}

// checkName refuses a name that is not a single entry directly under the
// source.
func checkName(name string) error {
	if name == "" || name == "." || name == ".." || name != filepath.Base(name) || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("%q is not a first-level name", name)
	}
	return nil
}

// Discard removes a link this operation just created, for rolling back when
// a later step fails. It goes through the source handle so only the link
// entry goes and its target is never touched.
func Discard(source, name string) error {
	root, err := sourcefs.Open(source)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.Unlink(name)
}
