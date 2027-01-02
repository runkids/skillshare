package sync

import (
	"os"
	"path/filepath"
	"strings"
	gosync "sync"
	"testing"
)

func withLintRulesData(t *testing.T, data []byte) {
	t.Helper()
	originalData := lintRulesData
	lintRulesData = data
	compiledLintRules = nil
	lintLoadErr = nil
	lintOnce = gosync.Once{}
	t.Cleanup(func() {
		lintRulesData = originalData
		compiledLintRules = nil
		lintLoadErr = nil
		lintOnce = gosync.Once{}
	})
}

func lintSkillOrFail(t *testing.T, name, description string, bodyChars int) []LintIssue {
	t.Helper()
	issues, err := LintSkill(LintInput{Name: name, Description: description, BodyChars: bodyChars})
	if err != nil {
		t.Fatalf("LintSkill failed: %v", err)
	}
	return issues
}

func TestLintSkill_MissingName(t *testing.T) {
	issues := lintSkillOrFail(t, "", "some description", 100)
	assertHasIssue(t, issues, "missing-name", LintError)
}

func TestLintSkill_MissingDescription(t *testing.T) {
	issues := lintSkillOrFail(t, "my-skill", "", 100)
	assertHasIssue(t, issues, "missing-description", LintError)
}

func TestLintSkill_EmptyBody(t *testing.T) {
	issues := lintSkillOrFail(t, "my-skill", "Use this skill when testing", 0)
	assertHasIssue(t, issues, "empty-body", LintError)
}

func TestLintSkill_BodyTooLong(t *testing.T) {
	issues, err := LintSkill(LintInput{Name: "my-skill", Description: "Use this skill when testing", BodyChars: 100, BodyLines: 501})
	if err != nil {
		t.Fatal(err)
	}
	assertHasIssue(t, issues, "body-too-long", LintWarning)
}

func TestLintSkill_BodyAtLineLimit(t *testing.T) {
	issues, err := LintSkill(LintInput{Name: "my-skill", Description: "Use this skill when testing", BodyChars: 100, BodyLines: 500})
	if err != nil {
		t.Fatal(err)
	}
	assertNoIssue(t, issues, "body-too-long")
}

func TestLintSkill_DescriptionTooShort(t *testing.T) {
	issues := lintSkillOrFail(t, "my-skill", "Short desc", 100)
	assertHasIssue(t, issues, "description-too-short", LintWarning)
	for _, issue := range issues {
		if issue.Rule == "description-too-short" && !strings.Contains(issue.Message, "10 chars") {
			t.Errorf("expected message to contain char count, got: %s", issue.Message)
		}
	}
}

func TestLintSkill_DescriptionTooLong(t *testing.T) {
	longDesc := strings.Repeat("a", 1025)
	issues := lintSkillOrFail(t, "my-skill", longDesc, 100)
	assertHasIssue(t, issues, "description-too-long", LintWarning)
}

func TestLintSkill_DescriptionNearLimit(t *testing.T) {
	desc := strings.Repeat("a", 950)
	issues := lintSkillOrFail(t, "my-skill", desc, 100)
	assertHasIssue(t, issues, "description-near-limit", LintWarning)
	assertNoIssue(t, issues, "description-too-long")
}

func TestLintSkill_DescriptionAtExact1024(t *testing.T) {
	desc := strings.Repeat("a", 1024)
	issues := lintSkillOrFail(t, "my-skill", desc, 100)
	assertHasIssue(t, issues, "description-near-limit", LintWarning)
	assertNoIssue(t, issues, "description-too-long")
}

func TestLintSkill_NoTriggerPhrase(t *testing.T) {
	issues := lintSkillOrFail(t, "my-skill", "This analyzes CSV data and generates reports for the user", 100)
	assertHasIssue(t, issues, "no-trigger-phrase", LintWarning)
}

func TestLintSkill_WithTriggerPhrase(t *testing.T) {
	issues := lintSkillOrFail(t, "my-skill", "Use this skill when analyzing CSV data and generating reports", 100)
	assertNoIssue(t, issues, "no-trigger-phrase")
}

