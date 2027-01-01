package hooks

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func rowsOf(t *testing.T, s *Service) []NativeHook {
	t.Helper()
	list, err := s.NativeHooks()
	must(t, err)
	return list.Hooks
}

func row(t *testing.T, rows []NativeHook, match func(NativeHook) bool) NativeHook {
	t.Helper()
	for _, r := range rows {
		if match(r) {
			return r
		}
	}
	t.Fatalf("no such row in %+v", rows)
	return NativeHook{}
}

func TestProgramOf_NamesWhatRunsAndMatchesIt(t *testing.T) {
	for _, tc := range []struct{ command, name, rule string }{
		{"rex __internal session-start --agent claude", "rex", "rex *"},
		{"codegraph", "codegraph", "codegraph"},
		{"~/.local/bin/guard stop", "guard", "*/guard *"},
		{"/Users/x/.claude/hooks/stop-check.sh", "stop-check.sh", "*/stop-check.sh"},
		{`bash "/Users/x/.claude/hooks/a b.sh" go`, "a b.sh", `*/a b.sh" *`},
		{"npx --yes prettier --write .", "prettier", "* prettier *"},
		{"node /opt/tool/hook.js", "hook.js", "*/hook.js"},
		{`if [ -x ~/.fleet/agent-hooks/c.sh ]; then /bin/sh ~/.fleet/agent-hooks/c.sh; else printf '{}'; fi`, "fleet", "*/.fleet/*"},
		{`if [ -n "${HOME-}" ] && [ -x "${HOME-}/.fleet/c.sh" ]; then /bin/sh "${HOME-}/.fleet/c.sh"; fi`, "fleet", "*/.fleet/*"},
		{`"${HOME:-}/.claude/hooks/done.sh"`, "done.sh", `*/done.sh"`},
		{`if [ -n "$TMUX" ]; then notify-me now; fi`, "notify-me", `if [ -n "$TMUX" ]; then notify-me now; fi`},
		{`for f in a b; do notify-me "$f"; done`, "notify-me", `for f in a b; do notify-me "$f"; done`},
		{`case "$1" in stop) notify-me;; esac`, "notify-me", `case "$1" in stop) notify-me;; esac`},
		{`msg="waiting for CI in progress"; notify-me "$msg"`, "notify-me", `msg="waiting for CI in progress"; notify-me "$msg"`},
		{`[ -n "$TMUX" ] || exit 0; notify-me now`, "notify-me", `[ -n "$TMUX" ] || exit 0; notify-me now`},
		{`if test -n "$TMUX"; then :; fi; exit-hook now`, "exit-hook", `if test -n "$TMUX"; then :; fi; exit-hook now`},
		{"! notify-me now", "notify-me", "* notify-me *"},
		{`'/Applications/My Tool.app/Contents/hook' run`, "My Tool", "*My Tool.app*"},
		{"FOO=1 notify-me now", "notify-me", "* notify-me *"},
		{"npx foo-hook || true", "foo-hook", "npx foo-hook || true"},
		{"command -v x >/dev/null && x hook", "x", "command -v x >/dev/null && x hook"},
		{"API_TOKEN=abc123 x && y", "x", "API_TOKEN=* x && y"},
		{"osascript -e 'display notification \"x\"'", "osascript", "osascript -e 'display notification \"x\"'"},
		{`curl -s "https://x.example/h?token=abc12345"`, "curl", `curl -s "https://x.example/*"`},
		{"docker compose up -d web", "docker", "docker compose up -d *"},
		{"/usr/bin/curl -fsSL https://x.example/a || true", "curl", "/usr/bin/curl -* https://x.example/* || true"},
		{`curl -d "hello" ntfy.sh/topic`, "curl", `curl -d "*" ntfy.sh/*`},
		{`say "done"`, "say", `say "done"`},
		{"/opt/homebrew/bin/node ~/.claude/hooks/notify.js", "notify.js", "*/notify.js"},
		{"/Users/x/.nvm/versions/node/v22.1.0/bin/node /srv/a.js x", "a.js", "*/a.js *"},
		{"/opt/homebrew/bin/python3.12 -m guard", "guard", "* guard"},
		{"~/.mytool/bin/run stop", "mytool", "*/.mytool/*"},
		{"~/.claude/hooks/run pre", "run", "*/run *"},
		{"/Applications/Foo.app/Contents/MacOS/task hook", "Foo", "*Foo.app*"},
		{"/opt/homebrew/bin/jq -r .a", "jq", "/opt/homebrew/bin/jq -r .a"},
		{"cd /srv/app && make lint", "make", "cd /srv/app && make lint"},
		{"gh secret set hunter -b x", "gh", "gh secret set * -b *"},
		{"docker login hunter", "docker", "docker login *"},
		{"echo x | docker login --password-stdin", "echo", "echo * | docker login --password-stdin"},
	} {
		name, rule := programOf(tc.command)
		if name != tc.name || rule.Command != tc.rule {
			t.Errorf("%s\n  = %q %q, want %q %q", tc.command, name, rule.Command, tc.name, tc.rule)
		}
	}
	for _, command := range []string{
		`curl -s "https://api.example.com/{id}?key=SECRET123abc" | cat`,
		`curl -H "Authorization: Bearer SECRET123abc" https://x.example/${Y}`,
		`curl -s https://user:SECRET123abc@example.com/h/${X}`,
		`curl -uuser:SECRETabc https://x.example/h`,
		`curl https://ntfy.sh/SECRETabc -d done`,
		`docker login -u me -p SECRETabc reg.example`,
		`echo SECRET123abc | tool login`,
		`echo SECRET | docker login --password-stdin`,
		`curl -fsSu admin:SECRET https://x.example/job`,
		`curl -u "admin:SECRET SECRET" https://x.example/job`,
		`curl --proxy-user bob:SECRET https://x.example`,
		`curl ntfy.sh/SECRET`,
		`docker login -pSECRET reg.example`,
		`docker login -p 'SECRET SECRET'`,
		`gh secret set NAME -b SECRET`,
		`docker login -p SECRET.a/b reg.example`,
		`vault login SECRET`,
		`curl -d x ntfy.sh/a SECRET/login`,
		`open https://ntfy.sh/SECRETabc`,
		`bash -c "curl -su admin:SECRET https://x.example/a"`,
		`/usr/bin/curl -u admin:SECRET https://x.example/a`,
		`mysql -uroot -pSECRET -e 'select 1'`,
		`KEY=SECRET curl --data=SECRET https://SECRET:SECRET@x.example/a`,
	} {
		if _, rule := programOf(command); strings.Contains(rule.Command, "SECRET") || !wildcard(rule.Command, command) || rule.Command == "*" {
			t.Errorf("rule for %q = %q, want it to match without the credential", command, rule.Command)
		}
	}
	for _, command := range []string{"", "*", "node -e 'x()'", "sh -c 'a; b'", "echo a; echo b", `"unterminated`, "git diff --quiet || exit 2", "FOO=1", "/bin/ls | wc"} {
		if _, rule := programOf(command); command != "" && !wildcard(rule.Command, command) {
			t.Errorf("rule %q does not match its own command %q", rule.Command, command)
		}
	}
}

