package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const trialSettings = `{"model":"opus","hooks":{"Stop":[{"hooks":[{"type":"command","command":"afplay /System/Library/Sounds/Glass.aiff","timeout":5}]}],"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"~/.claude/guard.sh"}]}]}}`

func importOne(t *testing.T, s *Service, from, name string) Candidate {
	t.Helper()
	c, err := s.Import(ImportRequest{From: from, Name: name})
	must(t, err)
	if len(c) != 1 {
		t.Fatalf("import %s: %+v", name, c)
	}
	return c[0]
}

func TestImport_CandidateNameTakesOnlyItsEvent(t *testing.T) {
	e := newEnv(t)
	write(t, filepath.Join(e.home, ".claude", "settings.json"), trialSettings)
	c := importOne(t, e.service, "claude", "claude-stop")
	if events := c.Entry.Bindings["claude"].Events; len(events) != 1 || events["Stop"] == nil {
		t.Fatalf("claude-stop must hold only Stop: %v", events)
	}
}

func TestImport_SavingTakesOverWithoutReplace(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".claude", "settings.json")
	write(t, path, trialSettings)
	c := importOne(t, e.service, "claude", "claude-stop")
	for _, w := range c.Warnings {
		if strings.Contains(w, "replace") {
			t.Fatalf("import must not ask for replace: %q", w)
		}
	}
	m := Mutation{Name: c.Name, Entry: &c.Entry, Adopt: true}
	p, err := e.service.PreviewMutation(m)
	must(t, err)
	if p.Blocked || actions(p) != "claude:claude-stop:adopt" {
		t.Fatalf("import preview: %s", actions(p))
	}
	// Saved without sync, the takeover is still recorded.
	if _, err := e.service.Mutate(m, p.Revision, false); err != nil {
		t.Fatal(err)
	}
	p, err = e.service.Preview()
	must(t, err)
	if p.Blocked || actions(p) != "claude:claude-stop:adopt" {
		t.Fatalf("sync after import: %s", actions(p))
	}
	r := sync(t, e.service)
	if len(r.Applied) != 0 || read(t, path) != trialSettings {
		t.Fatalf("taking over must not rewrite the file: %v\n%s", r.Applied, read(t, path))
	}
	if p, _ = e.service.Preview(); actions(p) != "claude:claude-stop:unchanged" {
		t.Fatalf("after the adopting sync: %s", actions(p))
	}
	if rest, _ := e.service.Import(ImportRequest{From: "claude"}); len(rest) != 1 || rest[0].Name != "claude-pretooluse" {
		t.Fatalf("PreToolUse stays unmanaged: %+v", rest)
	}
	write(t, path, strings.Replace(trialSettings, `"timeout":5`, `"timeout":9`, 1))
	if p, _ = e.service.Preview(); !p.Blocked {
		t.Fatalf("an outside edit after import is a conflict: %s", actions(p))
	}
}

func TestImport_AdoptNeverClaimsOtherConfigsOrPlainSaves(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".claude", "settings.json")
	write(t, path, trialSettings)
	c := importOne(t, e.service, "claude", "claude-stop")
	p, err := e.service.PreviewMutation(Mutation{Name: "copy", Entry: &c.Entry})
	must(t, err)
	if !p.Blocked {
		t.Fatalf("a plain add of an identical hook is still a conflict: %s", actions(p))
	}
}

func TestPlan_NarrowedEntryIsAnUpdateWithEventDetail(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".claude", "settings.json")
	write(t, path, `{"model":"opus"}`)
	both := entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}],"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo guard"}]}]}}}}`)
	p, err := e.service.PreviewMutation(Mutation{Name: "trial", Entry: both})
	must(t, err)
	if c := p.Changes[0]; c.Action != "add" || c.Events == nil || strings.Join(c.Events.Added, ",") != "PreToolUse,Stop" {
		t.Fatalf("add detail: %+v %+v", c, c.Events)
	}
	save(t, e.service, Mutation{Name: "trial", Entry: both})

	stop := entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo stop2"}]}]}}}}`)
	p, err = e.service.PreviewMutation(Mutation{Name: "trial", Entry: stop})
	must(t, err)
	c := p.Changes[0]
	if c.Action != "update" || c.Events == nil || strings.Join(c.Events.Removed, ",") != "PreToolUse" || strings.Join(c.Events.Updated, ",") != "Stop" || len(c.Events.Added) != 0 {
		t.Fatalf("narrowed entry: %+v %+v", c, c.Events)
	}

	narrowed := entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}]}}}}`)
	p, err = e.service.PreviewMutation(Mutation{Name: "trial", Entry: narrowed})
	must(t, err)
	if c := p.Changes[0]; c.Action != "update" || strings.Join(c.Events.Removed, ",") != "PreToolUse" || len(c.Events.Updated) != 0 {
		t.Fatalf("an entry that keeps Stop in the file is an update: %+v %+v", c, c.Events)
	}

	p, err = e.service.PreviewMutation(Mutation{Name: "trial", Remove: true})
	must(t, err)
	if c := p.Changes[0]; c.Action != "remove" || strings.Join(c.Events.Removed, ",") != "PreToolUse,Stop" {
		t.Fatalf("leaving the file entirely is a remove: %+v %+v", c, c.Events)
	}
}

func TestReplace_OwnedRegistrationEditedOutsideIsReplacedInPlace(t *testing.T) {
	for _, viaSync := range []bool{false, true} {
		e := newEnv(t)
		path := filepath.Join(e.home, ".claude", "settings.json")
		write(t, path, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"say done"}]}]}}`)
		c := importOne(t, e.service, "claude", "claude-stop")
		save(t, e.service, Mutation{Name: c.Name, Entry: &c.Entry, Adopt: true})
		write(t, path, strings.Replace(read(t, path), `"say done"`, `"say done", "timeout": 9`, 1))
		if p, _ := e.service.Preview(); !p.Blocked {
			t.Fatalf("an outside edit is a conflict: %s", actions(p))
		}
		m := Mutation{Name: c.Name, Entry: &c.Entry, Replace: true}
		if viaSync {
			m = Mutation{Name: c.Name, Replace: true}
		}
		p, err := e.service.PreviewMutation(m)
		must(t, err)
		files := p.Files()
		save(t, e.service, m)
		got := events(t, path, true)["Stop"]
		if len(got) != 1 || strings.Contains(read(t, path), "timeout") {
			t.Fatalf("replace must take the edited group over in place (sync=%t):\n%s", viaSync, read(t, path))
		}
		if len(files) != 1 || files[0].After != read(t, path) {
			t.Fatalf("preview after must match the written file: %+v", files)
		}
		if p, _ := e.service.Preview(); actions(p) != "claude:claude-stop:unchanged" {
			t.Fatalf("after replace: %s", actions(p))
		}
	}
}

