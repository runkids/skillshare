package install

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Each case declares path=source, and has path=source installed. SKILL.md of an
// installed skill holds its old path.
func TestFollowTeamMoves(t *testing.T) {
	for name, tt := range map[string]struct {
		declared, installed string
		setup               func(t *testing.T, dir string)
		want                string // new<-old
	}{
		"moved to a folder":                  {declared: "web/one=S", installed: "one=S", want: "web/one<-one"},
		"moved to the root":                  {declared: "one=S", installed: "web/one=S", want: "one<-web/one"},
		"renamed":                            {declared: "uno=S", installed: "one=S", want: "uno<-one"},
		"removed":                            {declared: "two=T", installed: "one=S two=T"},
		"another source":                     {declared: "web/one=T", installed: "one=S"},
		"another source at its path":         {declared: "one=T", installed: "one=S"},
		"still declared":                     {declared: "one=S web/one=S", installed: "one=S"},
		"already there":                      {declared: "web/one=S", installed: "one=S web/one=S"},
		"one copy, two new paths":            {declared: "a/one=S b/one=S", installed: "one=S"},
		"two copies, one new path":           {declared: "web/one=S", installed: "a/one=S b/one=S"},
		"names tell copies apart":            {declared: "web/one=S web/uno=S", installed: "one=S uno=S", want: "web/one<-one web/uno<-uno"},
		"into its own folder":                {declared: "one/one=S", installed: "one=S"},
		"takes the path another one left":    {declared: "b/one=S c/one=T", installed: "a/one=S b/one=T", want: "b/one<-a/one c/one<-b/one"},
		"with the skill below it":            {declared: "web/one=S web/one/in=T", installed: "one=S one/in=T", want: "web/one/in<-one/in web/one<-one"},
		"the skill below goes elsewhere":     {declared: "web/one=S in=T", installed: "one=S one/in=T", want: "in<-one/in web/one<-one"},
		"the skill below stays":              {declared: "web/one=S one/in=T", installed: "one=S one/in=T"},
		"carried by its parent first":        {declared: "web/one=S z/in=T", installed: "one=S one/in=T", want: "web/one<-one z/in<-one/in"},
		"a name that cannot be installed":    {declared: "web/a.b=S", installed: "one=S"},
		"below a skill not installed yet":    {declared: "web=U web/one=S", installed: "one=S"},
		"a folder is at the new path":        {declared: "web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) { writeSkillAt(t, dir, "web/one", "mine") }},
		"a file is where the folder must be": {declared: "web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) { writeFileAt(t, filepath.Join(dir, "web"), "x") }},
		"the new folder is inside a skill": {declared: "web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) {
			writeFileAt(t, filepath.Join(dir, "web", "SKILL.md"), "web")
		}},
		"the old folder is gone": {declared: "web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) {
			if err := os.RemoveAll(filepath.Join(dir, "one")); err != nil {
				t.Fatal(err)
			}
		}},
		"the old folder is a link": {declared: "web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) {
			outside := filepath.Join(t.TempDir(), "one")
			if err := os.Rename(filepath.Join(dir, "one"), outside); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(dir, "one")); err != nil {
				t.Skip(err)
			}
		}},
		"the new folder is below a link": {declared: "web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) {
			if err := os.Symlink(t.TempDir(), filepath.Join(dir, "web")); err != nil {
				t.Skip(err)
			}
		}},
		"the new folder is below a link to another folder": {declared: "web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) {
			writeFileAt(t, filepath.Join(dir, "other", "x"), "x")
			if err := os.Symlink("other", filepath.Join(dir, "web")); err != nil {
				t.Skip(err)
			}
		}},
		"into a tracked checkout": {declared: "_web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) {
			writeFileAt(t, filepath.Join(dir, "_web", "x"), "x")
			testutil.RunGit(t, filepath.Join(dir, "_web"), "init", "-q")
		}},
		"the new path has a record": {declared: "web/one=S", installed: "one=S web/one=T", setup: func(t *testing.T, dir string) {
			if err := os.RemoveAll(filepath.Join(dir, "web")); err != nil {
				t.Fatal(err)
			}
		}},
		"the team committed a file there": {declared: "web/one=S web/two=T", installed: "one=S two=T", want: "web/two<-two", setup: func(t *testing.T, dir string) {
			testutil.RunGit(t, dir, "init", "-q")
			testutil.RunGit(t, dir, "add", "one/SKILL.md")
		}},
		"a tracked repo":   {declared: "web/_one=S:tracked", installed: "_one=S:tracked"},
		"a plugin's skill": {declared: "web/one=S", installed: "one=S:bundle"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			store := NewMetadataStore()
			store.AuditAccepted = map[string][]string{}
			for _, item := range strings.Fields(tt.installed) {
				path, source, _ := strings.Cut(item, "=")
				source, kind, _ := strings.Cut(source, ":")
				writeSkillAt(t, dir, path, path)
				entry := &MetadataEntry{Source: source, Tracked: kind == "tracked"}
				if kind == "bundle" {
					entry.Bundle = "plugin"
				}
				store.Set(path, entry)
				store.AuditAccepted[path] = []string{"accepted at " + path}
			}
			if err := store.Save(dir); err != nil {
				t.Fatal(err)
			}
			var skills []SkillEntryDTO
			for _, item := range strings.Fields(tt.declared) {
				path, source, _ := strings.Cut(item, "=")
				source, kind, _ := strings.Cut(source, ":")
				skills = append(skills, SkillEntryDTO{Name: path, Source: source, Tracked: kind == "tracked"})
			}
			if tt.setup != nil {
				tt.setup(t, dir)
			}
			ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir}, skills: skills}
			before := treeOf(t, dir)

			for _, dryRun := range []bool{true, false} {
				moved, _, err := FollowTeamMoves(ctx, dryRun)
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				for to, from := range moved {
					got = append(got, to+"<-"+from)
				}
				slices.Sort(got)
				if strings.Join(got, " ") != tt.want {
					t.Errorf("dry run %v: moved %q, want %q", dryRun, got, tt.want)
				}
				if dryRun || tt.want == "" {
					if after := treeOf(t, dir); !maps.Equal(after, before) {
						t.Errorf("dry run %v changed the source:\n%v\n%v", dryRun, before, after)
					}
				}
			}
			after, err := LoadMetadata(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, move := range strings.Fields(tt.want) {
				to, from, _ := strings.Cut(move, "<-")
				if body, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(to), "SKILL.md")); err != nil || string(body) != from {
					t.Errorf("%s holds %q, %v", to, body, err)
				}
				if after.GetExact(to) == nil || !slices.Equal(after.AuditAccepted[to], []string{"accepted at " + from}) {
					t.Errorf("%s: record %+v, accepted %v", to, after.GetExact(to), after.AuditAccepted[to])
				}
			}
			if len(after.Entries) != len(store.Entries) {
				t.Errorf("records = %v, had %v", after.List(), store.List())
			}
		})
	}
}

