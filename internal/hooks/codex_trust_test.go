package hooks

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// fakeCodex stands in for `codex app-server`: it lists every handler in a home's
// hooks.json under Codex's key format and keeps hooks.state in that home's config.toml.
type fakeCodex struct {
	t           *testing.T
	disabled    map[string]bool
	writes      []map[string]string
	starts      []string // each home started, with "(default)" when CODEX_HOME was left unset
	beforeList  func(home string)
	setTrustErr error
	failHome    string // only this home's write fails, when set
	listErrHome string // this home's hooks/list fails
}

var fakeCodexEvents = map[string]string{"SessionStart": "session_start", "Stop": "stop"}

type fakeCodexServer struct {
	f    *fakeCodex
	home string
}

func (f *fakeCodex) start(home string, defaultHome bool) (CodexAppServer, error) {
	f.starts = append(f.starts, home+map[bool]string{true: "(default)"}[defaultHome])
	return &fakeCodexServer{f, home}, nil
}

func (s *fakeCodexServer) state() map[string]map[string]any {
	var doc struct {
		Hooks struct {
			State map[string]map[string]any `toml:"state"`
		} `toml:"hooks"`
	}
	if data, err := os.ReadFile(filepath.Join(s.home, "config.toml")); err == nil {
		must(s.f.t, toml.Unmarshal(data, &doc))
	}
	if doc.Hooks.State == nil {
		return map[string]map[string]any{}
	}
	return doc.Hooks.State
}

func (s *fakeCodexServer) ListHooks(cwd string) ([]CodexHook, error) {
	if s.f.beforeList != nil {
		s.f.beforeList(s.home)
	}
	if s.f.listErrHome == s.home {
		return nil, fmt.Errorf("hooks/list failed")
	}
	path := filepath.Join(s.home, "hooks.json")
	source := "user"
	if cwd != s.home {
		path, source = filepath.Join(cwd, ".codex", "hooks.json"), "project"
	}
	if !exists(path) {
		return nil, nil
	}
	state := s.state()
	var out []CodexHook
	for event, groups := range events(s.f.t, path, true) {
		for g, group := range groups {
			handlers, _ := group.(map[string]any)["hooks"].([]any)
			for h, handler := range handlers {
				data, _ := json.Marshal([]any{event, handler})
				hash := fmt.Sprintf("sha256:%x", sha256.Sum256(data))
				key := fmt.Sprintf("%s:%s:%d:%d", path, fakeCodexEvents[event], g, h)
				status := "untrusted"
				if trusted, ok := state[key]["trusted_hash"].(string); ok {
					status = map[bool]string{true: "trusted", false: "modified"}[trusted == hash]
				}
				command, _ := handler.(map[string]any)["command"].(string)
				out = append(out, CodexHook{Command: command, Source: source, HandlerType: "command", Key: key, SourcePath: path, Enabled: !s.f.disabled[key], CurrentHash: hash, TrustStatus: status})
			}
		}
	}
	return out, nil
}

func (s *fakeCodexServer) SetTrust(hashes map[string]string) error {
	if s.f.setTrustErr != nil && (s.f.failHome == "" || s.f.failHome == s.home) {
		return s.f.setTrustErr
	}
	s.f.writes = append(s.f.writes, hashes)
	state := s.state()
	for key, hash := range hashes {
		if state[key] == nil {
			state[key] = map[string]any{}
		}
		state[key]["trusted_hash"] = hash
	}
	data, err := toml.Marshal(map[string]any{"hooks": map[string]any{"state": state}})
	must(s.f.t, err)
	write(s.f.t, filepath.Join(s.home, "config.toml"), string(data))
	return nil
}

func (s *fakeCodexServer) Close() error { return nil }

func trustEnv(t *testing.T) (*env, *fakeCodex) {
	t.Helper()
	e := accountEnv(t)
	f := &fakeCodex{t: t, disabled: map[string]bool{}}
	e.service.CodexAppServer = f.start
	return e, f
}

// trustNow previews and records trust in one step, as --yes does.
func trustNow(t *testing.T, s *Service) []CodexTrust {
	t.Helper()
	plan, err := s.PreviewCodexTrust()
	must(t, err)
	plan, err = s.TrustCodex(plan.Revision)
	must(t, err)
	return plan.Hooks
}

func trustActions(t *testing.T, trust []CodexTrust) string {
	t.Helper()
	var out []string
	for _, r := range trust {
		out = append(out, fmt.Sprintf("%s:%s:%s:%s", r.Target, r.Entry, r.Key[strings.LastIndex(r.Key, "hooks.json:")+len("hooks.json:"):], r.Action))
	}
	slices.Sort(out)
	return strings.Join(out, ",")
}