func TestLintSkill_TriggerPhraseVariants(t *testing.T) {
	variants := []string{
		"Use when the user wants to analyze data",
		"Trigger when files need processing",
		"Use this when building APIs",
		"Use for data transformation tasks",
		"Activate when the user mentions CSV",
		"Control Herdr, a terminal multiplexer for coding agents. Use only when the user explicitly mentions Herdr.",
		"Use this skill only when migrating databases",
		"Use this skill whenever the user asks to review code",
		"Use if the user wants to generate a report",
		"Use this before any creative work",
		"Activate for questions on billing or quotas",
		"Trigger on pull request creation",
		"Triggers: crash, segfault, core dump",
	}
	for _, desc := range variants {
		issues := lintSkillOrFail(t, "my-skill", desc, 100)
		assertNoIssue(t, issues, "no-trigger-phrase")
	}
}

func TestLintSkill_MultilingualTriggerPhrases(t *testing.T) {
	variants := []struct {
		name string
		desc string
	}{
		{"ru-review", "Ревью git-ветки относительно базовой. Используй при просьбе проверить ветку, MR/PR или изменения перед мержем."},
		{"ru-review-fix", "Используй, когда пользователь присылает замечания после код-ревью и просит их разобрать. Вызывается как /review-fix."},
		{"ru-only-if", "Используйте этот навык только если пользователь просит проверить миграции."},
		{"ru-triggers-colon", "Триггеры: код-ревью, проверка ветки, MR."},
		{"uk", "Використовуй, коли користувач просить перевірити зміни у гілці."},
		{"zh-hans", "当用户请求分析 CSV 数据时使用此技能"},
		{"zh-hant-when", "當使用者提到部署或發布時使用"},
		{"zh-hant-comma", "當使用者提到部署或發布時，使用本工具"},
		{"zh-hant-please", "當使用者提到部署或發布時，請使用本工具"},
		{"zh-hans-comma", "当用户需要分析数据时，使用该工具"},
		{"zh-hans-ascii", "当用户请求部署时, 请启用部署助手"},
		{"zh-hant-quoted", "當使用者輸入「你好！」時使用本工具"},
		{"zh-hant-frontend", "當前端建置失敗時，請使用本工具"},
		{"zh-hant-for", "適用於處理 PDF 檔案與表格轉換"},
		{"ja-toki", "ユーザーがCSVデータを分析したいときに使用します"},
		{"ja-sai", "PRのレビューを依頼された際に使用"},
		{"ja-baai-wa", "場合は使用"},
		{"ko", "사용자가 CSV 데이터를 분석할 때 사용하세요"},
		{"ko-myeon", "요청하면 사용"},
		{"de", "Verwende diesen Skill nur wenn der Benutzer nach Code-Review fragt"},
		{"de-comma", "Verwende diesen Skill, wenn der Benutzer nach Code-Review fragt"},
		{"fr", "Utilisez cette compétence quand l'utilisateur demande une revue de code"},
		{"fr-lorsqu-elision", "Utilisez cette compétence lorsqu'un fichier est modifié"},
		{"es", "Usa esta habilidad cuando el usuario necesite revisar cambios"},
		{"es-utilice", "Utilice esta habilidad cuando el usuario necesite revisar cambios"},
		{"pt", "Use esta habilidade quando o usuário precisar gerar relatórios"},
		{"id", "Gunakan skill ini ketika pengguna meminta analisis data CSV"},
		{"fa", "زمانی که کاربر درخواست تحلیل داده دارد از این مهارت استفاده کنید"},
		{"fa-zwnj", "هنگامی‌که کاربر درخواست بررسی دارد این مهارت اجرا می‌شود"},
	}
	for _, tc := range variants {
		t.Run(tc.name, func(t *testing.T) {
			issues := lintSkillOrFail(t, "my-skill", tc.desc, 100)
			assertNoIssue(t, issues, "no-trigger-phrase")
		})
	}
}

