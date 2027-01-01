package main

import (
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
)

func TestParseOptsFromConfig_IncludesAzureHosts(t *testing.T) {
	cfg := &config.Config{
		GitLabHosts: []string{"gitlab.corp.com"},
		AzureHosts:  []string{"azuredevops.corp.com"},
	}
	opts := parseOptsFromConfig(cfg)
	if len(opts.AzureHosts) != 1 || opts.AzureHosts[0] != "azuredevops.corp.com" {
		t.Errorf("parseOptsFromConfig: AzureHosts = %v, want [azuredevops.corp.com]", opts.AzureHosts)
	}
	if len(opts.GitLabHosts) != 1 || opts.GitLabHosts[0] != "gitlab.corp.com" {
		t.Errorf("parseOptsFromConfig: GitLabHosts = %v, want [gitlab.corp.com]", opts.GitLabHosts)
	}
}

func TestParseOptsFromProjectConfig_IncludesAzureHosts(t *testing.T) {
	cfg := &config.ProjectConfig{
		GitLabHosts: []string{"gitlab.corp.com"},
		AzureHosts:  []string{"azuredevops.corp.com"},
	}
	opts := parseOptsFromProjectConfig(cfg)
	if len(opts.AzureHosts) != 1 || opts.AzureHosts[0] != "azuredevops.corp.com" {
		t.Errorf("parseOptsFromProjectConfig: AzureHosts = %v, want [azuredevops.corp.com]", opts.AzureHosts)
	}
}

func TestConfigFromProjectRuntime_IncludesAzureHosts(t *testing.T) {
	runtime := &projectRuntime{
		sourcePath:       "/tmp/skills",
		agentsSourcePath: "/tmp/agents",
		config: &config.ProjectConfig{
			GitLabHosts: []string{"gitlab.corp.com"},
			AzureHosts:  []string{"azuredevops.corp.com"},
			Ignore:      []string{"tmp/"},
		},
	}
	cfg := configFromProjectRuntime(runtime)
	if len(cfg.Ignore) != 1 || cfg.Ignore[0] != "tmp/" {
		t.Fatalf("configFromProjectRuntime dropped Ignore: %v", cfg.Ignore)
	}
	opts := parseOptsFromConfig(cfg)
	source, err := install.ParseSourceWithOptions(
		"https://azuredevops.corp.com/Org/Project/_git/Repo", opts)
	if err != nil {
		t.Fatalf("ParseSourceWithOptions error: %v", err)
	}
	wantURL := "https://azuredevops.corp.com/Org/Project/_git/Repo"
	if source.CloneURL != wantURL {
		t.Errorf("CloneURL = %q, want %q (configFromProjectRuntime dropped AzureHosts)", source.CloneURL, wantURL)
	}
}

func TestFilterSkillsByName_ExactMatch(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "figma", Path: "figma"},
		{Name: "pdf", Path: "pdf"},
		{Name: "github-actions", Path: "github-actions"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"pdf"})
	if len(notFound) > 0 {
		t.Errorf("unexpected notFound: %v", notFound)
	}
	if len(matched) != 1 || matched[0].Name != "pdf" {
		t.Errorf("expected [pdf], got %v", matched)
	}
}

func TestFilterSkillsByName_FuzzyMatchSingle(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "figma", Path: "figma"},
		{Name: "pdf", Path: "pdf"},
		{Name: "github-actions", Path: "github-actions"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"fig"})
	if len(notFound) > 0 {
		t.Errorf("unexpected notFound: %v", notFound)
	}
	if len(matched) != 1 || matched[0].Name != "figma" {
		t.Errorf("expected fuzzy match [figma], got %v", matched)
	}
}

