package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// Units a skill listing limit, its native setting and skills.listing_budget
// are expressed in.
const (
	ListingUnitFraction = "fraction" // share of the model's context window
	ListingUnitTokens   = "tokens"
	ListingUnitChars    = "chars"
)

// skillListingSpec is a target's skill_listing entry in targets.yaml: the
// documented default limit of the listing of skill names and descriptions the
// runtime shows the model every turn. Exactly one of Fraction, Chars and Tokens
// is set.
type skillListingSpec struct {
	Fraction float64 `yaml:"fraction,omitempty"`
	// Window is the context window, in tokens, at which Fraction is compared.
	// The runtime scales such a limit with the model, so this is the window its
	// current models run with, and the comparison names it.
	Window int `yaml:"window,omitempty"`
	// CharsPerToken is set for a runtime that turns its share of the window
	// into a number of characters: how many it takes for one token.
	CharsPerToken int `yaml:"chars_per_token,omitempty"`
	Chars         int `yaml:"chars,omitempty"`
	Tokens        int `yaml:"tokens,omitempty"`
	// DescriptionCap is the length, in characters, past which the runtime cuts
	// one description.
	DescriptionCap int `yaml:"description_cap,omitempty"`
	// Shared marks a limit the skills share with other entries (MCP tools, subagents).
	Shared bool `yaml:"shared,omitempty"`
	// HidesManualOnly marks a runtime that leaves a skill with
	// disable-model-invocation: true out of the listing.
	HidesManualOnly bool `yaml:"hides_manual_only,omitempty"`
	// Reader names the program whose limit this is, when several programs
	// read the target's folder, such as VS Code for the copilot target.
	Reader string `yaml:"reader,omitempty"`
	// Others says how the other programs reading the folder list skills.
	Others string `yaml:"others,omitempty"`
	// SameAs names the Agent whose limit and setting apply, for a target
	// whose folder that Agent reads as its own, such as universal for Codex.
	// Reader and Others stay the target's own.
	SameAs string `yaml:"same_as,omitempty"`
	// Overflow says what the runtime does when the listing is over the limit.
	Overflow string `yaml:"overflow"`
	// Setting is the runtime's own key for the limit, when it documents one.
	Setting *listingSettingSpec `yaml:"setting,omitempty"`
}

type listingSettingSpec struct {
	// File is relative to the Agent's config directory (config_dir).
	File string `yaml:"file"`
	// Key is the dotted path of the key inside File.
	Key  string  `yaml:"key"`
	Unit string  `yaml:"unit"`
	Max  float64 `yaml:"max,omitempty"`
}

// ListingSetting is an Agent's native key for its skill listing limit.
type ListingSetting struct {
	File string // absolute path of the Agent's configuration file
	Key  string // dotted path inside File
	Unit string // ListingUnitFraction or ListingUnitTokens
	Max  float64
	// FollowsEnv marks a File chosen by the Agent's environment variable
	// (CLAUDE_CONFIG_DIR, CODEX_HOME) rather than an account's config_dir, so
	// a sync run with the variable and one run without it name different files.
	FollowsEnv bool
}

// SkillListing is the effective skill listing limit of one target.
type SkillListing struct {
	// Agent is the Agent whose limit applies.
	Agent string
	// Via is the built-in target whose folder Agent reads as its own, such as
	// universal for Codex; empty when the target is Agent's own.
	Via string
	// Unit is what Limit, a listing's size and skills.listing_budget are
	// measured in: the native setting's unit when the Agent has one, else the
	// default's. LimitIn says what a share of the window is compared in.
	Unit string
	// Window is the context window a share of it is compared at, and
	// CharsPerToken the characters the Agent takes for one of its tokens, 0
	// when the Agent measures its listing in tokens.
	Window        int
	CharsPerToken int
	// Limit is the default limit, or the target's skills.listing_budget, in Unit.
	Limit float64
	// Default is the Agent's default limit in Unit, which applies when neither
	// a budget nor the Agent's own setting does.
	Default float64
	// DescriptionCapChars is the per-description cap, 0 when there is none.
	DescriptionCapChars int
	Shared              bool
	// HidesManualOnly reports that the Agent lists no skill with
	// disable-model-invocation: true, so such a skill does not count.
	HidesManualOnly bool
	Overflow        string
	// Reader is the program whose limit this is when several read the
	// folder, and Others how the rest list skills; both empty otherwise.
	Reader string
	Others string
	// Custom reports a limit set by the target's skills.listing_budget.
	Custom bool
	// Budget is the target's skills.listing_budget, nil when it is not set.
	Budget *float64
	// Setting is the Agent's native key, nil when it has none.
	Setting *ListingSetting
}

// LimitIn returns the limit in the unit a listing is measured in. A share of
// the window is taken at Window, in the Agent's characters or in tokens.
func (s SkillListing) LimitIn(limit float64) (float64, string) {
	switch s.Unit {
	case ListingUnitFraction:
		share := limit * float64(s.Window)
		if s.CharsPerToken > 0 {
			return math.Round(share * float64(s.CharsPerToken)), ListingUnitChars
		}
		return math.Round(share), ListingUnitTokens
	default:
		return limit, s.Unit
	}
}

// listingConfigDirEnv names the variable that moves an Agent's own config
// directory, for the Agents whose listing setting lives there.
var listingConfigDirEnv = map[string]string{"claude": "CLAUDE_CONFIG_DIR", "codex": "CODEX_HOME"}

