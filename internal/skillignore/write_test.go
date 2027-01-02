package skillignore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddPattern_CreatesFileIfMissing(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")

	if _, err := AddPattern(fp, "my-skill"); err != nil {
		t.Fatalf("AddPattern: %v", err)
	}

	data, err := os.ReadFile(fp)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "my-skill\n" {
		t.Errorf("got %q, want %q", string(data), "my-skill\n")
	}
}

func TestAddPattern_AppendsToExisting(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("existing-skill\n"), 0644)

	if _, err := AddPattern(fp, "new-skill"); err != nil {
		t.Fatalf("AddPattern: %v", err)
	}

	data, _ := os.ReadFile(fp)
	want := "existing-skill\nnew-skill\n"
	if string(data) != want {
		t.Errorf("got %q, want %q", string(data), want)
	}
}

func TestAddPattern_NoDuplicate(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("my-skill\n"), 0644)

	if _, err := AddPattern(fp, "my-skill"); err != nil {
		t.Fatalf("AddPattern: %v", err)
	}

	data, _ := os.ReadFile(fp)
	if string(data) != "my-skill\n" {
		t.Errorf("got %q, want %q — duplicate was added", string(data), "my-skill\n")
	}
}

func TestAddPattern_PreservesCommentsAndBlanks(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("# comment\n\nexisting\n"), 0644)

	if _, err := AddPattern(fp, "new-skill"); err != nil {
		t.Fatalf("AddPattern: %v", err)
	}

	data, _ := os.ReadFile(fp)
	want := "# comment\n\nexisting\nnew-skill\n"
	if string(data) != want {
		t.Errorf("got %q, want %q", string(data), want)
	}
}

func TestAddPattern_NoTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("existing"), 0644)

	if _, err := AddPattern(fp, "new-skill"); err != nil {
		t.Fatalf("AddPattern: %v", err)
	}

	data, _ := os.ReadFile(fp)
	want := "existing\nnew-skill\n"
	if string(data) != want {
		t.Errorf("got %q, want %q", string(data), want)
	}
}

func TestRemovePattern_RemovesExact(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("skill-a\nskill-b\nskill-c\n"), 0644)

	removed, err := RemovePattern(fp, "skill-b")
	if err != nil {
		t.Fatalf("RemovePattern: %v", err)
	}
	if !removed {
		t.Error("expected removed=true")
	}

	data, _ := os.ReadFile(fp)
	want := "skill-a\nskill-c\n"
	if string(data) != want {
		t.Errorf("got %q, want %q", string(data), want)
	}
}

func TestRemovePattern_NotFound(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("skill-a\n"), 0644)

	removed, err := RemovePattern(fp, "nonexistent")
	if err != nil {
		t.Fatalf("RemovePattern: %v", err)
	}
	if removed {
		t.Error("expected removed=false for nonexistent pattern")
	}
}

func TestRemovePattern_FileNotExist(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")

	removed, err := RemovePattern(fp, "anything")
	if err != nil {
		t.Fatalf("RemovePattern: %v", err)
	}
	if removed {
		t.Error("expected removed=false for missing file")
	}
}

func TestRemovePattern_PreservesOtherContent(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("# header\n\nskill-a\ntarget-skill\nskill-c\n"), 0644)

	RemovePattern(fp, "target-skill")

	data, _ := os.ReadFile(fp)
	want := "# header\n\nskill-a\nskill-c\n"
	if string(data) != want {
		t.Errorf("got %q, want %q", string(data), want)
	}
}

func TestRemovePattern_GlobPattern(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("draft-*\nskill-a\n"), 0644)

	removed, _ := RemovePattern(fp, "draft-*")
	if !removed {
		t.Error("expected removed=true for glob pattern")
	}

	data, _ := os.ReadFile(fp)
	want := "skill-a\n"
	if string(data) != want {
		t.Errorf("got %q, want %q", string(data), want)
	}
}

func TestHasPattern_Exact(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("skill-a\nskill-b\n"), 0644)

	if !HasPattern(fp, "skill-a") {
		t.Error("expected true for existing pattern")
	}
	if HasPattern(fp, "nonexistent") {
		t.Error("expected false for missing pattern")
	}
}

func TestHasPattern_MissingFile(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")

	if HasPattern(fp, "anything") {
		t.Error("expected false for missing file")
	}
}

// --- CRLF line endings ---

func TestHasPattern_CRLF(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("my-skill\r\nother\r\n"), 0644)

	if !HasPattern(fp, "my-skill") {
		t.Error("HasPattern should find a pattern in a CRLF file")
	}
}

