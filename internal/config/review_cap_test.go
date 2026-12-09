package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewAbsoluteSourceInsideSharedFolderIsRelative(t *testing.T) {
	d := t.TempDir()
	got, _, err := toShared(ExtraConfig{Name: "rules", Source: filepath.Join(d, "rules")}, d)
	if err != nil || got.Source != "rules" {
		t.Fatalf("source = %q, error %v", got.Source, err)
	}
}

func TestReviewLocalPathReusesExpandPath(t *testing.T) {
	b, err := os.ReadFile("shared_path.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	start := strings.Index(s, "func localPath(")
	end := strings.Index(s[start:], "\n}")
	if !strings.Contains(s[start:start+end], "ExpandPath(") {
		t.Fatal("localPath duplicates ExpandPath instead of reusing it")
	}
}

func TestReviewFinishReusesValidatedSharedDocument(t *testing.T) {
	b, err := os.ReadFile("shared_write.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	start := strings.Index(s, "func (e *sharedEdit) finish(")
	end := strings.Index(s[start:], "\n}\n")
	body := s[start : start+end]
	if strings.Contains(body, "CheckSharedFile(e.sharedPath, e.sharedOld)") {
		t.Fatal("finish rescans already validated shared bytes")
	}
}

func TestReviewSharedAddOverrideAdvice(t *testing.T) {
	d := t.TempDir()
	local := filepath.Join(d, "config.yaml")
	shared := filepath.Join(d, "shared.yaml")
	if err := os.WriteFile(local, []byte("shared: {path: ./shared.yaml}\nextras:\n  - name: rules\n    source: /tmp/local-rules\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shared, []byte("version: 1\nextras:\n  - name: rules\n    source: /tmp/shared-rules\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := PrepareSharedAdd(local, "rules")
	if err == nil || !strings.Contains(err.Error(), "remove the local override") || !strings.Contains(err.Error(), "skip") {
		t.Fatalf("missing recovery advice: %v", err)
	}
}
