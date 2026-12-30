package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func skillBody(name string) string {
	return "---\nname: " + name + "\ndescription: d\n---\n# " + name + "\n"
}

// More than two full batches: the first save succeeds and the second one fails
// while items remain, however fast the machine is.
const stoppedBatchSize = 105

// failSecondSave makes every save of root's records after the first one fail,
// and returns the records the first one wrote.
func failSecondSave(t *testing.T, root string) func() *install.MetadataStore {
	t.Helper()
	var saved *install.MetadataStore
	newMetadataBatch = func(dir string, opts install.MetadataBatchOptions) *install.MetadataBatch {
		flushed := opts.OnFlush
		opts.OnFlush = func() {
			if flushed != nil {
				flushed()
			}
			if saved == nil {
				saved = install.LoadMetadataOrNew(root)
				writeTestFile(t, root, install.MetadataFileName, "not json")
			}
		}
		return install.NewMetadataBatch(dir, opts)
	}
	t.Cleanup(func() { newMetadataBatch = install.NewMetadataBatch })
	return func() *install.MetadataStore {
		t.Helper()
		if saved == nil {
			t.Fatal("no record was saved during the batch")
		}
		return saved
	}
}

// localRepo commits skills named name-0.. and returns the repository URL.
func localRepo(t *testing.T, dir, name string, n int) string {
	t.Helper()
	for i := range n {
		skill := fmt.Sprintf("%s-%d", name, i)
		writeTestFile(t, filepath.Join(dir, skill), "SKILL.md", skillBody(skill))
	}
	testutil.RunGit(t, dir, "init", "-q")
	testutil.ConfigureGitUser(t, dir)
	testutil.RunGit(t, dir, "add", ".")
	testutil.RunGit(t, dir, "commit", "-qm", "add")
	return "file://" + filepath.ToSlash(dir)
}

func TestInstallSelected_FailedSaveListsEveryItem(t *testing.T) {
	const n = stoppedBatchSize
	check := func(t *testing.T, summary installBatchSummary, saved *install.MetadataStore) {
		t.Helper()
		if summary.Err == nil || len(summary.InstalledSkills)+len(summary.FailedSkills) != n || len(summary.Failures) != len(summary.FailedSkills) {
			t.Fatalf("summary = %+v, want all %d items", summary, n)
		}
		for _, name := range summary.InstalledSkills {
			if !saved.Has(name) {
				t.Errorf("%s is reported installed without a record", name)
			}
		}
		if len(summary.InstalledSkills) == 0 {
			t.Error("the items saved before the failure are reported as failed")
		}
		if last := summary.Failures[len(summary.Failures)-1]; !errors.Is(last.Err, install.ErrNotAttempted) {
			t.Errorf("last item: %v, want not attempted", last.Err)
		}
	}

	t.Run("skills", func(t *testing.T) {
		src, root := t.TempDir(), t.TempDir()
		discovery := &install.DiscoveryResult{RepoPath: src, Source: &install.Source{Type: install.SourceTypeLocalPath, Path: src, Raw: src}}
		for i := range n {
			name := fmt.Sprintf("s-%d", i)
			writeTestFile(t, filepath.Join(src, name), "SKILL.md", skillBody(name))
			discovery.Skills = append(discovery.Skills, install.SkillInfo{Name: name, Path: name})
		}
		saved := failSecondSave(t, root)
		var summary installBatchSummary
		output := captureStdoutStderr(t, func() {
			summary = installSelectedSkills(discovery.Skills, discovery, &config.Config{Source: root}, install.InstallOptions{SourceDir: root})
		})
		check(t, summary, saved())
		if !strings.Contains(output, "not attempted: ") || !strings.Contains(output, "more") {
			t.Errorf("output does not name the skills left:\n%s", output)
		}
	})
	t.Run("agents", func(t *testing.T) {
		src, root := t.TempDir(), t.TempDir()
		discovery := &install.DiscoveryResult{RepoPath: src, Source: &install.Source{Type: install.SourceTypeLocalPath, Path: src, Raw: src}}
		for i := range n {
			name := fmt.Sprintf("a-%d", i)
			writeTestFile(t, src, name+".md", skillBody(name))
			discovery.Agents = append(discovery.Agents, install.AgentInfo{Name: name, Path: name + ".md", FileName: name + ".md"})
		}
		saved := failSecondSave(t, root)
		var summary installBatchSummary
		output := captureStdoutStderr(t, func() {
			summary = installSelectedAgents(discovery.Agents, discovery, root, install.InstallOptions{SourceDir: root})
		})
		check(t, summary, saved())
		if !strings.Contains(output, "not attempted: ") {
			t.Errorf("output does not name the agents left:\n%s", output)
		}
	})
	t.Run("agents beside skills", func(t *testing.T) {
		src, root := t.TempDir(), t.TempDir()
		discovery := &install.DiscoveryResult{RepoPath: src, Source: &install.Source{Type: install.SourceTypeLocalPath, Path: src, Raw: src}}
		for i := range n {
			name := fmt.Sprintf("a-%d", i)
			writeTestFile(t, src, name+".md", skillBody(name))
			discovery.Agents = append(discovery.Agents, install.AgentInfo{Name: name, Path: name + ".md", FileName: name + ".md"})
		}
		saved := failSecondSave(t, root)
		var summary installLogSummary
		var err error
		captureStdoutStderr(t, func() {
			err = installDiscoveredAgents(discovery, &config.Config{Source: t.TempDir(), AgentsSource: root}, install.InstallOptions{All: true}, &summary)
		})
		saved()
		if err == nil || len(summary.InstalledSkills)+len(summary.FailedSkills) != n {
			t.Errorf("summary = %+v, err = %v; want all %d agents", summary, err, n)
		}
	})
}

