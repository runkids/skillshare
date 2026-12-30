package server

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

type reviewedChange struct {
	Changes []struct {
		Path, Target, Before, After, Mode string
		Created, Edited, Removed, Deleted bool
	}
	Token, Before, After string
}

func reviewCall(t *testing.T, s *Server, method, path, body string, code int) string {
	t.Helper()
	rr := instructionsRequest(t, s, method, "/api/"+path, body)
	if rr.Code != code {
		t.Fatalf("%s %s: %d %s", method, path, rr.Code, rr.Body)
	}
	return rr.Body.String()
}

func readReview(t *testing.T, data string) reviewedChange {
	t.Helper()
	var r reviewedChange
	if err := json.Unmarshal([]byte(data), &r); err != nil || r.Token == "" {
		t.Fatalf("preview %s: %v", data, err)
	}
	return r
}

func TestReviewedAssign(t *testing.T) {
	for _, mode := range []string{"prepend", "append", "import", "copy", "symlink"} {
		t.Run(mode, func(t *testing.T) {
			s, home := newInstructionsServer(t, "claude")
			path := writeHome(t, home, ".claude/CLAUDE.md", "keep\n")
			reviewCall(t, s, "POST", "instructions", `{"name":"team","content":"Shared\n"}`, 200)
			base := `{"targets":["claude"],"extras":["team"],"mode":"` + mode + `"`
			r := readReview(t, reviewCall(t, s, "POST", "instructions/assign", base+`,"dry_run":true}`, 200))
			if len(r.Changes) != 1 || r.Changes[0].Before != "keep\n" || r.Changes[0].Mode != mode || readFile(t, path) != "keep\n" || len(s.cfg.Extras[0].Targets) != 0 {
				t.Fatal(r)
			}
			apply := base + `,"token":"` + r.Token + `"}`
			reviewCall(t, s, "POST", "instructions/assign", apply, 200)
			if got := readFile(t, path); got != r.Changes[0].After || got == "keep\n" {
				t.Fatalf("saved %q preview %+v", got, r)
			}
			reviewCall(t, s, "POST", "instructions/team/restore", `{"target":"claude"}`, 200)
			if got := readFile(t, path); got != "keep\n" {
				t.Fatal(got)
			}
		})
	}
}

func TestReviewedSync(t *testing.T) {
	s, home := newInstructionsServer(t, "claude", "codex")
	reviewCall(t, s, "POST", "instructions", `{"name":"team","content":"Shared\n"}`, 200)
	reviewCall(t, s, "POST", "instructions/assign", `{"targets":["claude","codex"],"extras":["team"],"mode":"copy"}`, 200)
	path := writeHome(t, home, ".claude/CLAUDE.md", "edited\n")
	preview := "instructions/team/sync-preview?target=claude"
	r := readReview(t, reviewCall(t, s, "GET", preview, "", 200))
	if len(r.Changes) != 1 || !r.Changes[0].Edited || r.Changes[0].Before != "edited\n" || readFile(t, path) != "edited\n" {
		t.Fatal(r)
	}
	apply := func(token string, code int) {
		reviewCall(t, s, "POST", "instructions/team/sync", `{"targets":["claude"],"token":"`+token+`"}`, code)
	}
	writeHome(t, home, ".claude/CLAUDE.md", "changed\n")
	apply(r.Token, 409)
	r = readReview(t, reviewCall(t, s, "GET", preview, "", 200))
	apply(r.Token, 200)
	if readFile(t, path) != r.Changes[0].After {
		t.Fatal(r)
	}
}

func TestReviewedConversionRestore(t *testing.T) {
	for _, original := range []string{"User rules\n", "User rules\n@~/.claude/tools.md\n"} {
		s, home := newInstructionsServer(t, "claude")
		path := writeHome(t, home, ".claude/CLAUDE.md", original)
		reviewCall(t, s, "POST", "instructions", `{"name":"team","from_target":"claude"}`, 200)
		reviewCall(t, s, "POST", "instructions/team/restore", `{"target":"claude"}`, 200)
		if got := readFile(t, path); got != original {
			t.Errorf("restored %q want %q", got, original)
		}
	}
}

