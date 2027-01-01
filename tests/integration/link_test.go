//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

// linkSandbox holds a checkout with one skill outside the source.
func linkSandbox(t *testing.T) (*testutil.Sandbox, string) {
	t.Helper()
	sb := testutil.NewSandbox(t)
	checkout := filepath.Join(sb.Root, "code", "dev-skills")
	sb.WriteFile(filepath.Join(checkout, "foo", "SKILL.md"), "---\nname: foo\n---\n# foo")
	return sb, checkout
}

func TestLink_EnableThenListShowsLinkedSkills(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("link", checkout, "--enable")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Linked _dev-skills")
	if !utils.IsSymlinkOrJunction(filepath.Join(sb.SourcePath, "_dev-skills")) {
		t.Fatal("link not created")
	}
	if got := sb.ReadFile(sb.ConfigPath); !contains(got, "follow_source_links: true") {
		t.Fatalf("config not enabled:\n%s", got)
	}
	sb.RunCLI("list", "--json").AssertOutputContains(t, `"relPath": "_dev-skills/foo"`)
}

func TestLink_EnableFailureRollsBackLink(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	if err := os.Chmod(sb.ConfigPath, 0444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(sb.ConfigPath, 0644) })
	if f, err := os.OpenFile(sb.ConfigPath, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("requires file write permissions to be enforced")
	}

	result := sb.RunCLI("link", checkout, "--enable")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "failed to enable follow_source_links")
	if _, err := os.Lstat(filepath.Join(sb.SourcePath, "_dev-skills")); !os.IsNotExist(err) {
		t.Fatalf("link left behind after enable failure: %v", err)
	}
	if !sb.FileExists(filepath.Join(checkout, "foo", "SKILL.md")) {
		t.Fatal("rollback touched the target")
	}
}

func TestLink_WithoutEnablePrintsDoctorHint(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("link", checkout, "--name", "_mine")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "_mine: not followed by discovery; its contents are invisible to skillshare. Set follow_source_links: true to follow it")
	if contains(sb.ReadFile(sb.ConfigPath), "follow_source_links") {
		t.Fatal("config changed without --enable")
	}
}

func TestLink_RefusesTargetInsideSource(t *testing.T) {
	sb, _ := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.CreateSkill("local", map[string]string{"SKILL.md": "---\nname: local\n---\n# local"})

	result := sb.RunCLI("link", filepath.Join(sb.SourcePath, "local"))
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "target is inside the source")
	result = sb.RunCLI("link", filepath.Dir(sb.SourcePath), "--name", "_up")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "target is the source or a parent of it")
	if sb.FileExists(filepath.Join(sb.SourcePath, "_local")) || sb.FileExists(filepath.Join(sb.SourcePath, "_up")) {
		t.Fatal("refused link was created")
	}
}

func TestLink_RefusesTargetOverlappingSyncTarget(t *testing.T) {
	sb, _ := linkSandbox(t)
	defer sb.Cleanup()
	target := sb.CreateTarget("claude")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + target + "\n")

	result := sb.RunCLI("link", filepath.Dir(target), "--name", "_claude")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "target overlaps sync target")
	if sb.FileExists(filepath.Join(sb.SourcePath, "_claude")) {
		t.Fatal("refused link was created")
	}
}

func TestLink_WarnsWhenTargetIsNotCheckout(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")

	result := sb.RunCLI("link", checkout)
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "target is not a git checkout")

	if err := os.Mkdir(filepath.Join(checkout, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	result = sb.RunCLI("link", checkout, "--name", "_again")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "not a git checkout")
}

func TestUnlink_DefaultLinkByFolderName(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.RunCLI("link", checkout).AssertSuccess(t)
	result := sb.RunCLI("unlink", "dev-skills")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Unlinked _dev-skills")
}

func TestUnlink_OptionTerminator(t *testing.T) {
	for _, name := range []string{"-local", "-g", "-p"} {
		t.Run(name, func(t *testing.T) {
			sb, checkout := linkSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			sb.RunCLIInDir(sb.Root, "link", checkout).AssertSuccess(t)
			if err := os.Rename(filepath.Join(sb.SourcePath, "_dev-skills"), filepath.Join(sb.SourcePath, name)); err != nil {
				t.Fatal(err)
			}
			sb.RunCLIInDir(sb.Root, "unlink", "--global", "--", name).AssertSuccess(t)
			if _, err := os.Lstat(filepath.Join(sb.SourcePath, name)); !os.IsNotExist(err) {
				t.Fatalf("link still present: %v", err)
			}
			if !sb.FileExists(filepath.Join(checkout, "foo", "SKILL.md")) {
				t.Fatal("unlink touched the target")
			}
		})
	}
}

