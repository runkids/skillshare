package listing

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/tokens"
	"skillshare/internal/utils"
)

// Skill is what one skill adds to an Agent's listing: its name and
// description, in characters (runes) and estimated tokens. Description is the
// description alone, so an Agent's per-description cap leaves the name whole.
// ManualOnly marks disable-model-invocation: true, which an Agent that hides
// such skills does not list.
type Skill struct {
	Chars       int
	Tokens      int
	Description string
	ManualOnly  bool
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
	Fraction float64 `json:"fraction,omitempty"`
	Window   int     `json:"window,omitempty"`
	// Shared marks a limit the skills share with other entries. Listing then
	// includes PoolTokens, the MCP tool definitions the last live check
	// counted for the target, and PoolUncounted names how many of its MCP
	// servers no live check has counted yet.
	Shared        bool `json:"shared,omitempty"`
	PoolTokens    int  `json:"pool_tokens,omitempty"`
	PoolUncounted int  `json:"pool_uncounted,omitempty"`
	// Reader is the program whose limit this is when several read the
	// target's folder, and Others how the rest list skills.
	Reader      string `json:"reader,omitempty"`
	Others      string `json:"others,omitempty"`
	LimitSource string `json:"limit_source"`
	Overflow    string `json:"overflow"`
	// Setting is the Agent's own key for the limit, which skills.listing_budget writes.
	Setting string `json:"setting,omitempty"`
	// Group is the target whose folder Target shares with other Agents, set
	// when Target is one of several writers to that folder.
	Group string `json:"group,omitempty"`
	// Also lists the other analyzed targets that write the same folder for
	// the same Agent setting, such as codex beside universal: the Agent
	// applies one limit there, so it is compared once, for all of them.
	Also []string `json:"also,omitempty"`
	// BudgetTarget is the global target whose skills.listing_budget a global
	// sync writes to Setting: Target itself, such as an account target with
	// its own config_dir, or for a project target the Agent's global target.
	// Empty when the Agent has no setting, when a project target's own
	// skills.listing_budget sets the limit, which only changes the comparison,
	// when Target's budget does not apply (see budgetBlocked), and when a
	// global target's limit is the value already in the Agent's setting.
	BudgetTarget string `json:"budget_target,omitempty"`

	// budgetBlocked reports that Target's budget does not apply, because sync
	// refuses it or the Agent's setting holds another value, so the comparison
	// used the setting or the default instead.
	budgetBlocked bool
}

// Check compares each target's listing with the limit its Agent applies: the
// target's skills.listing_budget, else the value in the Agent's own setting,
// else the documented default. A global budget that sync would not write, such
// as over a value set outside skillshare, does not apply: the plan a global
// sync would make now says which. Agents without a documented limit are left
// to the generic context_budget threshold. project reports that targets are a
// project's, whose budgets only change the comparison. pools holds, by place,
// what else fills a shared limit (see Pool).
func Check(skills map[string][]Skill, targets map[string]config.TargetConfig, project bool, pools map[PoolKey]Pool) []Warning {
	return check(skills, targets, project, pools, Current, budgetApplies(targets, project), false)
}

// budgetApplies reports whether a global budget applies: planned as sync
// plans it, which keeps the key of a target whose budget it refuses. When no
// plan can be made, sync fails before it writes, so a budget applies only
// where the setting already holds it. A project's budgets always apply.
func budgetApplies(targets map[string]config.TargetConfig, project bool) func(file, key string, budget float64) bool {
	if project {
		return nil
	}
	if planned, err := Sync(Wants(targets, invalidBudgets(targets)), StatePath(), true); err == nil {
		return planned.writes
	}
	return holds
}

// Usage reports each Agent's listing against its limit as Check works it
// out, whether or not the listing is over it, along with Check's warnings,
// so the sync plan both need is worked out once.
func Usage(skills map[string][]Skill, targets map[string]config.TargetConfig, project bool, pools map[PoolKey]Pool) (all, over []Warning) {
	applies := budgetApplies(targets, project)
	return check(skills, targets, project, pools, Current, applies, true), check(skills, targets, project, pools, Current, applies, false)
}

