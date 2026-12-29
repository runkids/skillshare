//go:build !online

package integration

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// writeLocalPack writes a folder with two skills and two agents.
func writeLocalPack(t *testing.T, sb *testutil.Sandbox) string {
	t.Helper()
	pack := filepath.Join(t.TempDir(), "pack")
	for _, name := range []string{"notes", "tasks"} {
		sb.WriteFile(filepath.Join(pack, "skills", name, "SKILL.md"), "---\nname: "+name+"\n---\nv1\n")
	}
	for _, name := range []string{"tutor", "coach"} {
		sb.WriteFile(filepath.Join(pack, "agents", name+".md"), "---\nname: "+name+"\n---\nv1\n")
	}
	return pack
}

// installedMarkdown lists the .md files below root's skills and agents folders.
func installedMarkdown(t *testing.T, root string) []string {
	t.Helper()
	files := []string{}
	for _, kind := range []string{"skills", "agents"} {
		err := filepath.WalkDir(filepath.Join(root, kind), func(p string, d os.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return nil
			}
			if err == nil && strings.HasSuffix(p, ".md") {
				rel, _ := filepath.Rel(root, p)
				files = append(files, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(files)
	return files
}

func jsonStrings(t *testing.T, value any) []string {
	t.Helper()
	list, ok := value.([]any)
	if !ok {
		t.Fatalf("not a list: %v", value)
	}
	out := []string{}
	for _, item := range list {
		out = append(out, item.(string))
	}
	sort.Strings(out)
	return out
}

// A local folder is searched as a repository is when the flags name something
// inside it (#1813); without them it is still copied as one skill.
func TestInstall_LocalFolder_InstallsOnlyWhatIsPicked(t *testing.T) {
	for _, tc := range []struct {
		name  string
		flags []string
		files []string
		json  []string
	}{
		{"skill", []string{"-s", "notes"}, []string{"skills/notes/SKILL.md"}, []string{"notes"}},
		{"agent", []string{"-a", "tutor"}, []string{"agents/tutor.md"}, []string{"tutor"}},
		{"all agents", []string{"--kind", "agent", "--all"}, []string{"agents/coach.md", "agents/tutor.md"}, []string{"coach", "tutor"}},
		{"skill and agent", []string{"-s", "notes", "-a", "tutor"}, []string{"agents/tutor.md", "skills/notes/SKILL.md"}, []string{"notes", "tutor"}},
		{"nothing picked", nil, []string{
			"skills/pack/agents/coach.md", "skills/pack/agents/tutor.md",
			"skills/pack/skills/notes/SKILL.md", "skills/pack/skills/tasks/SKILL.md",
		}, []string{"pack"}},
	} {
		for _, mode := range []string{"-p", "-g"} {
			t.Run(tc.name+mode, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				pack := writeLocalPack(t, sb)
				cwd, root := t.TempDir(), filepath.Dir(sb.SourcePath)
				if mode == "-p" {
					sb.RunCLIInDir(cwd, "init", "-p", "--targets", "claude").AssertSuccess(t)
					root = filepath.Join(cwd, ".skillshare")
				} else {
					sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
				}

				res := sb.RunCLIInDir(cwd, append([]string{"install", pack, mode, "--json"}, tc.flags...)...)
				res.AssertSuccess(t)

				if got := installedMarkdown(t, root); !slices.Equal(got, tc.files) {
					t.Errorf("installed %v, want %v", got, tc.files)
				}
				if got := jsonStrings(t, parseJSON(t, res.Stdout)["skills"]); !slices.Equal(got, tc.json) {
					t.Errorf("JSON lists %v, want %v", got, tc.json)
				}
			})
		}
	}
}

// A name the folder does not hold fails, keeps the JSON fields and writes nothing.
func TestInstall_LocalFolder_MissingPickFails(t *testing.T) {
	for _, flags := range [][]string{{"-s", "nope"}, {"-a", "nope"}, {"--kind", "agent"}} {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			app, empty := t.TempDir(), t.TempDir()
			sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)

			res := sb.RunCLIInDir(app, append([]string{"install", empty, "-p", "--into", "team", "--json"}, flags...)...)
			res.AssertFailure(t)

			out := parseJSON(t, res.Stdout)
			if out["source"] != empty || out["into"] != "team" || out["error"] == nil {
				t.Errorf("the failure lost the request: %v", out)
			}
			for _, kind := range []string{"skills", "agents"} {
				if _, err := os.Stat(filepath.Join(app, ".skillshare", kind, "team")); !os.IsNotExist(err) {
					t.Errorf("a failed install created %s/team, stat err=%v", kind, err)
				}
			}
		})
	}
}

