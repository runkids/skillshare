package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/memory"
)

func memoryFiles(t *testing.T, s *Server, files map[string]string) string {
	t.Helper()
	root, err := s.memoryRoot()
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func folderText(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		rel, _ := filepath.Rel(root, path)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestMemoryAPI_InitTurnsOnTheLog(t *testing.T) {
	for _, project := range []bool{false, true} {
		s, _ := newTestServerWithExtras(t, nil, "")
		if project {
			s, _ = newTestProjectServerWithExtras(t, nil)
		}
		index, mine := "# My index\n\n- [A](a.md)\n", "# A\n"
		root := memoryFiles(t, s, map[string]string{"INDEX.md": index, "learned.md": "# Learned\n", "a.md": mine})
		if rr := serveJSON(t, s, http.MethodPost, "/api/extras/memory/init", ""); rr.Code != http.StatusOK {
			t.Fatalf("%d %s", rr.Code, rr.Body)
		}
		if got := folderText(t, root); got["INDEX.md"] != index {
			t.Errorf("a plain init changed the index: %q", got["INDEX.md"])
		}
		for range 2 {
			if rr := serveJSON(t, s, http.MethodPost, "/api/extras/memory/init", `{"log":true}`); rr.Code != http.StatusOK {
				t.Fatalf("%d %s", rr.Code, rr.Body)
			}
		}
		got := folderText(t, root)
		if got["INDEX.md"] != "---\nx-skillshare-log: true\n---\n"+index || got["a.md"] != mine || len(got) != 3 {
			t.Errorf("with the log: %q", got)
		}
		rr := serveJSON(t, s, http.MethodGet, "/api/extras/memory/notes", "")
		if !strings.Contains(rr.Body.String(), `"log":true`) || strings.Contains(rr.Body.String(), `"declared":true`) {
			t.Errorf("status: %s", rr.Body)
		}
	}
}

func TestMemoryAPI_InitRefusesALogItCannotKeep(t *testing.T) {
	for code, files := range map[string]map[string]string{
		"memory_log_exists":   {"INDEX.md": "# Index\n", "log.md": "# My diary\n"},
		"memory_log_format":   {"INDEX.md": "---\nokf_version: \"0.3\"\n---\n", "log.md": "---\ntype: x\n---\n"},
		"memory_frontmatter":  {"INDEX.md": "---\n{a: 1}\n---\n# Index\n", "a.md": "# A\n"},
		"memory_log_conflict": {"INDEX.md": "# Index\n", "log.md": "# A\n", "LOG.md": "# B\n"},
	} {
		s, _ := newTestServerWithExtras(t, nil, "")
		root := memoryFiles(t, s, files)
		before := folderText(t, root)
		if len(before) != len(files) {
			continue // the disk takes both spellings for one file
		}
		rr := serveJSON(t, s, http.MethodPost, "/api/extras/memory/init", `{"log":true}`)
		if rr.Code == http.StatusOK || !strings.Contains(rr.Body.String(), `"error_code":"`+code+`"`) {
			t.Errorf("%s: %d %s", code, rr.Code, rr.Body)
		}
		after := folderText(t, root)
		if len(after) != len(before) || after["INDEX.md"] != before["INDEX.md"] {
			t.Errorf("%s changed the folder: %q", code, after)
		}
	}
}

func TestMemoryAPI_MetadataPlanWritesNothing(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	root := memoryFiles(t, s, map[string]string{"index.md": "# Index\n", "a.md": "# A\n", "b.md": "# B\n"})
	before := folderText(t, root)
	// The draft differs from the saved note, and it is what the answer builds on.
	rr := serveJSON(t, s, http.MethodPost, "/api/extras/memory/metadata/plan",
		`{"path":"a.md","content":"---\nx-mine: 1\n---\n# Draft\n","type":"guide","tags":["x"]}`)
	var plan struct {
		Content  string       `json:"content"`
		Metadata *memory.Meta `json:"metadata"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &plan); err != nil || rr.Code != http.StatusOK {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if plan.Content != "---\nx-mine: 1\ntype: guide\ntags: [x]\n---\n# Draft\n" || plan.Metadata.Type != "guide" {
		t.Errorf("plan: %+v", plan)
	}
	for body, code := range map[string]string{
		`{"path":"a.md","content":"---\na: [\n---\n","type":"x"}`:                                     "memory_frontmatter",
		`{"path":"a.md","content":"","superseded_by":"a.md"}`:                                         "memory_replacement",
		`{"path":"a.md","content":"","stale_after":"2020-01-01"}`:                                     "memory_review_later",
		`{"path":"a.md","content":"---\nstatus: deprecated\nsuperseded_by: b.md\n---\n","status":""}`: "memory_retired",
	} {
		if rr := serveJSON(t, s, http.MethodPost, "/api/extras/memory/metadata/plan", body); !strings.Contains(rr.Body.String(), code) {
			t.Errorf("%s: %d %s", code, rr.Code, rr.Body)
		}
	}
	if after := folderText(t, root); len(after) != len(before) || after["a.md"] != before["a.md"] {
		t.Errorf("the folder changed: %q", after)
	}
}
