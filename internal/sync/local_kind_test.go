package sync

import (
	"os"
	"path/filepath"
	"testing"
)

// localKindFixture builds a target folder holding one entry of each kind the
// classifier tells apart, and returns the target and source paths.
func localKindFixture(t *testing.T) (target, source string) {
	t.Helper()
	tmp := t.TempDir()
	source = filepath.Join(tmp, "source")
	target = filepath.Join(tmp, "target")
	other := filepath.Join(tmp, "other-tool")

	skill := func(dir string) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: x\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := func(dest, name string) {
		if err := os.Symlink(dest, filepath.Join(target, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}

	skill(filepath.Join(source, "synced"))
	skill(filepath.Join(other, "ext"))
	skill(filepath.Join(other, "made-here"))
	if err := os.MkdirAll(filepath.Join(other, "no-skill"), 0o755); err != nil {
		t.Fatal(err)
	}

	skill(filepath.Join(target, "mine"))
	skill(filepath.Join(target, ".hidden"))
	if err := os.MkdirAll(filepath.Join(target, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "readme.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	link(filepath.Join(source, "synced"), "synced")
	link(filepath.Join(other, "ext"), "from-tool")
	link(filepath.Join(other, "no-skill"), "tool-folder")
	link(filepath.Join(other, "gone"), "broken")
	link(filepath.Join(other, "made-here"), "recorded")

	m := &Manifest{Managed: map[string]string{"recorded": "symlink"}}
	for _, name := range []string{"gone", "reincluded", "copied"} {
		dir := filepath.Join(target, name)
		skill(dir)
		if name == "reincluded" {
			if err := os.WriteFile(filepath.Join(dir, ".DS_Store"), []byte("finder"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		sum, err := DirChecksum(dir)
		if err != nil {
			t.Fatal(err)
		}
		m.Managed[name] = sum
	}
	if err := os.WriteFile(filepath.Join(target, "copied", "SKILL.md"), []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(target, "gone", "__pycache__")
	if err := os.Mkdir(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "x.pyc"), []byte("cache"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(target, m); err != nil {
		t.Fatal(err)
	}
	return target, source
}

func TestClassifyLocal(t *testing.T) {
	target, source := localKindFixture(t)
	manifest, _ := ReadManifest(target)

	tests := []struct {
		name  string
		merge LocalKind
		copy  LocalKind
	}{
		{"mine", LocalSkill, LocalSkill},
		{"gone", NotLocal, NotLocal},
		{"reincluded", NotLocal, NotLocal},
		{"copied", LocalSkill, NotLocal},
		{".hidden", NotLocal, NotLocal},
		{"notes", NotLocal, NotLocal},
		{"readme.txt", NotLocal, NotLocal},
		{"synced", NotLocal, NotLocal},
		{"from-tool", ForeignSkill, ForeignSkill},
		{"tool-folder", NotLocal, NotLocal},
		{"broken", NotLocal, NotLocal},
		{"recorded", NotLocal, NotLocal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClassifyLocal(target, tt.name, source, "merge", manifest); got != tt.merge {
				t.Errorf("merge: got %v, want %v", got, tt.merge)
			}
			if got := ClassifyLocal(target, tt.name, source, "copy", manifest); got != tt.copy {
				t.Errorf("copy: got %v, want %v", got, tt.copy)
			}
		})
	}
}

// The local count a target page shows is the number of skills collect lists.
func TestLocalCountMatchesCollect(t *testing.T) {
	target, source := localKindFixture(t)
	writeAnalyzeSkill(t, target, "mlops/axolotl", "nested")
	for mode, check := range map[string]func(string, string) (TargetStatus, int, int){
		"merge": func(target, source string) (TargetStatus, int, int) {
			return CheckStatusMerge(target, source)
		},
		"copy": CheckStatusCopy,
	} {
		skills, err := FindLocalSkills(target, source, mode)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, local := check(target, source); local != len(skills) {
			t.Errorf("%s: count %d, collect lists %d (%v)", mode, local, len(skills), skills)
		}
	}
}