// trustedHash is the trusted_hash a home's config.toml holds for "<event>:<group>:<handler>".
func trustedHash(t *testing.T, home, key string) string {
	t.Helper()
	for full, state := range (&fakeCodexServer{&fakeCodex{t: t}, home}).state() {
		if strings.HasSuffix(full, "hooks.json:"+key) {
			hash, _ := state["trusted_hash"].(string)
			return hash
		}
	}
	return ""
}

func TestCodexTrustRecordsOnlyOwnedHooksInEachHome(t *testing.T) {
	e, f := trustEnv(t)
	codex := filepath.Join(e.home, ".codex")
	write(t, filepath.Join(codex, "hooks.json"), `{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"mine"}]}]}}`)
	save(t, e.service, Mutation{Name: "k", Entry: accountEntry(t, "codex", "codex-2")})

	plan, err := e.service.PreviewCodexTrust()
	must(t, err)
	if got, want := trustActions(t, plan.Hooks), "codex-2:k:session_start:0:0:needed,codex:k:session_start:1:0:needed"; got != want {
		t.Fatalf("preview = %s, want %s", got, want)
	}
	if len(plan.Needed()) != 2 || plan.Needed()[0].Command == "" || plan.Needed()[0].Command == "mine" {
		t.Fatalf("needed hooks must carry Skillshare's own command: %+v", plan.Needed())
	}
	if len(f.writes) != 0 || exists(filepath.Join(codex, "config.toml")) {
		t.Fatal("a preview recorded trust")
	}

	if got, want := trustActions(t, trustNow(t, e.service)), "codex-2:k:session_start:0:0:trusted,codex:k:session_start:1:0:trusted"; got != want {
		t.Fatalf("trust = %s, want %s", got, want)
	}
	if trustedHash(t, codex, "session_start:0:0") != "" {
		t.Fatal("trusted a hook Skillshare does not own")
	}
	if trustedHash(t, codex, "session_start:1:0") == "" || trustedHash(t, filepath.Join(e.home, ".codex-2"), "session_start:0:0") == "" {
		t.Fatal("owned hook not trusted")
	}
	if exists(filepath.Join(e.home, ".codex-3", "config.toml")) {
		t.Fatal("wrote a home with no Skillshare hooks")
	}
	writes := len(f.writes)
	if got := trustActions(t, trustNow(t, e.service)); got != "codex-2:k:session_start:0:0:unchanged,codex:k:session_start:1:0:unchanged" || len(f.writes) != writes {
		t.Fatalf("second run = %s, writes %d -> %d", got, writes, len(f.writes))
	}

	// A missing account home is skipped, not an error.
	must(t, os.RemoveAll(filepath.Join(e.home, ".codex-2")))
	if got := trustActions(t, trustNow(t, e.service)); got != "codex:k:session_start:1:0:unchanged" {
		t.Fatalf("missing home = %s", got)
	}
}

// Trust is recorded only for what a preview showed: a hook that changed after the
// listing is not trusted unseen.
func TestCodexTrustRefusesARevisionThatNoLongerMatches(t *testing.T) {
	e, f := trustEnv(t)
	codex := filepath.Join(e.home, ".codex")
	save(t, e.service, Mutation{Name: "k", Entry: codexTrustEntry(t, "echo reviewed")})
	plan, err := e.service.PreviewCodexTrust()
	must(t, err)

	save(t, e.service, Mutation{Name: "k", Entry: codexTrustEntry(t, "echo changed"), Replace: true})
	if _, err := e.service.TrustCodex(plan.Revision); !errors.Is(err, ErrStaleRevision) {
		t.Fatalf("err = %v, want ErrStaleRevision", err)
	}
	if _, err := e.service.TrustCodex(""); !errors.Is(err, ErrStaleRevision) {
		t.Fatalf("empty revision err = %v, want ErrStaleRevision", err)
	}
	if len(f.writes) != 0 || exists(filepath.Join(codex, "config.toml")) {
		t.Fatalf("trusted a hook nobody reviewed: %v", f.writes)
	}
}

// Trust follows a hook that moved; the entry at its old position stays, where it
// matches only the same hook again.
func TestCodexTrustFollowsMovesAndLeavesOldTrust(t *testing.T) {
	e, _ := trustEnv(t)
	codex := filepath.Join(e.home, ".codex")
	save(t, e.service, Mutation{Name: "k", Entry: accountEntry(t, "codex")})
	trustNow(t, e.service)
	old := trustedHash(t, codex, "session_start:0:0")

	// Another hook takes position 0, so Skillshare's moves to 1.
	path := filepath.Join(codex, "hooks.json")
	groups := append([]any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "mine"}}}}, events(t, path, true)["SessionStart"]...)
	data, err := json.Marshal(map[string]any{"hooks": map[string]any{"SessionStart": groups}})
	must(t, err)
	write(t, path, string(data))
	if got := trustActions(t, trustNow(t, e.service)); got != "codex:k:session_start:1:0:trusted" {
		t.Fatalf("after move = %s", got)
	}
	if trustedHash(t, codex, "session_start:0:0") != old || trustedHash(t, codex, "session_start:1:0") != old {
		t.Fatal("trust did not follow the hook, or the old entry was touched")
	}

	save(t, e.service, Mutation{Name: "k", Remove: true})
	if got := trustActions(t, trustNow(t, e.service)); got != "" {
		t.Fatalf("after remove = %s", got)
	}
	if trustedHash(t, codex, "session_start:1:0") != old {
		t.Fatal("removal changed Codex trust")
	}
}

