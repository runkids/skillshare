package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
)

func TestIgnoreAndUnignoreProjectSourceLink_Layouts(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(t *testing.T, root string) (source, wantGitignore, wantPattern string)
		skipIgnored bool
	}{
		{
			name: "default .skillshare/skills",
			setup: func(t *testing.T, root string) (string, string, string) {
				dir := filepath.Join(root, ".skillshare")
				src := filepath.Join(dir, "skills")
				if err := os.MkdirAll(src, 0755); err != nil {
					t.Fatal(err)
				}
				return src, filepath.Join(dir, ".gitignore"), "/skills/_team"
			},
		},
		{
			name: "visible skillshare/skills",
			setup: func(t *testing.T, root string) (string, string, string) {
				dir := filepath.Join(root, "skillshare")
				src := filepath.Join(dir, "skills")
				if err := os.MkdirAll(src, 0755); err != nil {
					t.Fatal(err)
				}
				return src, filepath.Join(dir, ".gitignore"), "/skills/_team"
			},
		},
		{
			name: "source at .skillshare root",
			setup: func(t *testing.T, root string) (string, string, string) {
				dir := filepath.Join(root, ".skillshare")
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				return dir, filepath.Join(dir, ".gitignore"), "/_team"
			},
		},
		{
			name: "custom source inside project root",
			setup: func(t *testing.T, root string) (string, string, string) {
				src := filepath.Join(root, "custom-skills")
				if err := os.MkdirAll(src, 0755); err != nil {
					t.Fatal(err)
				}
				return src, filepath.Join(root, ".gitignore"), "/custom-skills/_team"
			},
		},
		{
			name: "source at project root",
			setup: func(t *testing.T, root string) (string, string, string) {
				return root, filepath.Join(root, ".gitignore"), "/_team"
			},
		},
		{
			name: "external source outside project root",
			setup: func(t *testing.T, root string) (string, string, string) {
				return t.TempDir(), "", ""
			},
			skipIgnored: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			src, wantGI, wantPattern := tc.setup(t, root)

			giPath, err := IgnoreProjectSourceLink(root, src, "_team")
			if err != nil {
				t.Fatalf("IgnoreProjectSourceLink: %v", err)
			}
			if giPath != wantGI {
				t.Fatalf("gitignore path = %q, want %q", giPath, wantGI)
			}
			if tc.skipIgnored {
				if _, err := os.Stat(filepath.Join(root, ".gitignore")); !os.IsNotExist(err) {
					t.Fatalf("external source created project .gitignore: %v", err)
				}
				return
			}

			raw, err := os.ReadFile(wantGI)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), "\n"+wantPattern+"\n") {
				t.Fatalf(".gitignore missing %q:\n%s", wantPattern, raw)
			}
			if strings.Contains(string(raw), wantPattern+"/") {
				t.Fatalf(".gitignore wrote trailing slash for symlink:\n%s", raw)
			}

			if err := UnignoreProjectSourceLink(root, src, "_team", nil); err != nil {
				t.Fatalf("UnignoreProjectSourceLink: %v", err)
			}
			raw, err = os.ReadFile(wantGI)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(raw), "_team") {
				t.Fatalf(".gitignore still contains _team after unignore:\n%s", raw)
			}
		})
	}
}

func TestUnignoreProjectSourceLink_PreservesDeclaredExactSkill(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".skillshare")
	src := filepath.Join(dir, "skills")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := IgnoreProjectSourceLink(root, src, "_team"); err != nil {
		t.Fatal(err)
	}
	if err := install.UpdateGitIgnore(dir, "skills/_team/child"); err != nil {
		t.Fatal(err)
	}

	// Declared exact skill/tracked repo keeps its ignore rule on unlink.
	declaredExact := &ProjectConfig{
		Skills: []SkillEntry{{Name: "_team", Source: "https://example.invalid/team.git", Tracked: true}},
	}
	if err := UnignoreProjectSourceLink(root, src, "_team", declaredExact); err != nil {
		t.Fatal(err)
	}
	gi := filepath.Join(dir, ".gitignore")
	if ok, err := install.GitignoreContains(gi, "skills/_team"); err != nil || !ok {
		t.Fatalf("expected declared exact skill ignore rule to stay, got %v (%v)", ok, err)
	}

	// Declaring only a child skill inside the link still removes the link's own rule.
	declaredChild := &ProjectConfig{
		Skills: []SkillEntry{{Name: "child", Group: "_team", Source: "https://example.invalid/child.git"}},
	}
	if err := UnignoreProjectSourceLink(root, src, "_team", declaredChild); err != nil {
		t.Fatal(err)
	}
	if ok, err := install.GitignoreContains(gi, "skills/_team"); err != nil || ok {
		t.Fatalf("expected link rule removed when only child is declared, got %v (%v)", ok, err)
	}
	if ok, err := install.GitignoreContains(gi, "skills/_team/child"); err != nil || !ok {
		t.Fatalf("expected child ignore rule to stay, got %v (%v)", ok, err)
	}
}

func TestReconcileProjectSkills_ReignoresRestoredSourceLink(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".skillshare")
	src := filepath.Join(dir, "skills")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	if err := os.Symlink(target, filepath.Join(src, "_team")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(src, "plain"), 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &ProjectConfig{}
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()

	// Without restored names, reconcile does not force-ignore existing links.
	if err := ReconcileProjectSkills(root, cfg, store, src); err != nil {
		t.Fatal(err)
	}
	gi := filepath.Join(dir, ".gitignore")
	if ok, err := install.GitignoreContains(gi, "skills/_team"); err != nil || ok {
		t.Fatalf("unrestored reconcile unexpectedly ignored _team: %v (%v)", ok, err)
	}

	// Restoring a plain folder does not add a link rule.
	if err := ReconcileProjectSkills(root, cfg, store, src, "plain"); err != nil {
		t.Fatal(err)
	}
	if ok, err := install.GitignoreContains(gi, "skills/plain"); err != nil || ok {
		t.Fatalf("restoring plain folder unexpectedly ignored plain: %v (%v)", ok, err)
	}

	// Restoring the first-level source link re-adds /skills/_team without a trailing slash.
	if err := ReconcileProjectSkills(root, cfg, store, src, "_team"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(gi)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "\n/skills/_team\n") {
		t.Fatalf("restored link not added to .gitignore:\n%s", raw)
	}
}

func TestProjectSourceLinkLeavesLinkedIgnoreFileAlone(t *testing.T) {
	root := t.TempDir()
	other := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(other, []byte("mine\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(root, ".gitignore")); err != nil {
		t.Skip(err)
	}
	if _, err := IgnoreProjectSourceLink(root, root, "_team"); err == nil {
		t.Fatal("expected warning")
	}
	if err := UnignoreProjectSourceLink(root, root, "_team", nil); err == nil {
		t.Fatal("expected warning")
	}
	if got, err := os.ReadFile(other); err != nil || string(got) != "mine\n" {
		t.Fatalf("outside file: %q %v", got, err)
	}
}
