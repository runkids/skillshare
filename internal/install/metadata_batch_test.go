package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func makeMultiSkillRepo(t *testing.T, count int) string {
	t.Helper()
	repo := initTestRepo(t)
	for i := range count {
		dir := filepath.Join(repo, "skills", fmt.Sprintf("skill-%03d", i))
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		content := fmt.Sprintf("---\nname: skill-%03d\ndescription: test %d\n---\n# Skill %d\n", i, i, i)
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, fmt.Sprintf("add %d skills", count))
	return repo
}

// setSaveInterval replaces the time after which a batch saves.
func setSaveInterval(t *testing.T, d time.Duration) {
	t.Helper()
	old := maxSaveInterval
	maxSaveInterval = d
	t.Cleanup(func() { maxSaveInterval = old })
}

// A process that is killed must not lose the records of slow installs.
func TestMetadataBatch_SavesAfterTheInterval(t *testing.T) {
	setSaveInterval(t, 0)
	dir := t.TempDir()
	batch := NewMetadataBatch(dir, MetadataBatchOptions{})
	if err := batch.InstallOptions(InstallOptions{SourceDir: dir}).writeMeta(filepath.Join(dir, "one"), &SkillMeta{Source: "x"}); err != nil {
		t.Fatal(err)
	}
	if err := batch.FlushIfFull(); err != nil {
		t.Fatal(err)
	}
	if !LoadMetadataOrNew(dir).Has("one") {
		t.Error("the record was not saved once the interval had passed")
	}
}

func TestUpdateSkillsFromRepo_StopSavesAndLeavesTheRest(t *testing.T) {
	setSaveInterval(t, time.Hour)
	repo, root := makeMultiSkillRepo(t, 5), t.TempDir()
	targets := map[string]string{}
	for i := range 5 {
		name := fmt.Sprintf("skill-%03d", i)
		targets["skills/"+name] = filepath.Join(root, name)
	}
	asked := 0
	stop := func() bool { asked++; return asked > 2 }
	res, err := UpdateSkillsFromRepo(fileURL(repo), "", targets, InstallOptions{SourceDir: root, Update: true, Force: true, SkipAudit: true, StopBatch: stop})
	if !errors.Is(err, ErrStopping) || res == nil || len(res.Results) != 2 || len(res.Errors) != 3 {
		t.Fatalf("result = %+v, err = %v; want 2 updated and 3 left", res, err)
	}
	for subdir, err := range res.Errors {
		if !errors.Is(err, ErrNotAttempted) {
			t.Errorf("%s: %v, want not attempted", subdir, err)
		}
	}
	if got := len(LoadMetadataOrNew(root).Entries); got != 2 {
		t.Errorf("records = %d, want 2", got)
	}
}

func TestMetadataBatch_PeriodicFlushAndSingleBaseline(t *testing.T) {
	setSaveInterval(t, time.Hour)
	total := maxPendingRecords + 5
	repo := makeMultiSkillRepo(t, total)
	source, err := ParseSource("file://" + repo)
	if err != nil {
		t.Fatal(err)
	}
	discovery, err := DiscoverFromGit(source)
	if err != nil {
		t.Fatal(err)
	}
	defer CleanupDiscovery(discovery)

	sourceDir := t.TempDir()
	flushes := 0
	batch := NewMetadataBatch(sourceDir, MetadataBatchOptions{
		Discovery: discovery,
		OnFlush:   func() { flushes++ },
	})
	defer func() { _ = batch.Close() }()

	opts := batch.InstallOptions(InstallOptions{
		SourceDir: sourceDir,
		SkipAudit: true,
	})

	for i, skill := range discovery.Skills {
		destPath := filepath.Join(sourceDir, skill.Name)
		if _, err := InstallFromDiscovery(discovery, skill, destPath, opts); err != nil {
			t.Fatalf("install %s: %v", skill.Name, err)
		}
		if err := batch.FlushIfFull(); err != nil {
			t.Fatalf("FlushIfFull at %d: %v", i, err)
		}
		if i == maxPendingRecords-2 {
			// Before reaching maxPendingRecords, .metadata.json has not been flushed yet.
			if _, err := os.Stat(filepath.Join(sourceDir, MetadataFileName)); !os.IsNotExist(err) {
				t.Fatalf("expected no metadata flush before %d skills", maxPendingRecords)
			}
		}
		if i == maxPendingRecords-1 {
			// Right after reaching maxPendingRecords, all 50 records are persisted on disk.
			store := LoadMetadataOrNew(sourceDir)
			if len(store.Entries) != maxPendingRecords {
				t.Fatalf("entries after first flush = %d, want %d", len(store.Entries), maxPendingRecords)
			}
		}
	}

	if err := batch.Close(); err != nil {
		t.Fatalf("batch.Close: %v", err)
	}
	if flushes != 2 {
		t.Fatalf("flushes = %d, want 2 (1 full + 1 remainder)", flushes)
	}

	store := LoadMetadataOrNew(sourceDir)
	if len(store.Entries) != total {
		t.Fatalf("final entries = %d, want %d", len(store.Entries), total)
	}
	for _, skill := range discovery.Skills {
		entry := store.Get(skill.Name)
		if entry == nil {
			t.Fatalf("missing metadata entry for %s", skill.Name)
		}
		if entry.Version != discovery.CommitHash {
			t.Errorf("%s version = %q, want %q", skill.Name, entry.Version, discovery.CommitHash)
		}
		if entry.TreeHash == "" {
			t.Errorf("%s missing TreeHash", skill.Name)
		}
	}

	baseline := store.Baseline(source.CloneURL, source.Branch)
	if baseline == nil || len(baseline.Skills) != total {
		t.Fatalf("baseline = %+v, want %d skills", baseline, total)
	}
}