// Regression for #1546: a hook that moved is one Codex no longer trusts, and the
// sync reported only success.
func TestWritesWarnAboutCodexHooksThatMove(t *testing.T) {
	const own = `{"hooks":[{"type":"command","command":"mine"}]}`
	group := func(command string) string {
		return fmt.Sprintf(`{"hooks":[{"type":"command","command":%q}]}`, command)
	}
	bind := func(groups ...string) *Entry {
		return entry(t, `{"bindings":{"codex":{"events":{"SessionStart":[`+strings.Join(groups, ",")+`]}}}}`)
	}
	two := `{"hooks":[{"type":"command","command":"one"},{"type":"command","command":"two"}]}`
	for name, tt := range map[string]struct {
		file   string // the user's own hooks, before Skillshare's
		start  map[string]*Entry
		change Mutation
		want   string // "" for no warning
		how    string
	}{
		"remove the last":           {"", map[string]*Entry{"a": bind(group("one")), "b": bind(group("two"))}, Mutation{Name: "b", Remove: true}, "", ""},
		"add at the end":            {"", map[string]*Entry{"a": bind(group("one"))}, Mutation{Name: "b", Entry: bind(group("two"))}, "", ""},
		"change one in place":       {"", map[string]*Entry{"a": bind(group("one"), group("two"))}, Mutation{Name: "a", Entry: bind(group("new"), group("two"))}, "", ""},
		"remove the first":          {"", map[string]*Entry{"a": bind(group("one")), "b": bind(group("two"))}, Mutation{Name: "a", Remove: true}, "1 SessionStart hook ", "hooks sync --trust -g"},
		"swap two groups":           {"", map[string]*Entry{"a": bind(group("one"), group("two"))}, Mutation{Name: "a", Entry: bind(group("two"), group("one"))}, "2 SessionStart hooks ", "hooks sync --trust -g"},
		"drop a first handler":      {"", map[string]*Entry{"a": bind(two)}, Mutation{Name: "a", Entry: bind(group("two"))}, "1 SessionStart hook ", "hooks sync --trust -g"},
		"change a matcher":          {"", map[string]*Entry{"a": bind(group("one"))}, Mutation{Name: "a", Entry: bind(`{"matcher":"resume","hooks":[{"type":"command","command":"one"}]}`)}, "", ""},
		"move and change a matcher": {"", map[string]*Entry{"a": bind(group("one"), group("two"))}, Mutation{Name: "a", Entry: bind(`{"matcher":"resume","hooks":[{"type":"command","command":"two"}]}`)}, "", ""},
		"move only the user's":      {own, map[string]*Entry{"a": bind(group("one"))}, Mutation{Name: "a", Remove: true}, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			e, _ := trustEnv(t)
			if tt.file != "" {
				write(t, filepath.Join(e.home, ".codex", "hooks.json"), `{"hooks":{"SessionStart":[`+tt.file+`]}}`)
			}
			for _, k := range sortedKeys(tt.start) {
				save(t, e.service, Mutation{Name: k, Entry: tt.start[k]})
			}
			p, err := e.service.PreviewMutation(tt.change)
			must(t, err)
			if tt.want == "" {
				if len(p.Warnings) != 0 {
					t.Errorf("nothing moves, got %v", p.Warnings)
				}
				return
			}
			if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], tt.want) || !strings.Contains(p.Warnings[0], tt.how) {
				t.Errorf("warnings = %v, want %q and %q", p.Warnings, tt.want, tt.how)
			}
		})
	}
}

// Syncing one hooks.projects root writes only its files, so it warns only about them.
func TestProjectSyncWarnsOnlyAboutItsOwnMovedCodexHooks(t *testing.T) {
	e, _ := trustEnv(t)
	root := t.TempDir()
	write(t, e.config, trustProjectConfig(root, "one", "two"))
	sync(t, e.service)
	write(t, e.config, trustProjectConfig(root, "two"))
	p, err := e.service.Preview()
	must(t, err)
	if len(p.Warnings) != 2 {
		t.Fatalf("warnings = %v, want the global file and the project's", p.Warnings)
	}
	r, err := e.service.ApplyProject(p.Revision, root)
	must(t, err)
	if len(r.Plan.Warnings) != 1 || !strings.Contains(r.Plan.Warnings[0], root) || strings.Contains(r.Plan.Warnings[0], "--trust") {
		t.Errorf("warnings = %v, want only the project's, reviewed in Codex", r.Plan.Warnings)
	}
}

