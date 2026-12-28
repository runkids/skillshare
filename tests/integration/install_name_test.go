//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestInstall_ContainerDirectoryName(t *testing.T) {
	for _, project := range []bool{false, true} {
		for _, sourceKind := range []string{"local-skill", "git-collection", "git-root"} {
			for _, customName := range []string{"", "custom-extractor"} {
				mode := "global"
				if project {
					mode = "project"
				}
				t.Run(mode+"/"+sourceKind+"/"+customName, func(t *testing.T) {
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

					repo := filepath.Join(sb.Root, "MinerU-Ecosystem")
					skillDir := filepath.Join(repo, "skills")
					if sourceKind == "git-root" {
						repo = skillDir
					}
					sb.WriteFile(filepath.Join(skillDir, "SKILL.md"), "---\nname: MinerU Document Extractor\n---\n# Extractor")
					source := repo
					switch sourceKind {
					case "local-skill":
						source = skillDir
					case "git-collection", "git-root":
						initGitRepo(t, repo)
						source = "file://" + repo
					}
					args = append(args, source, "-y")
					want := "mineru-document-extractor"
					if customName != "" {
						args = append(args, "--name", customName)
						want = customName
					}
					sb.RunCLIInDir(cwd, args...).AssertSuccess(t)
					dest := filepath.Join(destRoot, want)
					if !sb.FileExists(filepath.Join(dest, "SKILL.md")) {
						t.Fatalf("expected installed skill at %s", dest)
					}
					store, err := install.LoadMetadata(destRoot)
					if err != nil {
						t.Fatal(err)
					}
					meta := store.Get(want)
					if meta == nil {
						t.Fatal("missing metadata")
					}
					if sourceKind == "git-collection" && meta.Subdir != "skills" {
						t.Fatalf("metadata subdir = %q, want skills", meta.Subdir)
					}
					if customName == "" && sb.FileExists(filepath.Join(destRoot, "skills", "SKILL.md")) {
						t.Fatal("generic skill name should not be installed")
					}
				})
			}
		}
	}
}

func TestInstall_ContainerDirectoryNameCollision(t *testing.T) {
	for _, project := range []bool{false, true} {
		for _, rootSkill := range []bool{false, true} {
			mode := "global"
			if project {
				mode = "project"
			}
			layout := "nested"
			if rootSkill {
				layout = "root"
			}
			t.Run(mode+"/"+layout, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
				cwd, destRoot := sb.Root, sb.SourcePath
				args := []string{"install", "--all", "--force", "--into", "extractors"}
				if project {
					cwd = sb.SetupProjectDir("claude")
					destRoot = filepath.Join(cwd, ".skillshare", "skills")
					args = append(args, "-p")
				}
				repo := filepath.Join(sb.Root, "collection")
				skillDir := filepath.Join(repo, "skills")
				if rootSkill {
					repo = skillDir
				}
				genericContent := "---\nname: PDF\n---\n# Generic skill"
				pdfContent := "---\nname: PDF\n---\n# PDF skill"
				sb.WriteFile(filepath.Join(skillDir, "SKILL.md"), genericContent)
				sb.WriteFile(filepath.Join(repo, "pdf", "SKILL.md"), pdfContent)
				initGitRepo(t, repo)
				sb.RunCLIInDir(cwd, append(args, "file://"+repo)...).AssertSuccess(t)
				for name, want := range map[string]string{"skills": genericContent, "pdf": pdfContent} {
					if got := sb.ReadFile(filepath.Join(destRoot, "extractors", name, "SKILL.md")); got != want {
						t.Fatalf("skill %s was overwritten: %q", name, got)
					}
				}
			})
		}
	}
}

func TestInstall_ContainerDirectoryName_TrackedRepoUnchanged(t *testing.T) {
	for _, project := range []bool{false, true} {
		for _, fileURL := range []bool{false, true} {
			mode := "global"
			if project {
				mode = "project"
			}
			sourceKind := "local"
			if fileURL {
				sourceKind = "file-url"
			}
			t.Run(mode+"/"+sourceKind, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
				cwd, destRoot := sb.Root, sb.SourcePath
				args := []string{"install", "--track"}
				if project {
					cwd = sb.SetupProjectDir("claude")
					destRoot = filepath.Join(cwd, ".skillshare", "skills")
					args = append(args, "-p")
				}
				repo := filepath.Join(sb.Root, "skills")
				sb.WriteFile(filepath.Join(repo, "SKILL.md"), "---\nname: MinerU Document Extractor\n---\n# Extractor")
				initGitRepo(t, repo)
				source := repo
				if fileURL {
					source = "file://" + repo
				}
				sb.RunCLIInDir(cwd, append(args, source)...).AssertSuccess(t)
				if !sb.FileExists(filepath.Join(destRoot, "_skills", "SKILL.md")) {
					t.Fatal("tracked repository should retain its directory name")
				}
			})
		}
	}
}

