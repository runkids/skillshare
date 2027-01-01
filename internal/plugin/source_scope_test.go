package plugin

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// sparseFile makes a file that counts toward the size limit without using the disk.
func sparseFile(t *testing.T, path string, size int64) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(size); err != nil {
		t.Fatal(err)
	}
}

func TestInspectRejectsOversizedManifestBeforeParsing(t *testing.T) {
	root := t.TempDir()
	sparseFile(t, filepath.Join(root, "package.json"), maxSourceBytes+1)
	if _, err := inspect(root); !errors.Is(err, errSourceTooLarge) {
		t.Fatalf("expected size error, got %v", err)
	}
}

func TestScopedPayloadCountsDirectoriesAndLinks(t *testing.T) {
	root := t.TempDir()
	writePluginFile(t, root, "pkg/file", "hello")
	if err := os.Symlink("file", filepath.Join(root, "pkg", "link")); err != nil {
		t.Fatal(err)
	}
	_, _, files, err := hashPayload(root, map[string]bool{"pkg": true})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{".", "pkg", filepath.Join("pkg", "link")} {
		if size, ok := files[path]; !ok || size != 0 {
			t.Errorf("missing zero-byte entry for %s: %v", path, files)
		}
	}
}

func TestOversizedMarketplaceInstallsOnlyTheSelectedPackage(t *testing.T) {
	root := t.TempDir()
	entry := func(name string) string { return `{"name":"` + name + `","source":"./apps/` + name + `"}` }
	writePluginFile(t, root, ".claude-plugin/marketplace.json", `{"name":"mono","plugins":[`+entry("small")+`,`+entry("big")+`,`+entry("first")+`,`+entry("second")+`,`+entry("missing")+`,{"name":"escape","source":"../escape"}]}`)
	for _, name := range []string{"small", "big", "first", "second"} {
		writePluginFile(t, root, "apps/"+name+"/.claude-plugin/plugin.json", `{"name":"`+name+`","version":"1"}`)
		writePluginFile(t, root, "apps/"+name+"/skills/demo/SKILL.md", "hello")
	}
	writePluginFile(t, root, "shared/note.md", "shared")
	if err := os.Symlink("../../shared/note.md", filepath.Join(root, "apps", "small", "note.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../..", filepath.Join(root, "apps", "small", "back")); err != nil {
		t.Fatal(err)
	}
	sparseFile(t, filepath.Join(root, "unrelated", "video.bin"), maxSourceBytes+1)
	sparseFile(t, filepath.Join(root, "apps", "big", "asset.bin"), maxSourceBytes+1)
	sparseFile(t, filepath.Join(root, "apps", "first", "asset.bin"), maxSourceBytes*3/5)
	sparseFile(t, filepath.Join(root, "apps", "second", "asset.bin"), maxSourceBytes*3/5)

	d, err := Discover(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	problems := map[string]bool{}
	for _, c := range d.Candidates {
		problems[c.Name] = c.Problem != ""
	}
	for name, blocked := range map[string]bool{"small": false, "big": true, "first": false, "second": false, "missing": true, "escape": true} {
		if got, ok := problems[name]; !ok || got != blocked {
			t.Errorf("%s: blocked=%v, listed=%v", name, got, ok)
		}
	}
	if err := d.selectionWithinLimits([]string{"first", "second"}); err == nil {
		t.Error("aggregate selection over the limit accepted")
	}

	agents := &fakeAgents{version: "1"}
	s := agents.service(t)
	request := Request{Action: "add", Source: root, Plugin: "small", Targets: []string{"claude"}}
	applyPluginRequest(t, s, request)
	matches, err := filepath.Glob(filepath.Join(s.managedRoot(), "*", "content"))
	if err != nil || len(matches) != 1 {
		matches, err = filepath.Glob(filepath.Join(s.managedRoot(), "*", "*", "content"))
	}
	if err != nil || len(matches) != 1 {
		t.Fatalf("snapshot not found: %v %v", matches, err)
	}
	for path, want := range map[string]bool{"apps/small/skills/demo/SKILL.md": true, "shared/note.md": true, "apps/small/note.md": true, "unrelated": false, "apps/big": false, "apps/first": false} {
		if _, err := os.Stat(filepath.Join(matches[0], path)); (err == nil) != want {
			t.Errorf("%s in snapshot: %v", path, err)
		}
	}

	if !copyUnchanged(filepath.Dir(matches[0])) {
		t.Error("an unedited copy of one package counts as changed, so prune would keep it")
	}

	// Unrelated changes leave the package's digest alone; its own, including through a link, do not.
	check := func(want string) {
		t.Helper()
		p, err := s.Preview(context.Background(), Request{Action: "check"})
		if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != want {
			t.Fatalf("check: want %s, got %+v %v", want, p, err)
		}
	}
	writePluginFile(t, root, "unrelated/new.txt", "new")
	check("noop")
	writePluginFile(t, root, "shared/note.md", "changed")
	check("update-available")

	request.Plugin = "big"
	if p, err := s.Preview(context.Background(), request); err == nil && !p.Blocked {
		t.Fatalf("oversized plugin accepted: %+v", p.Changes)
	}
}

func TestOversizedRootPluginIsRefused(t *testing.T) {
	root := fixture(t)
	sparseFile(t, filepath.Join(root, "asset.bin"), maxSourceBytes+1)
	if _, err := Discover(context.Background(), root); err == nil {
		t.Fatal("oversized root plugin accepted")
	}
}