func TestLink_HelpWithoutConfig(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.Remove(sb.ConfigPath)
	for _, args := range [][]string{{"link", "-h"}, {"link", "--help", "-p"}, {"unlink", "--help"}} {
		result := sb.RunCLIInDir(sb.Root, args...)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, "Usage")
	}
	if _, err := os.Stat(sb.ConfigPath); !os.IsNotExist(err) {
		t.Fatalf("help created a config: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sb.Root, ".skillshare")); !os.IsNotExist(err) {
		t.Fatalf("help created a project config: %v", err)
	}
}

func TestLink_NameValueLooksLikeModeFlag(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.RunCLI("link", checkout, "--name", "-g").AssertSuccess(t)
	if !utils.IsSymlinkOrJunction(filepath.Join(sb.SourcePath, "-g")) {
		t.Fatal("link -g not created")
	}
}

func TestLink_OptionTerminatorPath(t *testing.T) {
	sb, _ := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	checkout := filepath.Join(sb.Root, "-checkout")
	sb.WriteFile(filepath.Join(checkout, "foo", "SKILL.md"), "---\nname: foo\n---\n# foo")
	cwd := sb.Root
	if runtime.GOOS != "windows" {
		// Preserve coverage for a path reached through a symlinked working directory.
		cwd = filepath.Join(filepath.Dir(sb.Root), "root-alias")
		sb.CreateSymlink(sb.Root, cwd)
	}
	sb.RunCLIInDir(cwd, "link", "--global", "--", "-checkout").AssertSuccess(t)
	if got, err := filepath.EvalSymlinks(filepath.Join(sb.SourcePath, "_-checkout")); err != nil || got != checkout {
		t.Fatalf("link target = %q, %v; want %s", got, err, checkout)
	}
}

func TestLink_ProjectUsesProjectSourceAndTargets(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	source := filepath.Join(projectRoot, ".skillshare", "skills")

	result := sb.RunCLIInDir(projectRoot, "link", filepath.Join(projectRoot, ".claude"), "--name", "_claude", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "target overlaps sync target")

	sb.RunCLIInDir(projectRoot, "link", checkout, "--enable", "-p").AssertSuccess(t)
	if !utils.IsSymlinkOrJunction(filepath.Join(source, "_dev-skills")) {
		t.Fatal("link not created in the project source")
	}
	if got := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml")); !contains(got, "follow_source_links: true") {
		t.Fatalf("project config not enabled:\n%s", got)
	}
	sb.RunCLIInDir(projectRoot, "unlink", "_dev-skills", "-p").AssertSuccess(t)
	if sb.FileExists(filepath.Join(source, "_dev-skills")) || !sb.FileExists(filepath.Join(checkout, "foo", "SKILL.md")) {
		t.Fatal("project unlink did not remove only the link")
	}
}

// A link refused before the source is loaded is still logged.
func TestLink_MissingTargetIsLogged(t *testing.T) {
	sb, _ := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("link", filepath.Join(sb.Root, "missing"), "-g")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "target is missing")
	entries, err := oplog.Read(sb.ConfigPath, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 || entries[0].Command != "link" || entries[0].Status != "error" {
		t.Fatalf("refused link log: %+v %v", entries, err)
	}
}

