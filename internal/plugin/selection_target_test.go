package plugin

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Issue #1170: enable and disable only toggle a binding the package has. A target it has
// none for fails, naming how to add one, instead of saving nothing and succeeding.
func TestSelectionRejectsATargetWithoutABinding(t *testing.T) {
	for _, tc := range []struct {
		action  string
		targets []string
		key     string
		message string
	}{
		{"enable", []string{"codex"}, "plugins.error.enableTargetMissing", "review has no codex binding; add it with skillshare plugin add %s --name review --target codex --plugin demo -g"},
		{"enable", []string{"claude", "codex"}, "plugins.error.enableTargetMissing", "review has no codex binding"},
		{"disable", []string{"codex"}, "plugins.error.disableTargetMissing", "review has no codex binding; there is nothing to disable"},
	} {
		t.Run(tc.action+"/"+strings.Join(tc.targets, ","), func(t *testing.T) {
			s := (&fakeAgents{}).service(t)
			source := fixture(t)
			writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    review:\n      source: "+source+"\n      plugin: demo\n      bindings:\n        claude: {}\n")
			same := unchanged(t, s.ConfigPath)
			_, err := s.Preview(context.Background(), Request{Action: tc.action, Name: "review", Targets: tc.targets})
			if key, _ := ErrorKey(err); key != tc.key || !strings.Contains(err.Error(), strings.ReplaceAll(tc.message, "%s", source)) {
				t.Fatalf("error = %v (key %q), want %q: %s", err, key, tc.key, tc.message)
			}
			same()
		})
	}
}

// A package whose source is recorded only on its bindings names that source, quoted so the
// command can be pasted; a project plugin names the project scope.
func TestEnableNamesABindingSourceAndTheProjectScope(t *testing.T) {
	s := (&fakeAgents{}).service(t)
	s.ProjectRoot = filepath.Join(filepath.Dir(s.ConfigPath), "project")
	s.ConfigPath = filepath.Join(s.ProjectRoot, ".skillshare", "config.yaml")
	source := filepath.Join(t.TempDir(), "plugins(v2)")
	if err := os.CopyFS(source, os.DirFS(fixture(t))); err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    review:\n      bindings:\n        claude: {source: '"+source+"', plugin: demo}\n")
	_, err := s.Preview(context.Background(), Request{Action: "enable", Name: "review", Targets: []string{"codex"}})
	if want := "add it with skillshare plugin add '" + source + "' --name review --target codex --plugin demo -p"; err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

// A package imported from an Agent records no source, so the command leaves it to the user.
func TestEnableLeavesAnUnrecordedSourceToTheUser(t *testing.T) {
	s := (&fakeAgents{}).service(t)
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    review:\n      bindings:\n        claude: {imported: true, sync: true}\n")
	_, err := s.Preview(context.Background(), Request{Action: "enable", Name: "review", Targets: []string{"codex"}})
	if want := "add it with skillshare plugin add <source> --name review --target codex -g"; err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

// add takes no plugin selector with an npm source, so the command names none even when the
// OMP binding records one.
func TestEnableNamesNoPluginForAnNpmSource(t *testing.T) {
	s := (&fakeAgents{}).service(t)
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    omp-tool:\n      bindings:\n        omp: {source: 'npm:omp-tool', plugin: omp-tool}\n")
	_, err := s.Preview(context.Background(), Request{Action: "enable", Name: "omp-tool", Targets: []string{"pi"}})
	if want := "add it with skillshare plugin add npm:omp-tool --name omp-tool --target pi -g"; err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

// OMP takes a plugin selector with an npm source, choosing one of the package's plugins, so the
// command for an OMP binding keeps the one the package records.
func TestEnableKeepsTheNpmPluginSelectorForOMP(t *testing.T) {
	s, _, _ := ompNpmFixture(t, false)
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    omp-tool:\n      source: 'npm:omp-tool'\n      plugin: omp-tool\n      bindings:\n        pi: {}\n")
	_, err := s.Preview(context.Background(), Request{Action: "enable", Name: "omp-tool", Targets: []string{"omp"}})
	if want := "add it with skillshare plugin add npm:omp-tool --name omp-tool --target omp --plugin omp-tool -g"; err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
	if _, err := s.Preview(context.Background(), Request{Action: "add", Source: "npm:omp-tool", Name: "omp-tool", Plugin: "omp-tool", Targets: []string{"omp"}}); err != nil {
		t.Fatalf("the suggested add fails: %v", err)
	}
}
