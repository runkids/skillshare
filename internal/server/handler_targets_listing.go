package server

import (
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/listing"
)

// Where a target's skills.listing_budget stands (targetSkillListing.BudgetState).
const (
	budgetApplied  = "applied"  // the Agent's setting holds it
	budgetPending  = "pending"  // the next sync writes it
	budgetConflict = "conflict" // sync will not write it: the setting holds another value
	budgetDisagree = "disagree" // sync will not write it: a target in SharedWith sets another budget
	budgetInvalid  = "invalid"  // sync refuses it
	budgetCompare  = "compare"  // it only changes the comparison: no setting, or a project's target
)

// targetSkillListing is the skill listing limit a target's Agent applies and
// the skills.listing_budget that can set it.
type targetSkillListing struct {
	Agent string `json:"agent"`
	// Unit is listing_budget's unit: fraction (of the context window), tokens or chars.
	Unit string `json:"unit"`
	// Max is the highest listing_budget the Agent takes, 0 when it has no bound.
	Max    float64  `json:"max,omitempty"`
	Budget *float64 `json:"budget,omitempty"`
	// BudgetState says where Budget stands, when it is set.
	BudgetState string `json:"budgetState,omitempty"`
	BudgetError string `json:"budgetError,omitempty"`
	// Limit is the limit in use, in LimitUnit (tokens or chars); a share of
	// the window is Fraction of a Window-token window.
	Limit       int     `json:"limit"`
	LimitUnit   string  `json:"limitUnit"`
	Fraction    float64 `json:"fraction,omitempty"`
	Window      int     `json:"window,omitempty"`
	LimitSource string  `json:"limitSource"`
	// Setting and SettingFile are the Agent's own key that a global sync
	// writes the budget to, and AgentValue the value it holds now.
	Setting     string   `json:"setting,omitempty"`
	SettingFile string   `json:"settingFile,omitempty"`
	AgentValue  *float64 `json:"agentValue,omitempty"`
	// SharedWith names the other targets whose budget writes the same setting.
	SharedWith []string `json:"sharedWith,omitempty"`
}

// attachSkillListing sets each item's skill listing limit, for targets whose
// Agent documents one.
func attachSkillListing(items []targetItem, targets map[string]config.TargetConfig, project bool) {
	// Keyed by target and Agent: Agents reading one folder each have their own limit.
	byName := map[[2]string]listing.Warning{}
	for _, w := range listing.Limits(targets, project) {
		group := w.Target
		if w.Group != "" {
			group = w.Group
		}
		for _, name := range append([]string{group}, w.Also...) {
			byName[[2]string{name, w.Agent}] = w
		}
	}
	var wants []listing.Want
	if !project {
		wants = listing.Wants(targets, nil)
	}
	for i := range items {
		name := items[i].Name
		tc := targets[name]
		l, known := config.TargetSkillListing(name, tc)
		w, ok := byName[[2]string{name, l.Agent}]
		if !ok || !known {
			continue
		}
		out := &targetSkillListing{
			Agent: l.Agent, Unit: l.Unit, Budget: l.Budget,
			Limit: w.Limit, LimitUnit: w.Unit, Fraction: w.Fraction, Window: w.Window,
			LimitSource: w.LimitSource, Setting: w.Setting,
		}
		switch {
		case l.Unit == config.ListingUnitFraction:
			out.Max = 1
		case l.Setting != nil:
			out.Max = l.Setting.Max
		}
		var own *listing.Want
		for j := range wants {
			if wants[j].Target == name {
				own = &wants[j]
			}
		}
		disagree := false
		if own != nil {
			out.SettingFile = own.File
			if v, ok := listing.Current(own.File, own.Key); ok {
				out.AgentValue = &v
			}
			for _, o := range wants {
				if o.Target != name && o.Key == own.Key && filepath.Clean(o.File) == filepath.Clean(own.File) {
					out.SharedWith = append(out.SharedWith, o.Target)
					disagree = disagree || l.Budget != nil && o.Value != nil && listing.FormatValue(*o.Value) != listing.FormatValue(*l.Budget)
				}
			}
			slices.Sort(out.SharedWith)
		}
		if l.Budget != nil {
			switch err := config.ValidateListingBudget(name, tc); {
			case err != nil:
				out.BudgetState, out.BudgetError = budgetInvalid, err.Error()
			case own == nil:
				out.BudgetState = budgetCompare
			case disagree:
				out.BudgetState = budgetDisagree
			case w.LimitSource != listing.LimitBudget:
				out.BudgetState = budgetConflict
			case out.AgentValue != nil && listing.FormatValue(*out.AgentValue) == listing.FormatValue(*l.Budget):
				out.BudgetState = budgetApplied
			default:
				out.BudgetState = budgetPending
			}
		}
		items[i].SkillListing = out
	}
}