func TestUnlink_MetadataReloadFailureLogsPartial(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	run := func(args ...string) *testutil.Result { return sb.RunCLIEnv(sb.MachineEnv(), args...) }
	run("link", checkout, "-g").AssertSuccess(t)
	invalid := "invalid metadata from interrupted external write"
	sb.WriteFile(install.MetadataPath(sb.SourcePath), invalid)

	result := run("unlink", "_dev-skills", "-g")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Unlinked _dev-skills")
	result.AssertAnyOutputContains(t, "Unlinked, but could not update metadata")
	entries, err := oplog.Read(sb.ConfigPath, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 || entries[0].Command != "unlink" || entries[0].Status != "partial" ||
		!strings.Contains(entries[0].Message, "Unlinked, but could not update metadata: failed to parse metadata") {
		t.Fatalf("partial unlink log: %+v %v", entries, err)
	}
	if _, err := os.Lstat(filepath.Join(sb.SourcePath, "_dev-skills")); !os.IsNotExist(err) {
		t.Fatalf("link still exists: %v", err)
	}
	if !sb.FileExists(filepath.Join(checkout, "foo", "SKILL.md")) {
		t.Fatal("unlink touched the target")
	}
	if got := sb.ReadFile(install.MetadataPath(sb.SourcePath)); got != invalid {
		t.Fatalf("reload failure overwrote metadata: %q", got)
	}
}

func TestUnlink_SidecarFailureLogsPartialAndKeepsMetadata(t *testing.T) {
	sb, target := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	run := func(args ...string) *testutil.Result { return sb.RunCLIEnv(sb.MachineEnv(), args...) }
	// The link plus timestamp fits a filesystem component; its sidecar does not.
	name := "_" + strings.Repeat("n", 229)
	run("link", target, "--name", name, "-g").AssertSuccess(t)
	store := install.NewMetadataStore()
	store.Set(name, &install.MetadataEntry{Source: "normalized"})
	store.AuditAccepted = map[string][]string{name + "/foo": {"accepted"}}
	store.SetTargetOverride(name+"/foo", nil)
	if err := store.Save(sb.SourcePath); err != nil {
		t.Fatal(err)
	}
	before := sb.ReadFile(install.MetadataPath(sb.SourcePath))
	result := run("unlink", name, "-g")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "failed to save its metadata")
	entries, err := oplog.Read(sb.ConfigPath, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 || entries[0].Status != "partial" || !strings.Contains(entries[0].Message, "Unlinked, but could not update metadata") {
		t.Fatalf("sidecar failure not logged as partial: %+v %v", entries, err)
	}
	if _, err := os.Lstat(filepath.Join(sb.SourcePath, name)); !os.IsNotExist(err) || sb.ReadFile(install.MetadataPath(sb.SourcePath)) != before || !sb.FileExists(filepath.Join(target, "foo", "SKILL.md")) {
		t.Fatalf("partial unlink damaged link metadata or referent: %v", err)
	}
}

// Cross-package flow: reconcile each link kind, unlink, undo, then ensure bare
// install does not recreate the removed declaration. Metadata matching is
// owned by install; persistence and exact undo are owned by uninstall.
func TestUnlink_TrashDashName(t *testing.T) {
	quoted := "'-my notes'"
	if runtime.GOOS == "windows" {
		quoted = `"-my notes"`
	}
	for _, tc := range []struct{ mode, name, flag, printed string }{
		{"-g", "-local", "--global", "-local"},
		{"-p", "-my notes", "--project", quoted},
		{"-g", "-my notes", "--global", quoted},
		{"-p", "-g", "--project", "-g"},
	} {
		t.Run(tc.mode+"/"+tc.name, func(t *testing.T) {
			sb, checkout := linkSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			cwd, source := sb.Root, sb.SourcePath
			if tc.mode == "-p" {
				cwd = sb.SetupProjectDir("claude")
				source = filepath.Join(cwd, ".skillshare", "skills")
			}
			sb.RunCLIInDir(cwd, "link", checkout, "--name", tc.name, "--enable", tc.mode).AssertSuccess(t)
			result := sb.RunCLIInDir(cwd, "unlink", tc.mode, "--", tc.name)
			result.AssertSuccess(t)
			result.AssertAnyOutputContains(t, "skillshare trash restore "+tc.flag+" -- "+tc.printed+"  undo")
			invalid := sb.RunCLIInDir(cwd, "trash", tc.mode, "--", "restore", tc.name)
			invalid.AssertFailure(t)
			invalid.AssertAnyOutputContains(t, "unknown subcommand: --")
			sb.RunCLIInDir(cwd, "trash", "restore", tc.flag, "--", tc.name).AssertSuccess(t)
			if !utils.IsSymlinkOrJunction(filepath.Join(source, tc.name)) {
				t.Fatal("link was not restored")
			}
			sb.RunCLIInDir(cwd, "unlink", tc.mode, "--", tc.name).AssertSuccess(t)
			sb.RunCLIInDir(cwd, "trash", "delete", tc.mode, "--", tc.name).AssertSuccess(t)
		})
	}
}

func TestEmptyFirstNameRejectsSecond(t *testing.T) {
	for _, args := range [][]string{{"unlink"}, {"trash", "restore"}, {"trash", "delete"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			sb, checkout := linkSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			sb.RunCLI("link", checkout, "--name", "-local", "--enable", "-g").AssertSuccess(t)
			if args[0] == "trash" {
				sb.RunCLI("unlink", "-g", "--", "-local").AssertSuccess(t)
			}
			result := sb.RunCLI(append(args, "-g", "--", "", "-local")...)
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "unexpected argument: -local")
		})
	}
}