func TestNativeHooks_TellsWhoWroteEach(t *testing.T) {
	e := newEnv(t)
	settings := filepath.Join(e.home, ".claude", "settings.json")
	script := filepath.Join(e.home, "bin", "check.sh")
	write(t, script, "#!/bin/sh\n")
	write(t, settings, `{"hooks":{"Stop":[
		{"hooks":[{"type":"command","command":"sh `+script+`"},{"type":"command","command":"~/bin/gone.sh"}]}]}}`)
	write(t, filepath.Join(e.home, ".omp", "agent", "extensions", "pane-hooks.ts"), ompCode)
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, claudeEntry)})
	rows := rowsOf(t, e.service)
	mine := row(t, rows, func(r NativeHook) bool { return r.Entry == "guard" })
	if mine.Event != "PreToolUse" || mine.Matcher != "Bash" || mine.Editable || mine.Program != "" {
		t.Errorf("own row = %+v", mine)
	}
	check := row(t, rows, func(r NativeHook) bool { return r.Program == "check.sh" })
	if len(check.Files) != 1 || check.Files[0].Missing || !check.Editable {
		t.Errorf("check row = %+v", check)
	}
	gone := row(t, rows, func(r NativeHook) bool { return r.Program == "gone.sh" })
	if len(gone.Files) != 1 || !gone.Files[0].Missing {
		t.Errorf("gone row = %+v", gone)
	}
	file := row(t, rows, func(r NativeHook) bool { return r.Target == "omp" })
	if file.Source != "pane-hooks.ts" || file.Event != "" || len(file.Files) != 1 {
		t.Errorf("file row = %+v", file)
	}
	text, err := e.service.HookFileText(check.ID, script)
	must(t, err)
	if string(text) != "#!/bin/sh\n" {
		t.Errorf("script text = %q", text)
	}
	if _, err := e.service.HookFileText(gone.ID, gone.Files[0].Path); !errors.Is(err, ErrNoHookFile) {
		t.Errorf("a missing script = %v, want ErrNoHookFile", err)
	}
	if _, err := e.service.HookFileText(check.ID, settings); err == nil {
		t.Error("a file the row does not name must not be read")
	}
}

func TestNativeHooks_ShowsOnlyWhatACommandRuns(t *testing.T) {
	e := newEnv(t)
	key := filepath.Join(e.home, ".ssh", "id")
	write(t, key, "secret")
	write(t, filepath.Join(e.home, ".claude", "settings.json"), `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"cat `+key+`"}]}]}}`)
	if files := rowsOf(t, e.service)[0].Files; len(files) != 0 {
		t.Fatalf("files = %+v", files)
	}
}

func TestNativeHooks_TellsACommandsOwnCondition(t *testing.T) {
	e := newEnv(t)
	write(t, filepath.Join(e.home, ".claude", "settings.json"), `{"hooks":{"PreToolUse":[
		{"matcher":"Bash","hooks":[{"type":"command","command":"guard","if":"Bash(git *)"}]}]}}`)
	if got := row(t, rowsOf(t, e.service), func(r NativeHook) bool { return true }).Condition; got != "Bash(git *)" {
		t.Errorf("condition = %q", got)
	}
}