// trustProjectConfig has the same Codex hooks globally and under root.
func trustProjectConfig(root string, commands ...string) string {
	var groups []string
	for _, c := range commands {
		groups = append(groups, fmt.Sprintf(`{hooks: [{type: command, command: %q}]}`, c))
	}
	hook := `{bindings: {codex: {events: {SessionStart: [` + strings.Join(groups, ", ") + `]}}}}`
	return fmt.Sprintf("hooks:\n  entries:\n    a: %s\n  projects:\n    %q:\n      entries:\n        a: %s\n", hook, root, hook)
}

// hooks sync --trust leaves out hooks Skillshare does not manage, so the warning
// must not send the user there for them.
func TestMovedCodexHooksOfTheUserAreReviewedInCodex(t *testing.T) {
	e, _ := trustEnv(t)
	path := filepath.Join(e.home, ".codex", "hooks.json")
	save(t, e.service, Mutation{Name: "a", Entry: codexTrustEntry(t, "one")})
	groups := append(events(t, path, true)["SessionStart"],
		map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "mine"}}},
		map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "mine too"}}})
	data, err := json.Marshal(map[string]any{"hooks": map[string]any{"SessionStart": groups}})
	must(t, err)
	write(t, path, string(data))

	p, err := e.service.PreviewMutation(Mutation{Name: "a", Remove: true})
	must(t, err)
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "2 SessionStart hooks ") || strings.Contains(p.Warnings[0], "--trust") {
		t.Errorf("warnings = %v, want the user's two hooks to be reviewed in Codex", p.Warnings)
	}
	p, err = e.service.PreviewNativeEdits([]NativeEdit{{Target: "codex", Before: map[string]any{"SessionStart": []any{groups[1]}}}})
	must(t, err)
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "1 SessionStart hook ") {
		t.Errorf("native edit warnings = %v, want the hook that moves", p.Warnings)
	}
}

// A plan with a conflict writes nothing, so nothing moves.
func TestBlockedPlanDoesNotWarnAboutMovedCodexHooks(t *testing.T) {
	e, _ := trustEnv(t)
	path := filepath.Join(e.home, ".codex", "hooks.json")
	save(t, e.service, Mutation{Name: "a", Entry: codexTrustEntry(t, "one")})
	save(t, e.service, Mutation{Name: "b", Entry: codexTrustEntry(t, "two")})
	write(t, path, strings.Replace(read(t, path), `"two"`, `"two", "timeout": 5`, 1))
	write(t, e.config, "hooks:\n  entries:\n    b: {bindings: {codex: {events: {SessionStart: [{hooks: [{type: command, command: two}]}]}}}}\n")
	p, err := e.service.Preview()
	must(t, err)
	if !p.Blocked || strings.Contains(strings.Join(p.Warnings, "\n"), "Codex trusts a hook") {
		t.Errorf("blocked = %v, warnings = %v; want a conflict and no moved hooks", p.Blocked, p.Warnings)
	}
}

// Undoing the write that added a hook moves the ones added after it.
func TestRestoreWarnsAboutCodexHooksThatMove(t *testing.T) {
	e, _ := trustEnv(t)
	added := save(t, e.service, Mutation{Name: "a", Entry: codexTrustEntry(t, "one")})
	save(t, e.service, Mutation{Name: "b", Entry: codexTrustEntry(t, "two")})
	p, err := e.service.PreviewRestore(added.BackupIDs[0])
	must(t, err)
	if p.Blocked || len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "1 SessionStart hook ") || !strings.Contains(p.Warnings[0], "--trust -g") {
		t.Errorf("blocked = %v, warnings = %v; want the hook that moves", p.Blocked, p.Warnings)
	}
}

// Skillshare's own hook and the user's move together, so each gets its own way back.
func TestMovedCodexHooksOfBothKindsAreNamedApart(t *testing.T) {
	e, _ := trustEnv(t)
	s := e.project(t.TempDir())
	s.CodexAppServer = e.service.CodexAppServer
	path := filepath.Join(s.ProjectRoot, ".codex", "hooks.json")
	save(t, s, Mutation{Name: "a", Entry: codexTrustEntry(t, "one")})
	save(t, s, Mutation{Name: "b", Entry: codexTrustEntry(t, "two")})
	groups := append(events(t, path, true)["SessionStart"], map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "mine"}}})
	data, err := json.Marshal(map[string]any{"hooks": map[string]any{"SessionStart": groups}})
	must(t, err)
	write(t, path, string(data))
	p, err := s.PreviewMutation(Mutation{Name: "a", Remove: true})
	must(t, err)
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "2 SessionStart hooks ") || !strings.Contains(p.Warnings[0], "--trust -p' for the ones Skillshare manages") {
		t.Errorf("warnings = %v, want both ways to trust them", p.Warnings)
	}
}

