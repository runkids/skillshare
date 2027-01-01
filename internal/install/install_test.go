package install

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDiscoverSkills_RepoAgentsSkills(t *testing.T) {
	orig := TargetDotDirs
	TargetDotDirs = map[string]bool{".agents": true, ".claude": true}
	defer func() { TargetDotDirs = orig }()

	tests := []struct {
		name   string
		skills []string
		ignore string
		want   []string
	}{
		{
			name:   "only .agents/skills",
			skills: []string{".agents/skills/one", ".agents/skills/two", ".agents/other/no", ".agents/skills/one/.claude/skills/no"},
			want:   []string{".agents/skills/one", ".agents/skills/two"},
		},
		{
			name:   "skills and .agents/skills copies",
			skills: []string{"skills/x", ".agents/skills/x"},
			want:   []string{"skills/x"},
		},
		{
			name:   ".agents/skills skill ignored",
			skills: []string{".agents/skills/one", ".agents/skills/two"},
			ignore: ".agents/skills/two\n",
			want:   []string{".agents/skills/one"},
		},
		{
			name:   "authored skills ignored",
			skills: []string{"skills/x", ".agents/skills/x"},
			ignore: "skills/x\n",
			want:   nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := t.TempDir()
			for _, p := range tt.skills {
				dir := filepath.Join(repo, p)
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# Skill"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if tt.ignore != "" {
				if err := os.WriteFile(filepath.Join(repo, ".skillignore"), []byte(tt.ignore), 0644); err != nil {
					t.Fatal(err)
				}
			}
			var got []string
			for _, skill := range discoverSkills(repo, true) {
				got = append(got, skill.Path)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("discoverSkills() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDiscoverSkills_RootOnly(t *testing.T) {
	// Setup: repo with SKILL.md at root only
	repoPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(repoPath, "SKILL.md"), []byte("---\nname: test\n---\n# Test"), 0644); err != nil {
		t.Fatal(err)
	}

	skills := discoverSkills(repoPath, true)
	if len(skills) != 1 {
		t.Fatalf("expected 1 skill, got %d", len(skills))
	}
	if skills[0].Path != "." {
		t.Errorf("Path = %q, want %q", skills[0].Path, ".")
	}
}

func TestDiscoverSkills_RootOnly_ExcludeRoot(t *testing.T) {
	// Setup: repo with SKILL.md at root only, includeRoot=false
	repoPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(repoPath, "SKILL.md"), []byte("---\nname: test\n---\n# Test"), 0644); err != nil {
		t.Fatal(err)
	}

	skills := discoverSkills(repoPath, false)
	if len(skills) != 0 {
		t.Fatalf("expected 0 skills with includeRoot=false, got %d", len(skills))
	}
}

func TestDiscoverSkills_RootAndChildren(t *testing.T) {
	// Setup: repo with SKILL.md at root AND child directories
	repoPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(repoPath, "SKILL.md"), []byte("---\nname: root\n---\n# Root"), 0644); err != nil {
		t.Fatal(err)
	}

	childDir := filepath.Join(repoPath, "child-skill")
	if err := os.MkdirAll(childDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(childDir, "SKILL.md"), []byte("---\nname: child\n---\n# Child"), 0644); err != nil {
		t.Fatal(err)
	}

	dep := filepath.Join(repoPath, "node_modules", "pkg")
	if err := os.MkdirAll(dep, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dep, "SKILL.md"), []byte("# Dependency"), 0644); err != nil {
		t.Fatal(err)
	}

	skills := discoverSkills(repoPath, true)
	if len(skills) != 2 {
		t.Fatalf("expected 2 skills, got %d", len(skills))
	}

	// Verify we have both root and child
	var hasRoot, hasChild bool
	for _, s := range skills {
		if s.Path == "." {
			hasRoot = true
		}
		if s.Path == "child-skill" && s.Name == "child-skill" {
			hasChild = true
		}
	}
	if !hasRoot {
		t.Error("missing root skill (Path='.')")
	}
	if !hasChild {
		t.Error("missing child skill (Path='child-skill')")
	}
}