func TestInstall_LocalFolder_MissingFolderIsNamed(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := t.TempDir()
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)

	res := sb.RunCLIInDir(app, "install", "./nope", "-p", "-s", "notes")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "source path does not exist")
}

func TestInstall_LocalFolder_DryRunPreviewsPickedAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := t.TempDir()
	pack := writeLocalPack(t, sb)
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)

	res := sb.RunCLIInDir(app, "install", pack, "-p", "-s", "notes", "-a", "tutor", "--dry-run")
	res.AssertSuccess(t)

	res.AssertAnyOutputContains(t, "tutor")
	for want, args := range map[string][]string{
		`[{"name":"notes","path":"skills/notes"},{"name":"tutor","path":"agents/tutor.md","kind":"agent"}]`: {"-s", "notes", "-a", "tutor"},
		`[{"name":"tutor","path":"agents/tutor.md","kind":"agent"}]`:                                        {"-a", "tutor"},
	} {
		res := sb.RunCLIInDir(app, append([]string{"install", pack, "-p", "--dry-run", "--json"}, args...)...)
		res.AssertSuccess(t)
		var out struct {
			Planned json.RawMessage `json:"planned"`
		}
		if err := json.Unmarshal([]byte(res.Stdout), &out); err != nil {
			t.Fatalf("%v: %s", err, res.Stdout)
		}
		var planned bytes.Buffer
		if err := json.Compact(&planned, out.Planned); err != nil || planned.String() != want {
			t.Errorf("%v: planned = %s, want %s", args, planned.String(), want)
		}
	}
	if got := installedMarkdown(t, filepath.Join(app, ".skillshare")); len(got) != 0 {
		t.Errorf("a dry run installed %v", got)
	}
}

// What was picked from a folder follows its own file there, from any mode.
func TestInstall_LocalFolder_PicksFollowTheirSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	work := t.TempDir()
	app := filepath.Join(work, "app")
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(writeLocalPack(t, sb), filepath.Join(work, "pack")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)
	sb.RunCLIInDir(app, "install", "../pack", "-p", "-s", "notes", "-a", "tutor,coach").AssertSuccess(t)
	skill := filepath.Join(app, ".skillshare", "skills", "notes", "SKILL.md")
	tutor := filepath.Join(app, ".skillshare", "agents", "tutor.md")
	coach := filepath.Join(app, ".skillshare", "agents", "coach.md")
	sb.WriteFile(filepath.Join(work, "pack", "skills", "notes", "SKILL.md"), "v2 skill\n")
	sb.WriteFile(filepath.Join(work, "pack", "agents", "tutor.md"), "v2 tutor\n")
	sb.WriteFile(filepath.Join(work, "pack", "agents", "coach.md"), "v2 coach\n")
	sb.WriteFile(coach, "my edits\n")

	check := sb.RunCLIInDir(app, "check", "-p", "--all")
	check.AssertSuccess(t)
	if got := strings.Count(check.Output(), "update available ·"); got != 2 {
		t.Errorf("check reported %d updates, want the skill and tutor:\n%s", got, check.Output())
	}
	sb.RunCLIInDir(app, "update", "notes", "-p").AssertSuccess(t)
	update := sb.RunCLIInDir(app, "update", "agents", "--all", "-p")
	update.AssertSuccess(t)
	update.AssertAnyOutputContains(t, "its source changed too")
	update.AssertOutputNotContains(t, "--merge") // there is no version to merge from

	for path, want := range map[string]string{skill: "v2 skill\n", tutor: "v2 tutor\n", coach: "my edits\n"} {
		if got := sb.ReadFile(path); got != want {
			t.Errorf("%s = %q, want %q", filepath.Base(path), got, want)
		}
	}

	sb.RunCLIInDir(app, "update", "agents", "coach", "-p", "--force").AssertSuccess(t)
	if got := sb.ReadFile(coach); got != "v2 coach\n" {
		t.Errorf("after --force: %q, want the source's version", got)
	}
}

