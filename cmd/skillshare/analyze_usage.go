package main

import (
	"fmt"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/usage"
)

// attachUsage adds how often each skill was loaded in the last usage.Days days to
// the targets whose agent keeps session logs, or whose folder such an agent reads.
// Other targets, and targets with no session in that time, stay without usage: no
// data must not read as "not used".
// projectRoot is the project in project mode. cacheOnly answers from the last scan,
// for commands that must stay fast.
func attachUsage(entries []analyzeTargetEntry, targets map[string]config.TargetConfig, projectRoot string, cacheOnly bool) {
	readUsage(entries, targets, projectRoot, usage.NewReader(cacheOnly, targets))
}

func readUsage(entries []analyzeTargetEntry, targets map[string]config.TargetConfig, projectRoot string, reader *usage.Reader) []*usage.Target {
	used := make([]*usage.Target, len(entries))
	for i := range entries {
		e := &entries[i]
		if used[i] = reader.Target(e.Name, targets[e.Name], projectRoot); used[i] == nil {
			continue
		}
		for j := range e.Skills {
			s := &e.Skills[j]
			s.Usage = used[i].Skill(s.path, s.folder, s.DescriptionTokens)
		}
	}
	// A summary names the other targets that counted the same loads, so it waits
	// for all of them.
	for i, t := range used {
		if t != nil {
			entries[i].Usage = t.Summary()
		}
	}
	return used
}

// attachCachedUsage adds usage for sync's budget warning, and only when a target
// is over budget. It comes from the last analyze: sync reads no session log itself.
func attachCachedUsage(entries []analyzeTargetEntry, budget config.ContextBudgetConfig, targets map[string]config.TargetConfig, projectRoot string) {
	if len(checkBudget(entries, budget)) > 0 {
		attachUsage(entries, targets, projectRoot, true)
	}
}

// summarizeUsage recounts a target's unused skills after its skills were filtered.
func summarizeUsage(e *analyzeTargetEntry) {
	if e.Usage == nil {
		return
	}
	skills := make([]*usage.SkillUsage, len(e.Skills))
	tokens := make([]int, len(e.Skills))
	for i, s := range e.Skills {
		skills[i], tokens[i] = s.Usage, s.DescriptionTokens
	}
	e.Usage = usage.Summarize(e.Usage, skills, tokens)
}

// usageKey tells targets apart by what their logs say: two targets are shown as
// one only when every skill was used as often, and last at the same time.
func usageKey(e analyzeTargetEntry) string {
	if e.Usage == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%+v", *e.Usage)
	for _, s := range e.Skills {
		if s.Usage != nil {
			fmt.Fprintf(&b, "|%s:%d:%d:%d", s.Name, s.Usage.Count, s.Usage.ByUser, s.Usage.ByAgent)
			if s.Usage.LastUsed != nil {
				fmt.Fprintf(&b, ":%d", s.Usage.LastUsed.Unix())
			}
		}
	}
	return b.String()
}

// unusedLine sums up a target's unused skills and what they always load, or is empty
// when there is nothing to say. A target counted from other agents' logs names them.
func unusedLine(u *usage.TargetUsage) string {
	if u == nil || u.UnusedSkills == 0 {
		return ""
	}
	line := fmt.Sprintf("%s, %s tokens", plural(u.UnusedSkills, "skill"), formatTokensStr(u.UnusedTokens))
	if len(u.From) > 0 {
		line += " · from " + strings.Join(u.From, ", ") + " logs"
	}
	return line
}

// usageSuffix follows a skill's token count in a list.
func usageSuffix(u *usage.SkillUsage) string {
	switch {
	case u == nil:
		return ""
	case u.Count == 0:
		return " · not used"
	default:
		return " · " + plural(u.Count, "use")
	}
}

// usageFact spells out one skill's use for the details panel.
func usageFact(u *usage.SkillUsage, t *usage.TargetUsage, now time.Time) string {
	if u.Count == 0 {
		return fmt.Sprintf("not in the last %d days", t.Days)
	}
	fact := fmt.Sprintf("%s in %d days", plural(u.Count, "time"), t.Days)
	if t.Who {
		fact += fmt.Sprintf(" · %d by the agent, %d typed", u.ByAgent, u.ByUser)
	}
	if u.LastUsed != nil {
		switch days := int(now.Sub(*u.LastUsed).Hours() / 24); {
		case days <= 0:
			fact += " · last today"
		default:
			fact += " · last " + plural(days, "day") + " ago"
		}
	}
	if len(u.Shared) > 0 {
		fact += " · also counted for " + strings.Join(u.Shared, ", ")
	}
	return fact
}