func TestMarkSeen_LaterHooksAreNew(t *testing.T) {
	e := newEnv(t)
	settings := filepath.Join(e.home, ".claude", "settings.json")
	write(t, settings, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"one"}]}]}}`)
	list, err := e.service.NativeHooks()
	must(t, err)
	if list.Recorded || list.Hooks[0].New {
		t.Fatalf("nothing is new before the first record: %+v", list)
	}
	must(t, e.service.MarkSeen())
	write(t, settings, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"two"}]},{"hooks":[{"type":"command","command":"one"}]}]}}`)
	rows := rowsOf(t, e.service)
	if !rows[0].New || rows[1].New || rows[1].FirstSeen == "" {
		t.Fatalf("rows = %+v", rows)
	}
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, claudeEntry)})
	if mine := row(t, rowsOf(t, e.service), func(r NativeHook) bool { return r.Entry != "" }); mine.New {
		t.Fatalf("a hook of our own is never news: %+v", mine)
	}
}

const blockedRules = "targets: {}\nhooks:\n  blocked:\n    - command: '*/tool-hook *'\n    - file: tool-*\n"

func TestBlocked_SyncTakesOutOnlyWhatTheRuleNames(t *testing.T) {
	e := newEnv(t)
	settings := filepath.Join(e.home, ".claude", "settings.json")
	extension := filepath.Join(e.home, ".omp", "agent", "extensions", "tool-x.ts")
	before := `{"model":"x","hooks":{
		"Stop":[{"hooks":[{"type":"command","command":"/opt/tool-hook stop"}]},{"hooks":[{"type":"command","command":"mine"}]}],
		"SessionStart":[{"hooks":[{"type":"command","command":"/opt/tool-hook go"},{"type":"command","command":"mine too"}]}]}}`
	write(t, settings, before)
	write(t, extension, ompCode)
	write(t, filepath.Join(e.home, ".omp", "agent", "extensions", "mine.ts"), ompCode)
	write(t, e.config, blockedRules)
	p, err := e.service.Preview()
	must(t, err)
	if got := actions(p); got != "claude:*/tool-hook *:remove,omp:tool-x.ts:remove" && got != "omp:tool-x.ts:remove,claude:*/tool-hook *:remove" {
		t.Fatalf("plan = %s", got)
	}
	if read(t, settings) != before {
		t.Fatal("a preview wrote to the target")
	}
	result := sync(t, e.service)
	after := events(t, settings, true)
	if len(after["Stop"]) != 1 || command(t, after["Stop"][0]) != "mine" || len(after["SessionStart"]) != 1 {
		t.Fatalf("after = %+v", after)
	}
	if exists(extension) || !exists(filepath.Join(e.home, ".omp", "agent", "extensions", "mine.ts")) {
		t.Fatal("only the named file goes")
	}
	p, err = e.service.Preview()
	must(t, err)
	if len(p.Changes) != 0 {
		t.Fatalf("second sync plans %s", actions(p))
	}
	for _, id := range result.BackupIDs {
		p, err := e.service.PreviewRestore(id)
		must(t, err)
		_, err = e.service.Restore(id, p.Revision)
		must(t, err)
	}
	if len(events(t, settings, true)["Stop"]) != 2 || !exists(extension) {
		t.Fatal("the backups put the hooks back")
	}
}