// Replacing a skill folder with a skill picked from inside it would delete the
// rest of the folder.
func TestInstall_LocalFolder_SourceInsideDestinationIsKept(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	pack := filepath.Join(sb.SourcePath, "pack")
	sb.WriteFile(filepath.Join(pack, "pack", "SKILL.md"), "inner\n")
	sb.WriteFile(filepath.Join(pack, "notes.md"), "mine\n")

	res := sb.RunCLI("install", pack, "-g", "-s", "pack", "--force")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "is inside the install destination")

	if !sb.FileExists(filepath.Join(pack, "notes.md")) {
		t.Error("the install removed the folder its source is in")
	}

	// A skill picked from the source folder itself is replaced by its own copy.
	sb.CreateSkill("own", map[string]string{"SKILL.md": "own\n", "notes.md": "mine\n"})
	sb.RunCLI("install", sb.SourcePath, "-g", "-s", "own", "--force").AssertSuccess(t)
	if !sb.FileExists(filepath.Join(sb.SourcePath, "own", "notes.md")) {
		t.Error("the reinstall lost a file")
	}
}

// Options that apply to skills are not dropped in silence.
func TestInstall_LocalFolder_SkillOptionsWithAgentsOnly(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := t.TempDir()
	pack := writeLocalPack(t, sb)
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)

	named := sb.RunCLIInDir(app, "install", pack, "-p", "-a", "tutor", "--name", "mentor")
	named.AssertFailure(t)
	named.AssertAnyOutputContains(t, "--name renames a skill")
	sb.RunCLIInDir(app, "install", pack, "-p", "-a", "tutor", "--exclude", "coach").
		AssertAnyOutputContains(t, "--exclude applies to skills only")
}

// An installed skill's name resolves to its recorded source, which skips the
// dispatch a path goes through.
func TestInstall_InstalledSkillName_RejectsAgentOnlyRequest(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := t.TempDir()
	src := filepath.Join(t.TempDir(), "notes")
	skillFile := filepath.Join(src, "SKILL.md")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(skillFile, []byte("---\nname: notes\n---\nOld.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)
	sb.RunCLIInDir(app, "install", src, "-p").AssertSuccess(t)
	if err := os.WriteFile(skillFile, []byte("---\nname: notes\n---\nNew.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(app, "install", "notes", "-p", "--update", "--kind", "agent").AssertFailure(t)

	if got := sb.ReadFile(filepath.Join(app, ".skillshare", "skills", "notes", "SKILL.md")); got != "---\nname: notes\n---\nOld.\n" {
		t.Errorf("a refused update changed the skill: %q", got)
	}
}

// A folder of the user's own with the source's name is not in the way of agents.
func TestInstall_LocalFolder_AgentsLeaveSkillOfSameName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := t.TempDir()
	pack := writeLocalPack(t, sb)
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)
	own := filepath.Join(app, ".skillshare", "skills", "pack", "SKILL.md")
	sb.WriteFile(own, "mine\n")

	sb.RunCLIInDir(app, "install", pack, "-p", "--update", "-a", "tutor").AssertSuccess(t)

	if got := installedMarkdown(t, filepath.Join(app, ".skillshare")); !slices.Equal(got, []string{"agents/tutor.md", "skills/pack/SKILL.md"}) || sb.ReadFile(own) != "mine\n" {
		t.Errorf("after the install: %v, own skill %q", got, sb.ReadFile(own))
	}
}