func TestDiscoverLocal_ExplicitSkillTarget_ReturnsOnlyRootSkill(t *testing.T) {
	repoPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(repoPath, "SKILL.md"), []byte("---\nname: root\n---\n# Root"), 0644); err != nil {
		t.Fatal(err)
	}

	childDir := filepath.Join(repoPath, "skills", "child-skill")
	if err := os.MkdirAll(childDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(childDir, "SKILL.md"), []byte("---\nname: child\n---\n# Child"), 0644); err != nil {
		t.Fatal(err)
	}

	agentsDir := filepath.Join(repoPath, "agents")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentsDir, "helper.md"), []byte("# helper"), 0644); err != nil {
		t.Fatal(err)
	}

	discovery, err := DiscoverLocal(&Source{
		Type:          SourceTypeLocalPath,
		Raw:           repoPath + "/SKILL.md",
		Path:          repoPath,
		Name:          "root",
		ExplicitSkill: true,
	})
	if err != nil {
		t.Fatalf("DiscoverLocal() error = %v", err)
	}

	if len(discovery.Skills) != 1 {
		t.Fatalf("expected explicit skill target to return 1 skill, got %d: %+v", len(discovery.Skills), discovery.Skills)
	}
	if discovery.Skills[0].Path != "." {
		t.Fatalf("expected explicit skill target to keep root skill, got path %q", discovery.Skills[0].Path)
	}
	if len(discovery.Agents) != 0 {
		t.Fatalf("expected explicit skill target to ignore agents, got %d", len(discovery.Agents))
	}
}

