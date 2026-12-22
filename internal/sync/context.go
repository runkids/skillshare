package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"skillshare/internal/tokens"
	"skillshare/internal/utils"
)

// EstimateTokens approximates how many tokens s costs; see tokens.Estimate.
func EstimateTokens(s string) int { return tokens.Estimate(s) }

// skillContext is the context cost of one SKILL.md: the always-loaded layer
// (name + description) and the on-demand layer (body after the frontmatter).
type skillContext struct {
	Name        string
	Description string
	DescChars   int // rune count of name + description
	BodyChars   int // rune count of body after frontmatter
	BodyLines   int // line count of body after frontmatter
	DescTokens  int
	BodyTokens  int
	// ManualOnly mirrors disable-model-invocation: true, which keeps an
	// Agent such as Claude Code from listing the skill.
	ManualOnly bool
}

// CalcSkillContext reads a skill's SKILL.md once and returns rune counts for:
//   - descChars: name + description (always loaded into context for skill matching)
//   - bodyChars: everything after the frontmatter closing --- (loaded on demand)
//
// Returns (0, 0, nil) if SKILL.md does not exist or is empty.
func CalcSkillContext(skillPath string) (descChars, bodyChars int, description string, err error) {
	skillFile := filepath.Join(skillPath, "SKILL.md")
	content, err := os.ReadFile(skillFile)
	if err != nil {
		return 0, 0, "", nil
	}
	sc, _ := calcContextFromContent(content)
	return sc.DescChars, sc.BodyChars, sc.Description, nil
}

// calcContextFromContent parses frontmatter name+description and body from
// pre-read SKILL.md content, returning rune and token counts for each layer.
// yamlErr is non-nil when the frontmatter YAML between --- delimiters cannot
// be parsed; body metrics are still valid in that case.
func calcContextFromContent(content []byte) (sc skillContext, yamlErr error) {
	s := utils.TrimBOM(string(content))
	if len(s) == 0 {
		return sc, nil
	}

	// Find frontmatter boundaries (between --- delimiters)
	trimmed := strings.TrimSpace(s)
	if !strings.HasPrefix(trimmed, "---") {
		// No frontmatter — entire content is body
		body := strings.TrimSpace(s)
		sc.BodyChars = utf8.RuneCountInString(body)
		sc.BodyLines = countLines(body)
		sc.BodyTokens = EstimateTokens(body)
		return sc, nil
	}

	// Find closing ---
	rest := trimmed[3:] // skip opening ---
	rest = strings.TrimLeft(rest, " \t")
	if len(rest) > 0 && rest[0] == '\n' {
		rest = rest[1:]
	} else if len(rest) > 1 && rest[0] == '\r' && rest[1] == '\n' {
		rest = rest[2:]
	}

	closingIdx := strings.Index(rest, "\n---")
	if closingIdx < 0 {
		// Malformed frontmatter — no closing ---
		return sc, nil
	}

	fmRaw := rest[:closingIdx]
	body := strings.TrimSpace(rest[closingIdx+4:]) // skip \n---

	// Parse name and description from frontmatter YAML
	var fm struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
		// any, so a quoted "true" reads the same as the boolean.
		DisableModelInvocation any `yaml:"disable-model-invocation"`
	}
	yamlErr = yaml.Unmarshal([]byte(fmRaw), &fm)

	sc.Name = fm.Name
	sc.Description = fm.Description
	sc.ManualOnly = fm.DisableModelInvocation != nil && strings.EqualFold(strings.TrimSpace(fmt.Sprint(fm.DisableModelInvocation)), "true")
	sc.DescChars, sc.DescTokens = listingCost(sc.Name, sc.Description)
	sc.BodyChars = utf8.RuneCountInString(body)
	sc.BodyLines = countLines(body)
	sc.BodyTokens = EstimateTokens(body)
	return sc, yamlErr
}

func listingCost(name, description string) (chars, tokens int) {
	listing := name
	if description != "" {
		listing += " " + description
	}
	return utf8.RuneCountInString(listing), EstimateTokens(listing)
}

// countLines is how many lines s spans; an empty s has none.
func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}