func TestReviewedConversionSwitch(t *testing.T) {
	for _, mode := range []string{"copy", "symlink", "prepend", "append"} {
		t.Run(mode, func(t *testing.T) {
			s, home := newInstructionsServer(t, "claude")
			original := "User rules\n@~/.claude/tools.md\n"
			path := writeHome(t, home, ".claude/CLAUDE.md", original)
			reviewCall(t, s, "POST", "instructions", `{"name":"team","from_target":"claude"}`, 200)
			reviewCall(t, s, "PUT", "instructions/team/targets/claude/mode", `{"mode":"`+mode+`"}`, 200)
			reviewCall(t, s, "POST", "instructions/team/restore", `{"target":"claude"}`, 200)
			if got := readFile(t, path); got != original {
				t.Errorf("restored %q want %q", got, original)
			}
		})
	}
}

func TestReviewedRemoveGuidance(t *testing.T) {
	s, home := newInstructionsServer(t, "claude", "codex", "gemini")
	reviewCall(t, s, "POST", "instructions", `{"name":"team","content":"Keep me\n"}`, 200)
	reviewCall(t, s, "POST", "instructions/assign", `{"targets":["claude","codex"],"extras":["team"]}`, 200)
	applyGuidance(t, s, `["claude"]`, planGuidanceFor(t, s, `["claude"]`).Token)
	base := `{"remove":["claude"],"targets":["gemini"],"modes":{"gemini":"active"}`
	path := "extras/memory/guidance/"
	body := reviewCall(t, s, "POST", path+"plan", base+"}", 200)
	r := readReview(t, body)
	if len(r.Changes) != 2 || !strings.Contains(body, "also_read_by") || !strings.Contains(body, `"removed":true`) {
		t.Fatal(body)
	}
	reviewCall(t, s, "POST", path+"apply", base+`,"token":"`+r.Token+`"}`, 200)
	got := guidanceState(t, s)
	if got["codex"].State != "unconfigured" || got["gemini"].Mode != "active" || !strings.HasPrefix(readFile(t, got["codex"].File), "Keep me\n") {
		t.Fatal(got, home)
	}
}

func TestReviewedMemoryIndexAndBrief(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, nil)
	call := func(method, path, body string, code int) string {
		return reviewCall(t, s, method, "extras/memory/"+path, body, code)
	}
	call("POST", "init", "", 200)
	call("PUT", "notes/content", `{"path":"task.md","content":"# Deploy\nDocker"}`, 200)
	root, _ := s.memoryRoot()
	path := filepath.Join(root, "INDEX.md")
	before, _ := os.ReadFile(path)
	var note struct{ Version string }
	if err := json.Unmarshal([]byte(call("GET", "notes/content?path=INDEX.md", "", 200)), &note); err != nil {
		t.Fatal(err)
	}
	base := `{"path":"task.md","version":"` + note.Version + `"`
	r := readReview(t, call("PUT", "index", base+`,"dry_run":true}`, 200))
	if r.Before != string(before) || readFile(t, path) != r.Before || !strings.Contains(r.After, "task.md") {
		t.Fatal(r)
	}
	call("PUT", "index", base+`,"token":"bad"}`, 409)
	call("PUT", "index", base+`,"token":"`+r.Token+`"}`, 200)
	if readFile(t, path) != r.After {
		t.Fatal(r)
	}
	var b struct {
		Sections []struct {
			Key, Kind          string
			Included, Excluded bool
		}
		Text string
	}
	for i, q := range []string{"", "&exclude="} {
		if i == 1 {
			q += url.QueryEscape(b.Sections[0].Key)
		}
		if err := json.Unmarshal([]byte(call("GET", "brief?query=Docker"+q, "", 200)), &b); err != nil || len(b.Sections) == 0 || b.Sections[0].Kind != "match" || b.Sections[0].Included != (i == 0) || b.Sections[0].Excluded != (i == 1) || strings.Contains(b.Text, "Docker") != (i == 0) {
			t.Fatalf("%+v %v", b, err)
		}
	}
}