// A batch that stops in one repository lists every other skill once, those of
// other repositories and standalone skills included.
func TestBatchUpdate_StopListsEveryItem(t *testing.T) {
	root := t.TempDir()
	var targets []updateTarget
	for _, name := range []string{"a-0", "a-1", "b-0", "b-1", "solo"} {
		writeTestFile(t, filepath.Join(root, name), "SKILL.md", "# old")
		entry := &install.MetadataEntry{Source: t.TempDir(), Type: "local"}
		if name != "solo" {
			url := "https://example.com/" + name[:1]
			entry = &install.MetadataEntry{Source: url + "//" + name, Type: "git-https", RepoURL: url, Subdir: name}
		}
		targets = append(targets, updateTarget{name: name, path: filepath.Join(root, name), meta: entry})
	}
	calls := 0
	updateSkillsFromRepo = func(_, _ string, skills map[string]string, _ install.InstallOptions) (*install.BatchUpdateResult, error) {
		calls++
		res := &install.BatchUpdateResult{Results: map[string]*install.InstallResult{}, Errors: map[string]error{}, Current: map[string]bool{}}
		for subdir := range skills {
			if strings.HasSuffix(subdir, "-0") {
				res.Results[subdir] = &install.InstallResult{}
			} else {
				res.Errors[subdir] = install.NotAttempted(install.ErrInterrupted)
			}
		}
		res.NewUpstream = []install.NewUpstreamSkill{{Path: "new"}}
		return res, install.ErrInterrupted
	}
	defer func() { updateSkillsFromRepo = install.UpdateSkillsFromRepo }()

	var result updateResult
	var err error
	output := captureStdoutStderr(t, func() {
		result, err = executeBatchUpdate(&updateContext{sourcePath: root, opts: &updateOptions{force: true, discover: true}}, targets)
	})

	if err == nil || calls != 1 || result.updated != 1 || len(result.items) != len(targets) {
		t.Fatalf("calls = %d, items = %+v, err = %v; want one updated and all listed", calls, result.items, err)
	}
	for _, item := range result.items {
		if item.Status != "updated" && (item.Status != "failed" || !strings.HasPrefix(item.Error, "not attempted: ")) {
			t.Errorf("%s: %s %q, want not attempted", item.Name, item.Status, item.Error)
		}
	}
	if errors.Is(err, install.ErrInterrupted) {
		t.Errorf("err = %v, want it to say how to get the new skill", err)
	}
	if !strings.Contains(output, "4 skills not attempted: ") || strings.Count(output, "solo") != 1 {
		t.Errorf("output does not list what is left once:\n%s", output)
	}
}

