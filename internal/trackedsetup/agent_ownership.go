package trackedsetup

import (
	"fmt"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
)

// checkDeclaredAgentOwnership checks generated agent declarations before
// looking at the filesystem. A previous setup may have been approved but not
// synced yet, so its destination files need not exist as links yet.
func checkDeclaredAgentOwnership(cfg *config.Config, repo, targetDir string, names []string) error {
	targetDir = filepath.Clean(config.ExpandPath(targetDir))
	own := config.SetupName(repo) + "-"
	for _, extra := range cfg.Extras {
		if !extra.IsSetupAgent() || strings.HasPrefix(extra.Name, own) {
			continue
		}
		for _, target := range extra.Targets {
			dir := filepath.Clean(config.ExpandPath(target.Path))
			if dir != targetDir {
				continue
			}
			source := config.ExpandPath(extra.Source)
			managed, err := ssync.ManagedExtraTargetFiles(target, source, "")
			if err != nil {
				return fmt.Errorf("inspect tracked setup agent %q: %w", extra.Name, err)
			}
			for _, name := range names {
				if managed[name] {
					return fmt.Errorf("agent destination %s is already declared by tracked setup %q; detach it before enabling setup", filepath.Join(dir, name), extra.Name)
				}
			}
		}
	}
	return nil
}