func TestReviewedFirstSyncRestoresLocalFile(t *testing.T) {
	s, home := newInstructionsServer(t, "codex")
	createShared(t, s, "team")
	path := writeHome(t, home, ".codex/AGENTS.md", "local rules\n")
	s.cfg.Extras[0].Targets = []config.ExtraTargetConfig{{Path: filepath.Dir(path), Mode: "copy"}}
	if err := s.saveAndReloadConfig(); err != nil {
		t.Fatal(err)
	}
	r := readReview(t, reviewCall(t, s, "GET", "instructions/team/sync-preview", "", 200))
	reviewCall(t, s, "POST", "instructions/team/sync", `{"token":"`+r.Token+`"}`, 200)
	if len(r.Changes) != 1 || readFile(t, path) != "team\n" {
		t.Fatal(r)
	}
	reviewCall(t, s, "POST", "instructions/team/restore", `{"target":"codex"}`, 200)
	if got := readFile(t, path); got != "local rules\n" {
		t.Fatal(got)
	}
}

func TestReviewedBatchManaged(t *testing.T) {
	s, home := newInstructionsServer(t, "claude")
	createShared(t, s, "team")
	createShared(t, s, "work")
	path := filepath.Join(home, ".claude", "CLAUDE.md")
	for _, extras := range []string{`["team","work"]`, `[]`} {
		base := `{"targets":["claude"],"extras":` + extras
		r := readReview(t, reviewCall(t, s, "POST", "instructions/assign", base+`,"dry_run":true}`, 200))
		if len(r.Changes) != 1 {
			t.Fatal(r)
		}
		reviewCall(t, s, "POST", "instructions/assign", base+`,"token":"`+r.Token+`"}`, 200)
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) != r.Changes[0].Deleted || string(data) != r.Changes[0].After {
			t.Fatalf("preview %+v actual %q %v", r, data, err)
		}
	}
}

func TestReviewedProjectLocations(t *testing.T) {
	s, root := newProjectSharedServer(t)
	addLocation(t, s, "team", `{"path":"docs","mode":"copy"}`)
	addLocation(t, s, "team", `{"path":"other","mode":"copy"}`)
	if err := os.WriteFile(listShared(t, s)[0].Path, []byte("new\n"), 0600); err != nil {
		t.Fatal(err)
	}
	all := readReview(t, reviewCall(t, s, "GET", "instructions/team/sync-preview", "", 200))
	if len(all.Changes) != 2 {
		t.Fatal(all)
	}
	r := readReview(t, reviewCall(t, s, "GET", "instructions/team/sync-preview?target=docs", "", 200))
	if len(r.Changes) != 1 || r.Changes[0].Target != "docs" || r.Changes[0].Edited {
		t.Fatal(r)
	}
	reviewCall(t, s, "POST", "instructions/team/sync", `{"targets":["docs"],"token":"`+r.Token+`"}`, 200)
	if readFile(t, filepath.Join(root, "docs", "AGENTS.md")) != "new\n" || readFile(t, filepath.Join(root, "other", "AGENTS.md")) != "team\n" {
		t.Fatal("wrong location")
	}
}

