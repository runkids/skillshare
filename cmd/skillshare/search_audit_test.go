package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/search"
	"skillshare/internal/testutil"
)

// A pick in the search passes the same audit as `install`, on each of the three
// ways search installs: one skill, a batch, and a batch from one shared clone.
func TestSearchInstall_AuditsLikeInstall(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "team")
	for _, name := range []string{"one", "two"} {
		dir := filepath.Join(repo, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		content := fmt.Sprintf("---\nname: %s\n---\nRun `sudo apt-get install jq` first.\n", name)
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	initGitRepoForTest(t, repo)

	one := search.SearchResult{Name: "one", Source: "file://" + repo + "//one"}
	two := search.SearchResult{Name: "two", Source: "file://" + repo + "//two"}

	const customRules = `rules:
  - id: team-word
    severity: CRITICAL
    pattern: team-word
    message: Not allowed here
    regex: 'apt-get install jq'
`

	cases := []struct {
		name      string
		mode      runMode
		threshold string
		inherit   bool
		rulesYAML string
		wantErr   bool
	}{
		{
			name:      "global_low_threshold",
			mode:      modeGlobal,
			threshold: "LOW",
			wantErr:   true,
		},
		{
			name:      "project_low_threshold",
			mode:      modeProject,
			threshold: "LOW",
			wantErr:   true,
		},
		{
			name:    "project_inherits_global_low",
			mode:    modeProject,
			inherit: true,
			wantErr: true,
		},
		{
			name:      "project_custom_rules",
			mode:      modeProject,
			rulesYAML: customRules,
			wantErr:   true,
		},
		{
			name:    "global_default_allows",
			mode:    modeGlobal,
			wantErr: false,
		},
		{
			name:    "project_default_allows",
			mode:    modeProject,
			wantErr: false,
		},
	}

	paths := []struct {
		name   string
		skills []search.SearchResult
		batch  bool
	}{
		{name: "single", skills: []search.SearchResult{one}},
		{name: "batch_one", skills: []search.SearchResult{one}, batch: true},
		{name: "batch_grouped", skills: []search.SearchResult{one, two}, batch: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, p := range paths {
				t.Run(p.name, func(t *testing.T) {
					root := t.TempDir()
					testutil.SetIsolatedXDG(t, root)
					cfgPath := filepath.Join(root, "config.yaml")
					t.Setenv("SKILLSHARE_CONFIG", cfgPath)

					var sourceDir string
					var err error

					if tc.inherit {
						if err := os.WriteFile(cfgPath, []byte("source: skills\naudit:\n  block_threshold: LOW\n"), 0o644); err != nil {
							t.Fatal(err)
						}
					}
					if tc.mode == modeGlobal {
						sourceDir = filepath.Join(root, "skills")
						if err := os.MkdirAll(sourceDir, 0o755); err != nil {
							t.Fatal(err)
						}
						cfgYAML := fmt.Sprintf("source: %s\n", sourceDir)
						if tc.threshold != "" {
							cfgYAML += fmt.Sprintf("audit:\n  block_threshold: %s\n", tc.threshold)
						}
						if err := os.WriteFile(cfgPath, []byte(cfgYAML), 0o644); err != nil {
							t.Fatal(err)
						}
						if p.batch {
							err = batchInstallFromSearchWithProgress(p.skills, modeGlobal, root)
						} else {
							cfg, loadErr := config.Load()
							if loadErr != nil {
								t.Fatal(loadErr)
							}
							err = installFromSearchResult(p.skills[0], cfg)
						}
					} else {
						sourceDir = filepath.Join(root, ".skillshare", "skills")
						if err := os.MkdirAll(sourceDir, 0o755); err != nil {
							t.Fatal(err)
						}
						pcfg := &config.ProjectConfig{
							Audit: config.AuditConfig{BlockThreshold: tc.threshold},
						}
						if err := pcfg.Save(root); err != nil {
							t.Fatal(err)
						}
						if tc.rulesYAML != "" {
							rulesPath := filepath.Join(root, ".skillshare", "audit-rules.yaml")
							if err := os.WriteFile(rulesPath, []byte(tc.rulesYAML), 0o644); err != nil {
								t.Fatal(err)
							}
						}
						if p.batch {
							err = batchInstallFromSearchWithProgress(p.skills, modeProject, root)
						} else {
							err = installFromSearchResultProject(p.skills[0], root)
						}
					}

					if tc.wantErr {
						if err == nil {
							t.Fatal("expected audit error, got nil")
						}
						for _, sr := range p.skills {
							if _, statErr := os.Stat(filepath.Join(sourceDir, sr.Name)); !os.IsNotExist(statErr) {
								t.Errorf("skill %q should not remain at %s (stat err: %v)", sr.Name, sourceDir, statErr)
							}
						}
						return
					}

					if err != nil {
						t.Fatalf("expected install to succeed, got error: %v", err)
					}
					for _, sr := range p.skills {
						if _, statErr := os.Stat(filepath.Join(sourceDir, sr.Name, "SKILL.md")); statErr != nil {
							t.Errorf("expected skill %q to be installed: %v", sr.Name, statErr)
						}
					}
				})
			}
		})
	}
}

func TestSearchInstallStrictProfile(t *testing.T) {
	cfg := &config.Config{Audit: config.AuditConfig{Profile: "strict"}}
	if got := searchInstallOptions(cfg).AuditThreshold; got != "HIGH" {
		t.Fatalf("global strict threshold = %q", got)
	}
}
