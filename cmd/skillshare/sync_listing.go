package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/listing"
	"skillshare/internal/oplog"
	"skillshare/internal/ui"
)

// checkListing compares each analyzed target's skill listing with its Agent's
// own limit (see listing.Check); project marks a project's targets. planned
// is a dry run's native writes, which the comparison counts as done.
func checkListing(entries []analyzeTargetEntry, targets map[string]config.TargetConfig, project bool, planned *listing.Result) []listing.Warning {
	return listing.CheckPlanned(listingSkills(entries), targets, project, listingPools(targets, project), planned)
}

// checkSyncedListing is checkListing after a global sync ran, with the
// settings as it left them (see listing.CheckSynced).
func checkSyncedListing(entries []analyzeTargetEntry, targets map[string]config.TargetConfig) []listing.Warning {
	return listing.CheckSynced(listingSkills(entries), targets, listingPools(targets, false))
}

func listingSkills(entries []analyzeTargetEntry) map[string][]listing.Skill {
	skills := make(map[string][]listing.Skill, len(entries))
	for _, e := range entries {
		list := make([]listing.Skill, 0, len(e.Skills))
		for _, s := range e.Skills {
			list = append(list, listing.Skill{Chars: s.DescriptionChars, Tokens: s.DescriptionTokens, Description: s.description, ManualOnly: s.manualOnly})
		}
		skills[e.Name] = list
	}
	return skills
}

// listingPools reads, for the Agents whose listing limit is shared, the MCP
// tool definitions the last live check counted. It plans nothing when no
// target's limit is shared, and an MCP config it cannot read counts nothing.
func listingPools(targets map[string]config.TargetConfig, project bool) map[listing.PoolKey]listing.Pool {
	if !listing.NeedsPools(targets) {
		return nil
	}
	scope := "-g"
	if project {
		scope = "-p"
	}
	costs, err := loadMCPToolCosts(scope)
	if err != nil {
		return nil
	}
	return listing.MCPPools(costs)
}

func listingAmount(n int, unit string) string {
	if unit == config.ListingUnitChars {
		return formatTokenComma(n) + " characters"
	}
	return "~" + formatTokenComma(n) + " tokens"
}

// listingWindowText is a context window in tokens, such as 200K or 1M.
func listingWindowText(n int) string {
	if n >= 1_000_000 {
		return listing.FormatValue(float64(n)/1_000_000) + "M"
	}
	return fmt.Sprintf("%dK", n/1000)
}

func listingLimitText(w listing.Warning) string {
	limit := listingAmount(w.Limit, w.Unit)
	if w.Reader != "" {
		limit += " in " + w.Reader
	}
	if w.Fraction > 0 {
		// Rounded, so a budget such as 0.07 prints as 7%, not 7.000000000000001%.
		pct := math.Round(w.Fraction*1e6) / 1e4
		limit += fmt.Sprintf(" (%s%% of a %s window)", listing.FormatValue(pct), listingWindowText(w.Window))
	}
	switch w.LimitSource {
	case listing.LimitBudget:
		limit += ", from skills.listing_budget"
	case listing.LimitAgent:
		limit += ", set in the Agent's " + w.Setting
	}
	if w.Shared {
		limit += ", shared with MCP tools, subagents and workflows"
	}
	return limit
}

// listingUsedText is a listing's size, with the MCP tool definitions a shared
// limit counts and the servers no live check has counted yet.
func listingUsedText(w listing.Warning) string {
	used := listingAmount(w.Listing, w.Unit)
	if w.PoolTokens > 0 {
		used += " (" + listingAmount(w.PoolTokens, w.Unit) + " of it MCP tools)"
	}
	if w.PoolUncounted > 0 {
		used += fmt.Sprintf(", %d MCP server%s not counted yet", w.PoolUncounted, pluralS(w.PoolUncounted))
	}
	return used
}