func TestReviewedGuidanceBlockRemoval(t *testing.T) {
	s, home := newInstructionsServer(t, "codex")
	path := writeHome(t, home, ".codex/AGENTS.md", "user\n")
	createShared(t, s, "team")
	reviewCall(t, s, "POST", "instructions/assign", `{"targets":["codex"],"extras":["team"],"mode":"prepend"}`, 200)
	applyGuidance(t, s, `["codex"]`, planGuidanceFor(t, s, `["codex"]`).Token)
	if !strings.Contains(readFile(t, path), "skillshare:memory") {
		t.Fatal("guidance not propagated")
	}
	r := readReview(t, reviewCall(t, s, "POST", "extras/memory/guidance/plan", `{"remove":["codex"]}`, 200))
	reviewCall(t, s, "POST", "extras/memory/guidance/apply", `{"remove":["codex"],"token":"`+r.Token+`"}`, 200)
	if got := readFile(t, path); strings.Contains(got, "skillshare:memory") || !strings.Contains(got, "user\n") {
		t.Fatal(got)
	}
}

func TestReviewedAssignmentStale(t *testing.T) {
	s, home := newInstructionsServer(t, "codex")
	createShared(t, s, "team")
	base := `{"targets":["codex"],"extras":["team"]`
	r := readReview(t, reviewCall(t, s, "POST", "instructions/assign", base+`,"dry_run":true}`, 200))
	path := writeHome(t, home, ".codex/AGENTS.md", "new\n")
	reviewCall(t, s, "POST", "instructions/assign", base+`,"token":"`+r.Token+`"}`, 409)
	if readFile(t, path) != "new\n" || len(s.cfg.Extras[0].Targets) != 0 {
		t.Fatal("changed before confirmation")
	}
}

func TestReviewedDetachAfterLocalEdit(t *testing.T) {
	s, home := newInstructionsServer(t, "claude")
	path := writeHome(t, home, ".claude/CLAUDE.md", "Original rules\n")
	reviewCall(t, s, "POST", "instructions", `{"name":"team","from_target":"claude"}`, 200)
	writeHome(t, home, ".claude/CLAUDE.md", "New local rules\n"+readFile(t, path))
	base := `{"targets":["claude"],"extras":[]`
	plan := readReview(t, reviewCall(t, s, "POST", "instructions/assign", base+`,"dry_run":true}`, 200))
	reviewCall(t, s, "POST", "instructions/assign", base+`,"token":"`+plan.Token+`"}`, 200)
	got := readFile(t, path)
	if len(plan.Changes) != 1 || got != plan.Changes[0].After || !strings.Contains(got, "New local rules") || strings.Count(got, "Original rules") != 1 {
		t.Fatalf("preview %+v restored %q", plan, got)
	}
}

func TestReviewedRemoveOnlyGuidance(t *testing.T) {
	s, _ := newInstructionsServer(t, "claude")
	applyGuidance(t, s, `["claude"]`, planGuidanceFor(t, s, `["claude"]`).Token)
	base := `{"remove":["claude"]`
	plan := readReview(t, reviewCall(t, s, "POST", "extras/memory/guidance/plan", base+"}", 200))
	if len(plan.Changes) != 1 || !plan.Changes[0].Removed || plan.Changes[0].Deleted || plan.Changes[0].After != "" {
		t.Fatal(plan)
	}
	reviewCall(t, s, "POST", "extras/memory/guidance/apply", base+`,"token":"`+plan.Token+`"}`, 200)
	if got := readFile(t, plan.Changes[0].Path); got != "" {
		t.Fatalf("remaining %q", got)
	}
}

func TestReviewedBriefMultipleExclusions(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, nil)
	reviewCall(t, s, "POST", "extras/memory/init", "", 200)
	root, _ := s.memoryRoot()
	writeHome(t, root, "INDEX.md", "# Notes\n## Pinned\nKeep this\n")
	writeHome(t, root, "a.md", "# First\nCheck deployment\n")
	writeHome(t, root, "b.md", "# Second\nCheck deployment\n")
	var b struct {
		Sections []struct {
			Key, Kind          string
			Included, Excluded bool
		}
		Text    string
		Omitted int
	}
	endpoint := "extras/memory/brief?query=deployment"
	for i := 0; i < 2; i++ {
		if err := json.Unmarshal([]byte(reviewCall(t, s, "GET", endpoint, "", 200)), &b); err != nil || len(b.Sections) != 3 || b.Omitted != 0 || !strings.Contains(b.Text, "Keep this") {
			t.Fatalf("%+v %v", b, err)
		}
		for _, sec := range b.Sections {
			excluded := i == 1 && sec.Kind != "pinned"
			if sec.Excluded != excluded || sec.Included == excluded {
				t.Fatal(sec)
			}
			endpoint += "&exclude=" + url.QueryEscape(sec.Key)
		}
	}
	if strings.Contains(b.Text, "deployment") {
		t.Fatal(b.Text)
	}
}

