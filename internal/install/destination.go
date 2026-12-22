package install

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
	"skillshare/internal/validate"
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

// NormalizeDestination converts a typed path to the slash form used by move and install.
func NormalizeDestination(name string) string {
	name = strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	name = strings.TrimRight(name, "/")
	return strings.TrimPrefix(name, "./")
}

// CheckDestination checks the group and its ancestors. Installs leave link handling to sourcefs.
func CheckDestination(sourceDir, dest string, follow *sourcewalk.Follow, installing bool) (string, *DestinationError) {
	dest = NormalizeDestination(dest)
	if dest == "." {
		return "", nil
	}
	// A _ folder cannot be typed, so look for the checkout before validating:
	// the refusal then says what is wrong instead of what is not allowed.
	if repo, ok := TrackedAncestor(sourceDir, dest+"/x", follow); ok {
		return "", &DestinationError{CodeDestInsideTrackedRepo, fmt.Sprintf("destination %q is inside the tracked repo %s", dest, repo)}
	}
	if err := validate.IntoPath(dest); err != nil {
		return "", &DestinationError{CodeInvalidDest, fmt.Sprintf("invalid destination %q: %v", dest, err)}
	}
	prefix := ""
	for _, seg := range strings.Split(dest, "/") {
		prefix = path.Join(prefix, seg)
		abs := filepath.Join(sourceDir, filepath.FromSlash(prefix))
		info, err := os.Lstat(abs)
		linked := err == nil && utils.IsLinkMode(abs, info.Mode())
		switch {
		case err != nil:
			return dest, nil // the rest does not exist yet
		case linked && !installing:
			return "", &DestinationError{CodeLinkedFolder, fmt.Sprintf("destination %q is below the source link %s", dest, prefix)}
		case linked:
		case !info.IsDir():
			return "", &DestinationError{CodeInvalidDest, fmt.Sprintf("destination %q: %s is a file", dest, prefix)}
		}
		if _, err := os.Stat(filepath.Join(abs, "SKILL.md")); err == nil {
			return "", &DestinationError{CodeDestIsSkill, fmt.Sprintf("destination %q is inside the skill %s", dest, prefix)}
		}
	}
	return dest, nil
}

// CheckGroup checks an optional install group before any directory is created.
func CheckGroup(sourceDir, group string, follow *sourcewalk.Follow) error {
	if group != "" {
		if _, refusal := CheckDestination(sourceDir, group, follow, true); refusal != nil {
			return refusal
		}
	}
	return nil
}
