package hooks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const filesEntry = `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"sh {files}/check.sh --quick"}]}]},"files":{"check.sh":"#!/bin/sh\n"}}}}`

func command(t *testing.T, item any) string {
	t.Helper()
	return handlerCommands(hookHandlers(item)[0])[0]
}

func TestFilesToken_ExpandsInTargetNotInSource(t *testing.T) {
	e := newEnv(t)
	save(t, e.service, Mutation{Name: "check", Entry: entry(t, filesEntry)})
	dir := filepath.Join(e.home, ".claude", "hooks", "skillshare", "check")
	got := command(t, events(t, filepath.Join(e.home, ".claude", "settings.json"), true)["Stop"][0])
	if want := "sh '" + dir + "/check.sh' --quick"; got != want {
		t.Fatalf("command = %s, want %s", got, want)
	}
	if !strings.Contains(read(t, e.config), "sh {files}/check.sh --quick") {
		t.Fatalf("the source must keep {files}:\n%s", read(t, e.config))
	}
	inv, err := e.service.List()
	must(t, err)
	if src := command(t, inv.Source.Entries["check"].Bindings["claude"].Events["Stop"].([]any)[0]); !strings.Contains(src, "{files}") {
		t.Fatalf("listing the hook expanded its source: %s", src)
	}
	if a := actions(inv.Plan); strings.Contains(a, "update") || strings.Contains(a, "conflict") {
		t.Fatalf("a second sync must be idempotent: %s", a)
	}
}

func TestFilesToken_ProjectCommandHoldsNoMachinePath(t *testing.T) {
	e := newEnv(t)
	root := filepath.Join(filepath.Dir(e.home), "repo")
	project := e.project(root)
	must(t, os.MkdirAll(filepath.Join(root, ".git"), 0755))
	handler := `[{"hooks":[{"type":"command","command":"sh {files}/check.sh"}]}]`
	plain := `[{"type":"command","command":"sh {files}/check.sh"}]`
	files := `,"files":{"check.sh":"x"}}`
	save(t, project, Mutation{Name: "check", Entry: entry(t, `{"bindings":{
		"claude":{"events":{"Stop":`+handler+`}`+files+`,
		"codex":{"events":{"Stop":`+handler+`}`+files+`,
		"gemini":{"events":{"AfterAgent":`+handler+`}`+files+`,
		"droid":{"events":{"Stop":`+handler+`}`+files+`,
		"qwen":{"events":{"Stop":`+handler+`}`+files+`,
		"muse":{"events":{"Stop":`+handler+`}`+files+`,
		"cursor":{"events":{"stop":[{"command":"sh {files}/check.sh"}]}`+files+`,
		"copilot":{"events":{"agentStop":`+plain+`}`+files+`,
		"antigravity":{"events":{"Stop":`+plain+`}`+files+`}}`)})
	rows := map[string]NativeHook{}
	for _, r := range rowsOf(t, project) {
		rows[r.Target] = r
	}
	for agent, want := range map[string]string{
		"claude":      `sh "$CLAUDE_PROJECT_DIR/.claude/hooks/skillshare/check/check.sh"`,
		"codex":       `sh "$(git rev-parse --show-toplevel)/.codex/hooks/skillshare/check/check.sh"`,
		"gemini":      `sh $GEMINI_PROJECT_DIR/.gemini/hooks/skillshare/check/check.sh`,
		"droid":       `sh "$FACTORY_PROJECT_DIR"/.factory/hooks/skillshare/check/check.sh`,
		"qwen":        `sh "$QWEN_PROJECT_DIR/.qwen/hooks/skillshare/check/check.sh"`,
		"muse":        `sh ./.muse/hooks/skillshare/check/check.sh`,
		"cursor":      `sh ./.cursor/hooks/skillshare/check/check.sh`,
		"copilot":     `sh ./.github/hooks/skillshare/check/check.sh`,
		"antigravity": `sh ./hooks/skillshare/check/check.sh`,
	} {
		if got := strings.Join(rows[agent].Commands, "|"); got != want {
			t.Errorf("%s = %s, want %s", agent, got, want)
		}
		dir, err := project.scriptDir(agent, "check")
		must(t, err)
		if !exists(filepath.Join(dir, "check.sh")) {
			t.Errorf("%s: no script in %s", agent, dir)
		}
	}
	if content := read(t, filepath.Join(root, ".github", "hooks", "skillshare-check.json")); !strings.Contains(content, `"cwd": "."`) {
		t.Errorf("Copilot needs a folder to start in: %s", content)
	}
}