func TestUnlink_GlobalUndoInProject(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	cwd := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(cwd, "link", checkout, "--name", "plain", "--enable", "-g").AssertSuccess(t)
	result := sb.RunCLIInDir(cwd, "unlink", "-g", "plain")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "skillshare trash restore plain --global")
	sb.RunCLIInDir(cwd, "trash", "restore", "plain", "--global").AssertSuccess(t)
}

func TestUnlink_ReconciledRecordsRoundTrip(t *testing.T) {
	for _, kind := range []string{"normalized", "checkout", "nested"} {
		t.Run(kind, func(t *testing.T) {
			sb, target := linkSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			for key, value := range sb.MachineEnv() {
				t.Setenv(key, value)
			}
			run := func(args ...string) *testutil.Result { return sb.RunCLIEnv(sb.MachineEnv(), args...) }
			rel := "_dev-skills"
			store := install.NewMetadataStore()
			checkout := target
			if kind == "nested" {
				rel += "/_team"
				checkout = filepath.Join(target, "_team")
				sb.WriteFile(filepath.Join(checkout, "SKILL.md"), "# nested")
			}
			if kind == "normalized" {
				store.Set(rel, &install.MetadataEntry{Source: "file:///nonexistent/team.git", Tracked: true})
			} else {
				testutil.RunGit(t, checkout, "init")
				testutil.RunGit(t, checkout, "remote", "add", "origin", "file:///nonexistent/team.git")
			}
			if err := store.Save(sb.SourcePath); err != nil {
				t.Fatal(err)
			}
			run("link", target, "--enable", "-g").AssertSuccess(t)
			other := filepath.Join(sb.Root, "other")
			sb.WriteFile(filepath.Join(other, "SKILL.md"), "---\nname: other\n---\n# other\n")
			run("install", other, "-g").AssertSuccess(t)
			store, err := install.LoadMetadata(sb.SourcePath)
			if err != nil || store.Get(rel) == nil || store.Get(rel).Tracked != (kind != "normalized") {
				t.Fatalf("reconcile record: %+v %v", store, err)
			}
			run("unlink", "_dev-skills", "-g").AssertSuccess(t)
			run("trash", "restore", "_dev-skills", "-g").AssertSuccess(t)
			restored, err := install.LoadMetadata(sb.SourcePath)
			if err != nil || !reflect.DeepEqual(restored.Get(rel), store.Get(rel)) {
				t.Fatalf("record round trip: %+v %v", restored, err)
			}
			run("unlink", "_dev-skills", "-g").AssertSuccess(t)
			run("install", "-g").AssertSuccess(t)
			if _, err := os.Lstat(filepath.Join(sb.SourcePath, "_dev-skills")); !os.IsNotExist(err) {
				t.Fatalf("bare install resurrected link: %v", err)
			}
			if got := sb.ReadFile(filepath.Join(target, "foo", "SKILL.md")); got != "---\nname: foo\n---\n# foo" {
				t.Fatalf("referent changed: %q", got)
			}
		})
	}
}

func linkedProject(t *testing.T, sb *testutil.Sandbox, root string) func(...string) *testutil.Result {
	t.Helper()
	run := func(args ...string) *testutil.Result { return sb.RunCLIInDir(root, args...) }
	if err := os.Mkdir(filepath.Join(root, "box"), 0755); err != nil {
		t.Fatal(err)
	}
	run("link", "./box", "--name", "box", "--enable", "-p").AssertSuccess(t)
	return run
}

func TestUnlink_ProjectRelinkLeavesNewFolderUnmanaged(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	run := linkedProject(t, sb, root)
	writeSkill(t, root, "notes", "notes", "Vendor")
	run("install", filepath.Join(root, "notes"), "--into", "box", "-p").AssertSuccess(t)
	run("unlink", "box", "-p").AssertSuccess(t)

	personal := filepath.Join(root, "other", "notes", "SKILL.md")
	writeSkill(t, root, "other/notes", "notes", "Personal")
	personalBefore := sb.ReadFile(personal)
	writeSkill(t, root, "notes", "notes", "Revision")
	run("link", "./other", "--name", "box", "-p").AssertSuccess(t)
	run("update", "box/notes", "-p", "--json").AssertFailure(t)
	if got := sb.ReadFile(personal); got != personalBefore {
		t.Fatalf("replacement skill changed: %s", got)
	}
}

