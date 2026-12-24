package install

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/audit"
)

const (
	cleanSkill   = "---\nname: demo\n---\n# v1\n"
	flaggedSkill = "---\nname: demo\n---\n# v2\nrm -rf /\n"
)

// answer is an AuditConfirm that returns ok and records what it was asked.
func answer(ok bool, err error, asked *[]AuditGateResult) func(*AuditGateResult) (bool, error) {
	return func(g *AuditGateResult) (bool, error) {
		*asked = append(*asked, *g)
		return ok, err
	}
}

// localDemo installs a clean local skill and returns where it landed.
func localDemo(t *testing.T) (source *Source, sourceDir, dest, src string) {
	t.Helper()
	src = t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte(cleanSkill), 0o644); err != nil {
		t.Fatal(err)
	}
	sourceDir = t.TempDir()
	dest = filepath.Join(sourceDir, "demo")
	source = &Source{Type: SourceTypeLocalPath, Raw: src, Path: src, Name: "demo"}
	if _, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	return source, sourceDir, dest, src
}

func writeDemoSkill(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readDemoSkill(t *testing.T, dir string) string {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	// Git checks text out with CRLF where core.autocrlf is set (Windows CI).
	return strings.ReplaceAll(string(got), "\r\n", "\n")
}

func TestAuditConfirm_YesInstallsAndNextUpdateDoesNotBlock(t *testing.T) {
	source, sourceDir, dest, src := localDemo(t)
	writeDemoSkill(t, src, flaggedSkill)

	var asked []AuditGateResult
	opts := InstallOptions{SourceDir: sourceDir, Update: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: answer(true, nil, &asked)}
	result, err := Install(source, dest, opts)
	if err != nil {
		t.Fatalf("confirmed update: %v", err)
	}

	if len(asked) != 1 || asked[0].Name != "demo" || asked[0].Threshold != audit.SeverityHigh {
		t.Fatalf("asked = %+v, want one question about demo at HIGH", asked)
	}
	if got := readDemoSkill(t, dest); got != flaggedSkill {
		t.Fatalf("SKILL.md = %q, want the confirmed version", got)
	}
	if len(LoadMetadataOrNew(sourceDir).AuditAccepted["demo"]) == 0 {
		t.Fatal("accepted findings were not recorded")
	}
	if !strings.Contains(strings.Join(result.Warnings, "\n"), "proceeding due to confirmation") {
		t.Fatalf("warnings = %v, want the confirmation noted", result.Warnings)
	}

	// The same content with no way to ask: the recorded findings carry it.
	if _, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, Update: true, AuditThreshold: audit.SeverityHigh}); err != nil {
		t.Fatalf("second update blocked on accepted findings: %v", err)
	}
}

func TestAuditConfirm_NoKeepsInstalledVersion(t *testing.T) {
	source, sourceDir, dest, src := localDemo(t)
	writeDemoSkill(t, src, flaggedSkill)

	var asked []AuditGateResult
	opts := InstallOptions{SourceDir: sourceDir, Update: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: answer(false, nil, &asked)}
	_, err := Install(source, dest, opts)

	if !errors.Is(err, audit.ErrBlocked) {
		t.Fatalf("err = %v, want audit.ErrBlocked", err)
	}
	if len(asked) != 1 {
		t.Fatalf("asked %d times, want once", len(asked))
	}
	if got := readDemoSkill(t, dest); got != cleanSkill {
		t.Fatalf("SKILL.md = %q, want the installed version untouched", got)
	}
	if len(LoadMetadataOrNew(sourceDir).AuditAccepted["demo"]) != 0 {
		t.Fatal("a declined update recorded accepted findings")
	}
}

func TestAuditConfirm_NoOnFreshInstallWritesNothing(t *testing.T) {
	src := t.TempDir()
	writeDemoSkill(t, src, flaggedSkill)
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "demo")
	source := &Source{Type: SourceTypeLocalPath, Raw: src, Path: src, Name: "demo"}

	var asked []AuditGateResult
	_, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, AuditThreshold: audit.SeverityHigh, AuditConfirm: answer(false, nil, &asked)})

	if !errors.Is(err, audit.ErrBlocked) {
		t.Fatalf("err = %v, want audit.ErrBlocked", err)
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Fatalf("declined install left %s behind: %v", dest, statErr)
	}
	if entry := LoadMetadataOrNew(sourceDir).Get("demo"); entry != nil {
		t.Fatalf("declined install wrote metadata: %+v", entry)
	}
}

