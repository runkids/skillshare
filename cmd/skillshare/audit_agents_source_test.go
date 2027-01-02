package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/audit"
)

// The agents-only audit must read the agents source itself: the caller keeps
// the skills source untouched so the TUI's Skills tab scans skills, not agents.
func TestAuditInstalled_AgentsKindScansAgentsSource(t *testing.T) {
	skills := t.TempDir()
	// The runner TEMP is an 8.3 short path on Windows; the scan reports the long one.
	agents, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(skills, "demo"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "demo", "SKILL.md"), []byte("---\nname: demo\n---\n# demo\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "helper.md"), []byte("---\nname: helper\n---\n# helper\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var results []*audit.Result
	captureStdout(t, func() {
		var err error
		results, _, err = auditInstalled(skills, agents, "global", "", "medium", kindAgents, auditOptions{Format: formatJSON}, audit.DefaultRegistry())
		if err != nil {
			t.Errorf("auditInstalled: %v", err)
		}
	})

	if len(results) != 1 || results[0].Kind != "agent" || !strings.HasPrefix(results[0].ScanTarget, agents) {
		t.Fatalf("expected the one agent from the agents source, got %+v", results)
	}
	if results[0].SkillName != "helper.md" {
		t.Fatalf("expected the name relative to the agents source, got %q", results[0].SkillName)
	}
}

func TestAuditSkillByName_AgentsAcceptsListName(t *testing.T) {
	agents := t.TempDir()
	if err := os.WriteFile(filepath.Join(agents, "r.md"), []byte("---\nname: r\n---\n# r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(agents, "team"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "team", "reviewer.md"), []byte("---\nname: code-reviewer\n---\n# reviewer\n"), 0644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		query string
		want  string
	}{
		{"r", "r.md"},
		{"r.md", "r.md"},
		{"team/reviewer", filepath.Join("team", "reviewer.md")},
		{"team__reviewer.md", filepath.Join("team", "reviewer.md")},
		{"code-reviewer", filepath.Join("team", "reviewer.md")},
	}
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			results, _, err := auditSkillByName(agents, tc.query, "global", "", "medium", formatJSON, "", kindAgents, audit.DefaultRegistry(), auditOptions{}.skillsWalk, "", auditOptions{}.markAccepted)
			if err != nil {
				t.Fatalf("auditSkillByName(%q): %v", tc.query, err)
			}
			if len(results) != 1 || results[0].Kind != "agent" {
				t.Fatalf("expected 1 agent result, got %+v", results)
			}
			if results[0].SkillName != tc.want {
				t.Fatalf("SkillName = %q, want %q", results[0].SkillName, tc.want)
			}
		})
	}
}

func TestAuditFiltered_AgentsAcceptsListNames(t *testing.T) {
	skills := t.TempDir()
	agents := t.TempDir()
	if err := os.WriteFile(filepath.Join(agents, "r.md"), []byte("# r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "s.md"), []byte("---\nname: custom-s\n---\n# s\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// An exact path wins over a different agent's display name, even in a list.
	if err := os.WriteFile(filepath.Join(agents, "other.md"), []byte("---\nname: r\n---\n# other\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(filepath.Join(agents, "team"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "team", "helper.md"), []byte("# helper\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var results []*audit.Result
	captureStdout(t, func() {
		var err error
		results, _, err = auditFiltered(skills, agents, []string{"r", "custom-s", "helper.md"}, nil, "global", "", "medium", kindAgents, auditOptions{Format: formatJSON}, audit.DefaultRegistry())
		if err != nil {
			t.Errorf("auditFiltered: %v", err)
		}
	})
	want := map[string]bool{"r.md": true, "s.md": true, "helper.md": true}
	for _, result := range results {
		base := filepath.Base(result.ScanTarget)
		if !want[base] {
			t.Errorf("unexpected agent %s", base)
		}
		delete(want, base)
	}
	if len(want) != 0 {
		t.Fatalf("missing agents: %v", want)
	}
}

func TestAuditAgents_SymlinkedAgentsFolderKeepsRelativeSkillName(t *testing.T) {
	base := t.TempDir()
	skills := filepath.Join(base, "skills")
	dotAgents := filepath.Join(base, "dot", "agents")
	agentsLink := filepath.Join(base, "config", "skillshare", "agents")

	if err := os.MkdirAll(skills, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dotAgents, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(agentsLink), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dotAgents, "r.md"), []byte("---\nname: r\n---\n# r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dotAgents, agentsLink); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	var results []*audit.Result
	captureStdout(t, func() {
		var err error
		results, _, err = auditInstalled(skills, agentsLink, "global", "", "medium", kindAgents, auditOptions{Format: formatJSON}, audit.DefaultRegistry())
		if err != nil {
			t.Errorf("auditInstalled: %v", err)
		}
	})
	if len(results) != 1 {
		t.Fatalf("expected 1 agent result, got %d", len(results))
	}
	if results[0].SkillName != "r.md" {
		t.Fatalf("auditInstalled SkillName = %q, want %q", results[0].SkillName, "r.md")
	}
	if !strings.HasPrefix(results[0].ScanTarget, agentsLink) {
		t.Fatalf("auditInstalled ScanTarget = %q, want prefix %q", results[0].ScanTarget, agentsLink)
	}

	single, _, err := auditSkillByName(agentsLink, "r", "global", "", "medium", formatJSON, "", kindAgents, audit.DefaultRegistry(), auditOptions{}.skillsWalk, "", auditOptions{}.markAccepted)
	if err != nil {
		t.Fatalf("auditSkillByName(r): %v", err)
	}
	if len(single) != 1 || single[0].SkillName != "r.md" {
		t.Fatalf("auditSkillByName(r) SkillName = %q, want %q", single[0].SkillName, "r.md")
	}
}