func TestLintSkill_NoTriggerPhraseBoundariesAndMultilingual(t *testing.T) {
	cases := []struct {
		name string
		desc string
	}{
		{"en-word-boundary", "Because for this reason it analyzes CSV data and generates reports"},
		{"ru-no-trigger", "Анализирует CSV-файлы и генерирует отчёты для пользователя"},
		{"ru-word-boundary", "Используй приложение для создания отчётов"},
		{"zh-no-trigger", "分析 CSV 数据并生成图表报表"},
		{"zh-runtime", "运行时使用"},
		{"zh-current-runtime", "当前版本运行时，使用缓存提高性能"},
		{"zh-runtime-comma", "运行时，使用缓存提高性能"},
		{"zh-separate-sentences", "檢視當前設定。執行時，使用快取。"},
		{"ja-no-trigger", "CSVデータを分析してレポートを生成します"},
		{"ja-douji", "同時に使用"},
		{"ja-jissai", "実際に使われて"},
		{"ko-no-trigger", "CSV 데이터를 분석하고 보고서를 생성합니다"},
		{"ko-dongsi", "동시 사용자"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issues := lintSkillOrFail(t, "my-skill", tc.desc, 100)
			assertHasIssue(t, issues, "no-trigger-phrase", LintWarning)
		})
	}
}

func TestLintSkill_CleanSkill(t *testing.T) {
	issues := lintSkillOrFail(t, "my-skill", "Use this skill when the user needs to analyze CSV data and generate charts. Works with CSV, TSV, and Excel files.", 500)
	if len(issues) != 0 {
		t.Errorf("expected no issues for clean skill, got %d: %v", len(issues), issues)
	}
}

func TestLintSkill_EmptyDescriptionNoDoubleReport(t *testing.T) {
	issues := lintSkillOrFail(t, "my-skill", "", 100)
	assertHasIssue(t, issues, "missing-description", LintError)
	assertNoIssue(t, issues, "description-too-short")
	assertNoIssue(t, issues, "no-trigger-phrase")
}

func TestLintSkill_NameFormat(t *testing.T) {
	desc := "Use this skill when formatting markdown tables and aligning columns across files."

	for _, name := range []string{"good", "my-skill", "pdf_tools", "_internal", "v2-helper"} {
		t.Run("valid/"+name, func(t *testing.T) {
			issues := lintSkillOrFail(t, name, desc, 100)
			assertNoIssue(t, issues, "invalid-name-format")
		})
	}

	for _, name := range []string{"Table Formatter", "MySkill", "my skill", "123-skill", "my.skill"} {
		t.Run("invalid/"+name, func(t *testing.T) {
			issues := lintSkillOrFail(t, name, desc, 100)
			assertHasIssue(t, issues, "invalid-name-format", LintWarning)
			for _, issue := range issues {
				if issue.Rule == "invalid-name-format" && !strings.Contains(issue.Message, name) {
					t.Errorf("expected message to mention %q, got: %s", name, issue.Message)
				}
			}
		})
	}

	t.Run("empty-no-double-report", func(t *testing.T) {
		issues := lintSkillOrFail(t, "", desc, 100)
		assertHasIssue(t, issues, "missing-name", LintError)
		assertNoIssue(t, issues, "invalid-name-format")
	})
}

func TestLintSkill_CategoryField(t *testing.T) {
	issues := lintSkillOrFail(t, "", "", 0)
	for _, issue := range issues {
		if issue.Category == "" {
			t.Errorf("issue %s has empty category", issue.Rule)
		}
	}
}

func TestLintSkill_InvalidRegexReturnsCachedError(t *testing.T) {
	withLintRulesData(t, []byte(`
rules:
  - id: bad-regex
    severity: error
    category: structure
    check: field-matches
    field: description
    patterns:
      - "["
    message: broken regex
`))

	for i := 0; i < 2; i++ {
		_, err := LintSkill(LintInput{Name: "my-skill", Description: "Use this skill when testing", BodyChars: 100})
		if err == nil {
			t.Fatal("expected lint rule load error")
		}
		if !strings.Contains(err.Error(), "invalid regex in rule bad-regex") {
			t.Fatalf("expected invalid regex error, got: %v", err)
		}
	}
}

