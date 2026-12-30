package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/projects"
	ssync "skillshare/internal/sync"
)

func TestProjectParsePreservesValuesAndTerminator(t *testing.T) {
	o, err := parseProjectArgs([]string{"edit", "--name", "-p", "--target", "claude", "--", "--json"})
	if err != nil || o.json || o.token != "--json" || o.values["--name"][0] != "-p" {
		t.Fatalf("%+v %v", o, err)
	}
	o, err = parseProjectArgs([]string{"--name=--json", "edit", "app"})
	if err != nil || o.json || o.values["--name"][0] != "--json" {
		t.Fatalf("%+v %v", o, err)
	}
}

func TestProjectBareHelpSubcommand(t *testing.T) {
	var err error
	output := captureStdout(t, func() {
		err = cmdProject([]string{"help"})
	})
	if err != nil {
		t.Fatalf("project help returned error: %v", err)
	}
	if !strings.Contains(output, "Manage the project folders the global config syncs to") {
		t.Fatalf("project help output missing heading: %s", output)
	}
}

func TestProjectPatchKeepsResourceSettingsAndCopiesLists(t *testing.T) {
	entry := config.ManagedProject{Targets: []string{"claude"}, Skills: &config.ResourceTargetConfig{Mode: "copy", Include: []string{"old"}}, Agents: &config.ResourceTargetConfig{Mode: "merge"}}
	original := *entry.Skills
	o, err := parseProjectArgs([]string{"edit", "app", "--skills", "--skills-include", "new", "--agents-exclude", "ignore"})
	if err != nil {
		t.Fatal(err)
	}
	next, err := patchProject(entry, o)
	if err != nil {
		t.Fatal(err)
	}
	if next.Skills.Mode != "copy" || !reflect.DeepEqual(next.Skills.Include, []string{"new"}) || !reflect.DeepEqual(entry.Skills.Include, original.Include) || len(entry.Agents.Exclude) != 0 {
		t.Fatalf("next %+v original %+v", next, entry)
	}
}

func TestProjectFilterFlagsRejectMisuse(t *testing.T) {
	for want, args := range map[string][]string{
		"--add-exclude requires project edit; use --skills-exclude with project add":       {"add", "app", "--target", "claude", "--add-exclude", "x"},
		"--add-agent-include requires project edit; use --agents-include with project add": {"add", "app", "--target", "claude", "--add-agent-include=x"},
		"--remove-exclude requires a pattern":                                              {"edit", "app", "--remove-exclude="},
		"--no-skills and --add-exclude are contradictory":                                  {"edit", "app", "--no-skills", "--add-exclude", "x"},
		"--no-agents and --remove-agent-include are contradictory":                         {"edit", "app", "--no-agents", "--remove-agent-include", "x"},
		"--skills-exclude replaces the list, so it cannot be combined with --add-exclude":  {"edit", "app", "--skills-exclude", "x", "--add-exclude", "y"},
	} {
		if _, err := parseProjectArgs(args); err == nil || err.Error() != want {
			t.Errorf("%v: got %v, want %s", args, err, want)
		}
	}
}