func TestReviewedModeSwitch(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		location bool
	}{
		{"prepend", "symlink", false}, {"import", "copy", false}, {"append", "copy", true}, {"prepend", "symlink", true},
		{"copy", "prepend", false}, {"symlink", "append", true}, {"append", "import", false}, {"copy", "symlink", false},
	} {
		t.Run(tc.from+"-"+tc.to, func(t *testing.T) {
			var s *Server
			var file, root string
			target, endpoint, base := "claude", "instructions/team/targets/claude/mode", `{"mode":"`+tc.to+`"`
			if tc.location {
				s, root = newProjectSharedServer(t)
				target, endpoint, base = "docs", "instructions/team/locations/mode", base+`,"path":"docs"`
				file = writeHome(t, root, "docs/AGENTS.md", "local rules\n")
				addLocation(t, s, "team", `{"path":"docs","mode":"`+tc.from+`"}`)
			} else {
				s, root = newInstructionsServer(t, "claude")
				file = writeHome(t, root, ".claude/CLAUDE.md", "local rules\n")
				createShared(t, s, "team")
				reviewCall(t, s, "POST", "instructions/assign", `{"targets":["claude"],"extras":["team"],"mode":"`+tc.from+`"}`, 200)
			}
			before := readFile(t, file)
			preview := func() reviewedChange {
				return readReview(t, reviewCall(t, s, "PUT", endpoint, base+`,"dry_run":true}`, 200))
			}
			plan := preview()
			if len(plan.Changes) != 1 || plan.Changes[0].Before != before || plan.Changes[0].Mode != tc.to || plan.Changes[0].Target != target || readFile(t, file) != before || (*s.sharedExtras())[0].Targets[0].Mode != tc.from {
				t.Fatal(plan)
			}
			apply := func(code int) string {
				return reviewCall(t, s, "PUT", endpoint, base+`,"token":"`+plan.Token+`"}`, code)
			}
			if tc.from == "prepend" || tc.from == "append" || tc.from == "import" {
				edited := before + "new local rules\n"
				if err := os.WriteFile(file, []byte(edited), 0600); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(apply(409), "instructions_preview_stale") || readFile(t, file) != edited {
					t.Fatal("overwrote a local edit")
				}
				before = edited
				plan = preview()
			}
			if tc.to == "copy" || tc.to == "symlink" {
				if err := os.WriteFile(listShared(t, s)[0].Path, []byte("changed source\n"), 0600); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(apply(409), "instructions_preview_stale") || readFile(t, file) != before || (*s.sharedExtras())[0].Targets[0].Mode != tc.from {
					t.Fatal("stale mode applied")
				}
				plan = preview()
			}
			apply(200)
			if got := readFile(t, file); got != plan.Changes[0].After || (*s.sharedExtras())[0].Targets[0].Mode != tc.to {
				t.Fatalf("saved %q preview %+v", got, plan)
			}
		})
	}
}

