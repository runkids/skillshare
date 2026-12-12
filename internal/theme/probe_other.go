//go:build !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd

package theme

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

// probeBackgroundWithTimeout asks lipgloss for the background. On Windows
// termenv sends no terminal query, so the answer comes back at once.
func probeBackgroundWithTimeout(time.Duration) (Mode, bool) {
	if lipgloss.HasDarkBackground() {
		return ModeDark, true
	}
	return ModeLight, true
}