func TestReplace_PickedCopyThatRunsSomethingElse(t *testing.T) {
	const own = `{"matcher":"Bash","hooks":[{"type":"command","command":"my-own"}]}`
	const managed = `{"matcher":"Bash","hooks":[{"type":"command","command":"guard"}]}`
	for name, tt := range map[string]struct {
		copy string
		pick bool
		want []string
	}{
		"picked":                          {strings.Replace(managed, `"guard"`, `"guard --soft"`, 1), true, []string{"guard", "my-own"}},
		"not picked":                      {strings.Replace(managed, `"guard"`, `"guard --soft"`, 1), false, []string{"guard --soft", "my-own", "guard"}},
		"picked beside a hook of its own": {strings.Replace(managed, `[{`, `[{"type":"command","command":"mine"},{`, 1), true, nil},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			path := filepath.Join(e.home, ".claude", "settings.json")
			save(t, e.service, Mutation{Name: "guard", Entry: entry(t, `{"bindings":{"claude":{"events":{"PreToolUse":[`+managed+`]}}}}`)})
			copy := tt.copy
			if tt.want == nil {
				copy = strings.Replace(copy, `"guard"`, `"guard --soft"`, 1)
			}
			write(t, path, `{"hooks":{"PreToolUse":[`+copy+","+own+`]}}`)
			m := Mutation{Name: "guard", Replace: true}
			if tt.pick {
				list, err := e.service.NativeHooks()
				must(t, err)
				for _, row := range list.Hooks {
					if strings.HasPrefix(row.Commands[0], "guard") {
						m.ReplaceRows = append(m.ReplaceRows, row.ID)
					}
				}
			}
			save(t, e.service, m)
			var got []string
			for _, item := range events(t, path, true)["PreToolUse"] {
				got = append(got, handlerNames(item)...)
			}
			want := tt.want
			if want == nil {
				want = []string{"mine", "guard --soft", "my-own", "guard"}
			}
			if !slices.Equal(got, want) {
				t.Errorf("file runs %q, want %q", got, want)
			}
		})
	}
	if _, err := newEnv(t).service.PreviewMutation(Mutation{ReplaceRows: []string{"x"}}); err == nil {
		t.Error("replaceRows without replace must be refused")
	}
}

func TestReplace_EveryPickedCopyGoes(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".claude", "settings.json")
	const two = `{"matcher":"Bash","hooks":[{"type":"command","command":"guard"}]},{"matcher":"Edit","hooks":[{"type":"command","command":"lint"}]}`
	save(t, e.service, Mutation{Name: "both", Entry: entry(t, `{"bindings":{"claude":{"events":{"PreToolUse":[`+two+`]}}}}`)})
	write(t, path, `{"hooks":{"PreToolUse":[`+strings.NewReplacer(`"guard"`, `"guard --soft"`, `"lint"`, `"lint --soft"`).Replace(two)+`]}}`)
	list, err := e.service.NativeHooks()
	must(t, err)
	m := Mutation{Name: "both", Replace: true}
	for _, row := range list.Hooks {
		m.ReplaceRows = append(m.ReplaceRows, row.ID)
	}
	save(t, e.service, m)
	var got []string
	for _, item := range events(t, path, true)["PreToolUse"] {
		got = append(got, handlerNames(item)...)
	}
	if want := []string{"guard", "lint"}; !slices.Equal(got, want) {
		t.Errorf("file runs %q, want %q", got, want)
	}
}