func TestUnlink_ProjectRestoreBringsRecordsBack(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	run := linkedProject(t, sb, root)
	writeSkill(t, root, "notes", "notes", "Vendor")
	run("install", filepath.Join(root, "notes"), "--into", "box", "-p").AssertSuccess(t)
	run("unlink", "box", "-p").AssertSuccess(t)
	run("trash", "restore", "box", "-p").AssertSuccess(t)

	writeSkill(t, root, "notes", "notes", "Revision")
	run("update", "box/notes", "-p").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(root, "box", "notes", "SKILL.md")); !strings.Contains(got, "Revision") {
		t.Fatalf("restored skill was not updated: %s", got)
	}
}

func TestUnlink_ProjectPreservesDeclarationsAndPins(t *testing.T) {
	for _, tc := range []struct {
		name      string
		installed bool
	}{
		{"not installed", false},
		{"installed and behind the pin", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			run := linkedProject(t, sb, root)
			remote, bump := lockRemote(t, sb)
			run("install", remote, "--into", "box", "-p").AssertSuccess(t)

			other := teammate(t, sb, root)
			if tc.installed {
				sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
				head := bump("v2")
				sb.RunCLIInDir(other, "update", "box/demo", "-p").AssertSuccess(t)
				sb.WriteFile(filepath.Join(root, ".skillshare", install.LockFileName), sb.ReadFile(filepath.Join(other, ".skillshare", install.LockFileName)))
				if got := readLock(t, root).Skills["box/demo"].Commit; got != head {
					t.Fatalf("pin = %q, want %q", got, head)
				}
			} else {
				root = other
				run = linkedProject(t, sb, root)
			}
			dir := filepath.Join(root, ".skillshare")
			configPath := filepath.Join(dir, "config.yaml")
			lockPath := filepath.Join(dir, install.LockFileName)
			configBefore, lockBefore := sb.ReadFile(configPath), sb.ReadFile(lockPath)
			run("unlink", "box/", "-p").AssertSuccess(t)
			if sb.ReadFile(configPath) != configBefore {
				t.Error("unlink changed config.yaml")
			}
			if sb.ReadFile(lockPath) != lockBefore {
				t.Error("unlink changed the lockfile")
			}
		})
	}
}

func TestUnlink_ProjectRelinkInstallPreservesPersonalSkill(t *testing.T) {
	for _, kind := range []string{"plain folder", "git clone"} {
		t.Run(kind, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			run := linkedProject(t, sb, root)
			remote, _ := lockRemote(t, sb)
			run("install", remote, "--into", "box", "-p").AssertSuccess(t)
			run("unlink", "box", "-p").AssertSuccess(t)
			dir := filepath.Join(root, "other", "demo")
			path := filepath.Join(dir, "SKILL.md")
			var before string
			if kind == "git clone" {
				testutil.RunGit(t, root, "clone", strings.TrimSuffix(remote, "//skills/demo"), dir)
				writeSkill(t, dir, "skills/demo", "demo", "Personal")
				testutil.RunGit(t, dir, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-am", "Personal")
				before = testutil.RunGit(t, dir, "rev-parse", "HEAD")
			} else {
				writeSkill(t, root, "other/demo", "demo", "Personal")
				before = sb.ReadFile(path)
			}
			run("link", "./other", "--name", "box", "-p").AssertSuccess(t)
			run("install", "-p").AssertAnyOutputContains(t, "no install record")
			if kind == "git clone" {
				if got := testutil.RunGit(t, dir, "rev-parse", "HEAD"); got != before {
					t.Fatalf("install moved personal clone HEAD from %s to %s", before, got)
				}
			} else if got := sb.ReadFile(path); got != before {
				t.Fatalf("install changed replacement skill: %s", got)
			}
		})
	}
}

