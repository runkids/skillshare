package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	xansi "github.com/charmbracelet/x/ansi"

	"skillshare/internal/listing"
	ssync "skillshare/internal/sync"
)

func TestComputeThresholds(t *testing.T) {
	tests := []struct {
		name     string
		tokens   []int
		wantLow  int
		wantHigh int
	}{
		{"single", []int{100}, 100, 100},
		{"two", []int{10, 90}, 10, 90},
		{"four even", []int{10, 20, 30, 40}, 20, 40},
		{"empty", []int{}, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			low, high := computeThresholds(tt.tokens)
			if low != tt.wantLow {
				t.Errorf("low: got %d, want %d", low, tt.wantLow)
			}
			if high != tt.wantHigh {
				t.Errorf("high: got %d, want %d", high, tt.wantHigh)
			}
		})
	}
}

func TestTokenColor(t *testing.T) {
	tests := []struct {
		tokens    int
		low, high int
		wantColor string
	}{
		{100, 20, 80, "1"},
		{50, 20, 80, "3"},
		{10, 20, 80, "2"},
		{80, 20, 80, "1"},
		{20, 20, 80, "3"},
	}
	for _, tt := range tests {
		color := tokenColorCode(tt.tokens, tt.low, tt.high)
		if color != tt.wantColor {
			t.Errorf("tokenColorCode(%d, %d, %d) = %q, want %q",
				tt.tokens, tt.low, tt.high, color, tt.wantColor)
		}
	}
}

func TestRenderBar(t *testing.T) {
	bar := renderTokenBar(50, 100, 10)
	if len([]rune(bar)) != 5 {
		t.Errorf("bar length: got %d, want 5", len([]rune(bar)))
	}
	bar = renderTokenBar(0, 100, 10)
	if bar != "" {
		t.Errorf("0 tokens bar: got %q, want empty", bar)
	}
	bar = renderTokenBar(50, 0, 10)
	if bar != "" {
		t.Errorf("maxTokens 0: got %q, want empty", bar)
	}
}

func TestCycleSort(t *testing.T) {
	delegate := analyzeSkillDelegate{}
	l := list.New(nil, delegate, 80, 20)
	m := &analyzeTUIModel{
		sortBy:  "tokens",
		sortAsc: false,
		list:    l,
	}

	m.cycleSort()
	if m.sortBy != "tokens" || !m.sortAsc {
		t.Errorf("step 1: got %s/%v", m.sortBy, m.sortAsc)
	}

	m.cycleSort()
	if m.sortBy != "name" || !m.sortAsc {
		t.Errorf("step 2: got %s/%v", m.sortBy, m.sortAsc)
	}

	m.cycleSort()
	if m.sortBy != "name" || m.sortAsc {
		t.Errorf("step 3: got %s/%v", m.sortBy, m.sortAsc)
	}

	m.cycleSort()
	if m.sortBy != "tokens" || m.sortAsc {
		t.Errorf("step 4: got %s/%v", m.sortBy, m.sortAsc)
	}
}

func TestSwitchTarget(t *testing.T) {
	delegate := analyzeSkillDelegate{}
	l := list.New(nil, delegate, 80, 20)
	m := &analyzeTUIModel{
		list:   l,
		sortBy: "tokens",
		groups: []analyzeTargetGroup{
			{
				entry: analyzeTargetEntry{
					Name:       "claude",
					SkillCount: 2,
					Skills: []analyzeSkillEntry{
						{Name: "big", DescriptionChars: 400, DescriptionTokens: 100, description: "big skill"},
						{Name: "small", DescriptionChars: 40, DescriptionTokens: 10, description: "small"},
					},
				},
				names: []string{"claude"},
			},
			{
				entry: analyzeTargetEntry{
					Name:       "cursor",
					SkillCount: 1,
					Skills: []analyzeSkillEntry{
						{Name: "only", DescriptionChars: 200, DescriptionTokens: 50, description: "only skill"},
					},
				},
				names: []string{"cursor"},
			},
		},
		groupIdx: 0,
	}

	m.switchTarget()

	if len(m.allItems) != 2 {
		t.Fatalf("allItems: got %d, want 2", len(m.allItems))
	}
	if m.matchCount != 2 {
		t.Errorf("matchCount: got %d, want 2", m.matchCount)
	}
	if m.thresholdLow == 0 && m.thresholdHigh == 0 {
		t.Error("thresholds not computed")
	}

	m.groupIdx = 1
	m.switchTarget()

	if len(m.allItems) != 1 {
		t.Fatalf("allItems after switch: got %d, want 1", len(m.allItems))
	}
	if m.matchCount != 1 {
		t.Errorf("matchCount after switch: got %d, want 1", m.matchCount)
	}
}