// Regressions for #1954 and #1972: replace took whatever stood where Skillshare
// last wrote its hook, or the whole group, and deleted hooks the user wrote.
func TestReplace_KeepsTheUsersOwnHooks(t *testing.T) {
	const own = `{"matcher":"Bash","hooks":[{"type":"command","command":"my-own"}]}`
	const managed = `{"matcher":"Edit","hooks":[{"type":"command","command":"fmt"}]}`
	edited := strings.Replace(managed, `"fmt"`, `"fmt","timeout":9`, 1)
	for name, tt := range map[string]struct {
		groups  string
		blocked bool
		want    int
	}{
		"managed hook removed":             {own, false, 2},
		"own hook above":                   {own + "," + edited, false, 2},
		"own hook below":                   {edited + "," + own, false, 2},
		"own command in the managed group": {strings.Replace(managed, `[{`, `[{"type":"command","command":"my-own"},{`, 1), true, 1},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			path := filepath.Join(e.home, ".claude", "settings.json")
			write(t, path, `{"hooks":{"PostToolUse":[`+managed+`]}}`)
			c := importOne(t, e.service, "claude", "claude-posttooluse")
			save(t, e.service, Mutation{Name: c.Name, Entry: &c.Entry, Adopt: true})
			write(t, path, `{"hooks":{"PostToolUse":[`+tt.groups+`]}}`)

			p, err := e.service.PreviewMutation(Mutation{Name: c.Name, Replace: true})
			must(t, err)
			if p.Blocked != tt.blocked {
				t.Fatalf("blocked = %t, want %t: %s", p.Blocked, tt.blocked, actions(p))
			}
			if !tt.blocked {
				save(t, e.service, Mutation{Name: c.Name, Replace: true})
			}
			text := read(t, path)
			if got := events(t, path, true)["PostToolUse"]; len(got) != tt.want || !strings.Contains(text, "my-own") || strings.Count(text, `"fmt"`) != 1 {
				t.Errorf("want the user's hook and one managed hook:\n%s", text)
			}
		})
	}
}

// The recorded position alone does not make a hook Skillshare's: after its own
// was deleted by hand, the user's hook below moves there, with the same matcher.
// A hook whose command was edited looks the same, so it stays as well. Of two
// hooks with one command, the one with Skillshare's matcher is replaced.
func TestReplace_ChoosesTheManagedHook(t *testing.T) {
	const own = `{"hooks":[{"type":"command","command":"my-own"}]}`
	const managed = `{"hooks":[{"type":"command","command":"fmt"}]}`
	const bash, edit = `{"matcher":"Bash","hooks":[{"type":"command","command":"fmt"}]}`, `{"matcher":"Edit","hooks":[{"type":"command","command":"fmt"}]}`
	timeout := func(s string) string { return strings.Replace(s, `"fmt"`, `"fmt","timeout":9`, 1) }
	edited := strings.Replace(managed, "fmt", "fmt2", 1)
	for name, tt := range map[string]struct {
		event, managed, after string
		want                  []string
	}{
		"no matcher, managed hook deleted":   {"Stop", managed, own, []string{own, managed}},
		"command edited":                     {"Stop", managed, edited, []string{edited, managed}},
		"same command above, timeout edited": {"PostToolUse", edit, bash + "," + timeout(edit), []string{bash, edit}},
		"same command below, timeout edited": {"PostToolUse", edit, timeout(edit) + "," + bash, []string{edit, bash}},
		"matcher edited in place":            {"PostToolUse", edit, strings.Replace(edit, "Edit", "Write", 1), []string{edit}},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			path := filepath.Join(e.home, ".claude", "settings.json")
			hooks := func(groups string) string { return `{"hooks":{"` + tt.event + `":[` + groups + `]}}` }
			write(t, path, hooks(tt.managed))
			c := importOne(t, e.service, "claude", "claude-"+strings.ToLower(tt.event))
			save(t, e.service, Mutation{Name: c.Name, Entry: &c.Entry, Adopt: true})
			write(t, path, hooks(tt.after))
			p, err := e.service.PreviewMutation(Mutation{Name: c.Name, Replace: true})
			must(t, err)
			if stays := strings.Contains(p.Changes[0].Message, "stays"); stays != (tt.event == "Stop") {
				t.Errorf("preview message = %q", p.Changes[0].Message)
			}
			save(t, e.service, Mutation{Name: c.Name, Replace: true})
			var want []any
			must(t, json.Unmarshal([]byte("["+strings.Join(tt.want, ",")+"]"), &want))
			if got := mustJSON(events(t, path, true)[tt.event]); got != mustJSON(want) {
				t.Errorf("hooks = %s\nwant    %s", got, mustJSON(want))
			}
		})
	}
}