// The team's .skillignore says what the team wants at the new path.
func TestFollowTeamMoves_IgnoreWarnings(t *testing.T) {
	for name, tt := range map[string]struct{ team, local, want string }{
		"a skill below, by local":      {local: "/one/sub", want: "web/one/sub becomes enabled by the .skillignore rules"},
		"the team moved its rule":      {team: "/web/one"},
		"only the old path, by local":  {local: "/one\n!/one/sub", want: "web/one becomes enabled by the .skillignore rules"},
		"only the new path, by local":  {local: "/web/one\n!/web/one/sub", want: "web/one becomes disabled by the .skillignore rules"},
		"both paths, by local":         {local: "one"},
		"the new path, by both files":  {team: "/web/one", local: "/web/one"},
		"local enables what team does": {team: "/web/one", local: "!/web/one"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			store := NewMetadataStore()
			writeSkillAt(t, dir, "one", "one")
			writeSkillAt(t, dir, "one/sub", "mine") // without a record
			store.Set("one", &MetadataEntry{Source: "S"})
			if err := store.Save(dir); err != nil {
				t.Fatal(err)
			}
			writeFileAt(t, filepath.Join(dir, ".skillignore"), tt.team)
			writeFileAt(t, filepath.Join(dir, ".skillignore.local"), tt.local)
			ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir}, skills: []SkillEntryDTO{{Name: "web/one", Source: "S"}}}
			for _, dryRun := range []bool{true, false} {
				_, warnings, err := FollowTeamMoves(ctx, dryRun)
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.Join(warnings, "; "); got != tt.want {
					t.Errorf("dry run %v: warnings %q, want %q", dryRun, got, tt.want)
				}
			}
		})
	}
}

