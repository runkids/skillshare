package hooks

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const agyNative = `{"lint":{"PostToolUse":[{"matcher":"run_command","hooks":[{"command":"./lint.sh","timeout":10}]}]},"off":{"enabled":false,"Stop":[{"command":"echo off"}]},"mine":{"Stop":[{"command":"echo mine"}]}}`

func TestAntigravity_ImportTakesOverNamedBlockInPlace(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".gemini", "config", "hooks.json")
	write(t, path, agyNative)
	candidates, err := e.service.Import(ImportRequest{From: "agy"})
	must(t, err)
	got := map[string]int{}
	for _, c := range candidates {
		got[c.Name] = len(c.Problems)
	}
	if len(got) != 3 || got["lint"] != 0 || got["off"] != 1 {
		t.Fatalf("one candidate per block, disabled blocks blocked: %+v", candidates)
	}
	c := importOne(t, e.service, "antigravity-cli", "lint")
	m := Mutation{Name: "lint", Entry: &c.Entry, Adopt: true}
	p, err := e.service.PreviewMutation(m)
	must(t, err)
	if p.Blocked || actions(p) != "antigravity:lint:adopt" {
		t.Fatalf("import preview: %s", actions(p))
	}
	save(t, e.service, m)
	if read(t, path) != agyNative {
		t.Fatalf("taking over a block must not rewrite the file:\n%s", read(t, path))
	}
	save(t, e.service, Mutation{Name: "lint", Remove: true})
	if got := read(t, path); strings.Contains(got, `"lint"`) || !strings.Contains(got, `"mine"`) || !strings.Contains(got, `"enabled":false`) {
		t.Fatalf("remove prunes only the owned block:\n%s", got)
	}
}

func TestAntigravity_ImportUnderAnotherNameIsAConflict(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".gemini", "config", "hooks.json")
	write(t, path, agyNative)
	c := importOne(t, e.service, "agy", "lint")
	p, err := e.service.PreviewMutation(Mutation{Name: "renamed", Entry: &c.Entry, Adopt: true})
	must(t, err)
	if !p.Blocked || actions(p) != "antigravity:renamed:conflict" {
		t.Fatalf("a renamed takeover would leave the original block running beside a copy: %s", actions(p))
	}
}

func TestAntigravity_SameNamedUnmanagedBlockIsAConflict(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".gemini", "config", "hooks.json")
	write(t, path, agyNative)
	m := Mutation{Name: "mine", Entry: entry(t, `{"bindings":{"antigravity":{"events":{"Stop":[{"command":"echo other"}]}}}}`)}
	p, err := e.service.PreviewMutation(m)
	must(t, err)
	if !p.Blocked {
		t.Fatalf("a different block with the same name is a conflict: %s", actions(p))
	}
	m.Replace = true
	p, err = e.service.PreviewMutation(m)
	must(t, err)
	if c := p.Changes[0]; c.Action != "update" || strings.Join(c.Events.Updated, ",") != "Stop" {
		t.Fatalf("replace takes the block over: %+v %+v", c, c.Events)
	}
	save(t, e.service, m)
	if got := read(t, path); strings.Count(got, `"mine"`) != 1 || !strings.Contains(got, "echo other") {
		t.Fatalf("the block is replaced in place:\n%s", got)
	}
}

// agy refuses a hooks.json with a hooks group under an event that takes handlers
// directly, and then runs none of its hooks.
func TestAntigravity_GroupedHandlerEventIsRefusedBeforeWriting(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".gemini", "config", "hooks.json")
	write(t, path, agyNative)
	write(t, e.config, `targets: {}
hooks:
  entries:
    shared-memory:
      bindings:
        antigravity:
          events:
            SessionStart:
              - hooks:
                  - type: command
                    command: echo memory
              - command: echo other
`)
	_, err := e.service.Mutate(Mutation{}, "", true)
	want := `hook shared-memory: antigravity: event SessionStart takes handlers directly, not a hooks group; replace it with:
"SessionStart": [
  {
    "command": "echo memory",
    "type": "command"
  },
  {
    "command": "echo other"
  }
]`
	if err == nil || err.Error() != want {
		t.Fatalf("want an error naming the hook and event with the fixed list:\n%s\ngot %v", want, err)
	}
	if read(t, path) != agyNative {
		t.Fatalf("a refused entry must leave hooks.json as it was:\n%s", read(t, path))
	}
}