func TestImport_CodeAgentAdoptsOriginalFileAndRetiresItOnSync(t *testing.T) {
	for _, ext := range []string{".ts", ".js"} {
		for _, viaSync := range []bool{false, true} {
			e := newEnv(t)
			extDir := filepath.Join(e.home, ".pi", "agent", "extensions")
			orig := filepath.Join(extDir, "activity"+ext)
			code := "export default function (pi) {\n  pi.on(\"tool_call\", async () => {});\n}\n"
			write(t, orig, code)

			c := importOne(t, e.service, "pi", "activity")
			if c.Source != "activity"+ext {
				t.Fatalf("Source = %q, want activity%s", c.Source, ext)
			}
			m := Mutation{Name: "custom-activity", Entry: &c.Entry, Adopt: true, AdoptSource: c.Source}
			p, err := e.service.PreviewMutation(m)
			must(t, err)
			if p.Blocked {
				t.Fatalf("preview blocked: %s", actions(p))
			}
			var sawRetireMsg bool
			for _, ch := range p.Changes {
				if ch.Action == "remove" && ch.Path == orig && strings.Contains(ch.Message, "retires the imported original") {
					sawRetireMsg = true
				}
			}
			if !sawRetireMsg {
				t.Fatalf("expected retirement message on remove change: %+v", p.Changes)
			}
			res, err := e.service.Mutate(m, p.Revision, viaSync)
			must(t, err)

			// Immediately after saving (even before sync), the original file is owned so List/Import do not re-offer it as -2.
			inv, err := e.service.List()
			must(t, err)
			for _, u := range inv.Unmanaged {
				if u.Target == "pi" {
					t.Fatalf("adopted file still listed as unmanaged (ext=%s viaSync=%t): %+v", ext, viaSync, u)
				}
			}
			if again, err := e.service.Import(ImportRequest{From: "pi"}); err != nil || len(again) != 0 {
				t.Fatalf("adopted file offered again (ext=%s viaSync=%t): %+v, err=%v", ext, viaSync, again, err)
			}

			if !viaSync {
				if !exists(orig) {
					t.Fatal("source-only save must keep original file on disk until sync")
				}
				res = sync(t, e.service)
			}

			managed := filepath.Join(extDir, "skillshare-custom-activity.ts")
			// Managed output must be written before the retired original is deleted.
			if len(res.Applied) != 2 || res.Applied[0] != managed || res.Applied[1] != orig {
				t.Fatalf("expected write before retirement removal, got Applied=%v", res.Applied)
			}
			if exists(orig) || read(t, managed) != code {
				t.Fatalf("expected %s replaced by %s (ext=%s viaSync=%t)", orig, managed, ext, viaSync)
			}
			if p, _ := e.service.Preview(); p.Blocked || actions(p) != "pi:custom-activity:unchanged" {
				t.Fatalf("after sync: %s", actions(p))
			}
			if len(res.BackupIDs) != 2 {
				t.Fatalf("expected 2 backups (managed write + retired removal), got %v", res.BackupIDs)
			}

			// Previewing restore of the retired original names the hook, warns about double execution, and restores it unowned.
			rp, err := e.service.PreviewRestore(res.BackupIDs[1])
			must(t, err)
			if len(rp.Changes) != 1 || rp.Changes[0].Name != "custom-activity" {
				t.Fatalf("restore preview change: %+v", rp.Changes)
			}
			if !strings.Contains(strings.Join(rp.Warnings, "\n"), "custom-activity") {
				t.Fatalf("expected double-execution warning on restore preview, got %v", rp.Warnings)
			}
			// Source-only disable leaves the synced file live on disk, so restore preview must still warn until synced.
			disabled := false
			disabledEntry := c.Entry
			disabledEntry.Enabled = &disabled
			_, err = e.service.Mutate(Mutation{Name: "custom-activity", Entry: &disabledEntry}, "", false)
			must(t, err)
			rpUnsynced, err := e.service.PreviewRestore(res.BackupIDs[1])
			must(t, err)
			if !strings.Contains(strings.Join(rpUnsynced.Warnings, "\n"), "hooks sync") {
				t.Fatalf("expected unsynced live-output warning on restore preview, got %v", rpUnsynced.Warnings)
			}
			// Re-enable in source so the rest of the restore test leaves source enabled.
			_, err = e.service.Mutate(Mutation{Name: "custom-activity", Entry: &c.Entry}, "", false)
			must(t, err)
			rp, err = e.service.PreviewRestore(res.BackupIDs[1])
			must(t, err)
			_, err = e.service.Restore(res.BackupIDs[1], rp.Revision)
			must(t, err)
			if !exists(orig) {
				t.Fatal("expected retired original file restored")
			}
			// Restored retired original comes back unowned (offered by Import again).
			if restoredCandidates, err := e.service.Import(ImportRequest{From: "pi"}); err != nil || len(restoredCandidates) != 1 {
				t.Fatalf("expected restored original to be unowned: %+v, err=%v", restoredCandidates, err)
			}
		}
	}
}

func TestImport_CodeAgentEditedBeforeSyncBlocksRemoval(t *testing.T) {
	e := newEnv(t)
	orig := filepath.Join(e.home, ".pi", "agent", "extensions", "activity.ts")
	write(t, orig, "export default function () {}\n")
	c := importOne(t, e.service, "pi", "activity")
	m := Mutation{Name: c.Name, Entry: &c.Entry, Adopt: true, AdoptSource: c.Source}
	p, err := e.service.PreviewMutation(m)
	must(t, err)
	_, err = e.service.Mutate(m, p.Revision, false)
	must(t, err)

	// User edits the adopted file before running sync: sync must block instead of deleting their edit.
	write(t, orig, "export default function () { /* edited */ }\n")
	p, err = e.service.Preview()
	must(t, err)
	if !p.Blocked {
		t.Fatalf("expected conflict when adopted file was edited before sync: %s", actions(p))
	}
}