func TestMatchBlocked_SaysWhatASyncTakesOutAndWhatStays(t *testing.T) {
	e := newEnv(t)
	settings := filepath.Join(e.home, ".claude", "settings.json")
	write(t, settings, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/x/tool-hook stop"},{"type":"command","command":"mine"}]}]}}`)
	write(t, filepath.Join(e.home, ".codex", "config.toml"), "[[hooks.Stop]]\n[[hooks.Stop.hooks]]\ntype = \"command\"\ncommand = \"/x/tool-hook inline\"\n")
	matches, err := e.service.MatchBlocked([]External{{Command: "*/tool-hook *"}, {Command: "none *"}})
	must(t, err)
	got := map[string]string{}
	for _, u := range matches[0] {
		got[u.Target] = strings.Join(u.Commands["Stop"], ",") + "|" + u.Reason
	}
	if got["claude"] != "/x/tool-hook stop|" || got["codex"] != "/x/tool-hook inline|"+blockedReadOnlyMessage {
		t.Errorf("matches = %v", got)
	}
	if len(matches[0]) != 2 || len(matches[1]) != 0 {
		t.Errorf("matches = %+v", matches)
	}
	write(t, e.config, "targets: {}\nhooks:\n  entries:\n    bad: {bindings: {nobody: {events: {Stop: [{}]}}}}\n")
	if broken, err := e.service.MatchBlocked([]External{{Command: "*/tool-hook *"}}); err != nil || len(broken[0]) != 2 {
		t.Errorf("beside an entry sync refuses, matches = %+v, %v", broken, err)
	}
	write(t, e.config, "targets: {}\n")
	p, err := e.service.PreviewMutation(Mutation{Block: []External{{Command: "*/tool-hook *"}}})
	must(t, err)
	for _, c := range p.Changes {
		if removed := c.Events != nil && len(c.Events.Removed) == 1; removed != (c.Action == "remove") || len(c.Commands["Stop"]) != 1 {
			t.Errorf("%s: %s, events %+v, commands %v", c.Target, c.Action, c.Events, c.Commands)
		}
	}
}

func TestBlocked_LeavesAProjectWithItsOwnConfig(t *testing.T) {
	e := newEnv(t)
	root := t.TempDir()
	settings := filepath.Join(root, ".claude", "settings.json")
	write(t, settings, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/x/tool-hook stop"}]}]}}`)
	write(t, e.config, blockedRules+"  projects:\n    "+root+":\n      entries: {}\n")
	p, err := e.service.Preview()
	must(t, err)
	if len(p.Changes) != 1 || p.Changes[0].Root != root {
		t.Fatalf("a project of the global config is covered: %s", actions(p))
	}
	write(t, filepath.Join(root, ".skillshare", "config.yaml"), "targets: []\n")
	p, err = e.service.Preview()
	must(t, err)
	for _, c := range p.Changes {
		if c.Blocked != nil {
			t.Fatalf("plan = %s", actions(p))
		}
	}
}

func TestBlocked_ANewRuleOutdatesTheRevision(t *testing.T) {
	e := newEnv(t)
	write(t, filepath.Join(e.home, ".codex", "config.toml"), "[[hooks.Stop]]\n[[hooks.Stop.hooks]]\ntype = \"command\"\ncommand = \"/x/tool-hook a\"\n")
	revision := func(rule string) string {
		write(t, e.config, "targets: {}\nhooks:\n  blocked:\n    - command: '"+rule+"'\n")
		p, err := e.service.Preview()
		must(t, err)
		return p.Revision
	}
	if revision("*/tool-hook *") == revision("*/tool-hook a") {
		t.Fatal("two rules share a revision")
	}
}

func TestBlocked_KeepsHooksAConfigOwns(t *testing.T) {
	e := newEnv(t)
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, claudeEntry)})
	save(t, e.service, Mutation{Block: []External{{Command: "echo *"}}})
	if got := events(t, filepath.Join(e.home, ".claude", "settings.json"), true)["PreToolUse"]; len(got) != 1 {
		t.Fatalf("own hook = %+v", got)
	}
}

func TestBlocked_AHookLeavingTheConfigIsRemovedOnce(t *testing.T) {
	e := newEnv(t)
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, claudeEntry)})
	write(t, e.config, "targets: {}\nhooks:\n  blocked:\n    - command: 'echo *'\n")
	r := sync(t, e.service)
	if actions(r.Plan) != "claude:guard:remove" {
		t.Errorf("plan = %s", actions(r.Plan))
	}
	if rows := rowsOf(t, e.service); len(rows) != 0 {
		t.Errorf("rows = %+v, want none", rows)
	}
}