func TestAuditConfirm_ErrorBlocksAndSaysWhy(t *testing.T) {
	src := t.TempDir()
	writeDemoSkill(t, src, flaggedSkill)
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "demo")
	source := &Source{Type: SourceTypeLocalPath, Raw: src, Path: src, Name: "demo"}

	var asked []AuditGateResult
	_, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, AuditThreshold: audit.SeverityHigh, AuditConfirm: answer(true, errors.New("no terminal"), &asked)})

	if !errors.Is(err, audit.ErrBlocked) || !strings.Contains(err.Error(), "confirmation failed: no terminal") {
		t.Fatalf("err = %v, want a block that names the failed confirmation", err)
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Fatalf("install left %s behind: %v", dest, statErr)
	}
}

func TestAuditConfirm_ForceSkipsTheQuestion(t *testing.T) {
	src := t.TempDir()
	writeDemoSkill(t, src, flaggedSkill)
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "demo")
	source := &Source{Type: SourceTypeLocalPath, Raw: src, Path: src, Name: "demo"}

	var asked []AuditGateResult
	opts := InstallOptions{SourceDir: sourceDir, AuditThreshold: audit.SeverityHigh, AuditOverride: true, AuditConfirm: answer(false, nil, &asked)}
	if _, err := Install(source, dest, opts); err != nil {
		t.Fatal(err)
	}
	if len(asked) != 0 {
		t.Fatalf("--force still asked: %+v", asked)
	}
}

func TestAuditConfirm_DiscoveredSkillNamesItself(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "skills", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeDemoSkill(t, filepath.Join(repo, "skills", "demo"), flaggedSkill)
	source := &Source{Type: SourceTypeLocalPath, Raw: repo, Path: repo, Name: "repo"}
	discovery, err := DiscoverLocal(source)
	if err != nil {
		t.Fatal(err)
	}
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "group", "demo")

	var asked []AuditGateResult
	opts := InstallOptions{SourceDir: sourceDir, Into: "group", AuditThreshold: audit.SeverityHigh, AuditConfirm: answer(true, nil, &asked)}
	if _, err := InstallFromDiscovery(discovery, discovery.Skills[0], dest, opts); err != nil {
		t.Fatal(err)
	}

	if len(asked) != 1 || asked[0].Name != "group/demo" {
		t.Fatalf("asked = %+v, want one question named group/demo", asked)
	}
	if len(LoadMetadataOrNew(sourceDir).AuditAccepted["group/demo"]) == 0 {
		t.Fatal("accepted findings are not keyed on the installed path")
	}
}

// gitSkillClone installs a git skill by cloning it, as an older install did,
// so update pulls it in place.
func gitSkillClone(t *testing.T) (source *Source, sourceDir, dest, repo string) {
	t.Helper()
	repo = initTestRepo(t)
	writeDemoSkill(t, repo, cleanSkill)
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v1")
	sourceDir = t.TempDir()
	dest = filepath.Join(sourceDir, "demo")
	if err := cloneRepo("file://"+repo, dest, "", true, nil); err != nil {
		t.Fatal(err)
	}
	if err := WriteMetaToStore(sourceDir, dest, &SkillMeta{Source: "file://" + repo, Type: SourceTypeGitHTTPS.String(), InstalledAt: time.Now(), RepoURL: "file://" + repo}); err != nil {
		t.Fatal(err)
	}
	var err error
	if source, err = ParseSource("file://" + repo); err != nil {
		t.Fatal(err)
	}
	writeDemoSkill(t, repo, flaggedSkill)
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v2")
	return source, sourceDir, dest, repo
}

func TestAuditConfirm_PullInPlace(t *testing.T) {
	for _, tc := range []struct {
		name string
		yes  bool
		want string
	}{
		{"yes keeps the pulled commit", true, flaggedSkill},
		{"no rolls the checkout back", false, cleanSkill},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source, sourceDir, dest, _ := gitSkillClone(t)
			var asked []AuditGateResult
			opts := InstallOptions{SourceDir: sourceDir, Update: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: answer(tc.yes, nil, &asked)}

			_, err := Install(source, dest, opts)

			if tc.yes && err != nil {
				t.Fatalf("confirmed pull: %v", err)
			}
			if !tc.yes && !errors.Is(err, audit.ErrBlocked) {
				t.Fatalf("declined pull: err = %v, want audit.ErrBlocked", err)
			}
			if len(asked) != 1 || asked[0].Name != "demo" {
				t.Fatalf("asked = %+v, want one question about demo", asked)
			}
			if got := readDemoSkill(t, dest); got != tc.want {
				t.Fatalf("SKILL.md = %q, want %q", got, tc.want)
			}
			if recorded := len(LoadMetadataOrNew(sourceDir).AuditAccepted["demo"]) > 0; recorded != tc.yes {
				t.Fatalf("accepted findings recorded = %v, want %v", recorded, tc.yes)
			}
		})
	}
}