// Limits is the limit each target's Agent applies to its skill listing and
// where it comes from, worked out as Check does but for every target with a
// documented limit and without measuring a listing: Listing is 0. A budget
// counts once sync would write it, and the Agent's setting as it is now. A
// target that shares the limit is named in Also or Group, as in Check.
func Limits(targets map[string]config.TargetConfig, project bool) []Warning {
	skills := make(map[string][]Skill, len(targets))
	for name := range targets {
		skills[name] = nil
	}
	return check(skills, targets, project, nil, Current, budgetApplies(targets, project), true)
}

// CheckPlanned is Check as the Agents will read their settings once a dry
// run's planned changes apply: a key the plan sets counts at its new value, a
// key it removes as absent, and a budget it does not write not at all.
// Without a plan it is Check.
func CheckPlanned(skills map[string][]Skill, targets map[string]config.TargetConfig, project bool, pools map[PoolKey]Pool, planned *Result) []Warning {
	if planned == nil {
		return Check(skills, targets, project, pools)
	}
	return check(skills, targets, project, pools, planned.current, planned.writes, false)
}

// CheckSynced is Check after a global sync ran: it reads the settings as the
// sync left them, so a budget applies only where the Agent's setting holds
// it, whether the sync wrote it, met a conflict or stopped.
func CheckSynced(skills map[string][]Skill, targets map[string]config.TargetConfig, pools map[PoolKey]Pool) []Warning {
	return check(skills, targets, false, pools, Current, holds, false)
}

// invalidBudgets lists the global targets whose skills.listing_budget sync
// refuses, so it leaves their keys as they are.
func invalidBudgets(targets map[string]config.TargetConfig) map[string]error {
	invalid := map[string]error{}
	for name, tc := range targets {
		if tc.ProjectRoot() != "" {
			continue
		}
		if err := config.ValidateListingBudget(name, tc); err != nil {
			invalid[name] = err
		}
	}
	return invalid
}

// holds reports whether a native key holds budget.
func holds(file, key string, budget float64) bool {
	v, ok := Current(file, key)
	return ok && FormatValue(v) == FormatValue(budget)
}

// current reads a native key as r's planned changes leave it, and the file
// for a key r does not change.
func (r *Result) current(file, key string) (float64, bool) {
	if r != nil {
		for _, c := range r.Changes {
			if c.Key != key || filepath.Clean(c.File) != filepath.Clean(file) {
				continue
			}
			switch c.Action {
			case ActionAdd, ActionUpdate:
				v, err := strconv.ParseFloat(c.Value, 64)
				return v, err == nil
			case ActionRemove:
				return 0, false
			}
		}
	}
	return Current(file, key)
}

// writes reports whether r leaves a native key holding the budget asked for:
// it adds or updates the key, or finds it set already. A conflict, such as a
// value set outside skillshare, or a key r keeps for an invalid target, stays
// as it is, and the Agent goes on applying that.
func (r *Result) writes(file, key string, _ float64) bool {
	for _, c := range r.Changes {
		if c.Key == key && filepath.Clean(c.File) == filepath.Clean(file) {
			return c.Action == ActionAdd || c.Action == ActionUpdate || c.Action == ActionUnchanged
		}
	}
	return false
}

// candidate is one member that can stand for an Agent's limit on a folder:
// the analyzed target it was found under, the member and its limit.
type candidate struct {
	name string
	m    member
	l    config.SkillListing
}

// preferred reports whether a goes before b when both apply the same limit:
// the member with its own skills.listing_budget, since only it carries the
// budget, then an analyzed target before a writer that only shares its
// folder. Otherwise the first found, by name, stays first.
func preferred(a, b candidate) bool {
	if a.l.Custom != b.l.Custom {
		return a.l.Custom
	}
	return a.m.name == a.name && b.m.name != b.name
}