func TestAntigravity_MatcherGroupStillSyncs(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".gemini", "config", "hooks.json")
	block := `{"PreToolUse":[{"matcher":"write_to_file","hooks":[{"command":"./guard.sh"}]}],"SessionStart":[{"command":"./memory.sh"}]}`
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, `{"bindings":{"antigravity":{"events":`+block+`}}}`)})
	var got map[string]any
	var want any
	must(t, json.Unmarshal([]byte(read(t, path)), &got))
	must(t, json.Unmarshal([]byte(block), &want))
	if !reflect.DeepEqual(got["guard"], want) {
		t.Fatalf("a PreToolUse matcher group and a flat SessionStart are written as given:\n%s", read(t, path))
	}
}

func TestAntigravity_SessionStartIsDocumented(t *testing.T) {
	x := entry(t, `{"bindings":{"antigravity":{"events":{"SessionStart":[{"command":"./memory.sh"}]}}}}`)
	if got := EventWarnings("shared-memory", *x); len(got) != 0 {
		t.Fatalf("%v", got)
	}
}

// The fix is shown only when pasting it would pass; otherwise the plain error stays.
func TestAntigravity_GroupFixIsOfferedOnlyWhenValid(t *testing.T) {
	for _, events := range []string{`{"Stop":[{"hooks":[]}]}`, `{"Stop":[{"hooks":[{"type":"prompt","command":"x"}]}]}`} {
		_, err := ParseEntry([]byte(`{"bindings":{"antigravity":{"events":` + events + `}}}`))
		if err == nil || strings.Contains(err.Error(), "replace it with") || !strings.Contains(err.Error(), "takes handlers directly") {
			t.Fatalf("%s: %v", events, err)
		}
	}
}

// agyBroken holds a valid matcher hook next to one a pre-fix release saved with a
// hooks group under a handler event.
const agyBroken = `targets: {}
hooks:
  entries:
    guard:
      bindings:
        antigravity:
          events:
            PreToolUse:
              - matcher: write_to_file
                hooks:
                  - command: ./guard.sh
    shared-memory:
      bindings:
        antigravity:
          events:
            SessionStart:
              - hooks:
                  - type: command
                    command: echo memory
`

func TestAntigravity_BrokenEntryIsListedWithItsFix(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, agyBroken)
	inv, err := e.service.List()
	must(t, err)
	want := []Problem{{
		Name:    "shared-memory",
		Message: "hook shared-memory: antigravity: event SessionStart takes handlers directly, not a hooks group; replace it with:\n\"SessionStart\": [\n  {\n    \"command\": \"echo memory\",\n    \"type\": \"command\"\n  }\n]",
		Fix:     &Fix{Binding: "antigravity", Events: map[string][]any{"SessionStart": {map[string]any{"type": "command", "command": "echo memory"}}}},
	}}
	if len(inv.Source.Entries) != 2 || !reflect.DeepEqual(inv.Source.Problems, want) || inv.Plan != nil || inv.PreviewError == "" {
		t.Fatalf("want both hooks listed, the broken one with its fix, and no plan:\nentries %v\nproblems %+v\nplan %v previewError %q", inv.Source.Entries, inv.Source.Problems, inv.Plan, inv.PreviewError)
	}
}

func TestAntigravity_FixCoversEveryGroupedEvent(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, "hooks:\n  entries:\n    memory:\n      bindings:\n        antigravity:\n          events:\n            SessionStart:\n              - hooks:\n                  - command: echo hi\n            Stop:\n              - hooks:\n                  - command: echo bye\n")
	inv, err := e.service.List()
	must(t, err)
	if len(inv.Source.Problems) != 1 || inv.Source.Problems[0].Fix == nil || len(inv.Source.Problems[0].Fix.Events) != 2 {
		t.Fatalf("want one fix that opens both SessionStart and Stop, got %+v", inv.Source.Problems)
	}
}

func TestAntigravity_BrokenProjectEntryNamesItsRoot(t *testing.T) {
	e := newEnv(t)
	root := filepath.Join(e.home, "proj")
	write(t, e.config, "hooks:\n  projects:\n    "+root+":\n      entries:\n        shared-memory:\n          bindings:\n            antigravity:\n              events:\n                Stop:\n                  - hooks:\n                      - command: echo bye\n")
	inv, err := e.service.List()
	must(t, err)
	if len(inv.Source.Problems) != 1 || inv.Source.Problems[0].Project != root || inv.Source.Problems[0].Name != "shared-memory" {
		t.Fatalf("want the project hook's problem under %s, got %+v", root, inv.Source.Problems)
	}
}

