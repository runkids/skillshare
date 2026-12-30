//go:build !windows

package install

import (
	"os"
	"path/filepath"
	"syscall"
)

// inheritGroup gives the temporary folder temp the group that a folder created
// in parent would get, as in a source shared through a setgid folder. The move
// into the source keeps it. It is best effort: without it the skill has the
// user's own group.
func inheritGroup(temp, parent string) {
	var st syscall.Stat_t
	for syscall.Stat(parent, &st) != nil {
		up := filepath.Dir(parent)
		if up == parent {
			return
		}
		parent = up
	}
	if os.Chown(temp, -1, int(st.Gid)) == nil && st.Mode&syscall.S_ISGID != 0 {
		_ = os.Chmod(temp, 0o700|os.ModeSetgid)
	}
}