func TestFilterSkillsByName_FuzzyMatchAmbiguous(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "github-actions", Path: "github-actions"},
		{Name: "github-pr", Path: "github-pr"},
		{Name: "pdf", Path: "pdf"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"github"})
	if len(matched) != 0 {
		t.Errorf("expected no match for ambiguous query, got %v", matched)
	}
	if len(notFound) != 1 {
		t.Fatalf("expected 1 notFound, got %d", len(notFound))
	}
	if notFound[0] == "github" {
		t.Error("notFound should contain 'did you mean' suggestions, got plain name")
	}
}

func TestFilterSkillsByName_NotFound(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "figma", Path: "figma"},
		{Name: "pdf", Path: "pdf"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"zzzzz"})
	if len(matched) != 0 {
		t.Errorf("expected no matches, got %v", matched)
	}
	if len(notFound) != 1 || notFound[0] != "zzzzz" {
		t.Errorf("expected notFound=[zzzzz], got %v", notFound)
	}
}

func TestFilterSkillsByName_ExactTakesPriority(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "fig", Path: "fig"},
		{Name: "figma", Path: "figma"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"fig"})
	if len(notFound) > 0 {
		t.Errorf("unexpected notFound: %v", notFound)
	}
	if len(matched) != 1 || matched[0].Name != "fig" {
		t.Errorf("exact match should take priority, got %v", matched)
	}
}

// --- Glob matching tests ---

func TestFilterSkillsByName_GlobWildcard(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "core-auth", Path: "core-auth"},
		{Name: "core-db", Path: "core-db"},
		{Name: "utils", Path: "utils"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"core-*"})
	if len(notFound) > 0 {
		t.Errorf("unexpected notFound: %v", notFound)
	}
	if len(matched) != 2 {
		t.Fatalf("expected 2 glob matches, got %d: %v", len(matched), matched)
	}
	names := map[string]bool{}
	for _, m := range matched {
		names[m.Name] = true
	}
	if !names["core-auth"] || !names["core-db"] {
		t.Errorf("expected core-auth and core-db, got %v", matched)
	}
}

func TestFilterSkillsByName_GlobQuestionMark(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "test-a", Path: "test-a"},
		{Name: "test-b", Path: "test-b"},
		{Name: "test-ab", Path: "test-ab"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"test-?"})
	if len(notFound) > 0 {
		t.Errorf("unexpected notFound: %v", notFound)
	}
	if len(matched) != 2 {
		t.Fatalf("expected 2 matches (test-a, test-b), got %d", len(matched))
	}
}

func TestFilterSkillsByName_GlobCaseInsensitive(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "Core-Auth", Path: "Core-Auth"},
		{Name: "core-db", Path: "core-db"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"core-*"})
	if len(notFound) > 0 {
		t.Errorf("unexpected notFound: %v", notFound)
	}
	if len(matched) != 2 {
		t.Fatalf("expected 2 case-insensitive glob matches, got %d", len(matched))
	}
}

func TestFilterSkillsByName_GlobNoMatch(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "figma", Path: "figma"},
		{Name: "pdf", Path: "pdf"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"core-*"})
	if len(matched) != 0 {
		t.Errorf("expected no matches, got %v", matched)
	}
	if len(notFound) != 1 || notFound[0] != "core-*" {
		t.Errorf("expected notFound=[core-*], got %v", notFound)
	}
}

func TestFilterSkillsByName_GlobStarAll(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "a", Path: "a"},
		{Name: "b", Path: "b"},
	}

	matched, notFound := filterSkillsByName(skills, []string{"*"})
	if len(notFound) > 0 {
		t.Errorf("unexpected notFound: %v", notFound)
	}
	if len(matched) != 2 {
		t.Errorf("glob '*' should match all skills, got %d", len(matched))
	}
}

func TestFilterSkillsByName_ExactTakesPriorityOverGlob(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "core-*", Path: "core-*"},
		{Name: "core-auth", Path: "core-auth"},
	}

	// If a skill is literally named "core-*", exact match wins
	matched, notFound := filterSkillsByName(skills, []string{"core-*"})
	if len(notFound) > 0 {
		t.Errorf("unexpected notFound: %v", notFound)
	}
	if len(matched) != 1 || matched[0].Name != "core-*" {
		t.Errorf("exact match should take priority over glob, got %v", matched)
	}
}

