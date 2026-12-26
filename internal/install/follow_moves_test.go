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
		"below a skill not installed yet":    {declared: "web=U web/one=S", installed: "one=S"},
		"a folder is at the new path":        {declared: "web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) { writeSkillAt(t, dir, "web/one", "mine") }},
		"a file is where the folder must be": {declared: "web/one=S", installed: "one=S", setup: func(t *testing.T, dir string) { writeFileAt(t, filepath.Join(dir, "web"), "x") }},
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
				moved, err := FollowTeamMoves(ctx, dryRun)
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