func TestUpdate_ContainerDirectoryName_PreservesInstalledName(t *testing.T) {
	for _, name := range []string{"skills", "mineru-document-extractor"} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			repo := filepath.Join(sb.Root, "MinerU-Ecosystem")
			skillFile := filepath.Join(repo, "skills", "SKILL.md")
			sb.WriteFile(skillFile, "---\nname: MinerU Document Extractor\n---\n# V1")
			initGitRepo(t, repo)
			// Keep GitHub source parsing while cloning an isolated local fixture.
			sb.SetEnv("GIT_CONFIG_COUNT", "2")
			sb.SetEnv("GIT_CONFIG_KEY_0", "url.file://"+filepath.ToSlash(repo)+".insteadOf")
			sb.SetEnv("GIT_CONFIG_VALUE_0", "https://github.com/test/mineru.git")
			sb.SetEnv("GIT_CONFIG_KEY_1", "protocol.file.allow")
			sb.SetEnv("GIT_CONFIG_VALUE_1", "always")
			sb.RunCLI("install", "test/mineru", "--name", name, "-y").AssertSuccess(t)

			sb.WriteFile(skillFile, "---\nname: New Extractor Name\n---\n# V2")
			initGitRepo(t, repo)
			sb.RunCLI("update", "--all", "--force").AssertSuccess(t)
			if got := sb.ReadFile(filepath.Join(sb.SourcePath, name, "SKILL.md")); got != sb.ReadFile(skillFile) {
				t.Fatalf("update did not preserve the destination and refresh its content: %s", got)
			}
			if sb.FileExists(filepath.Join(sb.SourcePath, "new-extractor-name")) {
				t.Fatal("update should not rename an existing install")
			}
		})
	}
}

// Regression for #1789: a skill in a folder could not be updated by its name, and
// its path was read as a GitHub repository and cloned.
func TestInstall_UpdateByInstalledName(t *testing.T) {
	for _, project := range []bool{false, true} {
		for _, name := range []string{"docx", "tools/docx"} {
			t.Run(map[bool]string{false: "global/", true: "project/"}[project]+name, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
				cwd, destRoot, scope := sb.Root, sb.SourcePath, "-g"
				if project {
					cwd, scope = sb.SetupProjectDir("claude"), "-p"
					destRoot = filepath.Join(cwd, ".skillshare", "skills")
				}
				repo := filepath.Join(sb.Root, "collection")
				skill := filepath.Join(repo, "docx", "SKILL.md")
				sb.WriteFile(skill, "---\nname: docx\n---\n# One")
				initGitRepo(t, repo)
				sb.RunCLIInDir(cwd, "install", "file://"+repo+"//docx", "--into", "tools", scope).AssertSuccess(t)

				sb.WriteFile(skill, "---\nname: docx\n---\n# Two")
				run(t, repo, "git", "commit", "-am", "two")
				sb.RunCLIInDir(cwd, "install", name, "--update", scope).AssertSuccess(t)

				if got := sb.ReadFile(filepath.Join(destRoot, "tools", "docx", "SKILL.md")); !strings.HasSuffix(got, "# Two") {
					t.Errorf("the installed skill = %q", got)
				}
				if _, err := os.Stat(filepath.Join(destRoot, "docx")); !os.IsNotExist(err) {
					t.Errorf("a second copy was installed at the top: %v", err)
				}
			})
		}
	}
}

func TestInstall_UpdateKeepsGitEdits(t *testing.T) {
	for _, project := range []bool{false, true} {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
		cwd, root, scope := sb.Root, sb.SourcePath, "-g"
		if project {
			cwd, scope = sb.SetupProjectDir("claude"), "-p"
			root = filepath.Join(cwd, ".skillshare", "skills")
		}
		repo := filepath.Join(sb.Root, "collection")
		const original = "---\nname: notes\n---\n# Original"
		for _, name := range []string{"notes", "other"} {
			sb.WriteFile(filepath.Join(repo, name, "SKILL.md"), strings.Replace(original, "notes", name, 1))
		}
		initGitRepo(t, repo)
		url := "file://" + repo
		sb.RunCLIInDir(cwd, "install", url, "-s", "notes", scope).AssertSuccess(t)
		file := filepath.Join(root, "notes", "SKILL.md")
		extra := filepath.Join(root, "notes", "extra.md")
		sb.WriteFile(file, original+"\nDraft")
		sb.WriteFile(extra, "Mine")
		for _, args := range [][]string{{"notes"}, {url, "-s", "notes"}, {url + "//notes"}} {
			for _, preview := range [][]string{{"--dry-run"}, nil} {
				cmd := append([]string{"install", "--update", scope}, args...)
				result := sb.RunCLIInDir(cwd, append(cmd, preview...)...)
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, "local changes since install")
				if sb.ReadFile(file) != original+"\nDraft" || sb.ReadFile(extra) != "Mine" {
					t.Fatalf("%v replaced local files", cmd)
				}
			}
		}
		sb.RunCLIInDir(cwd, "install", "notes", "--update", "--force", scope).AssertSuccess(t)
		if sb.ReadFile(file) != original {
			t.Error("--force did not replace the local edit")
		}
	}
}