// The baseline has moved, so every new skill without a record needs a hint.
func TestInstallNewUpstream_FailedSaveKeepsAHintForTheRest(t *testing.T) {
	root := t.TempDir()
	var all []install.NewUpstreamSkill
	for _, repo := range []string{"a", "b"} {
		url := localRepo(t, t.TempDir(), repo, stoppedBatchSize)
		for i := range stoppedBatchSize {
			all = append(all, install.NewUpstreamSkill{RepoURL: url, Path: fmt.Sprintf("%s-%d", repo, i)})
		}
	}
	uc := &updateContext{sourcePath: root, opts: &updateOptions{discover: true}, newUpstream: all}
	saved := failSecondSave(t, root)

	var result updateResult
	var err error
	captureStdoutStderr(t, func() { _, err = uc.reportUpstream(&result) })

	before := saved()
	if err == nil {
		t.Fatal("the failed save was not reported")
	}
	for _, n := range all {
		if hinted := slices.Contains(uc.newLeft, n); hinted == before.Has(n.Path) {
			t.Errorf("%s: hint = %t, recorded = %t", n.Path, hinted, before.Has(n.Path))
		}
	}
}

func TestInterruptedDiscover_SaysWhatAnotherRunDoes(t *testing.T) {
	left := []install.NewUpstreamSkill{{Path: "c"}}
	for _, tc := range []struct {
		name    string
		uc      updateContext
		err     error
		updates bool
		want    string
	}{
		{"new skills left", updateContext{newLeft: left}, install.ErrInterrupted, false, "install interrupted; " + installLeftHint},
		{"updates and new skills left", updateContext{newLeft: left}, install.ErrInterrupted, true, "install interrupted; run it again to finish the updates, and " + installLeftHint},
		{"nothing new left", updateContext{}, install.ErrInterrupted, true, install.ErrInterrupted.Error()},
		{"failed save", updateContext{newLeft: left}, os.ErrPermission, true, os.ErrPermission.Error()},
	} {
		tc.uc.opts = &updateOptions{discover: true}
		if got := tc.uc.discoverStopError(tc.err, tc.updates); got.Error() != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestInstallNewUpstream_InterruptKeepsAHintForTheRest(t *testing.T) {
	installUpstreamFromRepo = func(_ *updateContext, _, _ string, paths []string) ([]upstreamResult, error) {
		return []upstreamResult{{path: paths[0], item: updateJSONItem{Status: "installed"}}}, install.ErrInterrupted
	}
	defer func() { installUpstreamFromRepo = (*updateContext).installFromRepo }()
	uc := &updateContext{opts: &updateOptions{discover: true}, newUpstream: []install.NewUpstreamSkill{
		{RepoURL: "a", Path: "one"}, {RepoURL: "a", Path: "two"}, {RepoURL: "b", Path: "three"},
	}}
	var result updateResult
	var err error
	captureStdoutStderr(t, func() { _, err = uc.reportUpstream(&result) })
	if want := "install interrupted; " + installLeftHint; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if !slices.Equal(uc.newLeft, uc.newUpstream[1:]) {
		t.Errorf("left = %+v, want the two not installed", uc.newLeft)
	}
}

func TestPrintNotAttempted_NamesTheFirstTen(t *testing.T) {
	names := make([]string, 12)
	for i := range names {
		names[i] = fmt.Sprintf("s%02d", i)
	}
	output := captureStdoutStderr(t, func() { printNotAttempted(names, "skill") })
	if !strings.Contains(output, "12 skills not attempted: s00") || !strings.Contains(output, "s09, +2 more") {
		t.Errorf("output = %q", output)
	}
}

// Skills chosen from a list are recorded in the summary when the batch stops.
func TestAskAndInstallSkills_StopKeepsTheSummary(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	discovery := &install.DiscoveryResult{RepoPath: src, Source: &install.Source{Type: install.SourceTypeLocalPath, Path: src, Raw: src}}
	for i := range stoppedBatchSize {
		name := fmt.Sprintf("a-%d", i)
		writeTestFile(t, filepath.Join(src, name), "SKILL.md", skillBody(name))
		discovery.Skills = append(discovery.Skills, install.SkillInfo{Name: name, Path: name})
	}
	old := askWhichSkills
	defer func() { askWhichSkills = old }()
	askWhichSkills = func(skills []install.SkillInfo) ([]install.SkillInfo, error) { return skills, nil }
	saved := failSecondSave(t, root)
	var summary installLogSummary
	var err error
	captureStdoutStderr(t, func() {
		_, err = askAndInstallSkills(discovery.Skills, discovery, &config.Config{Source: root}, install.InstallOptions{SourceDir: root}, &summary)
	})
	if err == nil || len(summary.InstalledSkills) != len(saved().Entries) || len(summary.FailedSkills) != stoppedBatchSize-len(summary.InstalledSkills) {
		t.Errorf("installed %d, failed %d of %d, err %v", len(summary.InstalledSkills), len(summary.FailedSkills), stoppedBatchSize, err)
	}
}
