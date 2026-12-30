package install

import (
	"path/filepath"

	"skillshare/internal/sourcewalk"
)

// FollowedCheckout also protects skills inside a followed Git checkout.
func FollowedCheckout(path string, follow *sourcewalk.Follow) string {
	for {
		target, ok := follow.Resolve(path)
		if !ok {
			return ""
		}
		if IsGitRepo(path) {
			return target
		}
		path = filepath.Dir(path)
	}
}