func TestBlocked_AHookTakenOverStays(t *testing.T) {
	e := newEnv(t)
	settings := filepath.Join(e.home, ".claude", "settings.json")
	write(t, settings, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/opt/tool-hook stop"}]}]}}`)
	write(t, e.config, blockedRules)
	save(t, e.service, Mutation{Name: "stop", Adopt: true, Entry: entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"/opt/tool-hook stop"}]}]}}}}`)})
	if got := events(t, settings, true)["Stop"]; len(got) != 1 {
		t.Fatalf("Stop = %+v, want the hook kept once", got)
	}
}

func TestBlocked_ABlockBeingReplacedIsNotAlsoRemoved(t *testing.T) {
	e := newEnv(t)
	path, err := e.service.nativePath("antigravity")
	must(t, err)
	write(t, path, `{"stop":{"Stop":[{"type":"command","command":"/opt/tool-hook stop"}]}}`)
	write(t, e.config, blockedRules)
	save(t, e.service, Mutation{Name: "stop", Replace: true, Entry: entry(t, `{"bindings":{"antigravity":{"events":{"Stop":[{"type":"command","command":"mine"}]}}}}`)})
	if got := read(t, path); !strings.Contains(got, "mine") || strings.Contains(got, "tool-hook") {
		t.Fatalf("file = %s", got)
	}
}

func TestBlocked_LeavesLinksAlone(t *testing.T) {
	e := newEnv(t)
	real := filepath.Join(filepath.Dir(e.home), "tool-x.ts")
	link := filepath.Join(e.home, ".omp", "agent", "extensions", "tool-x.ts")
	write(t, real, ompCode)
	must(t, os.MkdirAll(filepath.Dir(link), 0755))
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	write(t, e.config, blockedRules)
	sync(t, e.service)
	if !exists(link) || !exists(real) {
		t.Fatal("a linked file must stay")
	}
	p, err := e.service.Preview()
	must(t, err)
	if len(p.Changes) != 1 || p.Changes[0].Action != "inactive" || p.Changes[0].Message != blockedLinkMessage {
		t.Fatalf("changes = %+v, want the reason it stays", p.Changes)
	}
}

func TestBlocked_ReportsWhatALinkedCopilotFileRuns(t *testing.T) {
	e := newEnv(t)
	real := filepath.Join(filepath.Dir(e.home), "tools.json")
	link := filepath.Join(e.home, ".copilot", "hooks", "tools.json")
	const body = `{"version":1,"hooks":{"sessionStart":[{"type":"command","bash":"/x/tool-hook start"}]}}`
	write(t, real, body)
	must(t, os.MkdirAll(filepath.Dir(link), 0755))
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	matches, err := e.service.MatchBlocked([]External{{Command: "*/tool-hook *"}})
	must(t, err)
	if len(matches[0]) != 1 || matches[0][0].Reason != blockedLinkMessage || strings.Join(matches[0][0].Commands["sessionStart"], "|") != "/x/tool-hook start" {
		t.Fatalf("matches = %+v, want the linked file with the reason it stays", matches)
	}
	must(t, e.service.AddBlocked(External{Command: "*/tool-hook *"}))
	sync(t, e.service)
	if data, err := os.ReadFile(real); err != nil || string(data) != body {
		t.Errorf("the linked file changed: %s, %v", data, err)
	}
}

func TestNativeHooks_ListsHooksInLinkedFiles(t *testing.T) {
	const events = `{"Stop":[{"hooks":[{"type":"command","command":"/x/tool-hook stop"}]}]}`
	for _, c := range []struct {
		target, link, body string
		project            bool
	}{
		{"copilot", ".copilot/hooks/tools.json", `{"version":1,"hooks":{"sessionStart":[{"type":"command","bash":"/x/tool-hook stop"}]}}`, false},
		{"codex", ".codex/config.toml", "[[hooks.Stop]]\n[[hooks.Stop.hooks]]\ntype = \"command\"\ncommand = \"/x/tool-hook stop\"\n", false},
		{"droid", ".factory/hooks/hooks.json", events, false},
		{"claude", ".claude/settings.local.json", `{"hooks":` + events + `}`, true},
		{"muse", ".config/muse/managed.json", `{"hooks":` + events + `}`, false},
	} {
		t.Run(c.target, func(t *testing.T) {
			e := newEnv(t)
			write(t, filepath.Join(e.home, ".config", "muse", "settings.json"), `{"managed_hooks_path":"managed.json"}`)
			s, root := e.service, e.home
			if c.project {
				root = filepath.Join(filepath.Dir(e.home), "work")
				must(t, os.MkdirAll(root, 0755))
				s = s.scoped(root)
			}
			real, link := filepath.Join(filepath.Dir(e.home), "real-"+c.target), filepath.Join(root, filepath.FromSlash(c.link))
			write(t, real, c.body)
			must(t, os.MkdirAll(filepath.Dir(link), 0755))
			if err := os.Symlink(real, link); err != nil {
				t.Skip(err)
			}
			rows := s.nativeHooks(&Source{}, ledger{})
			if len(rows) != 1 || rows[0].Target != c.target || rows[0].Path != link || rows[0].Editable || rows[0].Removable || rows[0].Importable {
				t.Errorf("hooks = %+v, want the one at the link, which nothing here can change", rows)
			}
		})
	}
}

func TestNativeHooks_ListsItsOwnCopilotFileMovedBehindALink(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, "targets: {}\nhooks:\n  entries:\n    check:\n      bindings:\n        copilot: {events: {sessionStart: [{type: command, bash: /x/check}]}}\n")
	sync(t, e.service)
	dir := filepath.Join(e.home, ".copilot", "hooks")
	files, err := os.ReadDir(dir)
	must(t, err)
	path, real := filepath.Join(dir, files[0].Name()), filepath.Join(filepath.Dir(e.home), "moved.json")
	must(t, os.Rename(path, real))
	if err := os.Symlink(real, path); err != nil {
		t.Skip(err)
	}
	list, err := e.service.NativeHooks()
	must(t, err)
	if len(list.Hooks) != 1 || list.Hooks[0].Entry != "check" {
		t.Errorf("hooks = %+v, want the hook the link still runs", list.Hooks)
	}
}

func TestNativeHooks_ListsALinkedDroidSettingsFile(t *testing.T) {
	e := newEnv(t)
	real := filepath.Join(filepath.Dir(e.home), "droid.json")
	link := filepath.Join(e.home, ".factory", "settings.json")
	write(t, real, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/x/tool-hook stop"}]}]}}`)
	must(t, os.MkdirAll(filepath.Dir(link), 0755))
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	list, err := e.service.NativeHooks()
	must(t, err)
	if len(list.Hooks) != 1 || list.Hooks[0].Target != "droid" || list.Hooks[0].Removable {
		t.Errorf("hooks = %+v, want Droid's hook, which nothing here can edit", list.Hooks)
	}
	matches, err := e.service.MatchBlocked([]External{{Command: "*/tool-hook *"}})
	must(t, err)
	if len(matches[0]) != 1 || matches[0][0].Reason != blockedReadOnlyMessage {
		t.Errorf("matches = %+v, want the reason it stays", matches)
	}
}

