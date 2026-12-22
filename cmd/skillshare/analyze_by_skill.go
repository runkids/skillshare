package main

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/listing"
	ssync "skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/usage"
	"skillshare/internal/utils"
)

type skillReport struct {
	From   time.Time   `json:"from"`
	To     time.Time   `json:"to"`
	Days   int         `json:"days"`
	Skills []*skillRow `json:"skills"`
}

type skillRow struct {
	Name         string      `json:"name"`
	Source       string      `json:"source"`
	Loads        *int        `json:"loads"`
	LastUsed     *time.Time  `json:"last_used,omitempty"`
	UnusedTokens int         `json:"unused_tokens"`
	Targets      []skillCell `json:"targets"`
	seen         usage.LoadSet
}

type skillCell struct {
	Target        string            `json:"target"`
	ListingTokens int               `json:"listing_tokens"`
	BodyTokens    int               `json:"body_tokens"`
	Usage         *usage.SkillUsage `json:"usage,omitempty"`
	From          []string          `json:"from,omitempty"`
	Who           bool              `json:"who,omitempty"`
}

func groupBySkill(entries []analyzeTargetEntry, used []*usage.Target, targets map[string]config.TargetConfig, sourcePath string, opts *analyzeOptions) []*skillRow {
	rows := []*skillRow{}
	byPath := map[string]*skillRow{}
	resolver := listing.NewResolver(targets)
	type listingKey struct {
		row           *skillRow
		id, configDir string
	}
	type listingUsage struct {
		cost   int
		loaded bool
	}
	listings := make(map[listingKey]listingUsage)
	filter := strings.ToLower(opts.filter)
	for i, e := range entries {
		target := targets[e.Name]
		spec, ok := resolver.Listing(e.Name, target)
		if !ok {
			spec.Agent = config.ScanAgent(e.Name, target)
		}
		// Separate symlink-mode targets each list the source independently.
		root := ssync.ResolveTargetRoot(filepath.Clean(config.ExpandPath(target.SkillsConfig().Path)), sourcePath)
		id := listing.Key(root, spec)
		for j, s := range e.Skills {
			// Usage was matched against the copy on disk. Group and filter
			// this report by its original source, even with sync turned off.
			if s.copyOrigin != "" {
				s.relPath = s.copyOrigin
				s.path = filepath.Join(sourcePath, s.copyOrigin)
				s.Name = utils.PathToFlatName(s.copyOrigin)
			}
			if !skillMatchesFilter(s, filter) {
				continue
			}
			r := byPath[s.path]
			if r == nil {
				source := cmp.Or(s.relPath, s.Name)
				if s.Local {
					source = e.Name + ":" + s.label()
				}
				r = &skillRow{Name: s.Name, Source: source}
				byPath[s.path] = r
				rows = append(rows, r)
			}
			cost := listing.Measure([]listing.Skill{{Tokens: s.DescriptionTokens, Description: s.description}}, config.ListingUnitTokens, spec.DescriptionCapChars)
			cell := skillCell{Target: e.Name, ListingTokens: cost, BodyTokens: s.BodyTokens, Usage: s.Usage}
			if spec.HidesManualOnly && s.manualOnly {
				cell.ListingTokens = 0
			}
			if u := s.Usage; u != nil {
				if r.Loads == nil {
					r.Loads = new(int)
				}
				if e.Usage != nil {
					cell.Who, cell.From = e.Usage.Who, e.Usage.From
				}
				// Universal can report Pi loads, but represents only Codex's listing.
				if spec.Via == "" || slices.Contains(cell.From, spec.Agent) {
					key := listingKey{r, id, target.ConfigDir}
					prev := listings[key]
					loaded := u.Count > 0 && (spec.Via == "" || used[i].LoadedBy(j, spec.Agent))
					listings[key] = listingUsage{max(prev.cost, cell.ListingTokens), prev.loaded || loaded}
				}
				if u.Count > 0 {
					if r.seen == nil {
						r.seen = make(usage.LoadSet)
					}
					r.seen.Add(used[i], j)
					*r.Loads = len(r.seen)
				}
				if u.LastUsed != nil && (r.LastUsed == nil || u.LastUsed.After(*r.LastUsed)) {
					r.LastUsed = u.LastUsed
				}
			}
			r.Targets = append(r.Targets, cell)
		}
	}
	for key, listing := range listings {
		if !listing.loaded {
			key.row.UnusedTokens += listing.cost
		}
	}
	for _, row := range rows {
		slices.SortFunc(row.Targets, func(a, b skillCell) int {
			return cmp.Compare(a.Target, b.Target)
		})
	}
	score := func(r *skillRow) int {
		if r.Loads == nil {
			return -1
		}
		if opts.bySkill == "unused" {
			return r.UnusedTokens
		}
		return *r.Loads
	}
	slices.SortFunc(rows, func(a, b *skillRow) int {
		return cmp.Or(cmp.Compare(score(b), score(a)), cmp.Compare(a.Source, b.Source))
	})
	return rows
}

func printBySkill(report skillReport) {
	rows := report.Skills
	if len(rows) == 0 {
		ui.Done(ui.MarkNone, "No skills to analyze", 0)
		return
	}
	now := report.To
	fmt.Printf("Loads %s to %s · estimated tokens per turn / on demand\n", report.From.Format(time.DateOnly), now.Format(time.DateOnly))
	for _, r := range rows {
		loads := "no data"
		if r.Loads != nil {
			loads = plural(*r.Loads, "load")
		}
		title := r.Source + " · " + loads
		if r.UnusedTokens > 0 {
			title += fmt.Sprintf(" · ~%d unused listing tokens", r.UnusedTokens)
		}
		ui.Section(title)
		labels := make([]string, len(r.Targets))
		for i, c := range r.Targets {
			labels[i] = c.Target
		}
		width := ui.RowWidth(labels...)
		for _, c := range r.Targets {
			detail := "no data"
			if c.Usage != nil {
				detail = usageFact(c.Usage, &usage.TargetUsage{Days: usage.Days, Who: c.Who}, now)
			}
			if len(c.From) > 0 {
				detail += " (from " + strings.Join(c.From, ", ") + ")"
			}
			ui.Row(ui.MarkNone, c.Target, fmt.Sprintf("~%d / ~%d · %s", c.ListingTokens, c.BodyTokens, detail), width)
		}
	}
}