func TestMetadataBatch_FailedSaveDoesNotAdvanceFlushBoundary(t *testing.T) {
	dir := t.TempDir()
	flushed := false
	batch := NewMetadataBatch(dir, MetadataBatchOptions{OnFlush: func() { flushed = true }})
	opts := batch.InstallOptions(InstallOptions{SourceDir: dir})
	if err := opts.writeMeta(filepath.Join(dir, "one"), &SkillMeta{}); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, MetadataFileName), 0755); err != nil {
		t.Fatal(err)
	}
	if err := batch.Close(); err == nil || !batch.Halted() || flushed {
		t.Fatalf("close = %v, halted = %v, flushed = %v", err, batch.Halted(), flushed)
	}
}

func TestUpdateSkillsFromRepo_FailedFinalSaveKeepsEarlierResults(t *testing.T) {
	setSaveInterval(t, time.Hour)
	total := maxPendingRecords + 1
	repo, root := makeMultiSkillRepo(t, total), t.TempDir()
	targets := make(map[string]string, total)
	for i := range total {
		name := fmt.Sprintf("skill-%03d", i)
		targets["skills/"+name] = filepath.Join(root, name)
	}
	meta := filepath.Join(root, MetadataFileName)
	opts := InstallOptions{SourceDir: root, Update: true, Force: true, SkipAudit: true}
	opts.OnProgress = func(line string) {
		if strings.HasPrefix(line, fmt.Sprintf("%s%d/%d ", BatchUpdateProgressPrefix, total, total)) {
			// Only the last record is still buffered when progress reaches the end.
			if err := os.Rename(meta, meta+".saved"); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(meta, 0755); err != nil {
				t.Fatal(err)
			}
		}
	}
	res, err := UpdateSkillsFromRepo(fileURL(repo), "", targets, opts)
	if err == nil || res == nil || len(res.Results) != maxPendingRecords || len(res.Errors) != 1 {
		t.Fatalf("expected one failed record after a full saved batch, got %+v, %v", res, err)
	}
	for _, err := range res.Errors {
		if errors.Is(err, ErrNotAttempted) {
			t.Errorf("a copied skill was reported as %v", err)
		}
	}
}