// Folders can hold different skills with the same name, so -s does not choose
// between them (#1575). The path rule is the one search uses.
func TestSelectSkills_SharedName(t *testing.T) {
	two := []install.SkillInfo{{Name: "lint", Path: "frontend/lint"}, {Name: "lint", Path: "backend/lint"}, {Name: "pdf", Path: "pdf"}}
	flat := []install.SkillInfo{{Name: "lint", Path: "backend/lint"}, {Name: "lint", Path: "lint"}, {Name: "lint", Path: "web/lint"}}
	const advice = "2 skills are called lint: frontend/lint, backend/lint\nPick one by its path, such as -s frontend/lint"
	for _, tc := range []struct {
		label  string
		skills []install.SkillInfo
		names  []string
		want   string // path of the pick
		err    string
	}{
		{"shared", two, []string{"lint"}, "", advice},
		{"shared, beside one that is found", two, []string{"pdf", "lint"}, "", advice},
		{"by path", two, []string{"backend/lint"}, "backend/lint", ""},
		{"one at exactly that path", flat, []string{"lint"}, "lint", ""},
		{"part of a shared name", two, []string{"lin"}, "", "lin (did you mean: frontend/lint, backend/lint?)"},
		{"root and a folder", []install.SkillInfo{{Name: "lint", Path: "."}, {Name: "lint", Path: "a b/lint"}}, []string{"lint"}, "", "such as -s ."},
		{"path with a space", []install.SkillInfo{{Name: "lint", Path: "a b/lint"}, {Name: "lint", Path: "c/lint"}}, []string{"lint"}, "", "-s " + shellArg("a b/lint")},
		{"path that can be a name", []install.SkillInfo{{Name: "lint", Path: "tools"}, {Name: "lint", Path: "x/lint"}}, []string{"lint"}, "", "such as -s x/lint"},
		{"no root skill", []install.SkillInfo{{Name: "next.js", Path: "a/next.js"}}, []string{"."}, "", "not found: ."},
	} {
		got, err := selectSkills(tc.skills, install.InstallOptions{Skills: tc.names})
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("%s: err = %v, want %q", tc.label, err, tc.err)
			}
			continue
		}
		if err != nil || len(got) != 1 || got[0].Path != tc.want {
			t.Errorf("%s: got %v, err %v, want %s", tc.label, got, err, tc.want)
		}
	}
}

// --- applyExclude glob tests ---

func TestRepeatedInstallAndInitFlags(t *testing.T) {
	s, _, err := parseInstallArgs([]string{"owner/repo", "-s", "one,two", "--skill", "three", "--exclude", "x", "--exclude", "y,z"})
	if err != nil || strings.Join(s.opts.Skills, ",") != "one,two,three" || strings.Join(s.opts.Exclude, ",") != "x,y,z" {
		t.Errorf("skill filters: %+v %v", s, err)
	}
	a, _, err := parseInstallArgs([]string{"owner/repo", "-a", "one", "--agent", "two,three"})
	if err != nil || strings.Join(a.opts.AgentNames, ",") != "one,two,three" {
		t.Errorf("agents: %+v %v", a, err)
	}
	args := []string{"--targets", "claude,codex", "--targets", "codex,cursor"}
	g, err := parseInitArgs(args)
	if err != nil || g.targetsArg != "claude,codex,cursor" {
		t.Errorf("global: %+v %v", g, err)
	}
	p, _, err := parseProjectInitArgs(args)
	if err != nil || strings.Join(p.targets, ",") != "claude,codex,cursor" {
		t.Errorf("project: %+v %v", p, err)
	}
}