func TestPatchProjectFilters(t *testing.T) {
	off := func() *config.ResourceTargetConfig {
		rc := &config.ResourceTargetConfig{Exclude: []string{"old"}}
		rc.SetEnabled(false)
		return rc
	}
	for name, tt := range map[string]struct {
		entry   config.ManagedProject
		mode    string
		args    []string
		include []string // of the resource the flags name
		exclude []string
		changes string
		warning string
		wantErr string
	}{
		"adds one and keeps the rest": {
			entry: config.ManagedProject{Skills: &config.ResourceTargetConfig{Exclude: []string{"old"}}},
			args:  []string{"--add-exclude", "new"}, exclude: []string{"old", "new"},
		},
		"removes every copy of a pattern": {
			entry: config.ManagedProject{Skills: &config.ResourceTargetConfig{Exclude: []string{"x", "old", "x"}}},
			args:  []string{"--remove-exclude", "x"}, exclude: []string{"old"},
		},
		"edits agents only": {
			entry: config.ManagedProject{Skills: &config.ResourceTargetConfig{}, Agents: &config.ResourceTargetConfig{Include: []string{"a"}}},
			args:  []string{"--add-agent-include", "b", "--remove-agent-include", "a"}, include: []string{"b"},
			changes: "added agent include: b|removed agent include: a",
		},
		"warns about a pattern that is not there": {
			entry: config.ManagedProject{Skills: &config.ResourceTargetConfig{Exclude: []string{"old"}}},
			args:  []string{"--remove-exclude", "typo"}, exclude: []string{"old"},
			warning: `no exclude filter "typo" (current: old)`,
		},
		"does not turn on skills that are off": {
			entry: config.ManagedProject{Skills: off()},
			args:  []string{"--add-exclude", "new"}, wantErr: "skills are off for this project",
		},
		"does not turn on agents that were never on": {
			entry: config.ManagedProject{Skills: &config.ResourceTargetConfig{}},
			args:  []string{"--add-agent-exclude", "new"}, wantErr: "agents are off for this project",
		},
		"turns them on when asked": {
			entry: config.ManagedProject{Skills: off()},
			args:  []string{"--skills", "--add-exclude", "new"}, exclude: []string{"old", "new"},
		},
		"refuses an inherited symlink mode": {
			entry: config.ManagedProject{Skills: &config.ResourceTargetConfig{}}, mode: "symlink",
			args: []string{"--add-exclude", "new"}, wantErr: "skills include/exclude filters are ignored in symlink mode; use --skills-mode merge or copy",
		},
		"agents do not inherit symlink mode": {
			entry: config.ManagedProject{Agents: &config.ResourceTargetConfig{Exclude: []string{"old"}}}, mode: "symlink",
			args: []string{"--remove-agent-exclude", "old"},
		},
		"refuses agents in symlink mode": {
			entry: config.ManagedProject{Agents: &config.ResourceTargetConfig{Mode: "symlink"}},
			args:  []string{"--add-agent-exclude", "new"}, wantErr: "agents include/exclude filters are ignored in symlink mode; use --agents-mode merge or copy",
		},
	} {
		t.Run(name, func(t *testing.T) {
			o, err := parseProjectArgs(append([]string{"edit", "app"}, tt.args...))
			if err != nil {
				t.Fatal(err)
			}
			entry, err := patchProject(tt.entry, o)
			if err != nil {
				t.Fatal(err)
			}
			changes, warnings, err := patchProjectFilters(entry, o, tt.mode)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("got %v, want %s", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			rc := entry.Skills
			if strings.Contains(tt.args[0], "agent") {
				rc = entry.Agents
			}
			if strings.Join(rc.Include, ",") != strings.Join(tt.include, ",") || strings.Join(rc.Exclude, ",") != strings.Join(tt.exclude, ",") {
				t.Errorf("include %v exclude %v", rc.Include, rc.Exclude)
			}
			if got := strings.Join(changes, "|"); tt.changes != "" && got != tt.changes {
				t.Errorf("changes %q", got)
			}
			if strings.Join(warnings, "|") != tt.warning {
				t.Errorf("warnings %q", warnings)
			}
		})
	}
}

func TestProjectPatchExplicitEnablePreservesDisabledSettings(t *testing.T) {
	for _, kind := range []string{"skills", "agents"} {
		for _, flag := range []string{"--" + kind, "--name=renamed", "--" + kind + "-include=new"} {
			t.Run(kind+flag, func(t *testing.T) {
				rc := &config.ResourceTargetConfig{Mode: "copy", Include: []string{"old"}}
				rc.SetEnabled(false)
				entry := config.ManagedProject{Targets: []string{"claude"}}
				if kind == "skills" {
					entry.Skills = rc
				} else {
					entry.Agents = rc
				}
				o, err := parseProjectArgs([]string{"edit", "app", flag})
				if err != nil {
					t.Fatal(err)
				}
				next, err := patchProject(entry, o)
				if err != nil {
					t.Fatal(err)
				}
				got := next.Skills
				if kind == "agents" {
					got = next.Agents
				}
				wantEnabled := flag != "--name=renamed"
				wantInclude := []string{"old"}
				if strings.Contains(flag, "-include=") {
					wantInclude = []string{"new"}
				}
				if !reflect.DeepEqual(got.Include, wantInclude) {
					t.Errorf("settings lost: got %v want %v", got.Include, wantInclude)
				}
				if got.IsEnabled() != wantEnabled || got.Mode != "copy" || rc.IsEnabled() || rc.Include[0] != "old" {
					t.Fatalf("explicit enable=%v: next=%+v original=%+v", wantEnabled, got, rc)
				}
			})
		}
	}
}

func TestProjectTextPreparedSyncDiagnostics(t *testing.T) {
	root := filepath.Join(t.TempDir(), "RUNNER~1", "app")
	expanded := loadProjectConfig(t, root, "claude, cursor")
	r := projectResult{Result: projects.Result{Expanded: expanded}, Sync: &projectSyncRun{ExecuteResult: ssync.ExecuteResult{
		Unmatched:       []ssync.TargetUnmatchedInclude{{Target: "app@claude", Patterns: []string{"typo"}, Suggestions: []string{"team_alpha"}, All: true}},
		FolderConflicts: []config.SkillsFolderConflict{{Targets: []string{"app@claude", "ordinary"}, Path: "/prepared/skills", Stop: []string{"ordinary", "app@claude"}}},
		PathOverlap:     2,
	}}}
	output := stripANSIWarnings(captureStdout(t, func() {
		if err := renderProjectResult(projectOptions{action: "sync", dryRun: true}, r, nil, time.Now()); err != nil {
			t.Fatal(err)
		}
	}))
	for _, want := range []string{`app@claude: include filter "typo" matches no skill`, `did you mean "team_alpha"`, "app@claude and ordinary sync skills to /prepared/skills with different settings", "keep one: skillshare target ordinary --skills=false", "keep one: skillshare project edit " + root + " --target cursor", "2 targets share skill folders", "skillshare doctor"} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in %s", want, output)
		}
	}
}