func TestCodexTrustReportsDisabled(t *testing.T) {
	e, f := trustEnv(t)
	save(t, e.service, Mutation{Name: "k", Entry: accountEntry(t, "codex")})
	f.disabled[filepath.Join(e.home, ".codex", "hooks.json")+":session_start:0:0"] = true
	trust := trustNow(t, e.service)
	if len(trust) != 1 || trust[0].Action != "trusted" || !trust[0].Disabled {
		t.Fatalf("trust = %+v", trust)
	}
}

func TestCodexTrustProjectPartial(t *testing.T) {
	e, f := trustEnv(t)
	s := e.project(t.TempDir())
	s.Accounts = map[string]Account{"codex-2": e.service.Accounts["codex-2"]}
	s.CodexAppServer = f.start
	save(t, s, Mutation{Name: "k", Entry: accountEntry(t, "codex")})
	f.listErrHome = s.Accounts["codex-2"].Dir
	must(t, os.MkdirAll(filepath.Join(e.home, ".codex"), 0755))
	p, err := s.PreviewCodexTrust()
	must(t, err)
	if len(p.Needed()) != 1 || len(p.Failed) != 1 || p.Failed[0].Target != "codex-2" {
		t.Fatalf("preview = %+v", p)
	}
	// Both homes now return the same project key and hash. The previously
	// skipped account must not inherit the first home's confirmation.
	f.listErrHome = ""
	result, err := s.TrustCodex(p.Revision)
	if err == nil || len(result.Failed) != 1 || result.Failed[0].Target != "codex-2" ||
		len(f.writes) != 1 || exists(filepath.Join(s.Accounts["codex-2"].Dir, "config.toml")) ||
		result.Hooks[0].Action != "trusted" || result.Hooks[1].Action != "needed" {
		t.Fatalf("partial result = %+v, err = %v", result, err)
	}
}