func TestOverlappingSkillSelectors(t *testing.T) {
	skills := []install.SkillInfo{{Name: "foo", Path: "tools/foo"}}
	got, missing := filterSkillsByName(skills, []string{"foo", "fo*", "oo"})
	if len(missing) > 0 || len(got) != 1 || got[0] != skills[0] {
		t.Fatalf("got %v, missing %v", got, missing)
	}
}

// A skill named like a pattern is excluded alone.
func TestApplyExclude_ExactNameWins(t *testing.T) {
	skills := []install.SkillInfo{{Name: "b[2]"}, {Name: "b2"}, {Name: "c3"}}
	for _, tc := range []struct {
		selected      []install.SkillInfo
		exclude, left string
		unmatched     string
	}{
		{skills, "b[2]", "b2, c3", ""},
		{skills, "b[2],c?", "b2", ""},
		{skills, "B?,c?", "b[2]", ""},
		{skills, "B2,B2", "b[2], b2, c3", "B2"},      // a plain name is matched as written
		{skills, "./b[2]", "b[2], b2, c3", "./b[2]"}, // like ./b2, a path is not a name
		{skills[1:], "b[2]", "b2, c3", "b[2]"},       // --skill left b[2] out
	} {
		var summary installLogSummary
		filtered := summary.applyExclude(tc.selected, skills, strings.Split(tc.exclude, ","))
		if got := skillNames(filtered); got != tc.left {
			t.Errorf("--exclude %s left %s, want %s", tc.exclude, got, tc.left)
		}
		want := "--exclude matched no selected skills: " + tc.unmatched
		if got := strings.Join(summary.Warnings, ""); got != want && (got != "" || tc.unmatched != "") {
			t.Errorf("--exclude %s: warnings = %q", tc.exclude, summary.Warnings)
		}
	}
}

func TestApplyExclude_GlobPattern(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "keep-a", Path: "keep-a"},
		{Name: "test-one", Path: "test-one"},
		{Name: "test-two", Path: "test-two"},
	}

	filtered := new(installLogSummary).applyExclude(skills, skills, []string{"test-*"})
	if len(filtered) != 1 {
		t.Fatalf("expected 1 remaining skill, got %d: %v", len(filtered), filtered)
	}
	if filtered[0].Name != "keep-a" {
		t.Errorf("expected keep-a, got %s", filtered[0].Name)
	}
}

func TestApplyExclude_MixedExactAndGlob(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "keep", Path: "keep"},
		{Name: "drop-a", Path: "drop-a"},
		{Name: "drop-b", Path: "drop-b"},
		{Name: "extra", Path: "extra"},
	}

	filtered := new(installLogSummary).applyExclude(skills, skills, []string{"extra", "drop-*"})
	if len(filtered) != 1 {
		t.Fatalf("expected 1 remaining skill, got %d: %v", len(filtered), filtered)
	}
	if filtered[0].Name != "keep" {
		t.Errorf("expected keep, got %s", filtered[0].Name)
	}
}

// --- isGlobPattern / matchGlob tests ---

