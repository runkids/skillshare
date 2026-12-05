package listing

import (
	"path/filepath"
	"sort"
	"strconv"

	"skillshare/internal/config"
)

// Skill is what one skill adds to an Agent's listing: its name and
// description, in characters (runes) and estimated tokens.
type Skill struct {
	Chars  int
	Tokens int
}

// Where the limit a Warning compares with comes from.
const (
	LimitDefault = "default"        // the Agent's documented default
	LimitBudget  = "listing_budget" // the target's skills.listing_budget
	LimitAgent   = "agent setting"  // the value in the Agent's own configuration
)

// Warning is a target whose skill listing is over its Agent's limit, so the
// Agent hides some of the descriptions skillshare synced.
type Warning struct {
	Target string `json:"target"`
	Agent  string `json:"agent"`
	// Unit is what Listing and Limit count: "tokens" (estimated) or "chars".
	Unit    string `json:"unit"`
	Listing int    `json:"listing"`
	Limit   int    `json:"limit"`
	// Fraction and Window are set when the limit is a share of the context
	// window, compared at Window tokens.
	Fraction    float64 `json:"fraction,omitempty"`
	Window      int     `json:"window,omitempty"`
	Shared      bool    `json:"shared,omitempty"`
	LimitSource string  `json:"limit_source"`
	Overflow    string  `json:"overflow"`
	// Setting is the Agent's own key for the limit, which skills.listing_budget writes.
	Setting string `json:"setting,omitempty"`
}

// Check compares each target's listing with the limit its Agent applies: the
// target's skills.listing_budget, else the value in the Agent's own setting,
// else the documented default. Agents without a documented limit are left to
// the generic context_budget threshold.
func Check(skills map[string][]Skill, targets map[string]config.TargetConfig) []Warning {
	var warnings []Warning
	for name, list := range skills {
		l, ok := config.TargetSkillListing(name, targets[name])
		if !ok {
			continue
		}
		value, source := l.Limit, LimitDefault
		switch {
		case l.Custom:
			source = LimitBudget
		case l.Setting != nil:
			if v, ok := Current(l.Setting.File, l.Setting.Key); ok {
				value, source = v, LimitAgent
			}
		}
		limit, unit := l.LimitIn(value)
		used := Measure(list, unit, l.DescriptionCapChars)
		if limit <= 0 || float64(used) <= limit {
			continue
		}
		w := Warning{
			Target:      name,
			Agent:       l.Agent,
			Unit:        unit,
			Listing:     used,
			Limit:       int(limit),
			Shared:      l.Shared,
			LimitSource: source,
			Overflow:    l.Overflow,
		}
		if l.Unit == config.ListingUnitFraction {
			w.Fraction, w.Window = value, config.ListingReferenceWindow
		}
		if l.Setting != nil {
			w.Setting = l.Setting.Key
		}
		warnings = append(warnings, w)
	}
	sort.Slice(warnings, func(i, j int) bool { return warnings[i].Target < warnings[j].Target })
	return warnings
}

// Measure sums a listing in unit ("chars" or "tokens"), counting each entry
// only up to the Agent's per-description cap in characters.
func Measure(list []Skill, unit string, capChars int) int {
	total := 0
	for _, s := range list {
		chars, tokens := s.Chars, s.Tokens
		if capChars > 0 && chars > capChars {
			tokens = tokens * capChars / chars
			chars = capChars
		}
		if unit == config.ListingUnitChars {
			total += chars
		} else {
			total += tokens
		}
	}
	return total
}

// Current reads the numeric value of an Agent's native key, reporting false
// when the file, the key or a number is missing.
func Current(file, key string) (float64, bool) {
	data, _, err := readFile(file)
	if err != nil {
		return 0, false
	}
	text, present, err := currentValue(file, data, key)
	if err != nil || !present {
		return 0, false
	}
	v, err := strconv.ParseFloat(text, 64)
	return v, err == nil
}

// Wants lists, per target whose Agent has a native listing key, the value its
// skills.listing_budget asks for. A target sync skips for invalid settings
// keeps its key as it is. Project targets never write the Agent's user-wide
// configuration. When the Agent's environment variable points a plain target
// at an account target's config_dir, the plain target uses the Agent's default
// directory, so the account keeps its own value.
func Wants(targets map[string]config.TargetConfig, invalid map[string]error) []Want {
	names := make([]string, 0, len(targets))
	for name := range targets {
		names = append(names, name)
	}
	sort.Strings(names)
	accountFiles := map[string]bool{}
	for _, name := range names {
		tc := targets[name]
		if tc.Agent == "" || tc.ProjectRoot() != "" {
			continue
		}
		if l, ok := config.TargetSkillListing(name, tc); ok && l.Setting != nil {
			accountFiles[filepath.Clean(l.Setting.File)] = true
		}
	}
	var wants []Want
	for _, name := range names {
		tc := targets[name]
		if tc.ProjectRoot() != "" {
			continue
		}
		l, ok := config.TargetSkillListing(name, tc)
		if !ok || l.Setting == nil {
			continue
		}
		file := l.Setting.File
		if tc.Agent == "" && accountFiles[filepath.Clean(file)] {
			if file = config.DefaultListingSettingFile(l.Agent); file == "" {
				continue
			}
		}
		_, skip := invalid[name]
		wants = append(wants, Want{Target: name, File: file, Key: l.Setting.Key, Unit: l.Setting.Unit, Value: l.Budget, Keep: skip})
	}
	return wants
}

// StatePath is the record of the native keys skillshare wrote.
func StatePath() string {
	return filepath.Join(config.StateDir(), "listing", "state.json")
}

// SyncTargets writes each Agent's native listing key from the targets'
// skills.listing_budget, and removes a key skillshare wrote once the value is
// gone. targets is the whole global configuration, not only the targets one
// sync writes, so a skipped target never loses its key.
func SyncTargets(targets map[string]config.TargetConfig, invalid map[string]error, dryRun bool) (*Result, error) {
	return Sync(Wants(targets, invalid), StatePath(), dryRun)
}