// Regression: UI discover endpoint defers CleanupDiscovery; for local sources
// RepoPath is the user's directory and must not be removed.
func TestCleanupDiscovery_PreservesLocalSource(t *testing.T) {
	repoPath := t.TempDir()
	skillFile := filepath.Join(repoPath, "SKILL.md")
	if err := os.WriteFile(skillFile, []byte("---\nname: keep-me\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}

	discovery, err := DiscoverLocal(&Source{
		Type: SourceTypeLocalPath,
		Raw:  repoPath,
		Path: repoPath,
		Name: filepath.Base(repoPath),
	})
	if err != nil {
		t.Fatalf("DiscoverLocal: %v", err)
	}
	if discovery.RepoPath != repoPath {
		t.Fatalf("RepoPath = %q, want %q", discovery.RepoPath, repoPath)
	}

	CleanupDiscovery(discovery)

	if _, err := os.Stat(skillFile); err != nil {
		t.Fatalf("local source was removed after CleanupDiscovery: %v", err)
	}
}

func TestCleanupDiscovery_SkipsWhenSourceNil(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	CleanupDiscovery(&DiscoveryResult{RepoPath: dir, Source: nil})
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("directory was removed when Source was nil: %v", err)
	}
}

func TestCleanupDiscovery_LogsRemoveFailure(t *testing.T) {
	var logs bytes.Buffer
	oldLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(oldLogger) })

	oldRemove := removeTempRepoPath
	removeTempRepoPath = func(path string) error {
		if path != "/tmp/skillshare-discover-test" {
			t.Fatalf("remove path = %q, want %q", path, "/tmp/skillshare-discover-test")
		}
		return errors.New("cleanup denied")
	}
	t.Cleanup(func() { removeTempRepoPath = oldRemove })

	CleanupDiscovery(&DiscoveryResult{
		RepoPath: "/tmp/skillshare-discover-test",
		Source:   &Source{Type: SourceTypeGitHTTPS},
	})

	got := logs.String()
	for _, want := range []string{
		"failed to clean up temp repo",
		`path=/tmp/skillshare-discover-test`,
		`error="cleanup denied"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("log output %q does not contain %q", got, want)
		}
	}
}

func TestDiscoverSkills_ChildrenOnly(t *testing.T) {
	// Setup: orchestrator repo with no root SKILL.md, only children
	repoPath := t.TempDir()

	for _, name := range []string{"skill-a", "skill-b"} {
		dir := filepath.Join(repoPath, name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+name+"\n---\n# "+name), 0644); err != nil {
			t.Fatal(err)
		}
	}

	skills := discoverSkills(repoPath, true)
	if len(skills) != 2 {
		t.Fatalf("expected 2 skills, got %d", len(skills))
	}
	for _, s := range skills {
		if s.Path == "." {
			t.Error("should not have root skill when no root SKILL.md exists")
		}
	}
}

func TestDiscoverSkills_SkipsGitDir(t *testing.T) {
	repoPath := t.TempDir()

	// Create .git directory with SKILL.md (should be skipped)
	gitDir := filepath.Join(repoPath, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "SKILL.md"), []byte("---\nname: git\n---"), 0644); err != nil {
		t.Fatal(err)
	}

	skills := discoverSkills(repoPath, true)
	if len(skills) != 0 {
		t.Errorf("expected 0 skills (.git skipped), got %d", len(skills))
	}
}

func TestDiscoverSkills_SkipsTargetDotDirs(t *testing.T) {
	// Simulate target dotdirs being set (as main.go does at startup)
	origDirs := TargetDotDirs
	TargetDotDirs = map[string]bool{".claude": true, ".cursor": true, ".skillshare": true}
	defer func() { TargetDotDirs = origDirs }()

	repoPath := t.TempDir()

	// Create source skills (should be found)
	for _, name := range []string{"adapt", "polish"} {
		dir := filepath.Join(repoPath, "source", "skills", name)
		os.MkdirAll(dir, 0755)
		os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+name+"\n---"), 0644)
	}

	// Create target directory copies (should be skipped)
	for _, name := range []string{"adapt", "polish"} {
		dir := filepath.Join(repoPath, ".claude", "skills", name)
		os.MkdirAll(dir, 0755)
		os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+name+"\n---"), 0644)
	}

	// Create .skillshare dir (should also be skipped)
	os.MkdirAll(filepath.Join(repoPath, ".skillshare"), 0755)
	os.WriteFile(filepath.Join(repoPath, ".skillshare", "config.yaml"), []byte(""), 0644)

	skills := discoverSkills(repoPath, false)
	if len(skills) != 2 {
		t.Fatalf("expected 2 skills (source only), got %d: %v", len(skills), skills)
	}
	for _, s := range skills {
		if strings.HasPrefix(s.Path, ".claude") {
			t.Errorf("found target dir skill that should have been skipped: %s", s.Path)
		}
	}
}

func TestDiscoverSkills_FindsNonTargetHiddenDirs(t *testing.T) {
	// Simulate target dotdirs being set
	origDirs := TargetDotDirs
	TargetDotDirs = map[string]bool{".claude": true, ".cursor": true}
	defer func() { TargetDotDirs = origDirs }()

	repoPath := t.TempDir()

	// Create hidden dirs with skills (like openai/skills .curated/, .system/)
	// These are NOT target dirs and should be discovered.
	for _, name := range []string{".curated", ".system"} {
		dir := filepath.Join(repoPath, name, "skill-a")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: skill-a\n---"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Also create a .git dir (should still be skipped)
	gitDir := filepath.Join(repoPath, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "SKILL.md"), []byte("---\nname: git\n---"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create .claude target dir (should be skipped)
	dir := filepath.Join(repoPath, ".claude", "skills", "my-skill")
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: my-skill\n---"), 0644)

	skills := discoverSkills(repoPath, false)
	if len(skills) != 2 {
		t.Fatalf("expected 2 skills from non-target hidden dirs, got %d: %v", len(skills), skills)
	}
}

func TestDiscover_ScansExplicitlyRequestedDotDirRoot(t *testing.T) {
	origDirs := TargetDotDirs
	TargetDotDirs = map[string]bool{".claude": true, ".cursor": true, ".skillshare": true}
	defer func() { TargetDotDirs = origDirs }()

	repoPath := t.TempDir()
	dotDir := filepath.Join(repoPath, ".claude")

	skillDir := filepath.Join(dotDir, "skills", "my-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: my-skill\n---"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dotDir, "reviewer.md"), []byte("---\nname: reviewer\n---"), 0644); err != nil {
		t.Fatal(err)
	}

	// Walking the repo root must still skip the dot-dir.
	if skills := discoverSkills(repoPath, false); len(skills) != 0 {
		t.Fatalf("expected repo-root walk to skip .claude, got %d: %v", len(skills), skills)
	}

	// Walking the dot-dir itself is an explicit request and must resolve.
	skills := discoverSkills(dotDir, false)
	if len(skills) != 1 || skills[0].Path != "skills/my-skill" {
		t.Fatalf("expected skills/my-skill from explicit .claude root, got %v", skills)
	}
	agents := scanAgentDir(dotDir, dotDir)
	if len(agents) != 1 || agents[0].Name != "reviewer" {
		t.Fatalf("expected reviewer agent from explicit .claude root, got %v", agents)
	}
}

func TestResolveSubdir(t *testing.T) {
	t.Run("exact match", func(t *testing.T) {
		repoPath := t.TempDir()
		// Create exact subdir with SKILL.md
		os.MkdirAll(filepath.Join(repoPath, "vue"), 0755)
		os.WriteFile(filepath.Join(repoPath, "vue", "SKILL.md"), []byte("# Vue"), 0644)

		resolved, err := resolveSubdir(repoPath, "vue")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resolved != "vue" {
			t.Errorf("resolved = %q, want %q", resolved, "vue")
		}
	})

	t.Run("fuzzy match via nested skill", func(t *testing.T) {
		repoPath := t.TempDir()
		// Skill lives under skills/ prefix, not at root
		os.MkdirAll(filepath.Join(repoPath, "skills", "vue"), 0755)
		os.WriteFile(filepath.Join(repoPath, "skills", "vue", "SKILL.md"), []byte("# Vue"), 0644)

		resolved, err := resolveSubdir(repoPath, "vue")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resolved != "skills/vue" {
			t.Errorf("resolved = %q, want %q", resolved, "skills/vue")
		}
	})

	t.Run("no match", func(t *testing.T) {
		repoPath := t.TempDir()
		// Empty repo — no skills at all
		_, err := resolveSubdir(repoPath, "nonexistent")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "does not exist") {
			t.Errorf("error = %q, want substring %q", err.Error(), "does not exist")
		}
	})

	t.Run("ambiguous match", func(t *testing.T) {
		repoPath := t.TempDir()
		// Two different paths with same skill name
		os.MkdirAll(filepath.Join(repoPath, "frontend", "pdf"), 0755)
		os.WriteFile(filepath.Join(repoPath, "frontend", "pdf", "SKILL.md"), []byte("# PDF FE"), 0644)
		os.MkdirAll(filepath.Join(repoPath, "backend", "pdf"), 0755)
		os.WriteFile(filepath.Join(repoPath, "backend", "pdf", "SKILL.md"), []byte("# PDF BE"), 0644)

		_, err := resolveSubdir(repoPath, "pdf")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "ambiguous") {
			t.Errorf("error = %q, want substring %q", err.Error(), "ambiguous")
		}
		if !strings.Contains(err.Error(), "frontend/pdf") {
			t.Errorf("error should list candidate 'frontend/pdf': %q", err.Error())
		}
		if !strings.Contains(err.Error(), "backend/pdf") {
			t.Errorf("error should list candidate 'backend/pdf': %q", err.Error())
		}
	})

	t.Run("not a directory", func(t *testing.T) {
		repoPath := t.TempDir()
		// Create a file (not dir) at the subdir path
		os.WriteFile(filepath.Join(repoPath, "vue"), []byte("not a dir"), 0644)

		_, err := resolveSubdir(repoPath, "vue")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "not a directory") {
			t.Errorf("error = %q, want substring %q", err.Error(), "not a directory")
		}
	})
}

func TestWrapGitErrorLocalizedProgress(t *testing.T) {
	stderr := "remote: Enumerating objects: 10, done.\n" +
		"remote: Counting objects:  10% (1/10)\rremote: Counting objects: 100% (10/10), done.\n" +
		"remote: Total 10 (delta 2), reused 0 (delta 0)\n" +
		"接收物件中:  50% (5/10), 10 MiB | 2 MiB/秒\n處理 delta 中: 100% (2/2), 完成.\n" +
		"git-lfs filter-process: git-lfs: command not found\n致命錯誤: bg-pattern.mp4：smudge 過濾器 lfs 失敗"
	got := WrapGitError(stderr, errors.New("exit status 128"), false).Error()
	for _, noise := range []string{"remote:", "接收物件中", "處理 delta 中"} {
		if strings.Contains(got, noise) {
			t.Errorf("progress %q in error: %s", noise, got)
		}
	}
	for _, want := range []string{"git-lfs: command not found", "bg-pattern.mp4", "install Git LFS"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in error: %s", want, got)
		}
	}
}

func TestWrapGitError(t *testing.T) {
	tests := []struct {
		name       string
		stderr     string
		err        error
		envVars    map[string]string
		tokenAuth  bool
		wantSubstr string
	}{
		{
			name:       "auth failed no token — shows options",
			stderr:     "fatal: Authentication failed for 'https://bitbucket.org/team/repo.git/'",
			err:        errors.New("exit status 128"),
			wantSubstr: "GITHUB_TOKEN",
		},
		{
			name:       "could not read Username no token — shows options",
			stderr:     "fatal: could not read Username for 'https://bitbucket.org': terminal prompts disabled",
			err:        errors.New("exit status 128"),
			wantSubstr: "SSH URL",
		},
		{
			name:       "terminal prompts disabled no token",
			stderr:     "fatal: terminal prompts disabled",
			err:        errors.New("exit status 128"),
			wantSubstr: "authentication required",
		},
		{
			name:       "auth failed with token — token rejected",
			stderr:     "fatal: Authentication failed for 'https://github.com/org/repo.git/'",
			err:        errors.New("exit status 128"),
			envVars:    map[string]string{"GITHUB_TOKEN": "ghp_expired"},
			tokenAuth:  true,
			wantSubstr: "token rejected",
		},
		{
			name:       "auth failed with generic token — token rejected",
			stderr:     "fatal: terminal prompts disabled",
			err:        errors.New("exit status 128"),
			envVars:    map[string]string{"SKILLSHARE_GIT_TOKEN": "custom_tok"},
			tokenAuth:  true,
			wantSubstr: "token rejected",
		},
		{
			name:       "git asked for another address — token not sent",
			stderr:     "fatal: could not read Username for 'https://git.example.com': terminal prompts disabled",
			err:        errors.New("exit status 128"),
			tokenAuth:  true,
			wantSubstr: "token was not sent to https://git.example.com\n",
		},
		{
			name:       "git asked for another address, user in URL — token not sent",
			stderr:     "fatal: could not read Password for 'https://bob@git.example.com:8443': terminal prompts disabled",
			err:        errors.New("exit status 128"),
			tokenAuth:  true,
			wantSubstr: "token was not sent to https://bob@git.example.com:8443\n",
		},
		{
			name:       "auth failed with unrelated token in env — still auth required",
			stderr:     "fatal: Authentication failed for 'https://bitbucket.org/team/repo.git/'",
			err:        errors.New("exit status 128"),
			envVars:    map[string]string{"GITHUB_TOKEN": "ghp_present_but_not_used"},
			wantSubstr: "authentication required",
		},
		{
			name:       "stderr with token value — sanitized",
			stderr:     "fatal: auth failed for https://x-access-token:ghp_leaked@github.com/",
			err:        errors.New("exit status 128"),
			envVars:    map[string]string{"GITHUB_TOKEN": "ghp_leaked"},
			tokenAuth:  true,
			wantSubstr: "[REDACTED]",
		},
		{
			name:       "ssl self-signed cert — shows SSL options",
			stderr:     "fatal: unable to access 'https://gitlab.internal.com/': SSL certificate problem: self signed certificate",
			err:        errors.New("exit status 128"),
			wantSubstr: "GIT_SSL_CAINFO",
		},
		{
			name:       "ssl unable to get issuer — shows SSL options",
			stderr:     "fatal: unable to access 'https://gitlab.internal.com/': SSL certificate problem: unable to get local issuer certificate",
			err:        errors.New("exit status 128"),
			wantSubstr: "SSL certificate verification failed",
		},
		{
			name:       "ssl certificate verify failed — shows SSL options",
			stderr:     "fatal: unable to access 'https://git.company.com/': server certificate verification failed. CAfile: /etc/ssl/certs/ca-certificates.crt CRLfile: none",
			err:        errors.New("exit status 128"),
			wantSubstr: "GIT_SSL_NO_VERIFY",
		},
		{
			name:       "other stderr — quotes git",
			stderr:     "fatal: repository not found",
			err:        errors.New("exit status 128"),
			wantSubstr: "git said: repository not found",
		},
		{
			name:       "ssh publickey denied — suggests ssh -T",
			stderr:     "git@git.company.com: Permission denied (publickey).\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.\n",
			err:        errors.New("exit status 128"),
			wantSubstr: "Permission denied (publickey).\n       check your SSH key: ssh -T git@git.company.com",
		},
		{
			name:       "git-lfs missing (filter-process) — asks to install Git LFS",
			stderr:     "git-lfs filter-process: 1: git-lfs: not found\nfatal: the remote end hung up unexpectedly\nwarning: Clone succeeded, but checkout failed.\nYou can inspect what was checked out with 'git status'\nand retry with 'git restore --source=HEAD :/'\n",
			err:        errors.New("exit status 128"),
			wantSubstr: "Git LFS, which is not installed",
		},
		{
			name:       "git-lfs missing (smudge, macOS shell) — asks to install Git LFS",
			stderr:     "git-lfs smudge -- 'skills/demo/assets/a.mp4': git-lfs: command not found\nerror: external filter 'git-lfs smudge -- %f' failed 127\nerror: external filter 'git-lfs smudge -- %f' failed\nfatal: skills/demo/assets/a.mp4: smudge filter lfs failed\nwarning: Clone succeeded, but checkout failed.\n",
			err:        errors.New("exit status 128"),
			wantSubstr: "https://git-lfs.com",
		},
		{
			name:       "git-lfs download fails — says LFS files could not be downloaded",
			stderr:     "Error downloading object: assets/a.mp4 (1a2b3c4): Smudge error: Error downloading assets/a.mp4 (1a2b3c4d): batch response: This repository is over its data quota.\n\nErrors logged to '/tmp/repo/.git/lfs/logs/20261128T141500.log'.\nUse `git lfs logs last` to view the log.\nerror: external filter 'git-lfs filter-process' failed\nfatal: assets/a.mp4: smudge filter lfs failed\nwarning: Clone succeeded, but checkout failed.\n",
			err:        errors.New("exit status 128"),
			wantSubstr: "could not be downloaded",
		},
		{
			name:       "empty stderr falls back to err",
			stderr:     "",
			err:        errors.New("exit status 1"),
			wantSubstr: "exit status 1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}
			got := WrapGitError(tt.stderr, tt.err, tt.tokenAuth)
			if !strings.Contains(got.Error(), tt.wantSubstr) {
				t.Errorf("WrapGitError() = %q, want substring %q", got.Error(), tt.wantSubstr)
			}
		})
	}
}

func TestExtractGitFatal(t *testing.T) {
	tests := []struct {
		name   string
		stderr string
		want   string
	}{
		{
			name:   "fatal line only",
			stderr: "fatal: repository not found",
			want:   "repository not found",
		},
		{
			name: "divergent branches with hints",
			stderr: "hint: You have divergent branches and need to specify how to reconcile them.\n" +
				"hint: You can do so by running one of the following commands:\n" +
				"hint:\n" +
				"hint:   git config pull.rebase false  # merge\n" +
				"hint:   git config pull.rebase true   # rebase\n" +
				"fatal: Need to specify how to reconcile divergent branches.",
			want: "Need to specify how to reconcile divergent branches.",
		},
		{
			name: "merge refusal keeps the listed files",
			stderr: "error: Your local changes to the following files would be overwritten by merge:\n" +
				"\tREADME.md\n\tSKILL.md\n" +
				"Please commit your changes or stash them before you merge.\nAborting",
			want: "Your local changes to the following files would be overwritten by merge: README.md, SKILL.md",
		},
		{
			name:   "error prefix",
			stderr: "error: cannot pull with rebase",
			want:   "cannot pull with rebase",
		},
		{
			name: "generic push error preserves earlier diagnostics",
			stderr: "pre-push hook rejected branch\n" +
				"error: failed to push some refs to 'https://github.com/org/repo.git'",
			want: "pre-push hook rejected branch; error: failed to push some refs to 'https://github.com/org/repo.git'",
		},
		{
			name:   "ssh publickey denied keeps reason",
			stderr: "Cloning into '/tmp/x'...\ngit@git.company.com: Permission denied (publickey).\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.\n",
			want:   "Could not read from remote repository — git@git.company.com: Permission denied (publickey).",
		},
		{
			name:   "ssh host key verification keeps reason",
			stderr: "Host key verification failed.\r\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.\n",
			want:   "Could not read from remote repository — Host key verification failed.",
		},
		{
			name:   "ssh unresolved hostname keeps reason",
			stderr: "ssh: Could not resolve hostname git.company.com: Name or service not known\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.\n",
			want:   "Could not read from remote repository — ssh: Could not resolve hostname git.company.com: Name or service not known",
		},
		{
			name:   "ssh connection refused skips known-hosts warning",
			stderr: "ssh: connect to host git.company.com port 22: Connection refused\nwarning: unrelated\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.\n",
			want:   "Could not read from remote repository — ssh: connect to host git.company.com port 22: Connection refused",
		},
		{
			name:   "ssh connection timed out keeps reason",
			stderr: "ssh: connect to host git.company.com port 22: Operation timed out\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.\n",
			want:   "Could not read from remote repository — ssh: connect to host git.company.com port 22: Operation timed out",
		},
		{
			name:   "remote read failure without reason unchanged",
			stderr: "fatal: Could not read from remote repository.",
			want:   "Could not read from remote repository.",
		},
		{
			name:   "no fatal or hint prefix",
			stderr: "some other git output",
			want:   "some other git output",
		},
		{
			name:   "empty string",
			stderr: "",
			want:   "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractGitFatal(tt.stderr)
			if got != tt.want {
				t.Errorf("extractGitFatal() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGitCommand_SetsEnv(t *testing.T) {
	t.Setenv("LC_ALL", "de_DE.UTF-8")
	t.Setenv("LANG", "de_DE.UTF-8")

	ctx := context.Background()
	cmd := gitCommand(ctx, "version")

	want := map[string]string{
		"LC_ALL":              "C",
		"GIT_TERMINAL_PROMPT": "0",
		"GIT_ASKPASS":         "",
		"SSH_ASKPASS":         "",
	}
	got := make(map[string]string, len(want))
	for _, env := range cmd.Env {
		k, v, ok := strings.Cut(env, "=")
		if !ok {
			continue
		}
		if _, tracked := want[k]; tracked {
			got[k] = v
		}
	}
	for k, wantVal := range want {
		gotVal, found := got[k]
		if !found || gotVal != wantVal {
			t.Errorf("gitCommand() env %s = %q (found=%v), want %q", k, gotVal, found, wantVal)
		}
	}
}

func TestUpdateTrackedRepo_BeforeHashFailure_FailsClosed(t *testing.T) {
	repoPath := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}

	result := &TrackedRepoResult{
		RepoName: "_broken-repo",
		RepoPath: repoPath,
	}

	_, err := updateTrackedRepo("", repoPath, result, InstallOptions{})
	if err == nil {
		t.Fatal("expected error when rollback commit cannot be determined")
	}
	if !strings.Contains(err.Error(), "cannot determine candidate base commit") {
		t.Fatalf("expected candidate base commit error, got: %v", err)
	}
}

func TestGetRemoteURL(t *testing.T) {
	dir := t.TempDir()
	// Init a bare git repo and set a remote URL.
	for _, args := range [][]string{
		{"git", "init", dir},
		{"git", "-C", dir, "remote", "add", "origin", "https://github.com/org/repo.git"},
	} {
		if out, err := runCmd(args...); err != nil {
			t.Fatalf("%v failed: %v\n%s", args, err, out)
		}
	}

	got := getRemoteURL(dir)
	if got != "https://github.com/org/repo.git" {
		t.Errorf("getRemoteURL() = %q, want %q", got, "https://github.com/org/repo.git")
	}

	// Non-git directory returns empty.
	if got := getRemoteURL(t.TempDir()); got != "" {
		t.Errorf("getRemoteURL(non-git) = %q, want empty", got)
	}
}

func runCmd(args ...string) (string, error) {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// linkedSkillsRepo lays out a repository like one that publishes skills kept
// elsewhere in it: pack/<name> links to store/<name>, and pack/d to a skill
// kept in a target dot dir, which discovery otherwise skips.
func linkedSkillsRepo(t *testing.T) string {
	t.Helper()
	orig := TargetDotDirs
	TargetDotDirs = map[string]bool{".claude": true}
	t.Cleanup(func() { TargetDotDirs = orig })

	repo := t.TempDir()
	outside := t.TempDir()
	skills := []string{"store/a", "store/b", ".claude/skills/d", ".claude/skills/helper", ".git/hooks", "skills/c", "skills/x"}
	for _, dir := range append(skills, "pack") {
		if err := os.MkdirAll(filepath.Join(repo, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range skills {
		if err := os.WriteFile(filepath.Join(repo, dir, "SKILL.md"), []byte("# skill"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(outside, "SKILL.md"), []byte("# outside"), 0644); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{
		"pack/a":          filepath.Join("..", "store", "a"),
		"pack/a2":         filepath.Join("..", "store", "a"),
		"pack/b":          filepath.Join("..", "store", "b"),
		"pack/d":          filepath.Join("..", ".claude", "skills", "d"),
		"pack/outside":    outside,
		"pack/hooks":      filepath.Join("..", ".git", "hooks"),
		"pack/loop":       ".",
		"aliases-c-link":  filepath.Join("skills", "c"),
		"skills/x/helper": filepath.Join("..", "..", ".claude", "skills", "helper"),
	}
	for name, target := range links {
		if err := os.Symlink(target, filepath.Join(repo, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	return repo
}

func skillPaths(skills []SkillInfo) []string {
	var paths []string
	for _, skill := range skills {
		paths = append(paths, skill.Path)
	}
	slices.Sort(paths)
	return paths
}

func TestDiscoverSkillsWithin_FollowsLinksInsideRepository(t *testing.T) {
	repo := linkedSkillsRepo(t)

	got := skillPaths(discoverSkillsWithin(repo, filepath.Join(repo, "pack"), true))
	// outside leaves the repository, hooks is in .git, and loop points back
	// at pack: none of them is followed.
	if want := []string{"a", "b", "d"}; !slices.Equal(got, want) {
		t.Fatalf("skills = %v, want %v", got, want)
	}
}

func TestDiscoverSkillsWithin_IgnoredLinkKeepsOtherLinkToSameFolder(t *testing.T) {
	repo := linkedSkillsRepo(t)
	if err := os.WriteFile(filepath.Join(repo, "pack", ".skillignore"), []byte("a/\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got := skillPaths(discoverSkillsWithin(repo, filepath.Join(repo, "pack"), true))
	if want := []string{"a2", "b", "d"}; !slices.Equal(got, want) {
		t.Fatalf("skills = %v, want %v", got, want)
	}
}

func TestDiscoverSkillsWithin_LinkFanOutStaysLinear(t *testing.T) {
	repo := t.TempDir()
	// Each level links twice to the next: following every path would walk
	// 2^depth folders.
	const depth = 40
	for i := 0; i <= depth; i++ {
		if err := os.MkdirAll(filepath.Join(repo, fmt.Sprintf("l%d", i)), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, fmt.Sprintf("l%d", depth), "SKILL.md"), []byte("# leaf"), 0644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < depth; i++ {
		for _, name := range []string{"x", "y"} {
			if err := os.Symlink(filepath.Join("..", fmt.Sprintf("l%d", i+1)), filepath.Join(repo, fmt.Sprintf("l%d", i), name)); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
		}
	}

	done := make(chan []SkillInfo, 1)
	go func() { done <- discoverSkills(repo, true) }()
	select {
	case skills := <-done:
		if len(skills) != 1 {
			t.Fatalf("skills = %+v, want the leaf once", skills)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("discovery did not finish: links were followed once per path")
	}
}

func TestDiscoverSkillsWithin_LinkedWalkRoot(t *testing.T) {
	repo := linkedSkillsRepo(t)

	skills := discoverSkillsWithin(repo, filepath.Join(repo, "pack", "a"), true)
	if len(skills) != 1 || skills[0].Path != "." {
		t.Fatalf("skills = %+v, want the root skill", skills)
	}
}

func TestDiscoverSkills_LinkedSkillListedOnceUnderDirectPath(t *testing.T) {
	repo := linkedSkillsRepo(t)

	got := skillPaths(discoverSkills(repo, true))
	// pack/a, pack/a2, pack/b and aliases-c-link repeat skills listed directly, and
	// skills/x/helper is part of skill x.
	if want := []string{"pack/d", "skills/c", "skills/x", "store/a", "store/b"}; !slices.Equal(got, want) {
		t.Fatalf("skills = %v, want %v", got, want)
	}
}

func TestDiscoverSkills_IgnoredDirectPathKeepsLinkedPath(t *testing.T) {
	repo := linkedSkillsRepo(t)
	if err := os.WriteFile(filepath.Join(repo, ".skillignore"), []byte("store/\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got := skillPaths(discoverSkills(repo, true))
	if want := []string{"pack/a", "pack/b", "pack/d", "skills/c", "skills/x"}; !slices.Equal(got, want) {
		t.Fatalf("skills = %v, want %v", got, want)
	}
}

func TestDiscoverSkillsByDirectory_DoesNotFollowLinks(t *testing.T) {
	repo := linkedSkillsRepo(t)

	// Tracked installs list what sync sees, and sync does not follow links
	// inside a tracked repository.
	got := skillPaths(discoverSkillsByDirectory(repo, true))
	if want := []string{"skills/c", "skills/x", "store/a", "store/b"}; !slices.Equal(got, want) {
		t.Fatalf("skills = %v, want %v", got, want)
	}
}

func TestDownloadErrorNamesSourceWithoutCredentials(t *testing.T) {
	for _, raw := range []string{"heygen-com/hyperframes", "https://user:s3cret@github.com/heygen-com/hyperframes"} {
		got := downloadError(&Source{Raw: raw}, errors.New("git said: x")).Error()
		if !strings.HasPrefix(got, "could not download ") || !strings.Contains(got, "heygen-com/hyperframes") || strings.Contains(got, "s3cret") {
			t.Errorf("downloadError(%q) = %q", raw, got)
		}
	}
}

func TestDownloadErrorNamesARefusedLogin(t *testing.T) {
	refused, other := errors.New("fatal: Authentication failed for 'https://github.com/o/r/'"), errors.New("git said: x")
	for _, tt := range []struct {
		raw  string
		err  error
		want bool
	}{
		{"https://user:s3cret@github.com/o/r", refused, true},
		{"https://github.com/o/r", refused, false},
		{"https://org@dev.azure.com/org/p/_git/r", refused, false},
		{"https://user:s3cret@github.com/o/r", other, false},
	} {
		got := downloadError(&Source{Raw: tt.raw}, tt.err).Error()
		if strings.Contains(got, "the login in the source URL did not work") != tt.want || strings.Contains(got, "s3cret") {
			t.Errorf("downloadError(%q, %v) = %q, want the login named: %v", tt.raw, tt.err, got, tt.want)
		}
	}
}

func TestKeepInstalledShape_LegacyRootWithDependency(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"SKILL.md": "# Report", "node_modules/pkg/SKILL.md": "# Dependency", "README.md": "Other files",
	})
	entry := &MetadataEntry{FileHashes: map[string]string{"SKILL.md": "old"}}
	if _, err := keepInstalledShape(entry, &Source{Type: SourceTypeGitHTTPS}, dir); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "SKILL.md" {
		t.Fatalf("updated root contains %v, want only SKILL.md: %v", entries, err)
	}
}