// check compares with the settings current reads. applies reports whether a
// global target's budget is what its Agent's setting holds; nil applies every
// budget, and a project's budget always applies, since it is only compared.
// check reports the groups over their limit, or with all every group, each
// with the strictest of its limits.
func check(skills map[string][]Skill, targets map[string]config.TargetConfig, project bool, pools map[PoolKey]Pool, current func(file, key string) (float64, bool), applies func(file, key string, budget float64) bool, all bool) []Warning {
	r := newResolver(targets)
	names := make([]string, 0, len(skills))
	for name := range skills {
		names = append(names, name)
	}
	sort.Strings(names)
	// One Agent reading one folder applies one limit, however many targets
	// write the folder, such as codex and universal, which share Codex's
	// limit. Its candidates are collected by folder, Agent and setting file.
	groups := map[string][]candidate{}
	var order []string
	for _, name := range names {
		folder := folderKey(name, targets[name])
		for _, m := range members(name, targets[name]) {
			if _, own := skills[m.name]; own && m.name != name {
				continue // analyzed as a target of its own
			}
			l, ok := r.listing(m.name, m.tc)
			if !ok {
				continue
			}
			key := folder + "\x00" + l.Agent
			if l.Setting != nil {
				key += "\x00" + filepath.Clean(l.Setting.File)
			}
			if _, seen := groups[key]; !seen {
				order = append(order, key)
			}
			groups[key] = append(groups[key], candidate{name, m, l})
		}
	}
	var warnings []Warning
	for _, key := range order {
		cands := groups[key]
		sort.SliceStable(cands, func(i, j int) bool { return preferred(cands[i], cands[j]) })
		// The candidates disagree only when their budgets do, or when the
		// Agent's setting holds a value a budget could not replace; the
		// strictest of them is reported, so no limit the Agent may apply
		// is missed.
		var w Warning
		var c candidate
		found := false
		for _, cand := range cands {
			root := targets[cand.name].ProjectRoot()
			l := cand.l
			// A budget sync refuses as invalid is never written, and one sync
			// cannot write is not what the setting holds: the Agent keeps the
			// setting's own value, or its default.
			blocked := l.Budget != nil && config.ValidateListingBudget(cand.m.name, cand.m.tc) != nil
			if !blocked && !project && root == "" && applies != nil && l.Budget != nil && l.Setting != nil {
				blocked = !applies(l.Setting.File, l.Setting.Key, *l.Budget)
			}
			if blocked {
				l.Custom, l.Limit = false, l.Default
			}
			cw, over := compare(l, skills[cand.name], poolFor(pools, cand.m.name, root), current)
			cw.budgetBlocked = blocked
			if (over || all) && (!found || cw.Limit < w.Limit) {
				w, c, found = cw, cand, true
			}
		}
		if !found {
			continue
		}
		w.Target = c.m.name
		if c.m.name != c.name {
			w.Group = c.name
		}
		inProject := project || targets[c.name].ProjectRoot() != ""
		if w.Setting != "" && !w.budgetBlocked && (inProject || w.LimitSource != LimitAgent) {
			// A budget sync cannot write is no way to raise the limit, and nor
			// is one under a value already in a global target's setting, which
			// sync leaves in place: the warning points at the setting instead.
			// A project's limit read from the global setting may be a value
			// skillshare wrote, so it still names the global target.
			w.BudgetTarget = budgetTarget(c.m.name, c.l, inProject)
		}
		also := map[string]bool{}
		for _, cand := range cands {
			// A member such as universal names the program whose limit this
			// is and how the other programs reading its folder list skills.
			if w.Reader == "" {
				w.Reader = cand.l.Reader
			}
			if w.Others == "" {
				w.Others = cand.l.Others
			}
			if cand.name != c.name {
				also[cand.name] = true
			}
		}
		for name := range also {
			w.Also = append(w.Also, name)
		}
		sort.Strings(w.Also)
		warnings = append(warnings, w)
	}
	sort.Slice(warnings, func(i, j int) bool {
		gi, gj := warnings[i].group(), warnings[j].group()
		if gi != gj {
			return gi < gj
		}
		return warnings[i].Target < warnings[j].Target
	})
	return warnings
}

