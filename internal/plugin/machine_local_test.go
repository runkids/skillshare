package plugin

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Issue #1169: a machine-local selection lives in this machine's plugin state.
// config.yaml stays byte-identical, and sync, check and update follow the override here.

func machineLocalDemo(t *testing.T) (*Service, *fakeAgents) {
	t.Helper()
	agents := &fakeAgents{version: "1.0.0"}
	s := agents.service(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: fixture(t), Targets: []string{"claude"}})
	if len(agents.installed["claude"]) != 1 {
		t.Fatalf("not installed: %+v", agents.installed)
	}
	agents.commands = nil
	return s, agents
}

func TestMachineLocalDisableUninstallsHereAndKeepsSharedConfig(t *testing.T) {
	s, agents := machineLocalDemo(t)
	same := unchanged(t, s.ConfigPath)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	if b := loadBinding(t, s); b.Selected() || !b.MachineLocal {
		t.Fatalf("binding after local disable: %+v", b)
	}
	if len(agents.commands) != 0 {
		t.Fatalf("disable ran native commands: %q", agents.commands)
	}
	applyPluginRequest(t, s, Request{Action: "sync"})
	if len(agents.installed["claude"]) != 0 {
		t.Fatalf("sync kept the locally disabled plugin: %+v", agents.installed)
	}
	agents.commands = nil
	applyPluginRequest(t, s, Request{Action: "sync"})
	applyPluginRequest(t, s, Request{Action: "update", All: true})
	if len(agents.commands) != 0 || len(agents.installed["claude"]) != 0 {
		t.Fatalf("second sync or update --all touched the plugin: %q", agents.commands)
	}
	if b := loadBinding(t, s); b.Selected() || !b.MachineLocal {
		t.Fatalf("override lost with the receipt: %+v", b)
	}
	same()
}