func TestLintSkill_InvalidRegexInPatternsReturnsError(t *testing.T) {
	withLintRulesData(t, []byte(`
rules:
  - id: bad-patterns
    severity: warning
    category: format
    check: field-not-matches
    field: description
    patterns:
      - '(?i)valid'
      - '['
    message: broken patterns
`))

	_, err := LintSkill(LintInput{Name: "my-skill", Description: "some description", BodyChars: 100})
	if err == nil {
		t.Fatal("expected lint rule load error")
	}
	if !strings.Contains(err.Error(), "invalid regex in rule bad-patterns") {
		t.Fatalf("expected invalid regex error, got: %v", err)
	}
}

func TestDiscoverSourceSkillsForAnalyze_ReturnsLintLoadError(t *testing.T) {
	withLintRulesData(t, []byte(`
rules:
  - id: bad-regex
    severity: error
    category: structure
    check: field-matches
    field: description
    patterns:
      - "["
    message: broken regex
`))

	dir := t.TempDir()
	skillDir := filepath.Join(dir, "my-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(`---
name: my-skill
description: Use this skill when testing
---
Body
`), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := DiscoverSourceSkillsForAnalyze(dir, nil)
	if err == nil {
		t.Fatal("expected discovery to return lint rule load error")
	}
	if !strings.Contains(err.Error(), "invalid regex in rule bad-regex") {
		t.Fatalf("expected invalid regex error, got: %v", err)
	}
}

func assertHasIssue(t *testing.T, issues []LintIssue, rule string, severity LintSeverity) {
	t.Helper()
	for _, issue := range issues {
		if issue.Rule == rule {
			if issue.Severity != severity {
				t.Errorf("rule %s: expected severity %s, got %s", rule, severity, issue.Severity)
			}
			return
		}
	}
	t.Errorf("expected issue %s not found in %v", rule, issues)
}

func assertNoIssue(t *testing.T, issues []LintIssue, rule string) {
	t.Helper()
	for _, issue := range issues {
		if issue.Rule == rule {
			t.Errorf("unexpected issue %s found: %s", rule, issue.Message)
		}
	}
}

func TestLintSkill_TokenBudgets(t *testing.T) {
	in := LintInput{Name: "my-skill", Description: "Use this skill when testing", BodyChars: 100, DescTokens: 300, BodyTokens: 5000}
	issues, err := LintSkill(in)
	if err != nil {
		t.Fatal(err)
	}
	assertNoIssue(t, issues, "description-over-token-budget")
	assertNoIssue(t, issues, "body-over-token-budget")

	in.DescTokens, in.BodyTokens = 301, 5001
	issues, err = LintSkill(in)
	if err != nil {
		t.Fatal(err)
	}
	assertHasIssue(t, issues, "description-over-token-budget", LintWarning)
	assertHasIssue(t, issues, "body-over-token-budget", LintWarning)
	for _, issue := range issues {
		if issue.Rule == "body-over-token-budget" && !strings.Contains(issue.Message, "5001 tokens") {
			t.Errorf("expected the token count in the message, got: %s", issue.Message)
		}
	}
}

func TestLintSkill_FileRulesNameTheEntries(t *testing.T) {
	issues, err := LintSkill(LintInput{
		Name: "my-skill", Description: "Use this skill when testing", BodyChars: 100,
		HiddenFiles: []string{".DS_Store", ".env"}, Symlinks: []string{"shared"},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertHasIssue(t, issues, "hidden-files", LintWarning)
	assertHasIssue(t, issues, "symlinks", LintWarning)
	for _, issue := range issues {
		if issue.Rule == "hidden-files" && !strings.Contains(issue.Message, ".DS_Store, .env") {
			t.Errorf("expected the hidden files in the message, got: %s", issue.Message)
		}
		if issue.Rule == "symlinks" && !strings.Contains(issue.Message, "shared") {
			t.Errorf("expected the link in the message, got: %s", issue.Message)
		}
	}
}

func lintIssuesOf(t *testing.T, skills []DiscoveredSkill, relPath string) []LintIssue {
	t.Helper()
	for _, s := range skills {
		if s.RelPath == relPath {
			return s.LintIssues
		}
	}
	t.Fatalf("skill %s not discovered", relPath)
	return nil
}

func TestDiscoverSourceSkillsForAnalyze_LintsSkillFolderEntries(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	skillMD := "---\nname: demo\ndescription: Use this skill when the user needs a demonstration of the lint rules\n---\nBody\n"
	write("clean/SKILL.md", skillMD)
	write("clean/.gitignore", "tmp\n")        // git's own file
	write("clean/scripts/.cache", "nested\n") // below the skill folder's top level
	write("messy/SKILL.md", skillMD)
	write("messy/.env", "TOKEN=x\n")
	write("messy/zz.txt", "sorts after SKILL.md\n")
	write("outside.txt", "target\n")
	if err := os.Symlink(filepath.Join(dir, "outside.txt"), filepath.Join(dir, "messy", "zlink")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	skills, err := DiscoverSourceSkillsForAnalyze(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if issues := lintIssuesOf(t, skills, "clean"); len(issues) != 0 {
		t.Errorf("clean skill should have no issues, got %v", issues)
	}
	messy := lintIssuesOf(t, skills, "messy")
	assertHasIssue(t, messy, "hidden-files", LintWarning)
	assertHasIssue(t, messy, "symlinks", LintWarning)
	for _, issue := range messy {
		if issue.Rule == "hidden-files" && !strings.Contains(issue.Message, "(.env)") {
			t.Errorf("hidden-files should name only .env, got: %s", issue.Message)
		}
		if issue.Rule == "symlinks" && !strings.Contains(issue.Message, "(zlink)") {
			t.Errorf("symlinks should name only zlink, got: %s", issue.Message)
		}
	}
}

func TestDiscoverSourceSkillsForAnalyze_HiddenFilesSkipsWhatSyncSkips(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "demo")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"SKILL.md":      "---\nname: demo\ndescription: Use this skill when the user needs a demonstration of the lint rules\n---\nBody\n",
		".DS_Store":     "finder\n", // OS metadata, and a built-in sync ignore
		".editorconfig": "root = true\n",
		".env":          "TOKEN=x\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(skillDir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	skills, err := DiscoverSourceSkillsForAnalyze(dir, EffectiveFileIgnorePatterns([]string{".editorconfig"}))
	if err != nil {
		t.Fatal(err)
	}
	issues := lintIssuesOf(t, skills, "demo")
	assertHasIssue(t, issues, "hidden-files", LintWarning)
	for _, issue := range issues {
		if issue.Rule == "hidden-files" && !strings.Contains(issue.Message, "(.env)") {
			t.Errorf("hidden-files should name only .env, got: %s", issue.Message)
		}
	}
}

func TestDiscoverSourceSkillsForAnalyze_UnreadableSkillFileIsAnError(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "broken")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "missing.md"), filepath.Join(skillDir, "SKILL.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	skills, err := DiscoverSourceSkillsForAnalyze(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	issues := lintIssuesOf(t, skills, "broken")
	assertHasIssue(t, issues, "unreadable-skill-file", LintError)
	assertHasIssue(t, issues, "symlinks", LintWarning)
	// The content rules would only repeat that nothing was read.
	assertNoIssue(t, issues, "missing-name")
	assertNoIssue(t, issues, "empty-body")
}

// A leftover inside a skill folder is copied with it, so the lint still names it.
func TestDiscoverSourceSkillsForAnalyze_NamesStagingDirInsideASkill(t *testing.T) {
	src := t.TempDir()
	writeSkillMD(t, filepath.Join(src, "parent"), "---\nname: parent\n---\n")
	writeSkillMD(t, filepath.Join(src, "parent", ".skillshare-child.old.dnrfdebdvb94"), "---\nname: child\n---\n")

	skills, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertHasIssue(t, lintIssuesOf(t, skills, "parent"), "hidden-files", LintWarning)
}