// TargetSkillListing returns the skill listing limit of a configured target:
// the built-in default of its Agent, or the target's skills.listing_budget.
// It reports false for targets whose Agent documents no limit. Setting names
// the file the Agent reads for this target: an account's config_dir, the
// directory the Agent's environment variable points at, or the default one.
func TargetSkillListing(name string, tc TargetConfig) (SkillListing, bool) {
	agent := name
	if tc.Agent != "" {
		agent = tc.Agent
	} else if _, tool, ok := SplitProjectTarget(name); ok {
		agent = tool
	}
	spec, via, ok := listingSpec(agent)
	if !ok {
		return SkillListing{}, false
	}
	l := spec.SkillListing
	out := SkillListing{
		Agent:               spec.Name,
		Via:                 via,
		Window:              l.Window,
		CharsPerToken:       l.CharsPerToken,
		DescriptionCapChars: l.DescriptionCap,
		Shared:              l.Shared,
		HidesManualOnly:     l.HidesManualOnly,
		Overflow:            l.Overflow,
		Reader:              l.Reader,
		Others:              l.Others,
	}
	switch {
	case l.Fraction > 0:
		out.Unit, out.Limit = ListingUnitFraction, l.Fraction
	case l.Chars > 0:
		out.Unit, out.Limit = ListingUnitChars, float64(l.Chars)
	default:
		out.Unit, out.Limit = ListingUnitTokens, float64(l.Tokens)
	}
	if l.Setting != nil && spec.ConfigDir != "" {
		dir := normalizeTargetPath(spec.ConfigDir)
		account := tc.Agent != "" && tc.ConfigDir != ""
		if account {
			dir = expandPath(tc.ConfigDir)
		} else if env := strings.TrimSpace(os.Getenv(listingConfigDirEnv[spec.Name])); env != "" {
			if abs, err := filepath.Abs(expandPath(env)); err == nil {
				dir = abs
			}
		}
		out.Setting = &ListingSetting{
			File:       filepath.Join(dir, filepath.FromSlash(l.Setting.File)),
			Key:        l.Setting.Key,
			Unit:       l.Setting.Unit,
			Max:        l.Setting.Max,
			FollowsEnv: !account && listingConfigDirEnv[spec.Name] != "",
		}
		if out.Unit != l.Setting.Unit {
			// The default is documented in another unit than the key, such as
			// Codex's 2% of the window against its token setting.
			out.Limit, _ = out.LimitIn(out.Limit)
			out.Unit = l.Setting.Unit
		}
	}
	out.Default = out.Limit
	if tc.Skills != nil && tc.Skills.ListingBudget != nil {
		v := *tc.Skills.ListingBudget
		out.Custom, out.Budget, out.Limit = true, &v, v
	}
	return out, true
}

// listingSpec returns the target spec whose skill listing limit applies to
// agent: its own, or for a skill_listing with same_as the named Agent's, with
// the target's own Reader and Others. via is then the target's own name.
func listingSpec(agent string) (spec targetSpec, via string, ok bool) {
	spec, ok = globalSpec(agent)
	if !ok || spec.SkillListing == nil {
		return targetSpec{}, "", false
	}
	if spec.SkillListing.SameAs == "" {
		return spec, "", true
	}
	base, ok := globalSpec(spec.SkillListing.SameAs)
	if !ok || base.SkillListing == nil || base.SkillListing.SameAs != "" {
		return targetSpec{}, "", false
	}
	l := *base.SkillListing
	l.Reader, l.Others = spec.SkillListing.Reader, spec.SkillListing.Others
	base.SkillListing = &l
	return base, spec.Name, true
}

// ListingBudgetWarning reports a skills.listing_budget skillshare cannot use,
// because it knows no skill listing limit of the target's Agent. Such a value
// is ignored, so the target still syncs.
func ListingBudgetWarning(name string, tc TargetConfig) string {
	if tc.Skills == nil || tc.Skills.ListingBudget == nil {
		return ""
	}
	if _, ok := TargetSkillListing(name, TargetConfig{Agent: tc.Agent, ConfigDir: tc.ConfigDir}); ok {
		return ""
	}
	return fmt.Sprintf("target %q: skills.listing_budget is ignored, because skillshare knows no skill listing limit for this Agent", name)
}

// ValidateListingBudget checks a skills.listing_budget value against the unit
// and range of the target's Agent. A value for an Agent without a known limit
// is left to ListingBudgetWarning.
func ValidateListingBudget(name string, tc TargetConfig) error {
	if tc.Skills == nil || tc.Skills.ListingBudget == nil {
		return nil
	}
	v := *tc.Skills.ListingBudget
	tc.Skills = nil
	l, ok := TargetSkillListing(name, tc)
	if !ok {
		return nil
	}
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("target %q: skills.listing_budget must be greater than 0", name)
	}
	switch l.Unit {
	case ListingUnitFraction:
		if v > 1 {
			return fmt.Errorf("target %q: skills.listing_budget is a share of the context window for %s and must be at most 1", name, l.Agent)
		}
	default:
		if v != math.Trunc(v) {
			return fmt.Errorf("target %q: skills.listing_budget is a number of %s for %s and must be a whole number", name, l.Unit, l.Agent)
		}
	}
	if l.Setting != nil && l.Setting.Max > 0 && v > l.Setting.Max {
		return fmt.Errorf("target %q: skills.listing_budget must be at most %g for %s", name, l.Setting.Max, l.Agent)
	}
	return nil
}

// DefaultListingSettingFile is the file an Agent reads its listing setting
// from in its default config directory, or "" when it has no such setting. A
// plain target uses it when the Agent's environment variable points at an
// account target's config_dir, so the account keeps its own value.
func DefaultListingSettingFile(agent string) string {
	spec, _, ok := listingSpec(agent)
	if !ok || spec.SkillListing.Setting == nil || spec.ConfigDir == "" {
		return ""
	}
	return filepath.Join(normalizeTargetPath(spec.ConfigDir), filepath.FromSlash(spec.SkillListing.Setting.File))
}