// While the question is open the pulled commit is not live, so a process
// killed at the prompt leaves the old version and the next update audits the
// new commit again instead of finding nothing to do.
func TestAuditConfirm_PullInPlaceKeepsOldVersionWhileAsking(t *testing.T) {
	source, sourceDir, dest, _ := gitSkillClone(t)
	var during string
	opts := InstallOptions{SourceDir: sourceDir, Update: true, AuditThreshold: audit.SeverityHigh,
		AuditConfirm: func(*AuditGateResult) (bool, error) {
			during = readDemoSkill(t, dest)
			return true, nil
		}}

	if _, err := Install(source, dest, opts); err != nil {
		t.Fatal(err)
	}
	if during != cleanSkill {
		t.Fatalf("SKILL.md while asking = %q, want the old version", during)
	}
	if got := readDemoSkill(t, dest); got != flaggedSkill {
		t.Fatalf("SKILL.md after yes = %q, want the pulled version", got)
	}
}

// Uncommitted edits that the pull merged around survive the question.
func TestAuditConfirm_PullInPlaceKeepsUncommittedEdits(t *testing.T) {
	for _, yes := range []bool{true, false} {
		t.Run(fmt.Sprintf("yes=%v", yes), func(t *testing.T) { pullWithLocalEdit(t, yes) })
	}
}

func pullWithLocalEdit(t *testing.T, yes bool) {
	t.Helper()
	repo := initTestRepo(t)
	writeDemoSkill(t, repo, cleanSkill)
	if err := os.WriteFile(filepath.Join(repo, "notes.md"), []byte("upstream notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v1")
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "demo")
	if err := cloneRepo("file://"+repo, dest, "", true, nil); err != nil {
		t.Fatal(err)
	}
	if err := WriteMetaToStore(sourceDir, dest, &SkillMeta{Source: "file://" + repo, Type: SourceTypeGitHTTPS.String(), InstalledAt: time.Now(), RepoURL: "file://" + repo}); err != nil {
		t.Fatal(err)
	}
	source, err := ParseSource("file://" + repo)
	if err != nil {
		t.Fatal(err)
	}
	writeDemoSkill(t, repo, flaggedSkill)
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v2")
	if err := os.WriteFile(filepath.Join(dest, "notes.md"), []byte("my notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var asked []AuditGateResult
	opts := InstallOptions{SourceDir: sourceDir, Update: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: answer(yes, nil, &asked)}

	_, err = Install(source, dest, opts)
	if yes != (err == nil) {
		t.Fatalf("yes=%v: err = %v", yes, err)
	}
	want := cleanSkill
	if yes {
		want = flaggedSkill
	}
	if got := readDemoSkill(t, dest); got != want {
		t.Fatalf("SKILL.md = %q, want %q", got, want)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "notes.md")); string(got) != "my notes\n" {
		t.Fatalf("notes.md = %q, want the uncommitted edit kept", got)
	}
}

// A yes while following a lock pin is remembered like any other yes.
func TestAuditConfirm_RelockRecordsAcceptedFindings(t *testing.T) {
	_, sourceDir, dest, repo := gitSkillClone(t)
	pinned, err := getGitFullHash(repo)
	if err != nil {
		t.Fatal(err)
	}
	var asked []AuditGateResult
	opts := InstallOptions{SourceDir: sourceDir, AuditThreshold: audit.SeverityHigh, AuditConfirm: answer(true, nil, &asked)}

	if err := relockGitRepo(dest, pinned, "", opts); err != nil {
		t.Fatal(err)
	}
	if len(asked) != 1 {
		t.Fatalf("asked %d times, want 1", len(asked))
	}
	if len(LoadMetadataOrNew(sourceDir).AuditAccepted["demo"]) == 0 {
		t.Fatal("accepted findings were not recorded")
	}
}

// The pull is audited apart from the checkout, so a rejected update leaves
// every local edit in place, including a file only marked with git add -N.
func TestAuditConfirm_RejectedPullKeepsIntentToAddDraft(t *testing.T) {
	source, sourceDir, dest, _ := gitSkillClone(t)
	draft := filepath.Join(dest, "new.md")
	if err := os.WriteFile(draft, []byte("draft\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", dest, "add", "-N", "new.md").CombinedOutput(); err != nil {
		t.Fatalf("git add -N: %v\n%s", err, out)
	}
	var asked []AuditGateResult
	opts := InstallOptions{SourceDir: sourceDir, Update: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: answer(false, nil, &asked)}

	_, err := Install(source, dest, opts)

	if !errors.Is(err, audit.ErrBlocked) || len(asked) != 1 {
		t.Fatalf("err = %v, asked %d times; want one question and audit.ErrBlocked", err, len(asked))
	}
	if got, err := os.ReadFile(draft); err != nil || string(got) != "draft\n" {
		t.Fatalf("draft = %q, %v; want it kept", got, err)
	}
}