// budgetTarget is the global target whose skills.listing_budget sets an
// Agent's limit for a target: the target itself when it is global, else the
// global target of the same kind, such as universal for a project's
// universal folder, since a project sync never writes the setting.
// A project target's own budget is the limit compared, and no global value
// changes that, so there is none.
func budgetTarget(target string, l config.SkillListing, project bool) string {
	switch {
	case !project:
		return target
	case l.Custom:
		return ""
	case l.Via != "":
		return l.Via
	default:
		return l.Agent
	}
}

// folderKey names the folder an analyzed target writes: the writers that
// share it, or the target alone.
func folderKey(name string, tc config.TargetConfig) string {
	shared := tc.SkillsConfig().SharedTargets
	if len(shared) == 0 {
		return name
	}
	names := make([]string, 0, len(shared))
	for _, id := range shared {
		names = append(names, id.Name)
	}
	sort.Strings(names)
	return strings.Join(names, "\x00")
}

// group is the analyzed target a warning belongs to.
func (w Warning) group() string {
	if w.Group != "" {
		return w.Group
	}
	return w.Target
}

// member is one Agent that reads a target's skills folder.
type member struct {
	name string
	tc   config.TargetConfig
}

// members lists the Agents that read a target's folder: the target itself,
// or each compatible writer when several share it, such as the tools of a
// managed project under .agents/skills. Only the target's own entry carries
// its skills.listing_budget.
func members(name string, tc config.TargetConfig) []member {
	shared := tc.SkillsConfig().SharedTargets
	if len(shared) == 0 {
		return []member{{name, tc}}
	}
	out := make([]member, 0, len(shared))
	for _, id := range shared {
		if id.Name == name {
			out = append(out, member{name, tc})
			continue
		}
		out = append(out, member{id.Name, config.TargetConfig{Agent: id.Agent}})
	}
	return out
}

// compare reports whether a listing is over the limit the Agent applies,
// reading the Agent's setting with current. A shared limit also counts the
// pool's MCP tool definitions.
func compare(l config.SkillListing, list []Skill, pool Pool, current func(file, key string) (float64, bool)) (Warning, bool) {
	value, source := l.Limit, LimitDefault
	switch {
	case l.Custom:
		source = LimitBudget
	case l.Setting != nil:
		if v, ok := current(l.Setting.File, l.Setting.Key); ok {
			value, source = v, LimitAgent
		}
	}
	limit, unit := l.LimitIn(value)
	if l.HidesManualOnly {
		list = slices.DeleteFunc(slices.Clone(list), func(s Skill) bool { return s.ManualOnly })
	}
	used := Measure(list, unit, l.DescriptionCapChars)
	shared := l.Shared && unit == config.ListingUnitTokens
	if shared {
		used += pool.Tokens
	}
	w := Warning{
		Agent:       l.Agent,
		Unit:        unit,
		Listing:     used,
		Limit:       int(limit),
		Shared:      l.Shared,
		Reader:      l.Reader,
		Others:      l.Others,
		LimitSource: source,
		Overflow:    l.Overflow,
	}
	if shared {
		w.PoolTokens, w.PoolUncounted = pool.Tokens, pool.Uncounted
	}
	if l.Unit == config.ListingUnitFraction {
		w.Fraction, w.Window = value, config.ListingReferenceWindow
	}
	if l.Setting != nil {
		w.Setting = l.Setting.Key
	}
	return w, limit > 0 && float64(used) > limit
}

// resolver resolves targets' listing limits against the whole configuration.
type resolver struct {
	accountDirs map[string][]string // by Agent: the directories of its account targets' settings
}