func TestCodexTrustProjectSkipsCheckoutHomeAndRemovedAccount(t *testing.T) {
	e, f := trustEnv(t)
	s := e.project(t.TempDir())
	inside := filepath.Join(s.ProjectRoot, "local-account")
	must(t, os.MkdirAll(inside, 0755))
	must(t, os.MkdirAll(filepath.Join(e.home, ".codex"), 0755))
	s.Accounts = map[string]Account{"local": {Agent: "codex", Dir: inside}, "codex-2": e.service.Accounts["codex-2"]}
	s.CodexAppServer = f.start
	save(t, s, Mutation{Name: "ready", Entry: accountEntry(t, "codex")})
	p, err := s.PreviewCodexTrust()
	must(t, err)
	if len(p.Needed()) != 2 || len(p.Failed) != 1 || p.Failed[0].Target != "local" {
		t.Fatalf("preview = %+v", p)
	}
	delete(s.Accounts, "codex-2")
	result, err := s.TrustCodex(p.Revision)
	if !errors.Is(err, ErrStaleRevision) || len(result.Failed) != 2 || len(f.writes) != 1 || exists(filepath.Join(inside, "config.toml")) {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
}

func TestProjectTrustReportsRemovalWhenAllRemainingHomesFail(t *testing.T) {
	e, f := trustEnv(t)
	s := e.project(t.TempDir())
	s.Accounts = map[string]Account{"codex-2": e.service.Accounts["codex-2"]}
	s.CodexAppServer = f.start
	f.listErrHome = filepath.Join(e.home, ".codex")
	save(t, s, Mutation{Name: "ready", Entry: accountEntry(t, "codex")})
	p, err := s.PreviewCodexTrust()
	must(t, err)
	delete(s.Accounts, "codex-2")
	result, err := s.TrustCodex(p.Revision)
	if !errors.Is(err, ErrStaleRevision) || len(result.Failed) != 2 || len(f.writes) != 0 {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
}

func TestProjectTrustCheckoutCaseAlias(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Checkout")
	must(t, os.MkdirAll(root, 0755))
	alias := filepath.Join(base, "checkout")
	if _, err := os.Stat(alias); os.IsNotExist(err) {
		t.Skip("case-sensitive filesystem")
	}
	if !projectTrustDestinationInside(root, filepath.Join(alias, ".codex")) {
		t.Fatal("case alias must still be recognized as the checkout")
	}
}

func TestCodexEventKey(t *testing.T) {
	for in, want := range map[string]string{"PreToolUse": "pre_tool_use", "Stop": "stop", "UserPromptSubmit": "user_prompt_submit"} {
		if got := codexEventKey(in); got != want {
			t.Errorf("%s = %s, want %s", in, got, want)
		}
	}
}

type discardCloser struct{}

func (discardCloser) Write(p []byte) (int, error) { return len(p), nil }
func (discardCloser) Close() error                { return nil }

func TestCodexCallSkipsServerRequestsWithTheSameID(t *testing.T) {
	p := &codexProcess{stdin: discardCloser{}, lines: make(chan []byte, 3)}
	p.lines <- []byte(`{"method":"item/started","params":{}}`)
	p.lines <- []byte(`{"id":1,"method":"account/refresh","params":{}}`)
	p.lines <- []byte(`{"id":1,"result":{"ok":true}}`)
	got, err := p.call("config/batchWrite", nil)
	must(t, err)
	if string(got) != `{"ok":true}` {
		t.Fatalf("result = %s", got)
	}
}

func TestCodexTrustIsScopedByConfigOwner(t *testing.T) {
	e, f := trustEnv(t)
	first := e.service
	second := *first
	second.ConfigPath = filepath.Join(filepath.Dir(e.config), "other.yaml")
	write(t, second.ConfigPath, "targets: {}\n")
	codex := filepath.Join(e.home, ".codex")

	save(t, first, Mutation{Name: "first", Entry: codexTrustEntry(t, "echo first")})
	if trust := trustNow(t, &second); len(trust) != 0 || len(f.writes) != 0 || exists(filepath.Join(codex, "config.toml")) {
		t.Fatalf("second config trusted first config's hook: trust=%+v writes=%v", trust, f.writes)
	}
	if trust := trustNow(t, first); len(trust) != 1 || trust[0].Action != "trusted" {
		t.Fatalf("first trust = %+v", trust)
	}

	save(t, &second, Mutation{Name: "second", Entry: codexTrustEntry(t, "echo second")})
	if trust := trustNow(t, &second); len(trust) != 1 || trust[0].Entry != "second" || trust[0].Action != "trusted" {
		t.Fatalf("second trust = %+v", trust)
	}
	if trustedHash(t, codex, "session_start:0:0") == "" || trustedHash(t, codex, "session_start:1:0") == "" {
		t.Fatal("missing per-config trust")
	}
}

func TestCodexTrustLocatesIdenticalHooksAcrossConfigOwners(t *testing.T) {
	for _, tc := range []struct {
		name  string
		alias bool
	}{{name: "shared path"}, {name: "symlink alias", alias: true}} {
		t.Run(tc.name, func(t *testing.T) {
			e, _ := trustEnv(t)
			first := e.service
			second := *first
			second.ConfigPath = filepath.Join(filepath.Dir(e.config), "other.yaml")
			write(t, second.ConfigPath, "targets: {}\n")
			codex := filepath.Join(e.home, ".codex")
			if tc.alias {
				must(t, os.MkdirAll(codex, 0755))
				alias := filepath.Join(e.home, "codex-alias")
				if err := os.Symlink(codex, alias); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
				second.ConfigDirs = map[string]string{"codex": alias}
			}

			save(t, first, Mutation{Name: "first", Entry: codexTrustEntry(t, "echo shared")})
			save(t, &second, Mutation{Name: "second", Entry: codexTrustEntry(t, "echo different")})
			save(t, &second, Mutation{Name: "second", Entry: codexTrustEntry(t, "echo shared")})

			trust := trustNow(t, &second)
			if len(trust) != 1 || trust[0].Entry != "second" || trust[0].Action != "trusted" {
				t.Fatalf("second config trust = %+v", trust)
			}
			firstOwner, err := filepath.Abs(first.ConfigPath)
			must(t, err)
			secondOwner, err := filepath.Abs(second.ConfigPath)
			must(t, err)
			state, _, err := second.loadLedger()
			must(t, err)
			firstIndex, secondIndex := -1, -1
			for _, r := range state.Records {
				if r.Owner == firstOwner && r.Entry == "first" {
					firstIndex = r.Index
				}
				if r.Owner == secondOwner && r.Entry == "second" {
					secondIndex = r.Index
				}
			}
			if firstIndex < 0 || secondIndex < 0 || firstIndex == secondIndex {
				t.Fatalf("hook indexes = first:%d second:%d", firstIndex, secondIndex)
			}
			if !strings.HasSuffix(trust[0].Key, fmt.Sprintf("hooks.json:session_start:%d:0", secondIndex)) {
				t.Fatalf("trusted key = %q, want second config's group %d", trust[0].Key, secondIndex)
			}
			if trustedHash(t, codex, fmt.Sprintf("session_start:%d:0", firstIndex)) != "" || trustedHash(t, codex, fmt.Sprintf("session_start:%d:0", secondIndex)) == "" {
				t.Fatal("want only the second config's key trusted")
			}
		})
	}
}

// Codex resolves CODEX_HOME's symlinks but not ~/.codex's, and the trust key holds
// that path: the app-server finds each home the way the user's Codex does.
func TestCodexTrustStartsCodexAsTheUserDoes(t *testing.T) {
	e, f := trustEnv(t)
	t.Setenv("HOME", e.home)
	codex := filepath.Join(e.home, ".codex")
	save(t, e.service, Mutation{Name: "k", Entry: accountEntry(t, "codex", "codex-2")})

	trustNow(t, e.service)
	want := []string{filepath.Join(e.home, ".codex-2"), codex + "(default)"}
	if got := f.starts[:2]; !slices.Equal(got, want) {
		t.Fatalf("starts = %v, want %v", got, want)
	}

	// The same home reached through CODEX_HOME is started with it, and only once.
	alias := filepath.Join(e.home, "codex-alias")
	if err := os.Symlink(codex, alias); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	e.service.ConfigDirs["codex"] = alias
	f.starts = nil
	if _, err := e.service.PreviewCodexTrust(); err != nil {
		t.Fatal(err)
	}
	if want := []string{filepath.Join(e.home, ".codex-2"), alias}; !slices.Equal(f.starts, want) {
		t.Fatalf("starts through CODEX_HOME = %v, want %v", f.starts, want)
	}
}

func TestCodexTrustRevalidatesHooksSnapshotAfterList(t *testing.T) {
	e, f := trustEnv(t)
	codex := filepath.Join(e.home, ".codex")
	path := filepath.Join(codex, "hooks.json")
	save(t, e.service, Mutation{Name: "owned", Entry: codexTrustEntry(t, "echo owned")})
	f.beforeList = func(home string) {
		groups := events(t, path, true)["SessionStart"]
		groups = append([]any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "echo foreign"}}}}, groups...)
		data, err := json.Marshal(map[string]any{"hooks": map[string]any{"SessionStart": groups}})
		must(t, err)
		write(t, path, string(data))
	}

	plan, err := e.service.PreviewCodexTrust()
	if err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("plan = %+v, err = %v; expected changed hooks.json to fail closed", plan, err)
	}
	if len(f.writes) != 0 || exists(filepath.Join(codex, "config.toml")) {
		t.Fatalf("stale snapshot was trusted: writes=%v", f.writes)
	}
}

