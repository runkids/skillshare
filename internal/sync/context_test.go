package sync

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCalcSkillContext_WithDescription(t *testing.T) {
	dir := t.TempDir()
	content := "---\nname: my-skill\ndescription: A helpful skill for testing\n---\n# My Skill\nBody content here"
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644)

	descChars, bodyChars, description, err := CalcSkillContext(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// "my-skill A helpful skill for testing" = 36 chars
	if descChars != 36 {
		t.Errorf("descChars: expected 36, got %d", descChars)
	}
	// "# My Skill\nBody content here" = 28 chars
	if bodyChars != 28 {
		t.Errorf("bodyChars: expected 28, got %d", bodyChars)
	}
	if description != "A helpful skill for testing" {
		t.Errorf("description: expected %q, got %q", "A helpful skill for testing", description)
	}
}

func TestCalcSkillContext_BOM(t *testing.T) {
	dir := t.TempDir()
	content := "\ufeff---\nname: my-skill\ndescription: A helpful skill\n---\n# My Skill"
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644)

	_, bodyChars, description, err := CalcSkillContext(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if description != "A helpful skill" || bodyChars != len("# My Skill") {
		t.Errorf("got description %q, bodyChars %d; want frontmatter split off the body", description, bodyChars)
	}
}

func TestCalcSkillContext_NoDescription(t *testing.T) {
	dir := t.TempDir()
	content := "---\nname: minimal\n---\n# Minimal\nJust body"
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644)

	descChars, bodyChars, description, err := CalcSkillContext(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if descChars != 7 {
		t.Errorf("descChars: expected 7 (name only), got %d", descChars)
	}
	if bodyChars == 0 {
		t.Errorf("bodyChars: expected > 0, got 0")
	}
	if description != "" {
		t.Errorf("description: expected empty, got %q", description)
	}
}

func TestCalcSkillContext_NoFrontmatter(t *testing.T) {
	dir := t.TempDir()
	content := "# No Frontmatter\nJust plain content"
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644)

	descChars, bodyChars, description, err := CalcSkillContext(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if descChars != 0 {
		t.Errorf("descChars: expected 0, got %d", descChars)
	}
	if bodyChars != 35 {
		t.Errorf("bodyChars: expected 35, got %d", bodyChars)
	}
	if description != "" {
		t.Errorf("description: expected empty, got %q", description)
	}
}

func TestCalcSkillContext_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(""), 0644)

	descChars, bodyChars, description, err := CalcSkillContext(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if descChars != 0 {
		t.Errorf("descChars: expected 0, got %d", descChars)
	}
	if bodyChars != 0 {
		t.Errorf("bodyChars: expected 0, got %d", bodyChars)
	}
	if description != "" {
		t.Errorf("description: expected empty, got %q", description)
	}
}

func TestCalcSkillContext_MultilineDescription(t *testing.T) {
	dir := t.TempDir()
	content := "---\nname: multi\ndescription: |\n  Line one\n  Line two\n---\n# Body"
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644)

	descChars, bodyChars, description, err := CalcSkillContext(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Must be > 5 ("multi") since description adds chars
	if descChars <= 5 {
		t.Errorf("descChars: expected > 5 for multiline description, got %d", descChars)
	}
	if bodyChars == 0 {
		t.Errorf("bodyChars: expected > 0, got 0")
	}
	if description == "" {
		t.Errorf("description: expected non-empty for multiline description")
	}
}

func TestCalcSkillContext_NoSkillMd(t *testing.T) {
	dir := t.TempDir()

	descChars, bodyChars, description, err := CalcSkillContext(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if descChars != 0 {
		t.Errorf("descChars: expected 0, got %d", descChars)
	}
	if bodyChars != 0 {
		t.Errorf("bodyChars: expected 0, got %d", bodyChars)
	}
	if description != "" {
		t.Errorf("description: expected empty, got %q", description)
	}
}

func TestCalcContextFromContent_ManualOnly(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"true", true},
		{"True", true},
		{`"true"`, true},
		{"false", false},
		{`"no"`, false},
		{"", false},
	} {
		fm := "---\nname: a\ndescription: b\n"
		if tc.value != "" {
			fm += "disable-model-invocation: " + tc.value + "\n"
		}
		sc, err := calcContextFromContent([]byte(fm + "---\nbody\n"))
		if err != nil {
			t.Fatalf("%q: %v", tc.value, err)
		}
		if sc.ManualOnly != tc.want || sc.Description != "b" {
			t.Errorf("%q: ManualOnly = %v, Description = %q; want %v", tc.value, sc.ManualOnly, sc.Description, tc.want)
		}
	}
}

func TestCalcContextFromContent_BodyLines(t *testing.T) {
	sc, err := calcContextFromContent([]byte("---\nname: a\n---\n\nline one\nline two\nline three\n"))
	if err != nil {
		t.Fatal(err)
	}
	if sc.BodyLines != 3 {
		t.Errorf("BodyLines = %d, want 3", sc.BodyLines)
	}
}
