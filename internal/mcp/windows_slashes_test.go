package mcp

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

const backslashProjects = `mcp:
  projects:
    # work app
    ~\projA:
      servers:
        docs: &docs
          command: docs-server
          targets: [cursor]
    ~\projB:
      servers:
        docs: *docs
`

func backslashService(t *testing.T, config string) *Service {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("\\ is a path separator only on Windows")
	}
	s, tmp := projectsService(t, config)
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	return s
}

// The mcp commands on Linux and macOS refuse a ~\ root, and every server with it.
func TestMutateProjectRespellsBackslashRoots(t *testing.T) {
	for name, tc := range map[string]struct {
		mutation Mutation
		want     []string
		gone     string
	}{
		"edit": {
			Mutation{Project: `~\projA`, Replace: true, Settings: &Settings{Targets: []string{"opencode"}}},
			[]string{"# work app\n    ~/projA:", "~/projB:"}, "",
		},
		"remove": {
			Mutation{Project: "~/projA", Remove: true},
			[]string{"~/projB:"}, "projA",
		},
		"add": {
			Mutation{Project: `~\projC`, Settings: &Settings{Targets: []string{"cursor"}}},
			[]string{"# work app\n    ~/projA:", "~/projB:", "docs: *docs", "~/projC:"}, "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := backslashService(t, backslashProjects)
			mutateSaved(t, s, tc.mutation)
			data, err := os.ReadFile(s.ConfigPath)
			if err != nil {
				t.Fatal(err)
			}
			saved := string(data)
			for _, want := range tc.want {
				if strings.Count(saved, want) != 1 {
					t.Errorf("want %q once", want)
				}
			}
			if strings.Contains(saved, `\`) || tc.gone != "" && strings.Contains(saved, tc.gone) {
				t.Error("an old root is left")
			}
			if t.Failed() {
				t.Logf("saved:\n%s", saved)
			}
		})
	}
}

func TestLoadSourceReportsProjectListedWithBothSeparators(t *testing.T) {
	s := backslashService(t, "mcp:\n  projects:\n    ~\\projA:\n      targets: [cursor]\n    ~/projA:\n      targets: [opencode]\n")
	if _, err := LoadSource(s.ConfigPath); err == nil || !strings.Contains(err.Error(), "listed twice") {
		t.Fatalf("err = %v, want a root listed twice", err)
	}
}
