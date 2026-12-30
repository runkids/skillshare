package install

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/testutil"
)

func TestInstallFromConfig_FolderWithoutRecord(t *testing.T) {
	keepLineEndings(t)
	for name, tc := range map[string]struct {
		have               string
		opts               InstallOptions
		pinned, tracked    bool
		recorded           bool
		installed, skipped int
	}{
		"same":            {have: cleanSkill, installed: 1},
		"edited":          {have: cleanSkill + "mine\n", skipped: 1},
		"committed":       {have: cleanSkill, opts: InstallOptions{Committed: func(string) bool { return true }}, skipped: 1},
		"dry run":         {have: cleanSkill, opts: InstallOptions{DryRun: true}, skipped: 1},
		"pinned, same":    {have: cleanSkill, opts: InstallOptions{Update: true}, pinned: true, installed: 1},
		"pinned, another": {have: cleanSkill + "mine\n", opts: InstallOptions{Update: true}, pinned: true},
		"pinned, forced":  {have: cleanSkill + "mine\n", opts: InstallOptions{Force: true}, pinned: true, installed: 1},
		"tracked":         {have: cleanSkill, tracked: true, skipped: 1},
		"recorded":        {have: cleanSkill, recorded: true, skipped: 1},
	} {
		t.Run(name, func(t *testing.T) {
			remote := configGroupRemote(t, map[string]string{"demo/SKILL.md": cleanSkill}, nil)
			source := fileURL(remote) + "//demo"
			ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}, skills: []SkillEntryDTO{{Name: "demo", Source: source, Tracked: tc.tracked}}}
			writeTree(t, ctx.dir, map[string]string{"demo/SKILL.md": tc.have})
			tc.opts.Quiet = true
			if tc.pinned {
				commit := testutil.RunGit(t, remote, "rev-parse", "HEAD")
				tc.opts.Lock = &Lock{Skills: map[string]LockEntry{"demo": {Source: source, Commit: commit}}}
			}
			if tc.recorded {
				store := NewMetadataStore()
				store.Set("demo", &MetadataEntry{Source: source})
				if err := store.Save(ctx.dir); err != nil {
					t.Fatal(err)
				}
				tc.opts.StopBatch = func() bool { t.Error("worked on a recorded skill"); return false }
			}
			result, err := InstallFromConfig(ctx, tc.opts)
			failed := 1 - tc.installed - tc.skipped
			if err != nil || result.Installed != tc.installed || result.Skipped != tc.skipped || len(result.FailedSkills) != failed {
				t.Errorf("installed %d, skipped %d, failed %v, %v", result.Installed, result.Skipped, result.FailedSkills, err)
			}
			if got := LoadMetadataOrNew(ctx.dir).Has("demo"); got != (tc.recorded || tc.installed == 1) {
				t.Errorf("recorded = %v", got)
			}
			want := tc.have
			if tc.opts.Force {
				want = cleanSkill
			}
			if data, err := os.ReadFile(filepath.Join(ctx.dir, "demo", "SKILL.md")); err != nil || string(data) != want {
				t.Errorf("file = %q, %v", data, err)
			}
		})
	}
}

func TestInstallFromConfig_StopsWithTheServer(t *testing.T) {
	setSaveInterval(t, 0)
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}}
	for _, name := range []string{"one", "two", "three"} {
		ctx.skills = append(ctx.skills, localConfigSkill(t, name, cleanSkill))
	}
	stop := func() bool { return LoadMetadataOrNew(ctx.dir).Has("one") }
	result, err := InstallFromConfig(ctx, InstallOptions{Quiet: true, StopBatch: stop})
	if !errors.Is(err, ErrStopping) || result.Installed != 1 || len(LoadMetadataOrNew(ctx.dir).Entries) != 1 {
		t.Errorf("installed %d, %v, want 1 and stopping", result.Installed, err)
	}
}

// The folder has the same skill, but the audit of its source blocks it.
func TestInstallFromConfig_BlockedFolderWithoutRecordFails(t *testing.T) {
	skill := localConfigSkill(t, "demo", flaggedSkill)
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}, skills: []SkillEntryDTO{skill}}
	writeTree(t, ctx.dir, map[string]string{"demo/SKILL.md": flaggedSkill})
	result, err := InstallFromConfig(ctx, InstallOptions{Quiet: true, AuditThreshold: audit.SeverityHigh})
	if err != nil || len(result.Failures) != 1 || !errors.Is(result.Failures[0].Err, audit.ErrBlocked) {
		t.Errorf("failures = %+v, %v, want blocked", result.Failures, err)
	}
}

func TestInstallFromConfig_BaselineOfEachRepository(t *testing.T) {
	setSaveInterval(t, time.Hour)
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}}
	ctx.skills = append(remoteConfigSkills(t, "a", "b", "c"), remoteConfigSkills(t, "d", "e", "f")...)
	if _, err := InstallFromConfig(ctx, InstallOptions{Quiet: true}); err != nil {
		t.Fatal(err)
	}
	store := LoadMetadataOrNew(ctx.dir)
	for _, name := range []string{"a", "d"} {
		entry := store.Get(name)
		if entry == nil {
			t.Fatalf("no record for %s", name)
		}
		if baseline := store.Baseline(entry.RepoURL, entry.Branch); baseline == nil || len(baseline.Skills) != 3 {
			t.Errorf("baseline of %s = %+v, want its 3 skills", name, baseline)
		}
	}
}
