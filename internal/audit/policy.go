package audit

// Profile is a preset shorthand for audit policy settings.
type Profile string

const (
	ProfileDefault    Profile = "default"
	ProfileStrict     Profile = "strict"
	ProfilePermissive Profile = "permissive"
)

// DedupeMode controls how duplicate findings are handled.
type DedupeMode string

const (
	DedupeLegacy DedupeMode = "legacy"
	DedupeGlobal DedupeMode = "global"
)

// Policy holds resolved audit policy settings.
type Policy struct {
	Profile          Profile
	Threshold        string
	DedupeMode       DedupeMode
	EnabledAnalyzers []string // nil = all enabled (default)
}

// PolicyInputs carries raw inputs from CLI flags and config for resolution.
type PolicyInputs struct {
	Profile   string // CLI --profile
	Threshold string // CLI --threshold (already normalized)
	Dedupe    string // CLI --dedupe

	ConfigProfile   string
	ConfigThreshold string
	ConfigDedupe    string

	EnabledAnalyzers []string // CLI --analyzer (repeatable)
	ConfigAnalyzers  []string // config.yaml audit.enabled_analyzers
}

var profilePresets = map[Profile]struct {
	Threshold  string
	DedupeMode DedupeMode
}{
	ProfileDefault:    {SeverityCritical, DedupeGlobal},
	ProfileStrict:     {SeverityHigh, DedupeGlobal},
	ProfilePermissive: {SeverityCritical, DedupeLegacy},
}

// ResolvePolicy applies CLI flags, then config values, then profile presets.
// A profile named on the command line can also make the config threshold
// stricter, never looser: init writes block_threshold: CRITICAL, which would
// otherwise turn --profile strict off.
func ResolvePolicy(in PolicyInputs) Policy {
	profile := resolveProfile(in.Profile, in.ConfigProfile)
	preset := profilePresets[profile]

	threshold := coalesce(in.Threshold, in.ConfigThreshold, preset.Threshold)
	if in.Profile != "" && in.Threshold == "" {
		threshold = StricterThreshold(threshold, preset.Threshold)
	}

	dedupe := resolveDedupeMode(coalesce(in.Dedupe, in.ConfigDedupe))
	if dedupe == "" {
		dedupe = preset.DedupeMode
	}

	analyzers := in.EnabledAnalyzers
	if len(analyzers) == 0 {
		analyzers = in.ConfigAnalyzers
	}
	// Keep nil when no explicit filter — nil means "all enabled" for ForPolicy.

	return Policy{
		Profile:          profile,
		Threshold:        threshold,
		DedupeMode:       dedupe,
		EnabledAnalyzers: analyzers,
	}
}

// ProfileThreshold returns the severity a profile blocks at by default.
func ProfileThreshold(p Profile) string {
	return profilePresets[p].Threshold
}

// StricterThreshold returns the threshold that blocks more, or a when both
// block the same.
func StricterThreshold(a, b string) string {
	if SeverityRank(b) > SeverityRank(a) {
		return b
	}
	return a
}

// EffectiveAnalyzers returns the active analyzer IDs.
// If EnabledAnalyzers is nil (meaning "all"), it returns the full built-in set.
func (p Policy) EffectiveAnalyzers() []string {
	if len(p.EnabledAnalyzers) > 0 {
		return p.EnabledAnalyzers
	}
	return DefaultRegistry().IDs()
}

func resolveProfile(cli, cfg string) Profile {
	raw := coalesce(cli, cfg)
	switch Profile(raw) {
	case ProfileDefault, ProfileStrict, ProfilePermissive:
		return Profile(raw)
	default:
		return ProfileDefault
	}
}

func resolveDedupeMode(raw string) DedupeMode {
	switch DedupeMode(raw) {
	case DedupeLegacy, DedupeGlobal:
		return DedupeMode(raw)
	case "":
		return ""
	default:
		return DedupeLegacy
	}
}

func coalesce(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