func TestMachineLocalEnableInstallsDespiteSharedDisable(t *testing.T) {
	s, agents := machineLocalDemo(t)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}})
	applyPluginRequest(t, s, Request{Action: "sync"})
	if len(agents.installed["claude"]) != 0 {
		t.Fatalf("shared disable did not uninstall: %+v", agents.installed)
	}
	same := unchanged(t, s.ConfigPath)
	applyPluginRequest(t, s, Request{Action: "enable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	applyPluginRequest(t, s, Request{Action: "sync"})
	if len(agents.installed["claude"]) != 1 {
		t.Fatalf("local enable did not install: %+v", agents.installed)
	}
	same()
	data, _ := os.ReadFile(s.ConfigPath)
	if !strings.Contains(string(data), "sync: false") {
		t.Fatalf("shared selection changed:\n%s", data)
	}
	// The install receipt records what was installed, not how this machine chose it.
	if state, _ := os.ReadFile(s.statePath()); strings.Contains(string(state), "machineLocal") || strings.Contains(string(state), "sharedSync") {
		t.Fatalf("receipt keeps the selection markers:\n%s", state)
	}
}

// The issue's main case: a machine that never installed the plugin opts out.
func TestMachineLocalDisableOnAMachineThatNeverInstalled(t *testing.T) {
	s, agents := machineLocalDemo(t)
	other := *s
	other.StateDir = t.TempDir()
	agents.installed["claude"] = nil
	applyPluginRequest(t, &other, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	for _, r := range []Request{{Action: "sync"}, {Action: "update", All: true}, {Action: "check"}} {
		p, err := other.Preview(context.Background(), r)
		if err != nil {
			t.Fatal(err)
		}
		if i := slices.IndexFunc(p.Changes, func(c Change) bool { return c.Action != "noop" }); i >= 0 {
			t.Fatalf("%s plans %+v", r.Action, p.Changes[i])
		}
	}
	applyPluginRequest(t, &other, Request{Action: "sync"})
	if len(agents.commands) != 0 || len(agents.installed["claude"]) != 0 {
		t.Fatalf("sync installed here: %q", agents.commands)
	}
}

// A shared enable or disable run here makes this machine follow config.yaml again.
func TestSharedSelectionClearsTheMachineLocalOverride(t *testing.T) {
	s, _ := machineLocalDemo(t)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	p, err := s.Preview(context.Background(), Request{Action: "enable", Name: "demo", Targets: []string{"claude"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Changes) != 1 || p.Changes[0].MessageKey != "plugins.note.selectionClearsLocal" {
		t.Fatalf("plan does not say the override goes: %+v", p.Changes)
	}
	applyPluginRequest(t, s, Request{Action: "enable", Name: "demo", Targets: []string{"claude"}})
	if b := loadBinding(t, s); !b.Selected() || b.MachineLocal {
		t.Fatalf("binding after shared enable: %+v", b)
	}
	data, _ := os.ReadFile(s.statePath())
	if strings.Contains(string(data), `"sync"`) {
		t.Fatalf("override left in state:\n%s", data)
	}
}

// Choosing here what every other machine has drops the override, so this
// machine follows later shared changes again.
func TestMachineLocalSelectionMatchingSharedClearsTheOverride(t *testing.T) {
	s, _ := machineLocalDemo(t)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	same := unchanged(t, s.ConfigPath)
	local := Request{Action: "enable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true}
	p, err := s.Preview(context.Background(), local)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Changes) != 1 || p.Changes[0].MessageKey != "plugins.note.localSelectionCleared" || p.Changes[0].Binding.MachineLocal {
		t.Fatalf("plan does not say the override goes: %+v", p.Changes)
	}
	applyPluginRequest(t, s, local)
	if b := loadBinding(t, s); !b.Selected() || b.MachineLocal {
		t.Fatalf("binding after matching the shared selection: %+v", b)
	}
	data, _ := os.ReadFile(s.statePath())
	if strings.Contains(string(data), `"sync"`) {
		t.Fatalf("override left in state:\n%s", data)
	}
	same()
}

// The Dashboard shows what other machines get next to this machine's own choice.
func TestMachineLocalBindingReportsTheSharedSelection(t *testing.T) {
	s, _ := machineLocalDemo(t)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	if b := loadBinding(t, s); b.SharedSync == nil || !*b.SharedSync {
		t.Fatalf("shared selection not reported: %+v", b)
	}
}

// Removing the target drops this machine's selection with it, so adding the
// target again follows shared config.
func TestRemoveDropsTheMachineLocalSelection(t *testing.T) {
	s, _ := machineLocalDemo(t)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	applyPluginRequest(t, s, Request{Action: "remove", Name: "demo", Targets: []string{"claude"}})
	data, _ := os.ReadFile(s.statePath())
	if strings.Contains(string(data), `"sync"`) {
		t.Fatalf("override left in state:\n%s", data)
	}
}

// Another machine removes the target from shared config: the next write here
// drops this machine's selection, so a later re-add follows shared config.
func TestSyncDropsTheSelectionOfATargetRemovedFromSharedConfig(t *testing.T) {
	s, _ := machineLocalDemo(t)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	other := *s
	other.StateDir = t.TempDir()
	applyPluginRequest(t, &other, Request{Action: "remove", Name: "demo", Targets: []string{"claude"}})
	applyPluginRequest(t, s, Request{Action: "sync"})
	data, _ := os.ReadFile(s.statePath())
	if strings.Contains(string(data), `"sync"`) {
		t.Fatalf("override outlived its shared target:\n%s", data)
	}
}

// A shared source change while this machine opts out removes the old install
// and installs nothing in its place.
func TestMachineLocalDisableBlocksASourceReplacement(t *testing.T) {
	s, _ := machineLocalDemo(t)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	data, err := os.ReadFile(s.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	old := loadBinding(t, s).Source
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), strings.ReplaceAll(string(data), old, fixture(t)))
	p, err := s.Preview(context.Background(), Request{Action: "sync"})
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(p.Changes, func(c Change) bool { return c.Action == "install" }) {
		t.Fatalf("locally disabled target is reinstalled: %+v", p.Changes)
	}
}

func TestMachineLocalSelectionRequiresEnableOrDisable(t *testing.T) {
	s, _ := machineLocalDemo(t)
	if _, err := s.Preview(context.Background(), Request{Action: "sync", MachineLocal: true}); err == nil {
		t.Fatal("sync accepted a machine-local request")
	}
}