func TestAddPattern_CRLFDoesNotDuplicate(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("my-skill\r\n"), 0644)

	added, err := AddPattern(fp, "my-skill")
	if err != nil {
		t.Fatalf("AddPattern: %v", err)
	}
	if added {
		t.Error("pattern already present in a CRLF file should not be added again")
	}
}

func TestRemovePattern_CRLF(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, ".skillignore")
	os.WriteFile(fp, []byte("keep\r\nmy-skill\r\n"), 0644)

	removed, err := RemovePattern(fp, "my-skill")
	if err != nil {
		t.Fatalf("RemovePattern: %v", err)
	}
	if !removed {
		t.Fatal("pattern in a CRLF file should be found and removed")
	}
	if HasPattern(fp, "my-skill") {
		t.Error("pattern should be gone")
	}
	if !HasPattern(fp, "keep") {
		t.Error("other patterns must be kept")
	}
}

func TestRenamePatterns_KeepsLinePlacement(t *testing.T) {
	// A negation naming a moved path follows it too, or it would stop undoing
	// the rule that disabled its neighbours.
	content := "# note\ndemo\n!other \nglob*\ndemo/sub\n"

	got, changed := RenamePatterns(content, map[string]string{"demo": "grp/demo", "other": "grp/other", "demo/sub": "grp/demo/sub"})

	if want := "# note\ngrp/demo\n!grp/other\nglob*\ngrp/demo/sub\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if !changed {
		t.Error("changed = false for a file with literal matches")
	}
	if _, changed := RenamePatterns(content, map[string]string{"absent": "x"}); changed {
		t.Error("changed = true without a matching line")
	}
}

// Disabling one of two same-named skills writes an anchored "/name" line, which
// must follow the skill when it moves.
func TestRenamePatterns_FollowsAnchoredLine(t *testing.T) {
	got, _ := RenamePatterns("/tdd\n!/demo\n", map[string]string{"tdd": "grp/tdd", "demo": "grp/demo"})
	if want := "/grp/tdd\n!/grp/demo\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A path is tied to one place, but a bare name matches at any depth, so a line
// that follows a skill to the root must not start matching its namesakes.
func TestRenamePatterns_AnchorsPathMovedToRoot(t *testing.T) {
	got, _ := RenamePatterns("one/tdd\n!/one/demo\n", map[string]string{"one/tdd": "tdd", "one/demo": "demo"})
	if want := "/tdd\n!/demo\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEditIgnoreFileKeepsBOM(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".skillignore")
	if err := os.WriteFile(p, []byte("\uFEFFfoo\nbar\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if !HasPattern(p, "foo") {
		t.Error("first rule missing")
	}
	if added, err := AddPattern(p, "foo"); err != nil || added {
		t.Fatalf("add an existing first rule: added=%v, err=%v", added, err)
	}
	if added, err := AddPattern(p, "new"); err != nil || !added {
		t.Fatalf("append a new rule: added=%v, err=%v", added, err)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != "\uFEFFfoo\nbar\nnew\n" {
		t.Errorf("appended bytes = %q, %v", b, err)
	}
	if got, changed := RenamePatterns("\uFEFFfoo\nbar\n", map[string]string{"foo": "new"}); !changed || got != "\uFEFFnew\nbar\n" {
		t.Errorf("rename first rule: %q, changed=%v", got, changed)
	}
	if removed, err := RemovePattern(p, "foo"); err != nil || !removed {
		t.Fatalf("remove first rule: removed=%v, err=%v", removed, err)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != "\uFEFFbar\nnew\n" {
		t.Errorf("edited bytes = %q, %v", b, err)
	}
}

// A literal U+FEFF is a valid first character in a skill name. Moving its
// rule to the start of an unsigned file must not turn it into a signature.
func TestEditIgnoreFileKeepsLiteralLeadingFEFF(t *testing.T) {
	const literal = "\uFEFFliteral"
	dir := t.TempDir()
	p := filepath.Join(dir, ".skillignore")
	if err := os.WriteFile(p, []byte("foo\n"+literal+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := RemovePattern(p, "foo"); err != nil {
		t.Fatal(err)
	}
	want := "\n" + literal + "\n"
	if b, err := os.ReadFile(p); err != nil || string(b) != want {
		t.Errorf("remove: got %q, %v; want %q", b, err, want)
	}
	m := ReadMatcher(dir)
	if !m.Match(literal, false) || m.Match("literal", false) {
		t.Error("removing foo changed what the remaining rule matches")
	}
	if got, changed := RenamePatterns("foo\n", map[string]string{"foo": literal}); !changed || got != want {
		t.Errorf("rename: got %q, changed=%v; want %q", got, changed, want)
	}
	if err := os.WriteFile(p, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := AddPattern(p, literal); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != want {
		t.Errorf("add: got %q, %v; want %q", b, err, want)
	}
}