func TestImport_CopilotProjectAccountAndOpenCodeV2AdoptFiles(t *testing.T) {
	// 1. Copilot: both plain foo.json (retired) and skillshare-bar.json (adopted in place).
	e := newEnv(t)
	copilotDir := filepath.Join(e.home, ".copilot", "hooks")
	hookJSON := "{\n  \"hooks\": {\n    \"sessionStart\": [\n      {\n        \"bash\": \"echo hi\",\n        \"type\": \"command\"\n      }\n    ]\n  },\n  \"version\": 1\n}\n"
	write(t, filepath.Join(copilotDir, "foo.json"), hookJSON)
	write(t, filepath.Join(copilotDir, "skillshare-bar.json"), hookJSON)

	foo := importOne(t, e.service, "copilot", "foo")
	save(t, e.service, Mutation{Name: foo.Name, Entry: &foo.Entry, Adopt: true, AdoptSource: foo.Source})
	if exists(filepath.Join(copilotDir, "foo.json")) || !exists(filepath.Join(copilotDir, "skillshare-foo.json")) {
		t.Fatal("expected foo.json retired into skillshare-foo.json")
	}

	bar := importOne(t, e.service, "copilot", "bar")
	if !strings.Contains(strings.Join(bar.Warnings, "\n"), "leaves them as they are") {
		t.Fatalf("expected in-place adopt warning for skillshare-bar.json: %v", bar.Warnings)
	}
	p, err := e.service.PreviewMutation(Mutation{Name: bar.Name, Entry: &bar.Entry, Adopt: true, AdoptSource: bar.Source})
	must(t, err)
	if actions(p) != "copilot:bar:adopt,copilot:foo:unchanged" {
		t.Fatalf("expected in-place adopt for skillshare-bar.json, got %s", actions(p))
	}
	res, err := e.service.Mutate(Mutation{Name: bar.Name, Entry: &bar.Entry, Adopt: true, AdoptSource: bar.Source}, p.Revision, true)
	must(t, err)
	if len(res.Applied) != 0 {
		t.Fatalf("in-place adopt must not rewrite unchanged file: %v", res.Applied)
	}

	// 2. Account target (omp-work) + hooks.projects root + OpenCode v2 flat .ts retirement.
	ompWorkDir := filepath.Join(e.home, ".omp-work", "agent")
	e.service.Accounts = map[string]Account{"omp-work": {Agent: "omp", Dir: ompWorkDir}}
	e.service.OpenCodeVersion = func(string) (string, error) { return "2.1.0", nil }

	write(t, filepath.Join(ompWorkDir, "extensions", "guard.ts"), "export default function () {}\n")
	ompCand := importOne(t, e.service, "omp-work", "guard")
	save(t, e.service, Mutation{Name: ompCand.Name, Entry: &ompCand.Entry, Adopt: true, AdoptSource: ompCand.Source})
	if exists(filepath.Join(ompWorkDir, "extensions", "guard.ts")) || !exists(filepath.Join(ompWorkDir, "extensions", "skillshare-guard.ts")) {
		t.Fatal("expected omp-work guard.ts retired into skillshare-guard.ts")
	}

	ocPlugin := filepath.Join(e.home, ".config", "opencode", "plugins", "legacy.ts")
	write(t, ocPlugin, "export default async () => ({})\n")
	ocCand := importOne(t, e.service, "opencode", "legacy")
	save(t, e.service, Mutation{Name: ocCand.Name, Entry: &ocCand.Entry, Adopt: true, AdoptSource: ocCand.Source})
	if exists(ocPlugin) || !exists(filepath.Join(e.home, ".config", "opencode", "plugins", "skillshare-legacy", "index.ts")) {
		t.Fatal("expected OpenCode v2 flat legacy.ts retired into skillshare-legacy/index.ts")
	}

	projRoot := filepath.Join(e.home, "proj")
	projOrig := filepath.Join(projRoot, ".pi", "extensions", "local.ts")
	write(t, projOrig, "export default function () {}\n")
	_, err = e.service.Mutate(Mutation{Project: projRoot}, "", false)
	must(t, err)
	projCands, err := e.service.Import(ImportRequest{From: "pi", Root: projRoot})
	must(t, err)
	if len(projCands) != 1 {
		t.Fatalf("expected 1 project candidate, got %+v", projCands)
	}
	pm := Mutation{Project: projRoot, Name: projCands[0].Name, Entry: &projCands[0].Entry, Adopt: true, AdoptSource: projCands[0].Source}
	pp, err := e.service.PreviewMutation(pm)
	must(t, err)
	_, err = e.service.Mutate(pm, pp.Revision, true)
	must(t, err)
	if exists(projOrig) || !exists(filepath.Join(projRoot, ".pi", "extensions", "skillshare-local.ts")) {
		t.Fatal("expected hooks.projects pi extension retired into skillshare-local.ts")
	}

	// 3. Disabled entry with AdoptSource is rejected instead of silently dropping adoption.
	disabled := false
	write(t, filepath.Join(ompWorkDir, "extensions", "off.ts"), "export default function () {}\n")
	offCand := importOne(t, e.service, "omp-work", "off")
	offCand.Entry.Enabled = &disabled
	if _, err := e.service.PreviewMutation(Mutation{Name: "off", Entry: &offCand.Entry, Adopt: true, AdoptSource: offCand.Source}); err == nil {
		t.Fatal("expected error when adopting file into disabled entry with no active output")
	}

	// 4. Mixed-case skillshare-Foo.ts on case-insensitive filesystems is adopted in place (not deleted),
	// and on case-sensitive filesystems is retired after skillshare-foo.ts is written.
	piDir := filepath.Join(e.home, ".pi", "agent", "extensions")
	mixed := filepath.Join(piDir, "skillshare-MixedCase.ts")
	lower := filepath.Join(piDir, "skillshare-mixedcase.ts")
	write(t, mixed, "export default function () {}\n")
	caseInsensitive := sameExistingFile(mixed, lower)
	mc := importOne(t, e.service, "pi", "mixedcase")
	if caseInsensitive && !strings.Contains(strings.Join(mc.Warnings, "\n"), "leaves them as they are") {
		t.Fatalf("expected in-place warning on case-insensitive filesystem: %v", mc.Warnings)
	}
	save(t, e.service, Mutation{Name: mc.Name, Entry: &mc.Entry, Adopt: true, AdoptSource: mc.Source})
	if !exists(lower) {
		t.Fatalf("expected managed hook file to exist after sync (caseInsensitive=%t)", caseInsensitive)
	}
	if !caseInsensitive && exists(mixed) {
		t.Fatal("expected mixed-case source retired on case-sensitive filesystem")
	}
	if again, err := e.service.Import(ImportRequest{From: "pi"}); err != nil || len(again) != 0 {
		t.Fatalf("mixed-case file must not remain unmanaged: %+v, err=%v", again, err)
	}
}