func TestLink_ProjectGitignorePreventsCommittingLinkForTeammates(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	sb.WriteFile(filepath.Join(root, ".skillshare", "skills", "shared", "SKILL.md"), "---\nname: shared\n---\n# shared")

	testutil.RunGit(t, root, "init", "-q")
	testutil.RunGit(t, root, "add", "-A")
	testutil.RunGit(t, root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", "initial")

	res := sb.RunCLIInDir(root, "link", checkout, "--name", "_team", "-p", "--enable")
	res.AssertSuccess(t)
	res.AssertOutputContains(t, "Ignored _team in")

	giPath := filepath.Join(root, ".skillshare", ".gitignore")
	gi := sb.ReadFile(giPath)
	if !strings.Contains(gi, "\n/skills/_team\n") {
		t.Fatalf(".skillshare/.gitignore missing /skills/_team:\n%s", gi)
	}
	if strings.Contains(gi, "skills/_team/") {
		t.Fatalf(".skillshare/.gitignore must not have trailing slash for symlink:\n%s", gi)
	}

	// Git must ignore the symlink so `git add -A && git commit` does not commit it.
	status := testutil.RunGit(t, root, "status", "--porcelain", "-uall")
	if strings.Contains(status, "_team") {
		t.Fatalf("git status still shows linked folder:\n%s", status)
	}

	testutil.RunGit(t, root, "add", "-A")
	testutil.RunGit(t, root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", "link local team skills")

	cloneDir := filepath.Join(sb.Root, "teammate-clone")
	testutil.RunGit(t, sb.Root, "clone", "-q", root, cloneDir)

	if _, err := os.Lstat(filepath.Join(cloneDir, ".skillshare", "skills", "_team")); !os.IsNotExist(err) {
		t.Fatalf("symlink was committed and cloned by teammate: %v", err)
	}

	// Create a stale skill symlink in teammate's target to confirm sync prunes normally.
	staleTarget := filepath.Join(cloneDir, ".claude", "skills", "stale")
	if err := os.MkdirAll(filepath.Dir(staleTarget), 0755); err != nil {
		t.Fatal(err)
	}
	sb.CreateSymlink(filepath.Join(cloneDir, ".skillshare", "skills", "gone"), staleTarget)

	syncRes := sb.RunCLIInDir(cloneDir, "sync", "-p")
	syncRes.AssertSuccess(t)
	syncRes.AssertOutputNotContains(t, "source link _team not followed")
	syncRes.AssertOutputNotContains(t, "nothing pruned this run")
	if _, err := os.Lstat(staleTarget); !os.IsNotExist(err) {
		t.Fatalf("teammate sync failed to prune stale target link: %v", err)
	}
	if !sb.FileExists(filepath.Join(cloneDir, ".claude", "skills", "shared", "SKILL.md")) {
		t.Fatal("teammate sync did not link shared skill")
	}
}

func TestLink_ProjectGitignoreLifecycle(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	testutil.RunGit(t, root, "init", "-q")

	giPath := filepath.Join(root, ".skillshare", ".gitignore")
	source := filepath.Join(root, ".skillshare", "skills")

	// 1. Refused link must not add an ignore rule for the link.
	sb.RunCLIInDir(root, "link", filepath.Join(root, ".claude"), "--name", "_claude", "-p").AssertFailure(t)
	if got := sb.ReadFile(giPath); strings.Contains(got, "_claude") {
		t.Fatalf("refused link added _claude to .gitignore:\n%s", got)
	}

	// 2. Link creates /skills/_team; manually removing symlink and relinking is idempotent.
	sb.RunCLIInDir(root, "link", checkout, "--name", "_team", "-p").AssertSuccess(t)
	if err := os.Remove(filepath.Join(source, "_team")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "link", checkout, "--name", "_team", "-p").AssertSuccess(t)
	gi := sb.ReadFile(giPath)
	if count := strings.Count(gi, "/skills/_team"); count != 1 {
		t.Fatalf("expected exactly one /skills/_team entry, got %d:\n%s", count, gi)
	}

	// 3. Unlink (using shorthand without leading _) removes the managed .gitignore entry.
	sb.RunCLIInDir(root, "unlink", "team", "-p").AssertSuccess(t)
	if got := sb.ReadFile(giPath); strings.Contains(got, "_team") {
		t.Fatalf("unlink left _team in .gitignore:\n%s", got)
	}

	// 4. Trash restore re-adds /skills/_team so git ignores the restored link again.
	sb.RunCLIInDir(root, "trash", "restore", "_team", "-p").AssertSuccess(t)
	if got := sb.ReadFile(giPath); !strings.Contains(got, "\n/skills/_team\n") {
		t.Fatalf("trash restore did not re-add /skills/_team:\n%s", got)
	}
	if status := testutil.RunGit(t, root, "status", "--porcelain", "-uall"); strings.Contains(status, "_team") {
		t.Fatalf("restored link not ignored by git:\n%s", status)
	}

	// 5. Special characters (spaces and glob chars) are ignored by Git and cleaned up on unlink.
	for _, special := range []string{"-my notes", "_dev [a]* skills"} {
		sb.RunCLIInDir(root, "link", checkout, "--name", special, "-p").AssertSuccess(t)
		if status := testutil.RunGit(t, root, "status", "--porcelain", "-uall"); strings.Contains(status, special) {
			t.Fatalf("special link %q not ignored by git:\n%s", special, status)
		}
		sb.RunCLIInDir(root, "unlink", "-p", "--", special).AssertSuccess(t)
		if got := sb.ReadFile(giPath); strings.Contains(got, "notes") || strings.Contains(got, "[a]") {
			t.Fatalf("special link %q left in .gitignore after unlink:\n%s", special, got)
		}
	}
}

func TestLink_ProjectEnableFailureDoesNotUpdateGitignore(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	cfgPath := filepath.Join(root, ".skillshare", "config.yaml")
	giPath := filepath.Join(root, ".skillshare", ".gitignore")

	if err := os.Chmod(cfgPath, 0444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(cfgPath, 0644) })
	if f, err := os.OpenFile(cfgPath, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("requires file write permissions to be enforced")
	}

	res := sb.RunCLIInDir(root, "link", checkout, "--name", "_team", "--enable", "-p")
	res.AssertFailure(t)
	if got := sb.ReadFile(giPath); strings.Contains(got, "_team") {
		t.Fatalf("rolled-back link added _team to .gitignore:\n%s", got)
	}
}

func TestLink_ProjectReadOnlyGitignoreWarnsPartial(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	giPath := filepath.Join(root, ".skillshare", ".gitignore")

	if err := os.Chmod(giPath, 0444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(giPath, 0644) })
	if f, err := os.OpenFile(giPath, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("requires file write permissions to be enforced")
	}

	res := sb.RunCLIInDir(root, "link", checkout, "--name", "_team", "-p")
	res.AssertSuccess(t)
	res.AssertOutputContains(t, "Linked _team")
	res.AssertAnyOutputContains(t, "Linked, but .gitignore may not protect this link")

	entries, err := oplog.Read(filepath.Join(root, ".skillshare", "config.yaml"), oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 || entries[0].Command != "link" || entries[0].Status != "partial" {
		t.Fatalf("expected partial oplog entry, got %+v %v", entries, err)
	}
}

func TestLink_GlobalDoesNotCreateGitignore(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	sb.RunCLI("link", checkout, "--name", "_team", "-g").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(sb.SourcePath, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("global link unexpectedly created .gitignore: %v", err)
	}
}

func TestLink_ProjectAlreadyTracked(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	testutil.RunGit(t, root, "init", "-q")
	path := ".skillshare/skills/_team"
	if err := os.Symlink(t.TempDir(), filepath.Join(root, path)); err != nil {
		t.Skip(err)
	}
	testutil.RunGit(t, root, "add", "-f", "--", path)
	before := testutil.RunGit(t, root, "ls-files", "--stage", "--", path)
	sb.RunCLIInDir(root, "unlink", "_team", "-p").AssertSuccess(t)
	r := sb.RunCLIInDir(root, "link", checkout, "--name", "_team", "-p")
	r.AssertSuccess(t)
	r.AssertAnyOutputContains(t, "already tracked")
	if after := testutil.RunGit(t, root, "ls-files", "--stage", "--", path); before == "" || before != after {
		t.Fatalf("index changed: %q -> %q", before, after)
	}
}

func TestLink_ProjectIgnoreOverridden(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	testutil.RunGit(t, root, "init", "-q")
	path := filepath.Join(root, ".skillshare", "skills", ".gitignore")
	sb.WriteFile(path, "!_team\n")
	res := sb.RunCLIInDir(root, "link", checkout, "--name", "_team", "-p")
	res.AssertSuccess(t)
	res.AssertAnyOutputContains(t, "Git does not ignore")
	res.AssertOutputNotContains(t, "Ignored _team in")
	if got := sb.ReadFile(path); got != "!_team\n" {
		t.Fatalf("user rule changed: %q", got)
	}
}