func TestAntigravity_BrokenEntryBlocksSavingOthers(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, agyBroken)
	_, err := e.service.Mutate(Mutation{Name: "other", Entry: entry(t, `{"bindings":{"antigravity":{"events":{"Stop":[{"command":"echo bye"}]}}}}`)}, "", false)
	if err == nil || err.Error() != "hook shared-memory needs a fix first; hooks writes wait until it is fixed or removed" || read(t, e.config) != agyBroken {
		t.Fatalf("want the save refused naming the broken hook and the config unchanged, got %v", err)
	}
}

// agyTwoBroken adds a second hook saved with a hooks group, so each must be fixable on its own.
const agyTwoBroken = agyBroken + `    notify:
      bindings:
        antigravity:
          events:
            Stop:
              - hooks:
                  - command: echo bye
`

var fixSharedMemory = `{"bindings":{"antigravity":{"events":{"SessionStart":[{"type":"command","command":"echo memory"}]}}}}`

func TestAntigravity_EachBrokenHookCanBeFixedOnItsOwn(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, agyTwoBroken)
	m := Mutation{Name: "shared-memory", Entry: entry(t, fixSharedMemory)}
	p, err := e.service.PreviewMutation(m)
	must(t, err)
	_, err = e.service.Mutate(m, p.Revision, false)
	must(t, err)
	inv, err := e.service.List()
	must(t, err)
	if len(inv.Source.Problems) != 1 || inv.Source.Problems[0].Name != "notify" {
		t.Fatalf("want only notify left to fix, got %+v", inv.Source.Problems)
	}
}

func TestAntigravity_FixSavesBesideAHookBoundToARemovedTarget(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, agyBroken+`    review:
      bindings:
        claude@work:
          events:
            Stop:
              - hooks:
                  - command: echo review
`)
	m := Mutation{Name: "shared-memory", Entry: entry(t, fixSharedMemory)}
	p, err := e.service.PreviewMutation(m)
	must(t, err)
	_, err = e.service.Mutate(m, p.Revision, false)
	must(t, err)
}

func TestAntigravity_SyncWaitsForEveryBrokenHook(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, agyTwoBroken)
	_, err := e.service.Mutate(Mutation{Name: "shared-memory", Entry: entry(t, fixSharedMemory)}, "", true)
	if err == nil || !strings.HasPrefix(err.Error(), "hook notify: antigravity: event Stop") || read(t, e.config) != agyTwoBroken {
		t.Fatalf("want the sync refused with notify's error and the config unchanged, got %v", err)
	}
}

func TestAntigravity_BrokenProjectEntryIsFixedInItsRoot(t *testing.T) {
	e := newEnv(t)
	root := filepath.Join(e.home, "proj")
	write(t, e.config, "hooks:\n  projects:\n    "+root+":\n      entries:\n        notify:\n          bindings:\n            antigravity:\n              events:\n                Stop:\n                  - hooks:\n                      - command: echo bye\n")
	_, err := e.service.Mutate(Mutation{Project: root, Name: "notify", Entry: entry(t, `{"bindings":{"antigravity":{"events":{"Stop":[{"command":"echo bye"}]}}}}`)}, "", false)
	must(t, err)
	inv, err := e.service.List()
	must(t, err)
	if len(inv.Source.Problems) != 0 || inv.Plan == nil {
		t.Fatalf("want the project hook fixed and a plan back, got %+v", inv.Source.Problems)
	}
}

func TestAntigravity_FixingOrRemovingTheBrokenEntryUnblocks(t *testing.T) {
	for name, m := range map[string]Mutation{
		"fix":    {Name: "shared-memory", Entry: entry(t, `{"bindings":{"antigravity":{"events":{"SessionStart":[{"type":"command","command":"echo memory"}]}}}}`)},
		"remove": {Name: "shared-memory", Remove: true},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			write(t, e.config, agyBroken)
			_, err := e.service.Mutate(m, "", false)
			must(t, err)
			_, err = e.service.Preview()
			must(t, err)
		})
	}
}