func TestCodexTrustDoesNotReportUnconfirmedEdits(t *testing.T) {
	e, f := trustEnv(t)
	save(t, e.service, Mutation{Name: "owned", Entry: codexTrustEntry(t, "echo owned")})
	plan, err := e.service.PreviewCodexTrust()
	must(t, err)
	f.setTrustErr = fmt.Errorf("batch write failed")
	plan, err = e.service.TrustCodex(plan.Revision)
	if err == nil {
		t.Fatal("expected failed config/batchWrite")
	}
	if got := trustActions(t, plan.Hooks); got != "codex:owned:session_start:0:0:needed" {
		t.Fatalf("a failed write was reported as %s", got)
	}
}

// One home's failed write leaves the other home trusted, and the error names both.
func TestCodexTrustKeepsWritingOtherHomesWhenOneFails(t *testing.T) {
	e, f := trustEnv(t)
	save(t, e.service, Mutation{Name: "k", Entry: accountEntry(t, "codex", "codex-2")})
	plan, err := e.service.PreviewCodexTrust()
	must(t, err)
	f.setTrustErr, f.failHome = fmt.Errorf("batch write failed"), filepath.Join(e.home, ".codex-2")

	plan, err = e.service.TrustCodex(plan.Revision)
	if err == nil || !strings.Contains(err.Error(), "recorded for codex, but not for every home: codex-2: batch write failed") {
		t.Fatalf("err = %v, want it to name the written and the failed home", err)
	}
	if got, want := trustActions(t, plan.Hooks), "codex-2:k:session_start:0:0:needed,codex:k:session_start:0:0:trusted"; got != want {
		t.Fatalf("trust = %s, want %s", got, want)
	}
	if trustedHash(t, filepath.Join(e.home, ".codex"), "session_start:0:0") == "" {
		t.Fatal("the home after the failed one was not written")
	}
}