func TestIsGlobPattern(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"core-*", true},
		{"test-?", true},
		{"[abc]", true},
		{"plain-name", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := isGlobPattern(tt.input); got != tt.want {
			t.Errorf("isGlobPattern(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestMatchGlob(t *testing.T) {
	tests := []struct {
		pattern, name string
		want          bool
	}{
		{"core-*", "core-auth", true},
		{"core-*", "CORE-AUTH", true},
		{"CORE-*", "core-auth", true},
		{"test-?", "test-a", true},
		{"test-?", "test-ab", false},
		{"*", "anything", true},
		{"no-match", "something", false},
	}
	for _, tt := range tests {
		if got := matchGlob(tt.pattern, tt.name); got != tt.want {
			t.Errorf("matchGlob(%q, %q) = %v, want %v", tt.pattern, tt.name, got, tt.want)
		}
	}
}

func TestNormalizeInstallAuditThreshold(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "critical", want: "CRITICAL"},
		{in: "high", want: "HIGH"},
		{in: "medium", want: "MEDIUM"},
		{in: "low", want: "LOW"},
		{in: "info", want: "INFO"},
		{in: "c", want: "CRITICAL"},
		{in: "h", want: "HIGH"},
		{in: "m", want: "MEDIUM"},
		{in: "l", want: "LOW"},
		{in: "i", want: "INFO"},
		{in: "crit", want: "CRITICAL"},
		{in: "med", want: "MEDIUM"},
		{in: "x", wantErr: true},
	}

	for _, tt := range tests {
		got, err := normalizeInstallAuditThreshold(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Fatalf("normalizeInstallAuditThreshold(%q) expected error", tt.in)
			}
			if !strings.Contains(err.Error(), "invalid audit threshold") {
				t.Fatalf("normalizeInstallAuditThreshold(%q) error mismatch: %v", tt.in, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("normalizeInstallAuditThreshold(%q) unexpected error: %v", tt.in, err)
		}
		if got != tt.want {
			t.Fatalf("normalizeInstallAuditThreshold(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParseInstallArgs_FrozenRefusals(t *testing.T) {
	for _, args := range [][]string{
		{"--frozen", "--dry-run"},
		{"--frozen", "--force"},
		{"--frozen", "owner/repo"},
	} {
		if _, _, err := parseInstallArgs(args); err == nil || !strings.Contains(err.Error(), "--frozen") {
			t.Errorf("parseInstallArgs(%v) error = %v, want a --frozen usage error", args, err)
		}
	}
}

func TestParseInstallArgs_AgentWithKindSkillRefused(t *testing.T) {
	for _, args := range [][]string{
		{"owner/repo", "--kind", "skill", "-a", "tutor"},
		{"owner/repo", "-a", "tutor", "--kind", "skill"},
	} {
		if _, _, err := parseInstallArgs(args); err == nil || !strings.Contains(err.Error(), "--kind skill") {
			t.Errorf("parseInstallArgs(%v) error = %v, want a refusal", args, err)
		}
	}
}

func TestParseInstallArgs_IntoTrailingSlash(t *testing.T) {
	valid := []struct {
		name string
		args []string
		want string
	}{
		{"single trailing slash", []string{"./a", "--into", "fe/"}, "fe"},
		{"equals form trailing slash", []string{"./a", "--into=fe/"}, "fe"},
		{"nested trailing slash", []string{"./a", "--into", "fe/ui/"}, "fe/ui"},
		{"multiple trailing slashes", []string{"./a", "--into", "fe///"}, "fe"},
		{"no trailing slash unchanged", []string{"./a", "--into", "fe/ui"}, "fe/ui"},
	}
	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			parsed, showHelp, err := parseInstallArgs(tt.args)
			if err != nil {
				t.Fatalf("parseInstallArgs(%v) unexpected error: %v", tt.args, err)
			}
			if showHelp {
				t.Fatalf("parseInstallArgs(%v) unexpectedly requested help", tt.args)
			}
			if parsed.opts.Into != tt.want {
				t.Errorf("Into = %q, want %q", parsed.opts.Into, tt.want)
			}
		})
	}

	invalid := []struct {
		name        string
		into        string
		errContains string
	}{
		{"root slash", "/", "must be relative"},
		{"double root slash", "//", "must be relative"},
		{"leading slash with trailing", "/fe/", "must be relative"},
		{"leading backslash", `\fe`, "must be relative"},
		{"interior empty segment", "fe//ui/", "invalid segment"},
		{"dot with trailing slash", "./", "invalid segment"},
		{"parent traversal with trailing slash", "../fe/", "invalid segment"},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := parseInstallArgs([]string{"./a", "--into", tt.into})
			if err == nil {
				t.Fatalf("parseInstallArgs(--into %q) expected error", tt.into)
			}
			if !strings.Contains(err.Error(), tt.errContains) {
				t.Errorf("parseInstallArgs(--into %q) error = %v, want containing %q", tt.into, err, tt.errContains)
			}
		})
	}
}

