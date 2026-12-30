package main

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/plugin"
)

// Unpacked plugins must stop at the level skill installs stop at.
func TestUnpackUsesTheInstallThreshold(t *testing.T) {
	for _, tc := range []struct{ name, global, project, wantGlobal, wantProject string }{
		{"nothing set", "", "", "CRITICAL", "CRITICAL"},
		{"profile only", "audit:\n  profile: strict\n", "audit:\n  profile: strict\n", "HIGH", "HIGH"},
		{"project inherits the threshold", "audit:\n  block_threshold: MEDIUM\n", "", "MEDIUM", "MEDIUM"},
		{"project inherits the profile", "audit:\n  profile: strict\n", "", "HIGH", "HIGH"},
		{"project keeps its own", "audit:\n  block_threshold: HIGH\n", "audit:\n  block_threshold: CRITICAL\n", "HIGH", "CRITICAL"},
		{"threshold wins over profile", "audit:\n  block_threshold: CRITICAL\n  profile: strict\n", "", "CRITICAL", "CRITICAL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfgPath, _, stateDir := setupGlobalBundleHome(t, tc.global)
			root := t.TempDir()
			projectCfg := config.ProjectConfigPath(root)
			if err := os.MkdirAll(filepath.Dir(projectCfg), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(projectCfg, []byte("targets: [claude]\n"+tc.project), 0o644); err != nil {
				t.Fatal(err)
			}

			for _, scope := range []struct {
				mode       runMode
				root, path string
				want       string
			}{{modeGlobal, "", cfgPath, tc.wantGlobal}, {modeProject, root, projectCfg, tc.wantProject}} {
				svc, err := bundleServiceFromScope(scope.mode, scope.root)
				if err != nil {
					t.Fatal(err)
				}
				if svc.AuditThreshold != scope.want {
					t.Errorf("unpack in %q: threshold %q, want %q", scope.root, svc.AuditThreshold, scope.want)
				}
				svc = bundleServiceFromPluginService(&plugin.Service{ConfigPath: scope.path, StateDir: stateDir, ProjectRoot: scope.root})
				if svc.AuditThreshold != scope.want {
					t.Errorf("plugin update in %q: threshold %q, want %q", scope.root, svc.AuditThreshold, scope.want)
				}
			}
		})
	}
}