func TestReviewedSyncSharedPath(t *testing.T) {
	s, home := newInstructionsServer(t, "first", "second")
	file := filepath.Join(home, "custom", "RULES.md")
	for name, target := range s.cfg.Targets {
		target.Instructions = &config.TargetInstructionsConfig{Path: file}
		s.cfg.Targets[name] = target
	}
	if err := s.saveAndReloadConfig(); err != nil {
		t.Fatal(err)
	}
	createShared(t, s, "team")
	reviewCall(t, s, "POST", "instructions/assign", `{"targets":["first"],"extras":["team"],"mode":"copy"}`, 200)
	if err := os.WriteFile(listShared(t, s)[0].Path, []byte("new\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"?target=first", "?target=second", "", "?target=first&target=second"} {
		plan := readReview(t, reviewCall(t, s, "GET", "instructions/team/sync-preview"+q, "", 200))
		if len(plan.Changes) != 1 || plan.Changes[0].Path != file || q == "?target=second" && plan.Changes[0].Target != "second" {
			t.Fatal(plan)
		}
		if strings.Contains(q, "&") {
			reviewCall(t, s, "POST", "instructions/team/sync", `{"targets":["first","second"],"token":"`+plan.Token+`"}`, 200)
			if readFile(t, file) != "new\n" {
				t.Fatal("not synced")
			}
		}
	}
	reviewCall(t, s, "GET", "instructions/team/sync-preview?target=unknown", "", 400)
}

func TestReviewedModeRetargetedLink(t *testing.T) {
	s, home := newInstructionsServer(t, "claude")
	first := writeHome(t, home, "rules-one.md", "local\n")
	path := writeHome(t, home, ".claude/CLAUDE.md", "")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(first, path); err != nil {
		t.Skip(err)
	}
	createShared(t, s, "team")
	reviewCall(t, s, "POST", "instructions/assign", `{"targets":["claude"],"extras":["team"],"mode":"import"}`, 200)
	endpoint := "instructions/team/targets/claude/mode"
	before := readFile(t, path)
	plan := readReview(t, reviewCall(t, s, "PUT", endpoint, `{"mode":"copy","dry_run":true}`, 200))
	second := writeHome(t, home, "rules-two.md", before)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(second, path); err != nil {
		t.Fatal(err)
	}
	got := reviewCall(t, s, "PUT", endpoint, `{"mode":"copy","token":"`+plan.Token+`"}`, 409)
	if !strings.Contains(got, "instructions_preview_stale") || readFile(t, second) != before || s.cfg.Extras[0].Targets[0].Mode != "import" {
		t.Fatal(got)
	}
}

func TestAssignRejectsInvalidUTF8BeforeWritingBatch(t *testing.T) {
	s, home := newInstructionsServer(t, "codex", "claude")
	first := writeHome(t, home, ".codex/AGENTS.md", "keep\n")
	second := writeHome(t, home, ".claude/CLAUDE.md", "\xff")
	reviewCall(t, s, "POST", "instructions", `{"name":"team","content":"Shared\n"}`, 200)
	for _, suffix := range []string{`,"dry_run":true}`, `}`} {
		body := `{"targets":["codex","claude"],"extras":["team"],"mode":"prepend"` + suffix
		if got := reviewCall(t, s, "POST", "instructions/assign", body, 400); !strings.Contains(got, "not UTF-8") {
			t.Fatalf("unexpected error: %s", got)
		}
		if readFile(t, first) != "keep\n" || readFile(t, second) != "\xff" || len(s.cfg.Extras[0].Targets) != 0 {
			t.Fatal("invalid target changed files or assignments")
		}
	}
}

func TestAssignTargetDirectoryConflict(t *testing.T) {
	s, home := newInstructionsServer(t, "codex")
	path := filepath.Join(home, ".codex", "AGENTS.md")
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	reviewCall(t, s, "POST", "instructions", `{"name":"team","content":"Shared\n"}`, 200)
	for _, suffix := range []string{`,"dry_run":true}`, `}`} {
		body := `{"targets":["codex"],"extras":["team"],"mode":"copy"` + suffix
		got := reviewCall(t, s, "POST", "instructions/assign", body, 409)
		var result struct {
			Code   string            `json:"error_code"`
			Params map[string]string `json:"error_params"`
		}
		if json.Unmarshal([]byte(got), &result) != nil || result.Code != "instructions_target_directory" || result.Params["path"] != path {
			t.Fatalf("unexpected conflict: %s", got)
		}
	}
}
