//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestInstall_ContainerDirectoryName_SourceUpdateCollision(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(map[bool]string{false: "global", true: "project"}[project], func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			cwd, destRoot := sb.Root, sb.SourcePath
			args := []string{"install", "--all"}
			if project {
				cwd = sb.SetupProjectDir("claude")
				destRoot = filepath.Join(cwd, ".skillshare", "skills")
				args = append(args, "-p")
			}
			repo := filepath.Join(sb.Root, "collection")
			original := "---\nname: pdf\n---\n# Original"
			sb.WriteFile(filepath.Join(repo, "skills", "SKILL.md"), original)
			sb.WriteFile(filepath.Join(repo, "other", "SKILL.md"), "# Other")
			initGitRepo(t, repo)
			args = append(args, "file://"+repo)
			sb.RunCLIInDir(cwd, args...).AssertSuccess(t)
			sb.WriteFile(filepath.Join(repo, "pdf", "SKILL.md"), "# Unrelated skill")
			sb.WriteFile(filepath.Join(repo, "other", "SKILL.md"), "# Updated other")
			initGitRepo(t, repo)
			selected := []string{"install", "file://" + repo, "--update", "--skill", "other"}
			if project {
				selected = append(selected, "-p")
			}
			sb.RunCLIInDir(cwd, selected...).AssertSuccess(t)
			if got := sb.ReadFile(filepath.Join(destRoot, "other", "SKILL.md")); got != "# Updated other" {
				t.Fatalf("selected skill was not updated: %q", got)
			}
			sb.RunCLIInDir(cwd, append(args, "--update", "--exclude", "pdf")...).AssertSuccess(t)
			result := sb.RunCLIInDir(cwd, append(args, "--update")...)
			if result.ExitCode == 0 || !strings.Contains(result.Stdout+result.Stderr, "already exists") {
				t.Fatalf("expected an already exists error, got %d: %s%s", result.ExitCode, result.Stdout, result.Stderr)
			}
			sb.RunCLIInDir(cwd, append(args, "--update", "--force")...).AssertAnyOutputContains(t, "collision")
			if got := sb.ReadFile(filepath.Join(destRoot, "pdf", "SKILL.md")); got != original {
				t.Fatalf("collision overwrote the installed skill: %q", got)
			}
		})
	}
}

func TestInstall_ContainerDirectoryName_UpdateConflict(t *testing.T) {
	for _, project := range []bool{false, true} {
		for _, unmanaged := range []bool{false, true} {
			name := map[bool]string{false: "global", true: "project"}[project] + "/" + map[bool]string{false: "different-repo", true: "unmanaged"}[unmanaged]
			for _, prefix := range []string{"", "file://"} {
				t.Run(name+"/"+map[string]string{"": "local", "file://": "git"}[prefix], func(t *testing.T) {
					sb := testutil.NewSandbox(t)
					defer sb.Cleanup()
					sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
					cwd, destRoot := sb.Root, sb.SourcePath
					args := []string{"install"}
					if project {
						cwd = sb.SetupProjectDir("claude")
						destRoot = filepath.Join(cwd, ".skillshare", "skills")
						args = append(args, "-p")
					}
					original := "# Original skill"
					dest := filepath.Join(destRoot, "pdf", "SKILL.md")
					if unmanaged {
						sb.WriteFile(dest, original)
					} else {
						first := filepath.Join(sb.Root, "first", "pdf")
						sb.WriteFile(filepath.Join(first, "SKILL.md"), original)
						initGitRepo(t, first)
						sb.RunCLIInDir(cwd, append(args, prefix+first)...).AssertSuccess(t)
					}
					incoming := filepath.Join(sb.Root, "second", "skills")
					sb.WriteFile(filepath.Join(incoming, "SKILL.md"), "---\nname: pdf\n---\n# Unrelated skill")
					initGitRepo(t, incoming)
					result := sb.RunCLIInDir(cwd, append(args, prefix+incoming, "--update")...)
					if result.ExitCode == 0 {
						t.Fatalf("update accepted an unrelated destination: %s%s", result.Stdout, result.Stderr)
					}
					if got := sb.ReadFile(dest); got != original {
						t.Fatalf("update overwrote an unrelated destination: %q", got)
					}
				})
			}
		}
	}
}

func TestInstall_ContainerDirectoryName_SourceUpdate(t *testing.T) {
	for _, project := range []bool{false, true} {
		for _, sourceKind := range []string{"local", "git-root", "git-subdir", "git-collection"} {
			for _, installedName := range []string{"skills", "original-extractor"} {
				mode := "global"
				if project {
					mode = "project"
				}
				t.Run(mode+"/"+sourceKind+"/"+installedName, func(t *testing.T) {
					sb := testutil.NewSandbox(t)
					defer sb.Cleanup()
					sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
					cwd, destRoot := sb.Root, sb.SourcePath
					args := []string{"install", "--into", "extractors"}
					if project {
						cwd = sb.SetupProjectDir("claude")
						destRoot = filepath.Join(cwd, ".skillshare", "skills")
						args = append(args, "-p")
					}
					repo := filepath.Join(sb.Root, "collection")
					skillDir := filepath.Join(repo, "skills")
					source := skillDir
					skillFile := filepath.Join(skillDir, "SKILL.md")
					sb.WriteFile(skillFile, "---\nname: Original Extractor\n---\n# First")
					if sourceKind != "local" {
						if sourceKind == "git-root" {
							repo = skillDir
						}
						if sourceKind == "git-collection" {
							sb.WriteFile(filepath.Join(repo, "other", "SKILL.md"), "---\nname: other\n---\n# Other")
							args = append(args, "--all")
						}
						initGitRepo(t, repo)
						source = "file://" + repo
						if sourceKind == "git-subdir" {
							source += "//skills"
						}
					}
					first := append(append([]string{}, args...), source)
					if installedName == "skills" {
						// Installing without frontmatter reproduces the legacy default.
						sb.WriteFile(skillFile, "# First")
						if sourceKind != "local" {
							initGitRepo(t, repo)
						}
					}
					sb.RunCLIInDir(cwd, first...).AssertSuccess(t)
					updated := "---\nname: New Extractor\n---\n# Second"
					sb.WriteFile(skillFile, updated)
					if sourceKind != "local" {
						initGitRepo(t, repo)
					}
					sb.RunCLIInDir(cwd, append(first, "--update")...).AssertSuccess(t)
					if got := sb.ReadFile(filepath.Join(destRoot, "extractors", installedName, "SKILL.md")); got != updated {
						t.Fatalf("source-based update did not preserve %s: %q", installedName, got)
					}
					if sb.FileExists(filepath.Join(destRoot, "extractors", "new-extractor")) {
						t.Fatal("source-based update created a duplicate installation")
					}
				})
			}
		}
	}
}