// A home Codex cannot list is reported and left out; the other home is still trusted.
func TestCodexTrustLeavesOutAHomeCodexCannotList(t *testing.T) {
	e, f := trustEnv(t)
	save(t, e.service, Mutation{Name: "k", Entry: accountEntry(t, "codex", "codex-2")})
	f.listErrHome = filepath.Join(e.home, ".codex-2")

	plan, err := e.service.PreviewCodexTrust()
	must(t, err)
	if got := trustActions(t, plan.Hooks); got != "codex:k:session_start:0:0:needed" {
		t.Fatalf("preview = %s", got)
	}
	if len(plan.Failed) != 1 || plan.Failed[0].Target != "codex-2" || !strings.Contains(plan.Failed[0].Error, "hooks/list failed") {
		t.Fatalf("failed = %+v, want codex-2 with its error", plan.Failed)
	}
	plan, err = e.service.TrustCodex(plan.Revision)
	if err == nil || !strings.Contains(err.Error(), "recorded for codex, but not for every home: codex-2: ") {
		t.Fatalf("err = %v, want it to name the written and the unlisted home", err)
	}
	if got := trustActions(t, plan.Hooks); got != "codex:k:session_start:0:0:trusted" {
		t.Fatalf("trust = %s", got)
	}

	// With no home left to list, the preview itself fails.
	must(t, os.RemoveAll(filepath.Join(e.home, ".codex")))
	if _, err := e.service.PreviewCodexTrust(); err == nil || !strings.Contains(err.Error(), "codex-2: ") {
		t.Fatalf("err = %v, want the only home's failure", err)
	}
}

// Codex reports a home it cannot load inside a successful reply.
func TestParseCodexHooksListFailsWhenCodexLoadedNothing(t *testing.T) {
	_, err := parseCodexHooksList(json.RawMessage(`{"data":[{"cwd":"/h","hooks":[],"warnings":[],"errors":[{"path":"/h","message":"/h/config.toml:3:6: key with no value"}]}]}`))
	if err == nil || !strings.Contains(err.Error(), "config.toml:3:6") {
		t.Fatalf("err = %v, want Codex's own reason", err)
	}
	hooks, err := parseCodexHooksList(json.RawMessage(`{"data":[{"hooks":[{"key":"k"}],"errors":[]}]}`))
	if err != nil || len(hooks) != 1 {
		t.Fatalf("hooks = %+v, err = %v", hooks, err)
	}
}

// A home that fails after the review is reported; the reviewed home is still trusted.
func TestCodexTrustKeepsReviewedHomesWhenAnotherFailsToListAgain(t *testing.T) {
	e, f := trustEnv(t)
	save(t, e.service, Mutation{Name: "k", Entry: accountEntry(t, "codex", "codex-2")})
	plan, err := e.service.PreviewCodexTrust()
	must(t, err)
	f.listErrHome = filepath.Join(e.home, ".codex-2")

	plan, err = e.service.TrustCodex(plan.Revision)
	if err == nil || errors.Is(err, ErrStaleRevision) || !strings.Contains(err.Error(), "codex-2: ") {
		t.Fatalf("err = %v, want the listing failure of codex-2, not a stale revision", err)
	}
	if got := trustActions(t, plan.Hooks); got != "codex:k:session_start:0:0:trusted" {
		t.Fatalf("trust = %s", got)
	}
}

// Codex can take a while to answer a preview; other hooks operations must not wait for it.
func TestCodexTrustPreviewDoesNotHoldTheOperationLock(t *testing.T) {
	e, f := trustEnv(t)
	save(t, e.service, Mutation{Name: "owned", Entry: codexTrustEntry(t, "echo owned")})
	f.beforeList = func(string) {
		lock, err := e.service.lock()
		if err != nil {
			t.Fatalf("a preview blocked other hooks operations: %v", err)
		}
		must(t, lock.Unlock())
	}
	if _, err := e.service.PreviewCodexTrust(); err != nil {
		t.Fatal(err)
	}
}

func codexTrustEntry(t *testing.T, command string) *Entry {
	t.Helper()
	return entry(t, fmt.Sprintf(`{"bindings":{"codex":{"events":{"SessionStart":[{"hooks":[{"type":"command","command":%q}]}]}}}}`, command))
}

func TestCodexTrustStateIsNotReportedAsUnmanagedInlineHook(t *testing.T) {
	e, _ := trustEnv(t)
	codex := filepath.Join(e.home, ".codex")
	save(t, e.service, Mutation{Name: "k", Entry: accountEntry(t, "codex", "codex-2")})
	trustNow(t, e.service)

	inv, err := e.service.List()
	must(t, err)
	for _, u := range inv.Unmanaged {
		if u.Target == "codex" || u.Target == "codex-2" {
			t.Fatalf("[hooks.state] trust ledger reported as unmanaged hook: %+v", u)
		}
	}

	// Real inline [hooks.<event>] entries alongside [hooks.state] still show up.
	cfgPath := filepath.Join(codex, "config.toml")
	write(t, cfgPath, read(t, cfgPath)+"\n[hooks.Stop]\ncommand = \"echo inline\"\n")
	inv, err = e.service.List()
	must(t, err)
	var got []string
	for _, u := range inv.Unmanaged {
		if u.Target == "codex" && u.Path == cfgPath {
			got = u.Names
		}
	}
	if !slices.Equal(got, []string{"Stop"}) {
		t.Fatalf("inline codex hooks = %v, want [Stop]", got)
	}
}
