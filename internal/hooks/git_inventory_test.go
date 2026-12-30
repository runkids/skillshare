package hooks

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitInventory(t *testing.T) {
	requireGitVersion(t, 55)
	e := gitEnv(t)
	e.service.GitGlobalConfig = filepath.Join(e.home, "explicit.gitconfig")
	write(t, e.service.GitGlobalConfig, "[core]\n hooksPath = /custom/hooks\n")
	r := save(t, e.service, Mutation{Name: "guard", Entry: entry(t, gitEntry)})
	if r.Applied[len(r.Applied)-1] != e.service.GitGlobalConfig {
		t.Fatal("explicit target ignored")
	}
	inv, err := e.service.List()
	must(t, err)
	if inv.Git == nil || !inv.Git.ConfigHooks || !inv.Git.Parallel || inv.Git.Version == "" || !inv.Git.Include.Present || !inv.Git.Include.Owned || !inv.Git.Include.Writable || inv.Git.HooksPath.Value != "/custom/hooks" {
		t.Fatalf("inventory: %+v", inv.Git)
	}
	_, err = e.service.Import(ImportRequest{From: "git"})
	if err == nil || !strings.Contains(err.Error(), "not supported yet") {
		t.Fatalf("Phase 1 import boundary: %v", err)
	}
}

func TestGitInventoryConditionalAncestryAndMissingOutput(t *testing.T) {
	e := gitEnv(t)
	d, err := e.service.gitDestination("")
	must(t, err)
	write(t, d.includeTarget, includeLines(d.includeValue))
	info := e.service.gitInventory("", ledger{})
	if !info.Include.Present || info.Include.Active == nil || *info.Include.Active {
		t.Fatalf("missing output reported active: %+v", info.Include)
	}
	group := filepath.Join(e.home, "group.gitconfig")
	write(t, group, includeLines(d.includeValue))
	write(t, d.includeTarget, "[includeIf \"gitdir:/never/\"]\n path = "+gitQuote(group)+"\n")
	info = e.service.gitInventory("", ledger{})
	if !info.Include.Present || !info.Include.Conditional || info.Include.Active != nil {
		t.Fatalf("conditional ancestry lost: %+v", info.Include)
	}
}

func TestGitUnmanaged_ListsAHookSplitOverTwoConfigs(t *testing.T) {
	requireGitVersion(t, 55)
	e := gitEnv(t)
	root := filepath.Join(filepath.Dir(e.home), "repo")
	project := e.project(root)
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %s", out)
	}
	write(t, filepath.Join(e.home, ".gitconfig"), "[hook \"lint\"]\n command = make lint\n[hook \"gone\"]\n command = make gone\n event = pre-commit\n[hook \"moved\"]\n command = make moved\n event = pre-commit\n")
	local := filepath.Join(root, ".git", "config")
	write(t, local, read(t, local)+"[hook \"lint\"]\n event = pre-commit\n[hook \"gone\"]\n event =\n[hook \"moved\"]\n event =\n event = pre-push\n")
	var commands, events, moved string
	for _, u := range project.gitUnmanaged(ledger{}) {
		commands += u.Git["lint"].Command
		events += strings.Join(u.Git["lint"].Events, ",")
		moved += strings.Join(u.Git["moved"].Events, ",")
		if _, listed := u.Git["gone"]; listed {
			t.Errorf("%s lists a hook whose events the repository clears", u.Path)
		}
	}
	if commands != "make lint" || events != "pre-commit" {
		t.Errorf("command %q at %q, want the one from the home config at the repository's event", commands, events)
	}
	if moved != "pre-push" {
		t.Errorf("moved runs at %q, want only what the repository sets after clearing", moved)
	}
}

func TestGitUnmanaged_SaysWhatRunsAndBelongsToTheMachineOnce(t *testing.T) {
	requireGitVersion(t, 55)
	e := gitEnv(t)
	root := filepath.Join(filepath.Dir(e.home), "repo")
	e.project(root)
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %s", out)
	}
	write(t, e.config, "targets: {}\nhooks:\n  projects:\n    "+filepath.ToSlash(root)+": {}\n")
	write(t, filepath.Join(e.home, ".gitconfig"), "[hook \"lint\"]\n command = old\n command = make lint\n event = post-merge\n event =\n event = pre-push\n event = pre-commit\n[hook \"off\"]\n command = make off\n event = pre-commit\n enabled = false\n[hook \"cleared\"]\n command = make cleared\n event = pre-commit\n event =\n")
	inv, err := e.service.List()
	must(t, err)
	var found []Unmanaged
	for _, u := range inv.Unmanaged {
		if u.Target == "git" {
			found = append(found, u)
		}
	}
	if len(found) != 1 || found[0].Project != "" {
		t.Fatalf("git hooks = %+v, want the user's own once", found)
	}
	for _, name := range []string{"off", "cleared"} {
		if _, listed := found[0].Git[name]; listed {
			t.Errorf("Git does not run hook %s, so it must not be listed", name)
		}
	}
	if lint := found[0].Git["lint"]; lint.Command != "make lint" || strings.Join(lint.Events, ",") != "pre-push,pre-commit" {
		t.Errorf("lint = %+v", lint)
	}
}