func TestMetadataBatch_ZeroWritesLeavesStoreAndBaselineUntouched(t *testing.T) {
	repo := makeMultiSkillRepo(t, 2)
	source, err := ParseSource("file://" + repo)
	if err != nil {
		t.Fatal(err)
	}
	discovery, err := DiscoverFromGit(source)
	if err != nil {
		t.Fatal(err)
	}
	defer CleanupDiscovery(discovery)

	sourceDir := t.TempDir()
	batch := NewMetadataBatch(sourceDir, MetadataBatchOptions{Discovery: discovery})
	if err := batch.Close(); err != nil {
		t.Fatalf("batch.Close: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sourceDir, MetadataFileName)); !os.IsNotExist(err) {
		t.Fatalf("empty batch should not create %s", MetadataFileName)
	}
}

func TestMetadataBatch_DuplicateDestFlushesBeforeConflictCheck(t *testing.T) {
	repo := makeMultiSkillRepo(t, 2)
	source, err := ParseSource("file://" + repo)
	if err != nil {
		t.Fatal(err)
	}
	discovery, err := DiscoverFromGit(source)
	if err != nil {
		t.Fatal(err)
	}
	defer CleanupDiscovery(discovery)

	sourceDir := t.TempDir()
	batch := NewMetadataBatch(sourceDir, MetadataBatchOptions{Discovery: discovery})
	defer func() { _ = batch.Close() }()
	opts := batch.InstallOptions(InstallOptions{SourceDir: sourceDir, SkipAudit: true})

	dest := filepath.Join(sourceDir, "shared-name")
	if _, err := InstallFromDiscovery(discovery, discovery.Skills[0], dest, opts); err != nil {
		t.Fatalf("first install: %v", err)
	}
	// Same skill to same dest in the same unflushed batch must flush and see ErrSkipSameRepo.
	_, err = InstallFromDiscovery(discovery, discovery.Skills[0], dest, opts)
	if !errors.Is(err, ErrSkipSameRepo) {
		t.Fatalf("second install err = %v, want ErrSkipSameRepo", err)
	}
	// Different skill from the same repo targeting the same dest must conflict, not skip.
	_, err = InstallFromDiscovery(discovery, discovery.Skills[1], dest, opts)
	if err == nil || errors.Is(err, ErrSkipSameRepo) {
		t.Fatalf("conflicting subdir err = %v, want conflict error", err)
	}
}

func TestMetadataBatch_ReadOnlySnapshotWithExistingSkillInstallName(t *testing.T) {
	repo := makeMultiSkillRepo(t, 3)
	source, err := ParseSource("file://" + repo)
	if err != nil {
		t.Fatal(err)
	}
	discovery, err := DiscoverFromGit(source)
	if err != nil {
		t.Fatal(err)
	}
	defer CleanupDiscovery(discovery)

	sourceDir := t.TempDir()
	for _, skill := range discovery.Skills {
		dest := filepath.Join(sourceDir, "custom-"+skill.Name)
		if _, err := InstallFromDiscovery(discovery, skill, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
			t.Fatal(err)
		}
	}

	roOpts := NewMetadataBatch(sourceDir, MetadataBatchOptions{}).ReadOnlyOptions(InstallOptions{
		SourceDir: sourceDir,
		Update:    true,
	})
	var names []string
	for _, skill := range discovery.Skills {
		name, err := ExistingSkillInstallName(sourceDir, source, skill, roOpts)
		if err != nil {
			t.Fatalf("ExistingSkillInstallName(%s): %v", skill.Name, err)
		}
		names = append(names, name)
	}
	want := []string{"custom-skill-000", "custom-skill-001", "custom-skill-002"}
	if !slices.Equal(names, want) {
		t.Fatalf("resolved names = %v, want %v", names, want)
	}
}

func TestMetadataBatchDropsReplacedLoginAfterLastChunk(t *testing.T) {
	const clean, login = "https://example.org/skills.git", "https://example-user@example.org/skills.git"
	dir := t.TempDir()
	store := NewMetadataStore()
	store.Set("last", &MetadataEntry{Source: login + "/last", RepoURL: login, Subdir: "last"})
	store.SetBaseline(login, "", []string{"last"})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	discovery := &DiscoveryResult{Source: &Source{Type: SourceTypeGitHTTPS, CloneURL: clean}, upstreamDone: true, upstream: []string{"first", "last"}}
	batch := NewMetadataBatch(dir, MetadataBatchOptions{Discovery: discovery})
	opts := batch.InstallOptions(InstallOptions{SourceDir: dir})
	for _, name := range []string{"first", "last"} {
		if err := opts.writeMeta(filepath.Join(dir, name), &SkillMeta{Source: clean + "/" + name, RepoURL: clean, Subdir: name}); err != nil {
			t.Fatal(err)
		}
		if err := batch.Flush(); err != nil {
			t.Fatal(err)
		}
		got, err := LoadMetadata(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got.Baseline(clean, "") == nil || (got.Baseline(login, "") != nil) != (name == "first") {
			t.Fatalf("unexpected source baselines after writing %s", name)
		}
	}
}

// A batch can be told to stop while a skill is audited, before its copy.
func TestMetadataBatch_SkillInHandIsNotAttempted(t *testing.T) {
	batch := NewMetadataBatch(t.TempDir(), MetadataBatchOptions{Stop: func() bool { return true }})
	batch.Halted()
	if err := batch.beginCopy(); !errors.Is(err, ErrNotAttempted) || !errors.Is(err, ErrStopping) {
		t.Errorf("beginCopy = %v, want not attempted", err)
	}
}

// ui/src/lib/batchStop.ts reads these texts.
func TestBatchStopTexts(t *testing.T) {
	if got, want := NotAttempted(ErrStopping).Error(), "not attempted: skillshare is shutting down"; got != want {
		t.Errorf("stopping = %q, want %q", got, want)
	}
	stop := configStop{saveErr: errors.New("disk full")}
	if got, want := stop.err().Error(), "failed to save install metadata: disk full"; got != want {
		t.Errorf("failed save = %q, want %q", got, want)
	}
}