func TestAnalyzeTitleLine_ShowsTokensAndTargetTabs(t *testing.T) {
	m := analyzeTUIModel{
		list:      list.New(nil, analyzeSkillDelegate{}, 80, 20),
		sortBy:    "tokens",
		modeLabel: "global",
		termWidth: 140,
		groups: []analyzeTargetGroup{
			{entry: analyzeTargetEntry{Skills: []analyzeSkillEntry{{Name: "a", DescriptionTokens: 100, BodyTokens: 900}}}, names: []string{"claude", "codex"}},
			{entry: analyzeTargetEntry{Skills: nil}, names: []string{"cursor"}},
		},
	}
	m.switchTarget()

	got := xansi.Strip(m.renderTitleLine())
	for _, want := range []string{"skillshare analyze", "global", "1 skill", "always", "on demand", "claude +1", "cursor"} {
		if !strings.Contains(got, want) {
			t.Errorf("title line %q is missing %q", got, want)
		}
	}
}

func TestAnalyzeNoteLine_NamesAListingOverTheAgentsLimit(t *testing.T) {
	m := analyzeTUIModel{
		list:      list.New(nil, analyzeSkillDelegate{}, 80, 20),
		sortBy:    "tokens",
		termWidth: 200,
		groups: []analyzeTargetGroup{
			{entry: analyzeTargetEntry{Skills: []analyzeSkillEntry{{Name: "a", DescriptionTokens: 100}}}, names: []string{"cursor", "claude"}},
			{entry: analyzeTargetEntry{Skills: nil}, names: []string{"opencode"}},
		},
		listing: map[string][]listing.Warning{"claude": {{
			Target: "claude", Unit: "tokens", Listing: 3000, Limit: 2000,
			Overflow: "lists every skill by name and drops the descriptions of the least-used skills",
		}}},
	}
	m.switchTarget()

	got := xansi.Strip(m.renderBottom())
	for _, want := range []string{"claude: listing ~3,000 tokens", "limit of ~2,000 tokens", "drops the descriptions"} {
		if !strings.Contains(got, want) {
			t.Errorf("note line %q is missing %q", got, want)
		}
	}

	m.groupIdx = 1
	m.switchTarget()
	if got := xansi.Strip(m.renderBottom()); strings.Contains(got, "listing") || !strings.Contains(got, "1 token") {
		t.Errorf("a target under its limit keeps the plain note, got %q", got)
	}

	// codex and universal share one limit: the warning that stands for both shows once.
	shared := listing.Warning{Target: "codex", Agent: "codex", Unit: "tokens", Listing: 5000, Limit: 4000, Overflow: "omits skills", Also: []string{"universal"}}
	m.groups = []analyzeTargetGroup{{entry: analyzeTargetEntry{Skills: []analyzeSkillEntry{{Name: "a", DescriptionTokens: 100}}}, names: []string{"codex", "universal"}}}
	m.listing = map[string][]listing.Warning{"codex": {shared}, "universal": {shared}}
	m.groupIdx = 0
	m.switchTarget()
	if got := xansi.Strip(m.renderBottom()); !strings.Contains(got, "codex: listing ~5,000 tokens") || strings.Contains(got, "more over the limit") {
		t.Errorf("shared limit note = %q", got)
	}
}

func TestAnalyzeO_CyclesTheSort(t *testing.T) {
	m := analyzeTUIModel{list: list.New(nil, analyzeSkillDelegate{}, 80, 20), sortBy: "tokens"}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	if got := next.(analyzeTUIModel); !got.sortAsc {
		t.Fatalf("o should switch to tokens ↑, got %s", got.sortLabel())
	}
}

func TestAnalyzeEnter_OpensTheSkillWithItsLintIssue(t *testing.T) {
	dir := t.TempDir()
	body := "---\nname: tiny\ndescription: Short\n---\n# Tiny skill\n\nDo the thing.\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	m := analyzeTUIModel{
		list:       list.New(nil, analyzeSkillDelegate{}, 80, 20),
		sortBy:     "tokens",
		termWidth:  120,
		termHeight: 30,
		groups: []analyzeTargetGroup{{names: []string{"claude"}, entry: analyzeTargetEntry{Skills: []analyzeSkillEntry{{
			Name: "tiny", path: dir,
			LintIssues: []ssync.LintIssue{{Severity: ssync.LintWarning, Message: "Description is too short (5 chars)"}},
		}}}}},
	}
	m.switchTarget()

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	view := xansi.Strip(next.View())

	for _, want := range []string{"skillshare analyze · tiny · SKILL.md", "description: Short", "Description is too short (5 chars)"} {
		if !strings.Contains(view, want) {
			t.Errorf("view is missing %q:\n%s", want, view)
		}
	}
}