func TestProjectPatchRejectsRootNames(t *testing.T) {
	for _, name := range []string{"~other", "./relative", "C:work"} {
		o, err := parseProjectArgs([]string{"edit", "app", "--name", name})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := patchProject(config.ManagedProject{}, o); err == nil {
			t.Fatalf("accepted root-looking name %q", name)
		}
	}
}
func TestProjectParseRejectsDisabledResourceSettings(t *testing.T) {
	for _, kind := range []string{"skills", "agents"} {
		if _, err := parseProjectArgs([]string{"edit", "app", "--no-" + kind, "--" + kind + "-mode=copy"}); err == nil {
			t.Fatalf("accepted disable plus %s setting", kind)
		}
	}
}
func TestProjectParseOperandCountMessages(t *testing.T) {
	if _, err := parseProjectArgs([]string{"list", "app"}); err == nil || err.Error() != "project list takes no project argument" {
		t.Fatalf("list with an operand: %v", err)
	}
	if _, err := parseProjectArgs([]string{"show"}); err == nil || err.Error() != "project show requires exactly one project argument" {
		t.Fatalf("show without an operand: %v", err)
	}
}

func TestProjectPartialEditRendering(t *testing.T) {
	r := projectResult{Result: projects.Result{Item: &projects.Item{Name: "app", Targets: []string{"claude"}}, Affected: []string{"/app"}, Registration: "kept", Detach: &projects.DetachReport{Removed: []string{"/app/manifest"}}}}
	failed := fmt.Errorf("save denied")
	output := captureStdout(t, func() { _ = renderProjectResult(projectOptions{action: "edit", json: true}, r, failed, time.Now()) })
	var got map[string]any
	if err := json.Unmarshal([]byte(output), &got); err != nil {
		t.Fatal(err)
	}
	if got["applied"] != false || got["registration"] != "kept" || got["detach"] == nil {
		t.Fatalf("false persisted state: %s", output)
	}
	output = stripANSIWarnings(captureStdout(t, func() { _ = renderProjectResult(projectOptions{action: "edit"}, r, failed, time.Now()) }))
	for _, want := range []string{"Removed", "/app/manifest", "Registration", "kept"} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing %q: %s", want, output)
		}
	}
	r.Registration = "updated"
	output = captureStdout(t, func() { _ = renderProjectResult(projectOptions{action: "edit", json: true}, r, failed, time.Now()) })
	if err := json.Unmarshal([]byte(output), &got); err != nil {
		t.Fatal(err)
	}
	if got["applied"] != true {
		t.Fatal("saved then failed sync lost applied state", output)
	}
}