func newResolver(targets map[string]config.TargetConfig) resolver {
	r := resolver{accountDirs: map[string][]string{}}
	for name, tc := range targets {
		if tc.Agent == "" || tc.ConfigDir == "" || tc.ProjectRoot() != "" {
			continue
		}
		if l, ok := config.TargetSkillListing(name, tc); ok && l.Setting != nil {
			r.accountDirs[l.Agent] = append(r.accountDirs[l.Agent], filepath.Dir(l.Setting.File))
		}
	}
	return r
}

// listing is a target's listing limit. When the Agent's environment variable
// points a plain target at an account target's directory, the plain target
// uses the Agent's default directory, so it neither reads nor writes the
// account's value. Directories are compared by filesystem identity, so a
// symlink or a case alias counts as the account's directory too.
func (r resolver) listing(name string, tc config.TargetConfig) (config.SkillListing, bool) {
	l, ok := config.TargetSkillListing(name, tc)
	if !ok || l.Setting == nil || tc.Agent != "" {
		return l, ok
	}
	dir := filepath.Dir(l.Setting.File)
	for _, account := range r.accountDirs[l.Agent] {
		if !sameDir(dir, account) {
			continue
		}
		setting := *l.Setting
		if setting.File = config.DefaultListingSettingFile(l.Agent); setting.File == "" {
			l.Setting = nil
		} else {
			l.Setting = &setting
		}
		break
	}
	return l, ok
}

// sameDir reports whether two paths name one directory, like the MCP writer's
// account check.
func sameDir(a, b string) bool {
	aInfo, aErr := os.Stat(a)
	bInfo, bErr := os.Stat(b)
	if aErr == nil && bErr == nil && os.SameFile(aInfo, bInfo) {
		return true
	}
	resolve := func(path string) string {
		if real, err := filepath.EvalSymlinks(path); err == nil {
			return real
		}
		return filepath.Clean(path)
	}
	return utils.PathsEqual(resolve(a), resolve(b))
}

// Measure sums a listing in unit ("chars" or "tokens"), counting each
// description only up to the Agent's per-description cap in characters. The
// name before it always counts whole.
func Measure(list []Skill, unit string, capChars int) int {
	total := 0
	for _, s := range list {
		chars, toks := s.Chars, s.Tokens
		if n := utf8.RuneCountInString(s.Description); capChars > 0 && n > capChars {
			capped := string([]rune(s.Description)[:capChars])
			chars -= n - capChars
			toks = max(toks-tokens.Estimate(s.Description)+tokens.Estimate(capped), 0)
		}
		if unit == config.ListingUnitChars {
			total += chars
		} else {
			total += toks
		}
	}
	return total
}

// Current reads the numeric value of an Agent's native key, reporting false
// when the file, the key or a number is missing. It follows a symlink, such as
// one a dotfiles manager keeps, since the Agent reads through it; only a
// write refuses one.
func Current(file, key string) (float64, bool) {
	data, err := os.ReadFile(file)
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
	r := newResolver(targets)
	var wants []Want
	for _, name := range names {
		tc := targets[name]
		if tc.ProjectRoot() != "" {
			continue
		}
		l, ok := r.listing(name, tc)
		if !ok || l.Setting == nil {
			continue
		}
		_, skip := invalid[name]
		wants = append(wants, Want{Target: name, File: l.Setting.File, Key: l.Setting.Key, Unit: l.Setting.Unit, Value: l.Budget, Keep: skip, FollowsEnv: l.Setting.FollowsEnv})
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

// LogEntry is the "sync listing" operation-log entry of a SyncTargets run that
// took d, for the CLI and the dashboard alike: nil for a dry run, and when the
// run wrote nothing and nothing failed. The caller adds its own Args.
func LogEntry(r *Result, err error, dryRun bool, d time.Duration) *oplog.Entry {
	if dryRun || (err == nil && (r == nil || !r.Applied)) {
		return nil
	}
	status := "ok"
	if err != nil {
		status = "error"
	}
	e := oplog.NewEntry("sync listing", status, d)
	if err != nil {
		e.Message = err.Error()
	}
	return &e
}
