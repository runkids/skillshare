package sync

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
)

var filterTestFiles = []string{"draft.md", "guides/draft-2.md", "guides/setup.md", "images/logo.png", "index.md"}

func TestFilterExtraFiles_GitignoreSemantics(t *testing.T) {
	tests := []struct {
		name             string
		include, exclude []string
		want             []string
	}{
		{"no filters keeps all", nil, nil, filterTestFiles},
		{"bare name matches at any depth", []string{"setup.md"}, nil, []string{"guides/setup.md"}},
		{"glob without slash matches at any depth", nil, []string{"draft*"}, []string{"guides/setup.md", "images/logo.png", "index.md"}},
		{"trailing slash covers a folder", nil, []string{"images/"}, []string{"draft.md", "guides/draft-2.md", "guides/setup.md", "index.md"}},
		{"double star matches nested files", []string{"**/*.png"}, nil, []string{"images/logo.png"}},
		{"exclude applies after include", []string{"guides/"}, []string{"draft*"}, []string{"guides/setup.md"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilterExtraFiles(filterTestFiles, tt.include, tt.exclude)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnmatchedIncludes_ReportsPatternWithNoFile(t *testing.T) {
	unmatched := UnmatchedIncludes(filterTestFiles, []string{"index.md", "index.mdd", "!index.md"})

	if !slices.Equal(unmatched, []string{"index.mdd"}) {
		t.Errorf("unmatched = %v, want [index.mdd]", unmatched)
	}
}

func TestDiscoverExtraTargetFiles_AppliesTargetFilters(t *testing.T) {
	src, _ := setupExtrasTest(t, map[string]string{"index.md": "i", "draft.md": "d"})

	files, warnings, err := DiscoverExtraTargetFiles(src, "", config.ExtraTargetConfig{Include: []string{"*.md", "*.txt"}, Exclude: []string{"draft*"}})

	if err != nil || !slices.Equal(files, []string{"index.md"}) || !slices.Equal(warnings, []string{UnmatchedIncludeWarning("*.txt")}) {
		t.Errorf("got files %v, warnings %v, err %v", files, warnings, err)
	}
}

func filterTestExtra(tgt string, target config.ExtraTargetConfig) config.ExtraConfig {
	target.Path = tgt
	return config.ExtraConfig{Name: "docs", Targets: []config.ExtraTargetConfig{target}}
}

func TestRunExtraTargets_IncludeSyncsOnlyMatches(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"index.md": "i", "draft.md": "d"})

	run := RunExtraTargets(filterTestExtra(tgt, config.ExtraTargetConfig{Include: []string{"index.md"}}), src, runTestOptions())

	if r := run.Targets[0]; r.Err != nil || r.Result.Synced != 1 {
		t.Fatalf("expected one synced file, got %+v", r)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "draft.md")); !os.IsNotExist(err) {
		t.Errorf("draft.md must not be synced, lstat err = %v", err)
	}
}

func TestRunExtraTargets_NarrowedFilterPrunesMergeLinks(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"index.md": "i", "draft.md": "d"})
	RunExtraTargets(filterTestExtra(tgt, config.ExtraTargetConfig{}), src, runTestOptions())

	run := RunExtraTargets(filterTestExtra(tgt, config.ExtraTargetConfig{Exclude: []string{"draft*"}}), src, runTestOptions())

	if r := run.Targets[0]; r.Err != nil || r.Result.Pruned != 1 {
		t.Fatalf("expected the draft.md link pruned, got %+v", r)
	}
}

func TestRunExtraTargets_CopyKeepsFilteredOutFiles(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"index.md": "i", "draft.md": "d"})
	RunExtraTargets(filterTestExtra(tgt, config.ExtraTargetConfig{Mode: "copy"}), src, runTestOptions())

	RunExtraTargets(filterTestExtra(tgt, config.ExtraTargetConfig{Mode: "copy", Exclude: []string{"draft*"}}), src, runTestOptions())

	if _, err := os.Stat(filepath.Join(tgt, "draft.md")); err != nil {
		t.Errorf("copy mode must keep draft.md, stat err = %v", err)
	}
}

func TestRunExtraTargets_WarnsUnmatchedInclude(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"index.md": "i"})

	run := RunExtraTargets(filterTestExtra(tgt, config.ExtraTargetConfig{Include: []string{"index.mdd"}}), src, runTestOptions())

	if r := run.Targets[0]; !slices.Contains(r.Result.Warnings, UnmatchedIncludeWarning("index.mdd")) {
		t.Errorf("expected unmatched include warning, got %v", r.Result.Warnings)
	}
}

