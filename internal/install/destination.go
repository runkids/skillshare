package install

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

const (
	CodeDestInsideTrackedRepo = "dest_inside_tracked_repo"
	CodeInvalidDest           = "invalid_dest"
	CodeLinkedFolder          = "linked_folder"
	CodeDestIsSkill           = "dest_is_skill"
)

// DestinationError identifies a group that cannot accept a skill.
type DestinationError struct {
	Code string
	Msg  string
}

func (e *DestinationError) Error() string {
	return fmt.Sprintf("%s (%s)", e.Msg, e.Code)
}

// CheckTrackedDestination rejects a group inside a tracked checkout.
func CheckTrackedDestination(sourceDir, dest string, follow *sourcewalk.Follow) *DestinationError {
	if repo, ok := TrackedAncestor(sourceDir, dest+"/x", follow); ok {
		return &DestinationError{CodeDestInsideTrackedRepo, fmt.Sprintf("destination %q is inside the tracked repo %s", dest, repo)}
	}
	return nil
}

// WalkDestination checks each ancestor after tracked and typed path checks.
func WalkDestination(sourceDir, dest string, installing bool) *DestinationError {
	prefix := ""
	for _, seg := range strings.Split(dest, "/") {
		prefix = path.Join(prefix, seg)
		abs := filepath.Join(sourceDir, filepath.FromSlash(prefix))
		info, err := os.Lstat(abs)
		linked := err == nil && utils.IsLinkMode(abs, info.Mode())
		switch {
		case err != nil:
			return nil // the rest does not exist yet
		case linked && !installing:
			return &DestinationError{CodeLinkedFolder, fmt.Sprintf("destination %q is below the source link %s", dest, prefix)}
		case linked:
		case !info.IsDir():
			return &DestinationError{CodeInvalidDest, fmt.Sprintf("destination %q: %s is a file", dest, prefix)}
		}
		if _, err := os.Stat(filepath.Join(abs, "SKILL.md")); err == nil {
			return &DestinationError{CodeDestIsSkill, fmt.Sprintf("destination %q is inside the skill %s", dest, prefix)}
		}
	}
	return nil
}

// CheckGroup checks an optional install group before any directory is created.
func CheckGroup(sourceDir, group string, follow *sourcewalk.Follow) error {
	if refusal := checkDeclaredGroup(sourceDir, filepath.ToSlash(filepath.Clean(group)), follow); refusal != nil {
		return refusal
	}
	return nil
}

func checkDeclaredGroup(sourceDir, group string, follow *sourcewalk.Follow) *DestinationError {
	if group == "." {
		return nil
	}
	if refusal := CheckTrackedDestination(sourceDir, group, follow); refusal != nil {
		return refusal
	}
	return WalkDestination(sourceDir, group, true)
}
