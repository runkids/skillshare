package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestArchiveCLISelectionAndNoop(t *testing.T) {
	payload := testutil.ZIP(t, map[string]string{"SKILL.md": "# Root", "pack/one/SKILL.md": "# one", "pack/two/SKILL.md": "# two"})
	url := testutil.ServeZIP(t, &payload)
	root := t.TempDir()
	cfg := &config.Config{Source: root}
	source, _ := install.ParseSource(url + "/pack.zip")
	member, _ := install.ParseSource(url + "/pack.zip#skill=pack%2Ftwo")
	for _, opts := range []install.InstallOptions{{Skills: []string{"one", "pack"}}, {Name: "custom"}} {
		opts.Into, opts.SourceDir = "legal", root
		from := source
		if opts.Name != "" {
			from = member
		}
		if _, err := dispatchInstall(from, cfg, opts); err != nil {
			t.Fatal(err)
		}
	}
	// Each install path reports an unchanged ZIP as skipped, not installed.
	for _, tc := range []struct {
		name    string
		source  *install.Source
		opts    install.InstallOptions
		direct  bool
		skipped []string
	}{
		{"single-subdir", member, install.InstallOptions{Name: "custom", Into: "legal", SourceDir: root, Update: true}, false, []string{"custom"}},
		{"multi-selection", source, install.InstallOptions{Skills: []string{"one", "pack"}, Into: "legal", SourceDir: root, Update: true}, false, []string{"one", "pack"}},
		{"installed-name", member, install.InstallOptions{Name: "custom", Into: "legal", SourceDir: root, Update: true}, true, []string{"custom"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := dispatchInstall
			if tc.direct {
				run = handleDirectInstall
			}
			summary, err := run(tc.source, cfg, tc.opts)
			slices.Sort(summary.SkippedSkills)
			if err != nil || summary.SkillCount != 0 || len(summary.InstalledSkills) != 0 || !slices.Equal(summary.SkippedSkills, tc.skipped) {
				t.Fatalf("unchanged install = %+v %v, want skipped %v", summary, err, tc.skipped)
			}
		})
	}
	// An archive with one root skill takes the non-subdir discovery branch.
	payload = testutil.ZIP(t, map[string]string{"SKILL.md": "# Solo"})
	solo, _ := install.ParseSource(url + "/solo.zip")
	if _, err := dispatchInstall(solo, cfg, install.InstallOptions{SourceDir: root}); err != nil {
		t.Fatal(err)
	}
	summary, err := dispatchInstall(solo, cfg, install.InstallOptions{SourceDir: root, Update: true})
	if err != nil || summary.SkillCount != 0 || !slices.Equal(summary.SkippedSkills, []string{"solo"}) {
		t.Fatalf("unchanged single-root install = %+v %v", summary, err)
	}
}

func TestArchiveUpdateMergeKeepsLocalEdit(t *testing.T) {
	payload := testutil.ZIP(t, map[string]string{"SKILL.md": "# v1"})
	source, _ := install.ParseSource(testutil.ServeZIP(t, &payload) + "/pack.zip")
	root := t.TempDir()
	if _, err := dispatchInstall(source, &config.Config{Source: root}, install.InstallOptions{SourceDir: root}); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "pack", "SKILL.md")
	if err := os.WriteFile(file, []byte("# Mine"), 0600); err != nil {
		t.Fatal(err)
	}
	payload = testutil.ZIP(t, map[string]string{"SKILL.md": "# v2"})
	_, err := updateRegularSkill(&updateContext{sourcePath: root, opts: &updateOptions{merge: true}}, "pack")
	if got, _ := os.ReadFile(file); err == nil || string(got) != "# Mine" {
		t.Fatalf("update --merge on a ZIP skill: content %q, err %v", got, err)
	}
}