// A skill that its parent carries first is named at its last path.
func TestFollowTeamMoves_IgnoreWarningAfterTwoMoves(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "skills") // a linked source
	if err := os.Symlink(t.TempDir(), dir); err != nil {
		t.Skip(err)
	}
	store := NewMetadataStore()
	for path, source := range map[string]string{"one": "S", "one/in": "T"} {
		writeSkillAt(t, dir, path, path)
		store.Set(path, &MetadataEntry{Source: source})
	}
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	writeFileAt(t, filepath.Join(dir, ".skillignore.local"), "/one/in")
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir}, skills: []SkillEntryDTO{
		{Name: "web/one", Source: "S"}, {Name: "z/in", Source: "T"},
	}}
	for _, dryRun := range []bool{true, false} {
		_, warnings, err := FollowTeamMoves(ctx, dryRun)
		if want := []string{"z/in becomes enabled by the .skillignore rules"}; err != nil || !slices.Equal(warnings, want) {
			t.Errorf("dry run %v: warnings %q, %v, want %q", dryRun, warnings, err, want)
		}
	}
}

// A folder that came along with an earlier move is not replaced.
func TestFollowTeamMoves_CarriedFolderAtTheNewPath(t *testing.T) {
	dir := t.TempDir()
	store := NewMetadataStore()
	for path, source := range map[string]string{"one": "S", "two": "T"} {
		writeSkillAt(t, dir, path, path)
		store.Set(path, &MetadataEntry{Source: source})
	}
	if err := os.Mkdir(filepath.Join(dir, "one", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir}, skills: []SkillEntryDTO{
		{Name: "web/one", Source: "S"}, {Name: "web/one/sub", Source: "T"},
	}}
	moved, _, err := FollowTeamMoves(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(moved) != 1 || moved["web/one"] != "one" {
		t.Errorf("moved = %v, want only one to web/one", moved)
	}
}

// The saved records name the old path, so the folder goes back there.
func TestFollowTeamMoves_RecordsCannotBeSaved(t *testing.T) {
	if os.Geteuid() <= 0 {
		t.Skip("needs a user that folder permissions apply to")
	}
	dir := t.TempDir()
	store := NewMetadataStore()
	writeSkillAt(t, dir, "a/one", "one")
	writeFileAt(t, filepath.Join(dir, "b", "x"), "x")
	store.Set("a/one", &MetadataEntry{Source: "S"})
	writeSkillAt(t, dir, "a/one/in", "in")
	store.Set("a/one/in", &MetadataEntry{Source: "T"})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir}, skills: []SkillEntryDTO{{Name: "b/one", Source: "S"}}}

	if moved, _, err := FollowTeamMoves(ctx, false); err == nil || len(moved) != 0 {
		t.Errorf("moved %v, error %v, want an error for records that were not saved", moved, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a", "one", "SKILL.md")); err != nil {
		t.Errorf("the skill is not back: %v", err)
	}
}

func writeSkillAt(t *testing.T, dir, rel, body string) {
	t.Helper()
	writeFileAt(t, filepath.Join(dir, filepath.FromSlash(rel), "SKILL.md"), body)
}

func writeFileAt(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// treeOf maps every file and folder below dir to its content.
func treeOf(t *testing.T, dir string) map[string]string {
	t.Helper()
	tree := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.Name() == ".git" {
			return err
		}
		body := ""
		if d.Type().IsRegular() {
			data, readErr := os.ReadFile(p)
			if readErr != nil {
				return readErr
			}
			body = string(data)
		}
		tree[p] = body
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}