func TestFilesToken_CodexProjectOutsideGitStartsInItsRoot(t *testing.T) {
	e := newEnv(t)
	project := e.project(filepath.Join(filepath.Dir(e.home), "repo"))
	save(t, project, Mutation{Name: "check", Entry: entry(t, `{"bindings":{"codex":{"events":{"Stop":[{"hooks":[{"type":"command","command":"sh {files}/check.sh"}]}]},"files":{"check.sh":"x"}}}}`)})
	if got := rowsOf(t, project)[0].Commands[0]; got != "sh ./.codex/hooks/skillshare/check/check.sh" {
		t.Errorf("command = %s", got)
	}
}

func TestFilesToken_LeftAloneWithoutScripts(t *testing.T) {
	e := newEnv(t)
	save(t, e.service, Mutation{Name: "brace", Entry: entry(t, `{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo {files}"}]}]}}}}`)})
	if got := command(t, events(t, filepath.Join(e.home, ".claude", "settings.json"), true)["Stop"][0]); got != "echo {files}" {
		t.Fatalf("command = %s", got)
	}
}

func TestExpandFiles_QuotesPerShell(t *testing.T) {
	home := scriptRef{dir: "/home/a b/.x/files"}
	project := scriptRef{dir: ".claude/hooks/skillshare/n", project: projectScripts["claude"]}
	windows := scriptRef{dir: `C:/Users/a b/files`, windows: true}
	for _, tc := range []struct {
		ref             scriptRef
		key, text, want string
	}{
		{home, "command", `sh "{files}/a.sh"`, `sh '/home/a b/.x/files/a.sh'`},
		{home, "command", `ls {files}`, `ls '/home/a b/.x/files'`},
		{home, "exec", `{files}/a.sh`, `/home/a b/.x/files/a.sh`},
		{home, "powershell", `& {files}/a.ps1`, `& '/home/a b/.x/files/a.ps1'`},
		{project, "command", `{files}/a.sh`, `"$CLAUDE_PROJECT_DIR/.claude/hooks/skillshare/n/a.sh"`},
		{windows, "command", `sh {files}/a.sh`, `sh "C:/Users/a b/files/a.sh"`},
		{home, "commandWindows", `sh {files}/a.sh`, `sh "/home/a b/.x/files/a.sh"`},
		{home, "command", `bash "{files}/a.sh --x"`, `bash ""'/home/a b/.x/files/a.sh'" --x"`},
		{home, "command", `sh -c 'cd {files} && ./a.sh'`, `sh -c 'cd '\''/home/a b/.x/files'\'' && ./a.sh'`},
		{home, "command", `sh -c 'cd "{files}" && ./a.sh'`, `sh -c 'cd ""'\''/home/a b/.x/files'\''"" && ./a.sh'`},
		{home, "command", `sh -lc "{files}/a.sh"`, `sh -lc "'/home/a b/.x/files/a.sh'"`},
		{project, "command", `sh -c "{files}/a.sh x"`, `sh -c "\"\$CLAUDE_PROJECT_DIR/.claude/hooks/skillshare/n/a.sh\" x"`},
		{windows, "command", `sh "{files}/a.sh --x"`, `sh "C:/Users/a b/files/a.sh --x"`},
		{project, "commandWindows", `sh {files}/a.sh`, `sh "./.claude/hooks/skillshare/n/a.sh"`},
		{home, "prompt", `read {files}`, `read {files}`},
	} {
		got := expandFiles(map[string]any{tc.key: tc.text}, tc.ref).(map[string]any)[tc.key]
		if got != tc.want {
			t.Errorf("%s %q = %q, want %q", tc.key, tc.text, got, tc.want)
		}
	}
	args := expandFiles(map[string]any{"args": []any{"{files}/a.sh", "-x"}}, home).(map[string]any)["args"].([]any)
	if args[0] != "/home/a b/.x/files/a.sh" || args[1] != "-x" {
		t.Errorf("args = %v", args)
	}
}