// --name and --into can point an update at a skill that did not come from its source.
func TestInstall_UpdateRefusesAnotherSkillsFolder(t *testing.T) {
	const mine = "---\nname: mine\n---\n# Mine"
	for _, tt := range []struct {
		name string
		file string // what is in the way, below the skills source
		args []string
		want string
	}{
		{"hand-made skill", "docx/SKILL.md", []string{"SOURCE", "--name", "docx"}, "already exists"},
		{"folder of skills", "docx/notes/SKILL.md", []string{"SOURCE", "--name", "docx"}, "holds other skills"},
		{"with --into", "office/docx/SKILL.md", []string{"SOURCE", "--name", "docx", "--into", "office"}, "already exists"},
		{"dry run", "docx/SKILL.md", []string{"SOURCE", "--name", "docx", "--dry-run"}, "already exists"},
		{"installed name with --name", "docx/SKILL.md", []string{"installed", "--name", "docx"}, "already exists"},
		{"installed name with --into", "office/installed/SKILL.md", []string{"installed", "--into", "office"}, "already exists"},
	} {
		for _, mode := range []string{"-g", "-p"} {
			t.Run(tt.name+" "+mode, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
				cwd, skills := sb.Root, sb.SourcePath
				if mode == "-p" {
					cwd = sb.SetupProjectDir("claude")
					skills = filepath.Join(cwd, ".skillshare", "skills")
				}
				source := filepath.Join(sb.Root, "tools")
				sb.WriteFile(filepath.Join(source, "SKILL.md"), "---\nname: tools\n---\n# Upstream")
				sb.RunCLIInDir(cwd, "install", source, "--name", "installed", mode).AssertSuccess(t)
				kept := filepath.Join(skills, tt.file)
				sb.WriteFile(kept, mine)

				args := []string{"install", "--update", mode}
				for _, arg := range tt.args {
					args = append(args, strings.ReplaceAll(arg, "SOURCE", source))
				}
				result := sb.RunCLIInDir(cwd, args...)
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, tt.want)
				if got := sb.ReadFile(kept); got != mine {
					t.Errorf("%s was replaced: %q", tt.file, got)
				}
			})
		}
	}
}

func TestInstall_UpdateWithNameFindsTheSameLocalSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	source := filepath.Join(sb.Root, "tools", "SKILL.md")
	if err := os.Symlink(sb.Root, filepath.Join(sb.Root, "link")); err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(source, "# First")
	sb.RunCLIInDir(sb.Root, "install", "./link/tools", "--name", "docx", "-g").AssertSuccess(t)
	sb.WriteFile(source, "# Second")
	sb.RunCLIInDir(sb.Root, "install", "./tools", "--name", "docx", "--update", "-g").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(sb.SourcePath, "docx", "SKILL.md")); got != "# Second" {
		t.Errorf("skill was not updated: %q", got)
	}
}

func TestInstall_UpdateWithNameReplacesWhatItMay(t *testing.T) {
	for _, tt := range []struct {
		name  string
		file  string
		flags []string
	}{
		{"empty folder", ".DS_Store", nil},
		{"hand-made skill with --force", "SKILL.md", []string{"--force"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			source := filepath.Join(sb.Root, "tools")
			sb.WriteFile(filepath.Join(source, "SKILL.md"), "# Upstream")
			sb.WriteFile(filepath.Join(sb.SourcePath, "docx", tt.file), "# Mine")
			args := append([]string{"install", source, "--name", "docx", "--update", "-g"}, tt.flags...)
			sb.RunCLI(args...).AssertSuccess(t)
			if got := sb.ReadFile(filepath.Join(sb.SourcePath, "docx", "SKILL.md")); got != "# Upstream" {
				t.Errorf("skill was not installed: %q", got)
			}
		})
	}
}

// --force does not replace a link, so the refusal must not suggest it.
func TestInstall_UpdateWithNameRefusesALink(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	source := filepath.Join(sb.Root, "tools")
	sb.WriteFile(filepath.Join(source, "SKILL.md"), "# Upstream")
	own := filepath.Join(sb.Root, "own", "SKILL.md")
	sb.WriteFile(own, "# Mine")
	if err := os.Symlink(filepath.Dir(own), filepath.Join(sb.SourcePath, "docx")); err != nil {
		t.Fatal(err)
	}

	result := sb.RunCLI("install", source, "--name", "docx", "--update", "-g")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "is a link; edit its target directly")
	if got := sb.ReadFile(own); got != "# Mine" {
		t.Errorf("linked skill changed: %q", got)
	}
}