func TestBlocked_LeavesALinkedSettingsFileAlone(t *testing.T) {
	e := newEnv(t)
	real, link := filepath.Join(filepath.Dir(e.home), "settings.json"), filepath.Join(e.home, ".claude", "settings.json")
	write(t, real, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/opt/tool-hook stop"}]}]}}`)
	must(t, os.MkdirAll(filepath.Dir(link), 0755))
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	write(t, e.config, blockedRules)
	if r := sync(t, e.service); len(r.Applied) != 0 || actions(r.Plan) != "claude:*/tool-hook *:inactive" {
		t.Fatalf("applied = %v, plan = %s", r.Applied, actions(r.Plan))
	}
	if rows := rowsOf(t, e.service); len(rows) != 1 || rows[0].Removable || rows[0].Importable {
		t.Fatalf("rows = %+v, want the hook listed and read-only", rows)
	}
}

func TestBlocked_LeavesFoldersAndFilesSyncNeverWrites(t *testing.T) {
	e := newEnv(t)
	e.service.OpenCodeVersion = func(string) (string, error) { return "2.0.0", nil }
	folder := filepath.Join(e.home, ".config", "opencode", "plugins", "tool-pkg", "index.ts")
	factory := filepath.Join(e.home, ".omp", "agent", "hooks", "pre", "tool-x.ts")
	write(t, folder, "export default {}\n")
	write(t, factory, ompCode)
	write(t, e.config, blockedRules)
	r := sync(t, e.service)
	if !exists(folder) || !exists(factory) || len(r.Applied) != 0 {
		t.Fatalf("applied = %v, want both to stay", r.Applied)
	}
	if actions(r.Plan) != "omp:tool-x.ts:inactive,opencode:tool-pkg:inactive" {
		t.Errorf("plan = %s", actions(r.Plan))
	}
	if pkg := row(t, rowsOf(t, e.service), func(r NativeHook) bool { return r.Target == "opencode" }); pkg.Removable {
		t.Errorf("a folder is not removed here: %+v", pkg)
	}
	if _, err := e.service.PreviewNativeEdits([]NativeEdit{{Target: "opencode", Source: "tool-pkg"}}); err == nil || !strings.Contains(err.Error(), "remove it yourself") {
		t.Errorf("deleting a folder = %v", err)
	}
}

func TestBlocked_AGroupKeepsItsOtherCommands(t *testing.T) {
	theirs, mine := `{"type":"command","command":"/opt/tool-hook stop"}`, `{"type":"command","command":"mine"}`
	for name, file := range map[string]struct{ path, body string }{
		"group": {".claude/settings.json", `{"model":"x","hooks":{"Stop":[{"matcher":"","hooks":[` + theirs + `,` + mine + `]}]}}`},
		"block": {".gemini/config/hooks.json", `{"team":{"enabled":false,"Stop":[` + theirs + `,` + mine + `]}}`},
		"file":  {".copilot/hooks/team.json", `{"version":1,"hooks":{"stop":[{"type":"command","bash":"/opt/tool-hook stop"},{"type":"command","bash":"mine"}]}}`},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			path := filepath.Join(e.home, filepath.FromSlash(file.path))
			write(t, path, file.body)
			write(t, e.config, blockedRules)
			r := sync(t, e.service)
			got := read(t, path)
			if strings.Contains(got, "tool-hook") || !strings.Contains(got, "mine") || strings.Contains(file.body, "enabled") != strings.Contains(got, "enabled") {
				t.Fatalf("file = %s", got)
			}
			if len(r.Plan.Changes) != 1 || len(r.BackupIDs) != 1 {
				t.Fatalf("plan = %+v", r.Plan.Changes)
			}
			for _, commands := range r.Plan.Changes[0].Commands {
				if len(commands) != 1 || !strings.Contains(commands[0], "tool-hook") {
					t.Errorf("commands = %v, want only what goes", commands)
				}
			}
			p, err := e.service.PreviewRestore(r.BackupIDs[0])
			must(t, err)
			_, err = e.service.Restore(r.BackupIDs[0], p.Revision)
			must(t, err)
			if rows := rowsOf(t, e.service); len(rows) != 2 {
				t.Errorf("after a restore = %+v, want both hooks", rows)
			}
		})
	}
}

func TestBlocked_SaysWhatSyncDoesNotEdit(t *testing.T) {
	e := newEnv(t)
	hook := `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/opt/tool-hook stop"}]}]}}`
	write(t, filepath.Join(e.home, ".factory", "settings.json"), hook)
	write(t, filepath.Join(e.home, ".codex", "config.toml"), "[[hooks.Stop]]\n[[hooks.Stop.hooks]]\ntype = \"command\"\ncommand = \"/opt/tool-hook stop\"\n")
	write(t, e.config, blockedRules)
	r := sync(t, e.service)
	if actions(r.Plan) != "codex:*/tool-hook *:inactive,droid:*/tool-hook *:inactive" || len(r.Applied) != 0 {
		t.Fatalf("plan = %s, applied = %v", actions(r.Plan), r.Applied)
	}
	if r.Plan.Changes[0].Message != blockedReadOnlyMessage {
		t.Errorf("message = %q", r.Plan.Changes[0].Message)
	}
}