func TestProjectRemoveDryRunAndNormalRendering(t *testing.T) {
	r := projectResult{Result: projects.Result{
		Item:         &projects.Item{Name: "app", Targets: []string{"claude"}},
		Affected:     []string{"/app"},
		Registration: "kept",
		Detach: &projects.DetachReport{
			Removed:    []string{"/app/.claude/skills/.skillshare-manifest.json"},
			CopiedBack: []string{"/app/.claude/skills/one"},
			Retained:   []string{"/app/.claude/skills/two"},
		},
	}}

	dryRunOut := stripANSIWarnings(captureStdout(t, func() {
		_ = renderProjectResult(projectOptions{action: "remove", dryRun: true}, r, nil, time.Now())
	}))
	for _, want := range []string{"Would remove", "Would copy back", "Retained", "Registration", "would be removed"} {
		if !strings.Contains(dryRunOut, want) {
			t.Fatalf("dry-run output missing %q:\n%s", want, dryRunOut)
		}
	}
	for _, forbidden := range []string{"✓", "Removed", "Copied back"} {
		if strings.Contains(dryRunOut, forbidden) {
			t.Fatalf("dry-run output should not contain %q:\n%s", forbidden, dryRunOut)
		}
	}

	for _, tc := range []struct {
		name     string
		affected []string
		err      error
		want     string
	}{
		{"edit", r.Affected, nil, "would be updated"},
		{"unchanged", nil, nil, "kept"},
		{"failed", r.Affected, fmt.Errorf("boom"), "kept"},
	} {
		preview := r
		preview.Affected = tc.affected
		out := stripANSIWarnings(captureStdout(t, func() {
			_ = renderProjectResult(projectOptions{action: "edit", dryRun: true}, preview, tc.err, time.Now())
		}))
		if !strings.Contains(out, "Registration  "+tc.want) {
			t.Errorf("%s preview: want registration %q:\n%s", tc.name, tc.want, out)
		}
	}

	r.Registration = "removed"
	normalOut := stripANSIWarnings(captureStdout(t, func() {
		_ = renderProjectResult(projectOptions{action: "remove"}, r, nil, time.Now())
	}))
	for _, want := range []string{"✓", "Removed", "Copied back", "Retained", "Registration", "removed"} {
		if !strings.Contains(normalOut, want) {
			t.Fatalf("normal output missing %q:\n%s", want, normalOut)
		}
	}
}

func TestProjectDisabledResourceJSON(t *testing.T) {
	output := captureStdout(t, func() {
		_ = renderProjectResult(projectOptions{action: "edit", json: true}, projectResult{Result: projects.Result{Item: &projects.Item{Name: "app", Skills: &projects.Resource{Disabled: true}, Agents: &projects.Resource{Disabled: true}}}}, nil, time.Now())
	})
	var got map[string]any
	if err := json.Unmarshal([]byte(output), &got); err != nil {
		t.Fatal(err)
	}
	item := got["project"].(map[string]any)
	if item["skills"] != nil || item["agents"] != nil {
		t.Fatal("disabled resources indistinguishable from enabled:", output)
	}
}

func TestProjectMaintenanceForMutations(t *testing.T) {
	for args, want := range map[string]bool{
		"":                           true,
		"list":                       true,
		"show app":                   true,
		"--help":                     true,
		"sync app --dry-run":         true,
		"edit app --name x --json":   true,
		"remove app --yes --json":    true,
		"edit app --target --json":   false,
		"add /p --target claude":     false,
		"edit app --name x":          false,
		"edit app":                   true,
		"edit app --skills-mode bad": true,
		"sync app":                   false,
		"remove app --yes":           false,
	} {
		if got := projectSkipsMaintenance(strings.Fields(args)); got != want {
			t.Errorf("%q: got %v, want %v", args, got, want)
		}
	}
}

func TestProjectPatchAgentSymlinkFiltersOnlyRejectsFlagsThatAddThem(t *testing.T) {
	stored := config.ManagedProject{Targets: []string{"claude"}, Agents: &config.ResourceTargetConfig{Mode: "symlink", Include: []string{"team-*"}}}
	for _, tc := range []struct {
		args    []string
		wantErr bool
	}{
		{[]string{"edit", "app", "--name", "renamed"}, false},
		{[]string{"edit", "app", "--target", "claude,cursor"}, false},
		{[]string{"edit", "app", "--agents-include", "other-*"}, true},
		{[]string{"edit", "app", "--agents-mode", "symlink"}, true},
		{[]string{"edit", "app", "--agents-mode", "merge"}, false},
		{[]string{"edit", "app", "--agents-include="}, false},
	} {
		o, err := parseProjectArgs(tc.args)
		if err != nil {
			t.Fatal(err)
		}
		_, err = patchProject(stored, o)
		if (err != nil) != tc.wantErr {
			t.Errorf("%v: err = %v, want error %v", tc.args, err, tc.wantErr)
		}
	}
}

func TestLogProjectUsesGlobalLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", path)
	t.Setenv("XDG_STATE_HOME", dir)
	if err := os.WriteFile(path, []byte("source: /tmp/skills\nlog:\n  max_entries: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"add", "remove"} {
		logProject("project", action, dir, "ok", nil, time.Now(), nil)
	}
	entries, err := oplog.Read(path, oplog.OpsFile, 0)
	if err != nil || len(entries) != 1 {
		t.Fatalf("got %d entries, want 1: %v", len(entries), err)
	}
}