func TestNormalizeAuditGroup(t *testing.T) {
	tests := []struct {
		in        string
		want      string
		wantExact bool
	}{
		{"fe", "fe", false},
		{"fe/", "fe", true},
		{"fe///", "fe", true},
		{`fe\`, "fe", true},
		{"fe/ui", "fe/ui", true},
		{"fe/ui/", "fe/ui", true},
		{`fe\ui\`, "fe/ui", true},
		{"fe__ui", "fe__ui", false},
		{"fe__ui/", "fe__ui", true},
		{"_team/", "_team", true},
		{"/", "", true},
		{"///", "", true},
		{"", "", false},
		{"/fe/", "/fe", true},
		{"fe//ui/", "fe//ui", true},
	}
	for _, tt := range tests {
		got := normalizeAuditGroup(tt.in)
		if got.prefix != tt.want || got.exact != tt.wantExact {
			t.Errorf("normalizeAuditGroup(%q) = %+v, want {prefix:%q exact:%v}", tt.in, got, tt.want, tt.wantExact)
		}
	}

	nested := auditSkillRef{name: "fe__ui__button", rel: "fe/ui/button"}
	decoy := auditSkillRef{name: "fe__ui__decoy", rel: "fe__ui/decoy"}
	if !normalizeAuditGroup("fe").matches(nested) || !normalizeAuditGroup("fe").matches(decoy) {
		t.Error("bare selector fe should preserve legacy flat-prefix matching")
	}
	if !normalizeAuditGroup("fe/").matches(nested) || normalizeAuditGroup("fe/").matches(decoy) {
		t.Error("explicit directory selector fe/ should match only skills under fe/")
	}
	if !normalizeAuditGroup("fe__ui").matches(nested) {
		t.Error("legacy flat selector fe__ui should match fe/ui/button")
	}
	if !normalizeAuditGroup("fe__ui/").matches(decoy) || normalizeAuditGroup("fe__ui/").matches(nested) {
		t.Error("explicit directory selector fe__ui/ should match only fe__ui/decoy")
	}
	if !normalizeAuditGroup("fe/ui/").matches(nested) || normalizeAuditGroup("fe/ui/").matches(decoy) {
		t.Error("explicit directory selector fe/ui/ should match only fe/ui/button")
	}
}

// A hub made from installed skills names a skill by its path (#2304). Whatever
// a name, a pattern or part of a name already finds stays as it was.
func TestFilterSkillsByName_Path(t *testing.T) {
	skills := []install.SkillInfo{
		{Name: "docx", Path: "a/docx"}, {Name: "docx", Path: "b/docx"},
		{Name: "review", Path: "skill"}, {Name: "my-skill", Path: "a/my-skill"},
		{Name: "b2", Path: "a/b2"}, {Name: "b[2]", Path: "a/b[2]"},
		{Name: "root", Path: "."}, {Name: "vue.js", Path: "a/vue.js"},
	}
	for _, tc := range []struct{ name, want string }{
		{".", "."},
		{"a/docx", "a/docx"},
		{"b/docx", "b/docx"},
		{"a/b[2]", "a/b[2]"},
		{"skill", "a/my-skill"},
		{"a/none", ""},
		{"a/*", ""},
	} {
		got, missing := filterSkillsByName(skills, []string{tc.name})
		if tc.want == "" {
			if len(got) != 0 || len(missing) != 1 {
				t.Errorf("%s: got %v, missing %v", tc.name, got, missing)
			}
			continue
		}
		if len(got) != 1 || got[0].Path != tc.want || len(missing) != 0 {
			t.Errorf("%s: got %v, missing %v, want %s", tc.name, got, missing, tc.want)
		}
	}
}