func printListingWarning(warnings []listing.Warning) {
	if len(warnings) == 0 {
		return
	}
	ui.Warning("Skill listing is over the Agent's limit on %s", plural(len(warnings), "target"))
	var budget, project, setting []string
	for _, w := range warnings {
		fmt.Printf("   %-12s %s, limit %s\n", w.Target, listingUsedText(w), listingLimitText(w))
		fmt.Printf("   %-12s %s\n", "", w.Overflow)
		if w.Others != "" {
			fmt.Printf("   %-12s %s\n", "", w.Others)
		}
		switch {
		case w.BudgetTarget != "":
			if !slices.Contains(budget, w.BudgetTarget) {
				budget = append(budget, w.BudgetTarget)
			}
		case w.Setting != "" && w.LimitSource == listing.LimitBudget:
			project = append(project, w.Target)
		case w.Setting != "" && w.LimitSource == listing.LimitAgent:
			setting = append(setting, w.Target)
		}
	}
	fmt.Println("   Skills from other sources, such as plugins, count toward the same limit.")
	if len(budget) > 0 {
		sort.Strings(budget)
		fmt.Printf("   Raise it with skills.listing_budget on the global target%s %s; a global sync writes it to the Agent.\n",
			pluralS(len(budget)), strings.Join(budget, ", "))
	}
	if len(project) > 0 {
		sort.Strings(project)
		fmt.Printf("   The limit of %s is the project's own skills.listing_budget, which only changes the comparison: raise or remove it there.\n",
			strings.Join(project, ", "))
	}
	if len(setting) > 0 {
		sort.Strings(setting)
		fmt.Printf("   The limit of %s is the value already in the Agent's own setting, which sync leaves in place: raise it there.\n",
			strings.Join(setting, ", "))
	}
}

// syncListingSettings writes the Agents' native listing keys for a global
// sync and logs the step when it changed or failed to change a file.
func syncListingSettings(cfg *config.Config, invalid map[string]error, dryRun bool) (*listing.Result, error) {
	start := time.Now()
	r, err := listing.SyncTargets(cfg.Targets, invalid, dryRun)
	if e := listing.LogEntry(r, err, dryRun, time.Since(start)); e != nil {
		if r != nil {
			e.Args = map[string]any{"changes": len(r.Changes)}
		}
		if logErr := oplog.Write(config.ConfigPath(), oplog.OpsFile, *e); logErr != nil {
			fmt.Fprintln(os.Stderr, "Warning: could not write the skill listing operation log")
		}
	}
	return r, err
}

// withListing adds the listing warnings and native writes to sync --json's
// context_cost, creating it when there is no cost data.
func withListing(ctxCost *contextCostJSON, warnings []listing.Warning, r *listing.Result, err error) *contextCostJSON {
	hasChanges := r != nil && len(r.Changes) > 0
	if len(warnings) == 0 && !hasChanges && err == nil {
		return ctxCost
	}
	if ctxCost == nil {
		ctxCost = &contextCostJSON{Groups: []contextCostGroup{}}
	}
	ctxCost.SkillListing = warnings
	if hasChanges {
		ctxCost.ListingSettings = r
	}
	if err != nil {
		ctxCost.ListingSettingsError = err.Error()
	}
	return ctxCost
}

func printListingResult(r *listing.Result, dryRun bool) {
	if r == nil {
		return
	}
	for _, c := range r.Changes {
		where := fmt.Sprintf("%s in %s", c.Key, c.File)
		who := strings.Join(c.Targets, ", ")
		switch c.Action {
		case listing.ActionAdd, listing.ActionUpdate:
			verb := "Set"
			if dryRun {
				verb = "Would set"
			}
			ui.Success("%s %s = %s (%s)", verb, where, c.Value, who)
		case listing.ActionRemove:
			verb := "Removed"
			if dryRun {
				verb = "Would remove"
			}
			ui.Success("%s %s", verb, where)
		case listing.ActionConflict:
			ui.Warning("Skill listing limit not written: %s: %s", where, c.Message)
		}
	}
}