func TestCollectExtraFiles_SkipsFilteredOutFiles(t *testing.T) {
	src, tgt := setupExtrasTest(t, nil)
	os.WriteFile(filepath.Join(tgt, "draft.md"), []byte("d"), 0644)

	result, err := CollectExtraFiles(src, tgt, config.ExtraTargetConfig{Exclude: []string{"draft*"}}, ExtraSyncOptions{})

	if err != nil || result.Collected != 0 {
		t.Fatalf("expected nothing collected, got %+v, err %v", result, err)
	}
	if _, err := os.Stat(filepath.Join(src, "draft.md")); !os.IsNotExist(err) {
		t.Errorf("draft.md must stay out of the source, stat err = %v", err)
	}
}

func TestRunExtraTargets_DotfileFilterPrunesMergeLinks(t *testing.T) {
	files := map[string]string{"base": "a", "sub/.editorconfig": "b", "sub/editorconfig": "c", "other.md": "d"}
	src, tgt := setupExtrasTest(t, files)
	symlink(t, "base", filepath.Join(src, ".editorconfig"))
	files[".editorconfig"] = "a"
	opts := runTestOptions()
	opts.ProjectRoot = filepath.Dir(src)
	second := filepath.Join(opts.ProjectRoot, "second")
	// Older project syncs linked directly to the resolved file.
	old, err := filepath.Rel(second, filepath.Join(src, "base"))
	if err != nil {
		t.Fatal(err)
	}
	symlink(t, old, filepath.Join(second, ".editorconfig"))
	extra := filterTestExtra(tgt, config.ExtraTargetConfig{})
	extra.Targets = append(extra.Targets, config.ExtraTargetConfig{Path: second})
	RunExtraTargets(extra, src, opts)

	for _, dir := range []string{tgt, second} {
		link, err := os.Readlink(filepath.Join(dir, ".editorconfig"))
		if err != nil || filepath.IsAbs(link) || filepath.Join(dir, link) != filepath.Join(src, ".editorconfig") {
			t.Errorf("%s: expected relative link to source .editorconfig, got %q, error %v", dir, link, err)
		}
	}

	local := filepath.Join(tgt, ".local")
	writeFile(t, local, "keep")
	symlink(t, local, filepath.Join(tgt, ".mine"))
	symlink(t, filepath.Join(tgt, "missing"), filepath.Join(tgt, ".broken"))
	symlink(t, filepath.Join(src, "other.md"), filepath.Join(tgt, ".alias"))
	symlink(t, filepath.Join(src, ".editorconfig"), filepath.Join(tgt, "personal/.editorconfig"))
	symlink(t, filepath.Join(src, "sub/.editorconfig"), filepath.Join(tgt, "mine/.editorconfig"))
	extra.Targets[0].Exclude = []string{"*editorconfig"}
	run := RunExtraTargets(extra, src, opts)
	if r := run.Targets[0]; r.Err != nil || r.Result.Pruned != 3 {
		t.Fatalf("expected three editorconfig links pruned, got %+v", r)
	}
	for name := range files {
		if _, err := os.Readlink(filepath.Join(second, name)); err != nil {
			t.Error(err)
		}
		if name != "other.md" && name != "base" {
			if _, err := os.Lstat(filepath.Join(tgt, name)); !os.IsNotExist(err) {
				t.Errorf("%s should have been pruned, got %v", name, err)
			}
		}
	}

	extra.Targets[0].Exclude = nil
	RunExtraTargets(extra, src, opts)
	if err := os.Remove(filepath.Join(src, ".editorconfig")); err != nil {
		t.Fatal(err)
	}
	if n, errs := PruneExtraTarget(tgt, src, "merge"); n != len(files) || len(errs) != 0 {
		t.Fatalf("pruned %d, errors %v", n, errs)
	}
	for _, name := range []string{".local", ".mine", ".broken", ".alias", "personal/.editorconfig", "mine/.editorconfig"} {
		if _, err := os.Lstat(filepath.Join(tgt, name)); err != nil {
			t.Error(err)
		}
	}

	// A flattened merge leaves the nested source link at the target root.
	symlink(t, filepath.Join(src, "sub/.editorconfig"), filepath.Join(tgt, ".editorconfig"))
	if n, errs := PruneExtraTarget(tgt, src, "merge"); n != 1 || len(errs) != 0 {
		t.Fatalf("expected one flattened link pruned, got %d, errors %v", n, errs)
	}
	if _, err := os.Lstat(filepath.Join(tgt, ".editorconfig")); !os.IsNotExist(err) {
		t.Errorf("flattened .editorconfig should have been pruned, got %v", err)
	}
}