func TestBlocked_FileAnEntryNeedsIsAConflict(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".omp", "agent", "extensions", "skillshare-demo.ts")
	write(t, path, "// mine\n")
	write(t, e.config, "targets: {}\nhooks:\n  blocked:\n    - file: skillshare-*\n")
	p, err := e.service.PreviewMutation(Mutation{Name: "demo", Entry: ompEntry(t, "omp")})
	must(t, err)
	if !p.Blocked || actions(p) != "omp:demo:conflict" {
		t.Fatalf("plan = %s, want only the conflict", actions(p))
	}
}

func TestNativeHooks_AnotherConfigsHooksStayItsOwn(t *testing.T) {
	e := newEnv(t)
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, claudeEntry)})
	second := *e.service
	second.ConfigPath = filepath.Join(filepath.Dir(e.config), "other.yaml")
	write(t, second.ConfigPath, "targets: {}\n")
	r := rowsOf(t, &second)
	if len(r) != 1 || !r[0].Other || r[0].Entry != "guard" || !strings.HasPrefix(r[0].Group, "other:") {
		t.Fatalf("rows = %+v", r)
	}
}

func TestNativeHooks_LeavesOutARootWithItsOwnConfig(t *testing.T) {
	e := newEnv(t)
	root := filepath.Join(filepath.Dir(e.home), "repo")
	write(t, filepath.Join(root, ".claude", "settings.json"), `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"x"}]}]}}`)
	write(t, e.config, "targets: {}\nhooks:\n  projects:\n    "+filepath.ToSlash(root)+": {}\n")
	if r := rowsOf(t, e.service); len(r) != 1 || r[0].Project == "" {
		t.Fatalf("rows = %+v, want the root's hook", r)
	}
	e.project(root)
	if r := rowsOf(t, e.service); len(r) != 0 {
		t.Fatalf("rows = %+v, want none", r)
	}
}

func TestPreviewNativeEdits_RefusesAFileSkillshareWrote(t *testing.T) {
	e := newEnv(t)
	save(t, e.service, Mutation{Name: "demo", Entry: ompEntry(t, "omp")})
	if _, err := e.service.PreviewNativeEdits([]NativeEdit{{Target: "omp", Source: "skillshare-demo.ts"}}); err == nil {
		t.Fatal("a managed file is removed with its hook, not here")
	}
}

func TestMutation_BlockAndUnblockKeepTheConfig(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, "targets: {} # keep\nhooks:\n  external:\n    - file: a.ts\n")
	rule := External{Command: "*/x *"}
	save(t, e.service, Mutation{Block: []External{rule}})
	if got := read(t, e.config); !strings.Contains(got, "# keep") || !strings.Contains(got, "blocked:") || !strings.Contains(got, "file: a.ts") {
		t.Fatalf("config = %s", got)
	}
	save(t, e.service, Mutation{Unblock: []External{rule}})
	if got := read(t, e.config); strings.Contains(got, "blocked") || !strings.Contains(got, "file: a.ts") {
		t.Fatalf("config = %s", got)
	}
	if _, err := e.service.PreviewMutation(Mutation{Block: []External{rule}, Name: "x"}); err == nil {
		t.Fatal("a rule is changed on its own")
	}
	if _, err := e.service.PreviewMutation(Mutation{Block: []External{{Command: "*"}}}); err == nil {
		t.Fatal("a rule for every hook must be refused")
	}
}

func TestRuns_CountsEachRunOnce(t *testing.T) {
	e := newEnv(t)
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	write(t, filepath.Join(e.home, ".claude", "settings.json"), `{"hooks":{"PostToolUse":[{"hooks":[{"type":"command","command":"fmt"}]}],"Stop":[{"hooks":[{"type":"command","command":"check"}]}]}}`)
	post := `{"uuid":"a","timestamp":"2026-12-31T10:00:00Z","attachment":{"type":"hook_success","hookEvent":"PostToolUse","command":"fmt","durationMs":12}}` + "\n"
	stop := `{"uuid":"b","timestamp":"2026-12-30T10:00:00Z","subtype":"stop_hook_summary","hookInfos":[{"command":"check","durationMs":30},{"command":"other","durationMs":1}]}` + "\n"
	stopLine := `{"uuid":"c","timestamp":"2026-12-30T10:00:00Z","attachment":{"type":"hook_success","hookEvent":"Stop","command":"check","durationMs":30}}` + "\n"
	old := `{"uuid":"d","timestamp":"2026-12-01T10:00:00Z","attachment":{"type":"hook_success","hookEvent":"PostToolUse","command":"fmt","durationMs":12}}` + "\n"
	unknown := `{"uuid":"e","timestamp":"2026-12-31T10:00:00Z","attachment":{"type":"hook_success","hookEvent":"PostToolUse","command":"fmt"}}` + "\n"
	session := filepath.Join(e.home, ".claude", "projects", "p", "s.jsonl")
	write(t, session, post+stop+stopLine+old+unknown+"not json \"hook_\n")
	write(t, filepath.Join(e.home, ".claude", "projects", "p", "resumed.jsonl"), post)
	for _, path := range []string{session, filepath.Join(e.home, ".claude", "projects", "p", "resumed.jsonl")} {
		must(t, os.Chtimes(path, now, now))
	}
	cache := &RunCache{}
	runs, err := e.service.Runs(cache, now)
	must(t, err)
	if len(runs.Dates) != 7 || runs.Dates[6] != "2026-12-31" {
		t.Fatalf("dates = %v", runs.Dates)
	}
	if got := runs.Groups["program::fmt"]; got == nil || got.Days[6] != 1 || got.P50 != 12 {
		t.Fatalf("fmt = %+v", got)
	}
	if got := runs.Groups["program::check"]; got == nil || got.Days[5] != 1 {
		t.Fatalf("check = %+v", got)
	}
	// What Claude adds later is counted without reading the file again.
	added := strings.Replace(post, `"a"`, `"f"`, 1)
	f, err := os.OpenFile(session, os.O_APPEND|os.O_WRONLY, 0)
	must(t, err)
	_, err = f.WriteString(added + added[:20])
	must(t, err)
	must(t, f.Close())
	runs, err = e.service.Runs(cache, now)
	must(t, err)
	if got := runs.Groups["program::fmt"].Days[6]; got != 2 {
		t.Fatalf("after an append = %d", got)
	}
}