func TestReplace_MultipleConflictingHooksAdoptedInOneSync(t *testing.T) {
	e := newEnv(t)
	claudePath := filepath.Join(e.home, ".claude", "settings.json")
	codexPath := filepath.Join(e.home, ".codex", "hooks.json")
	write(t, claudePath, trialSettings)
	write(t, codexPath, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo codex-stop"}]}]}}`)

	c1 := importOne(t, e.service, "claude", "claude-stop")
	c2 := importOne(t, e.service, "claude", "claude-pretooluse")
	c3 := importOne(t, e.service, "codex", "codex-stop")
	for _, c := range []Candidate{c1, c2, c3} {
		_, err := e.service.Mutate(Mutation{Name: c.Name, Entry: &c.Entry}, "", false)
		must(t, err)
	}

	if _, err := e.service.PreviewMutation(Mutation{Replace: true}); err == nil {
		t.Fatal("nameless Replace must still be rejected")
	}
	if p, err := e.service.Preview(); err != nil || !p.Blocked {
		t.Fatalf("expected conflict before takeover: %+v, err=%v", p, err)
	}

	m := Mutation{ReplaceNames: []string{"claude-stop", "claude-pretooluse", "codex-stop"}}
	p, err := e.service.PreviewMutation(m)
	must(t, err)
	if p.Blocked {
		t.Fatalf("multi-hook takeover preview still blocked: %s", actions(p))
	}
	_, err = e.service.Mutate(m, p.Revision, true)
	must(t, err)

	if p, _ := e.service.Preview(); p.Blocked || actions(p) != "claude:claude-pretooluse:unchanged,claude:claude-stop:unchanged,codex:codex-stop:unchanged" {
		t.Fatalf("after multi-hook takeover: %s", actions(p))
	}

	// Verify ReplaceNames also works inside a hooks.projects root and rejects unknown roots.
	projRoot := t.TempDir()
	if _, err := e.service.PreviewMutation(Mutation{Project: projRoot, ReplaceNames: []string{"claude-stop"}}); err == nil {
		t.Fatal("expected ErrUnknownProject for unregistered project root")
	}
	write(t, filepath.Join(projRoot, ".claude", "settings.json"), trialSettings)
	_, err = e.service.Mutate(Mutation{Project: projRoot}, "", false)
	must(t, err)
	for _, c := range []Candidate{c1, c2} {
		_, err = e.service.Mutate(Mutation{Project: projRoot, Name: c.Name, Entry: &c.Entry}, "", false)
		must(t, err)
	}
	pm := Mutation{Project: projRoot, ReplaceNames: []string{"claude-stop", "claude-pretooluse"}}
	pp, err := e.service.PreviewMutation(pm)
	must(t, err)
	if pp.Blocked {
		t.Fatalf("project multi-hook takeover still blocked: %s", actions(pp))
	}
	_, err = e.service.Mutate(pm, pp.Revision, true)
	must(t, err)
}

// Regression for #2014: after importing an outside-edited managed hook with
// --replace (without --sync), the next plain hooks sync must adopt it in place
// instead of reporting the same conflict again.
func TestImportReplace_ReAdoptsEditedManagedHookWithoutNextSyncConflict(t *testing.T) {
	t.Run("shared file (claude)", func(t *testing.T) {
		e := newEnv(t)
		path := filepath.Join(e.home, ".claude", "settings.json")
		initial := entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo v1"}]}]}}}}`)
		save(t, e.service, Mutation{Name: "fmt", Entry: initial})

		// User edits the managed hook outside Skillshare.
		editedJSON := strings.Replace(read(t, path), `"echo v1"`, `"echo v2"`, 1)
		write(t, path, editedJSON)
		if p, err := e.service.Preview(); err != nil || !p.Blocked {
			t.Fatalf("expected conflict after outside edit: %+v, err=%v", p, err)
		}

		// Re-import with --replace, saving without --sync.
		c := importOne(t, e.service, "claude", "fmt")
		m := Mutation{Name: c.Name, Entry: &c.Entry, Replace: true, Adopt: true}
		p, err := e.service.PreviewMutation(m)
		must(t, err)
		if p.Blocked || actions(p) != "claude:fmt:adopt" {
			t.Fatalf("import --replace preview = blocked:%t %s", p.Blocked, actions(p))
		}
		if _, err := e.service.Mutate(m, p.Revision, false); err != nil {
			t.Fatal(err)
		}

		// Plain sync (no --replace) must adopt in place without rewriting settings.json.
		p, err = e.service.Preview()
		must(t, err)
		if p.Blocked || actions(p) != "claude:fmt:adopt" {
			t.Fatalf("sync preview after import --replace = blocked:%t %s", p.Blocked, actions(p))
		}
		res := sync(t, e.service)
		if len(res.Applied) != 0 || read(t, path) != editedJSON {
			t.Fatalf("adopting sync must not rewrite file: applied=%v\n%s", res.Applied, read(t, path))
		}
		if p, _ := e.service.Preview(); p.Blocked || actions(p) != "claude:fmt:unchanged" {
			t.Fatalf("after adopting sync: blocked:%t %s", p.Blocked, actions(p))
		}

		// A subsequent outside edit must still be caught as a conflict.
		write(t, path, strings.Replace(editedJSON, `"echo v2"`, `"echo v3"`, 1))
		if p, _ := e.service.Preview(); !p.Blocked {
			t.Fatalf("later outside edit must still conflict: %s", actions(p))
		}
	})

	t.Run("shared file releases deleted secondary event", func(t *testing.T) {
		e := newEnv(t)
		path := filepath.Join(e.home, ".claude", "settings.json")
		initial := entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}],"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo guard"}]}]}}}}`)
		save(t, e.service, Mutation{Name: "fmt", Entry: initial})

		// User edits Stop and deletes PreToolUse outside Skillshare.
		editedJSON := `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo stop-v2"}]}]}}`
		write(t, path, editedJSON)
		if p, _ := e.service.Preview(); !p.Blocked {
			t.Fatalf("expected conflict before import: %s", actions(p))
		}

		c := importOne(t, e.service, "claude", "fmt")
		m := Mutation{Name: c.Name, Entry: &c.Entry, Replace: true, Adopt: true}
		p, err := e.service.PreviewMutation(m)
		must(t, err)
		if p.Blocked {
			t.Fatalf("import --replace preview blocked: %s", actions(p))
		}
		if _, err := e.service.Mutate(m, p.Revision, false); err != nil {
			t.Fatal(err)
		}

		p, err = e.service.Preview()
		must(t, err)
		if p.Blocked || actions(p) != "claude:fmt:adopt" {
			t.Fatalf("next plain sync must not block on deleted PreToolUse: blocked:%t %s", p.Blocked, actions(p))
		}
		sync(t, e.service)
		if p, _ := e.service.Preview(); p.Blocked || actions(p) != "claude:fmt:unchanged" {
			t.Fatalf("after sync: blocked:%t %s", p.Blocked, actions(p))
		}
	})

	t.Run("antigravity block", func(t *testing.T) {
		e := newEnv(t)
		path := filepath.Join(e.home, ".gemini", "config", "hooks.json")
		initial := entry(t, `{"bindings":{"antigravity":{"events":{"pre_write_code":[{"command":"echo v1"}]}}}}`)
		save(t, e.service, Mutation{Name: "fmt", Entry: initial})

		editedJSON := strings.Replace(read(t, path), `"echo v1"`, `"echo v2"`, 1)
		write(t, path, editedJSON)
		if p, _ := e.service.Preview(); !p.Blocked {
			t.Fatalf("expected conflict after outside edit: %s", actions(p))
		}

		c := importOne(t, e.service, "antigravity", "fmt")
		m := Mutation{Name: c.Name, Entry: &c.Entry, Replace: true, Adopt: true, AdoptSource: c.Source}
		p, err := e.service.PreviewMutation(m)
		must(t, err)
		if p.Blocked || actions(p) != "antigravity:fmt:adopt" {
			t.Fatalf("antigravity import --replace preview = blocked:%t %s", p.Blocked, actions(p))
		}
		if _, err := e.service.Mutate(m, p.Revision, false); err != nil {
			t.Fatal(err)
		}
		p, err = e.service.Preview()
		must(t, err)
		if p.Blocked || actions(p) != "antigravity:fmt:adopt" {
			t.Fatalf("antigravity next sync preview = blocked:%t %s", p.Blocked, actions(p))
		}
		res := sync(t, e.service)
		if len(res.Applied) != 0 || read(t, path) != editedJSON {
			t.Fatalf("antigravity adopt must not rewrite file: applied=%v\n%s", res.Applied, read(t, path))
		}
	})

	t.Run("file-based code hook via --file content", func(t *testing.T) {
		e := newEnv(t)
		path := filepath.Join(e.home, ".pi", "agent", "extensions", "skillshare-fmt.ts")
		initial := entry(t, `{"bindings":{"pi":{"code":"export default function() { return 1; }\n"}}}`)
		save(t, e.service, Mutation{Name: "fmt", Entry: initial})

		edited := "export default function() { return 2; }\n"
		write(t, path, edited)
		if p, _ := e.service.Preview(); !p.Blocked {
			t.Fatalf("expected conflict after outside file edit: %s", actions(p))
		}

		cands, err := e.service.Import(ImportRequest{From: "pi", Name: "fmt", Content: edited})
		must(t, err)
		if len(cands) != 1 {
			t.Fatalf("expected 1 candidate, got %+v", cands)
		}
		m := Mutation{Name: cands[0].Name, Entry: &cands[0].Entry, Replace: true, Adopt: true}
		p, err := e.service.PreviewMutation(m)
		must(t, err)
		if p.Blocked || actions(p) != "pi:fmt:adopt" {
			t.Fatalf("pi import --replace preview = blocked:%t %s", p.Blocked, actions(p))
		}
		if _, err := e.service.Mutate(m, p.Revision, false); err != nil {
			t.Fatal(err)
		}
		p, err = e.service.Preview()
		must(t, err)
		if p.Blocked || actions(p) != "pi:fmt:adopt" {
			t.Fatalf("pi next sync preview = blocked:%t %s", p.Blocked, actions(p))
		}
		res := sync(t, e.service)
		if len(res.Applied) != 0 || read(t, path) != edited {
			t.Fatalf("pi adopt must not rewrite file: applied=%v\n%s", res.Applied, read(t, path))
		}
	})

	t.Run("never steals another config's identical hook", func(t *testing.T) {
		e1 := newEnv(t)
		// Second Skillshare config sharing the same native home and state dir.
		cfg2 := filepath.Join(t.TempDir(), "config.yaml")
		write(t, cfg2, "source: /tmp\ntargets: {}\n")
		s2 := &Service{ConfigPath: cfg2, Home: e1.home, StateDir: e1.service.StateDir, Platform: "linux"}

		e1Entry := entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo owned-by-1"}]}]}}}}`)
		save(t, e1.service, Mutation{Name: "fmt", Entry: e1Entry})
		e2Entry := entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo owned-by-2"}]}]}}}}`)
		save(t, s2, Mutation{Name: "other", Entry: e2Entry})

		// Remove e1's registration from settings.json so e1 has a missing record,
		// while e2's registration remains owned by s2.
		path := filepath.Join(e1.home, ".claude", "settings.json")
		write(t, path, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo owned-by-2"}]}]}}`)

		// Attempting to import/adopt e2's command into e1's existing entry must NOT claim s2's element.
		m := Mutation{Name: "fmt", Entry: e2Entry, Replace: true, Adopt: true}
		p, err := e1.service.PreviewMutation(m)
		must(t, err)
		if actions(p) == "claude:fmt:adopt" {
			t.Fatalf("must not adopt another config's owned hook: %s", actions(p))
		}
	})

	t.Run("records on-disk peers when another hook has a pending same-command update", func(t *testing.T) {
		e := newEnv(t)
		path := filepath.Join(e.home, ".claude", "settings.json")
		save(t, e.service, Mutation{Name: "other", Entry: entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo other"}]}]}}}}`)})
		save(t, e.service, Mutation{Name: "fmt", Entry: entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo v1"}]}]}}}}`)})

		// Save a pending unsynced update on "other" to the same command "echo v2".
		pendingOther := entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo v2"}]}]}}}}`)
		if _, err := e.service.Mutate(Mutation{Name: "other", Entry: pendingOther}, "", false); err != nil {
			t.Fatal(err)
		}

		// User edits "fmt" outside Skillshare to "echo v2" (on disk there is still only 1 "echo v2").
		write(t, path, strings.Replace(read(t, path), `"echo v1"`, `"echo v2"`, 1))

		// Re-import "fmt" with --replace without syncing; ledger must record on-disk Peers=1, not post-edit Peers=2.
		c := importOne(t, e.service, "claude", "fmt")
		m := Mutation{Name: c.Name, Entry: &c.Entry, Replace: true, Adopt: true}
		p, err := e.service.PreviewMutation(m)
		must(t, err)
		if p.Blocked {
			t.Fatalf("import --replace preview blocked: %s", actions(p))
		}
		if _, err := e.service.Mutate(m, p.Revision, false); err != nil {
			t.Fatal(err)
		}

		// Next plain sync must locate "fmt" cleanly (adopt) and update "other" without conflict.
		p, err = e.service.Preview()
		must(t, err)
		if p.Blocked || actions(p) != "claude:fmt:adopt,claude:other:update" {
			t.Fatalf("next sync after import --replace = blocked:%t %s", p.Blocked, actions(p))
		}
		sync(t, e.service)
		if p, _ := e.service.Preview(); p.Blocked || actions(p) != "claude:fmt:unchanged,claude:other:unchanged" {
			t.Fatalf("after sync: blocked:%t %s", p.Blocked, actions(p))
		}
	})

	t.Run("applyScoped persists released records before a later write error", func(t *testing.T) {
		e := accountEnv(t)
		path := filepath.Join(e.home, ".claude", "settings.json")
		missingDir := filepath.Join(e.home, ".codex-2")
		initial := entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}],"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo guard"}]}]}}}}`)
		save(t, e.service, Mutation{Name: "fmt", Entry: initial})

		// Add another unsynced hook targeting codex-2.
		other := entry(t, `{"bindings":{"codex-2":{"events":{"SessionStart":[{"hooks":[{"type":"command","command":"echo codex"}]}]}}}}`)
		if _, err := e.service.Mutate(Mutation{Name: "other", Entry: other}, "", false); err != nil {
			t.Fatal(err)
		}

		// Edit Stop and delete PreToolUse outside Skillshare, preview import --replace,
		// save the source as Mutate does, then remove codex-2's dir so applyScoped fails pre-write.
		write(t, path, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo stop-v2"}]}]}}`)
		c := importOne(t, e.service, "claude", "fmt")
		m := Mutation{Name: c.Name, Entry: &c.Entry, Replace: true, Adopt: true}
		p, err := e.service.PreviewMutation(m)
		must(t, err)
		must(t, p.source.save(false))
		must(t, os.RemoveAll(missingDir))
		if _, err := e.service.applyScoped(p, nil); err == nil {
			t.Fatal("expected applyScoped error for missing codex-2 config_dir")
		}

		// After the missing account dir is restored, plain sync must not conflict on the released PreToolUse record.
		must(t, os.MkdirAll(missingDir, 0755))
		p, err = e.service.Preview()
		must(t, err)
		if p.Blocked || actions(p) != "claude:fmt:adopt,codex-2:other:add" {
			t.Fatalf("sync after failed import --replace --sync = blocked:%t %s", p.Blocked, actions(p))
		}
	})
}