func TestRuns_GivesARunToTheMatcherThatFits(t *testing.T) {
	e := newEnv(t)
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	write(t, filepath.Join(e.home, ".claude", "settings.json"), `{"hooks":{"PostToolUse":[
		{"matcher":"Edit|Write","hooks":[{"type":"command","command":"fmt"}]},
		{"matcher":"Bash","hooks":[{"type":"command","command":"fmt"}]}]}}`)
	session := filepath.Join(e.home, ".claude", "projects", "p", "s.jsonl")
	write(t, session, `{"uuid":"a","timestamp":"2026-12-31T10:00:00Z","attachment":{"type":"hook_success","hookEvent":"PostToolUse","hookName":"PostToolUse:Bash","command":"fmt","durationMs":12}}`+"\n")
	must(t, os.Chtimes(session, now, now))
	runs, err := e.service.Runs(&RunCache{}, now)
	must(t, err)
	bash := row(t, rowsOf(t, e.service), func(r NativeHook) bool { return r.Matcher == "Bash" })
	if len(runs.Hooks) != 1 || runs.Hooks[bash.ID] == nil || runs.Groups[bash.Group].Days[6] != 1 {
		t.Fatalf("hooks = %+v, group = %+v", runs.Hooks, runs.Groups[bash.Group])
	}
}

func TestDropEdits_TakesOutOnlyTheNamedHooks(t *testing.T) {
	e := newEnv(t)
	settings := filepath.Join(e.home, ".claude", "settings.json")
	write(t, settings, `{"model":"x","hooks":{"Stop":[{"matcher":"","hooks":[{"type":"command","command":"mine"},{"type":"command","command":"theirs a"}]},{"hooks":[{"type":"command","command":"theirs b"}]}]}}`)
	copilot := filepath.Join(e.home, ".copilot", "hooks", "team.json")
	write(t, copilot, `{"version":1,"hooks":{"sessionStart":[{"type":"command","bash":"theirs c"},{"type":"command","bash":"mine"}]}}`)
	pi := filepath.Join(e.home, ".pi", "agent", "extensions", "guard.ts")
	write(t, pi, "export default () => {}\n")
	var ids []string
	for _, r := range rowsOf(t, e.service) {
		if r.Path == pi || len(r.Commands) > 0 && strings.HasPrefix(r.Commands[0], "theirs") {
			ids = append(ids, r.ID)
		}
	}
	if len(ids) != 4 {
		t.Fatalf("rows to drop = %d, want 4", len(ids))
	}
	edits, err := e.service.DropEdits(ids)
	must(t, err)
	p, err := e.service.PreviewNativeEdits(edits)
	must(t, err)
	result, err := e.service.ApplyNativeEdits(edits, p.Revision)
	must(t, err)
	rows := rowsOf(t, e.service)
	if len(rows) != 2 || rows[0].Commands[0] != "mine" || rows[1].Commands[0] != "mine" {
		t.Errorf("left = %+v, want the two mine hooks", rows)
	}
	if exists(pi) || len(result.BackupIDs) != 3 {
		t.Errorf("pi file exists = %v, backups = %v, want a deleted file and three backups", exists(pi), result.BackupIDs)
	}
	if text := read(t, settings); !strings.Contains(text, `"model":"x"`) {
		t.Errorf("settings lost other keys: %s", text)
	}
	if _, err := e.service.DropEdits(ids); err == nil {
		t.Error("dropping hooks that are gone must fail")
	}
}

func TestDropEdits_RefusesManagedHooks(t *testing.T) {
	e := newEnv(t)
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, claudeEntry)})
	sync(t, e.service)
	if len(rowsOf(t, e.service)) == 0 {
		t.Fatal("no managed row")
	}
	for _, r := range rowsOf(t, e.service) {
		if _, err := e.service.DropEdits([]string{r.ID}); r.Entry == "" || err == nil {
			t.Errorf("row %+v: err = %v, want a managed row to be refused", r, err)
		}
	}
}
