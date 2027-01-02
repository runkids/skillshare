package sync

import (
	"strings"

	"skillshare/internal/config"
)

// SkillTargetClassification is a physical skill's selection result for previews.
// ReasonCode is set when the status alone does not say why, such as a skill
// that target_naming skips (see syncMatrixReason in the server).
type SkillTargetClassification struct{ Status, Reason, ReasonCode string }

// ClassifySkillsForTarget evaluates the full source selection once so preview
// rows share exact-agent routing, account identity, ambiguity handling, and
// target_naming validation with sync.
func ClassifySkillsForTarget(skills []DiscoveredSkill, name string, sc config.ResourceTargetConfig) (map[string]SkillTargetClassification, error) {
	selection, err := selectTargetSkills(skills, name, sc)
	if err != nil {
		return nil, err
	}
	selected := make(map[string]bool, len(selection.Skills))
	for _, skill := range selection.Skills {
		selected[skill.RelPath] = true
	}
	// Sync renames or skips the selected skills by the target's naming policy;
	// a skill naming skips is not delivered, so previews report the same skip.
	var namingSkipped map[string]string
	if naming := config.EffectiveTargetNaming(sc.TargetNaming); naming != "flat" {
		namingSkipped = resolveNaming(name, naming, selection.Skills).Skipped
	}
	rows := make(map[string]SkillTargetClassification, len(skills))
	for _, skill := range skills {
		targets := skill.Targets
		// Inferred membership comes from the shared exact-agent selector below.
		if skill.variantRouting || selected[skill.RelPath] {
			targets = nil
		}
		status, reason := classifyForTarget(skill.FlatName, targets, name, targetAgent(name, sc), sc.Include, sc.Exclude, false, sc.ProjectScope)
		if status == "synced" && !selected[skill.RelPath] {
			if warning, ok := selection.Skipped[skill.RelPath]; ok {
				status, reason = "skipped", warning
			} else if skill.Disabled {
				status, reason = "skipped", "disabled by .skillignore"
			} else {
				status, reason = "skill_target_mismatch", strings.Join(skill.Targets, ", ")
			}
		} else if status == "synced" {
			if warning, ok := namingSkipped[skill.RelPath]; ok {
				rows[skill.RelPath] = SkillTargetClassification{Status: "skipped", Reason: warning, ReasonCode: "sync_matrix.naming"}
				continue
			}
		}
		rows[skill.RelPath] = SkillTargetClassification{Status: status, Reason: reason}
	}
	return rows, nil
}

// ClassifyAgentForTarget determines whether an agent should sync to a target,
// accounting for explicit account agent identity (e.g. --agent claude).
func ClassifyAgentForTarget(flatName string, agentTargets []string, targetName string, ac config.ResourceTargetConfig) (status, reason string) {
	return classifyForTarget(flatName, agentTargets, targetName, targetAgent(targetName, ac), ac.Include, ac.Exclude, true, ac.ProjectScope)
}

// ClassifySkillForTarget determines whether a skill should sync to a target,
// returning a status string and an optional reason.
//
// Statuses:
//   - "synced": skill will be synced to this target
//   - "excluded": skill matched an exclude pattern (reason = the pattern)
//   - "not_included": include patterns exist but skill matched none
//   - "skill_target_mismatch": SKILL.md targets field excludes this target (reason = declared targets)
func ClassifySkillForTarget(flatName string, skillTargets []string, targetName string, include, exclude []string, agents, project bool) (status, reason string) {
	return classifyForTarget(flatName, skillTargets, targetName, "", include, exclude, agents, project)
}

func classifyForTarget(flatName string, skillTargets []string, targetName, agent string, include, exclude []string, agents, project bool) (status, reason string) {
	// 1. Check SKILL.md targets field first
	if skillTargets != nil {
		if !matchesDeclaredTargets(skillTargets, targetName, agent, agents, project) {
			return "skill_target_mismatch", strings.Join(skillTargets, ", ")
		}
	}

	// Normalize patterns (trim whitespace, validate syntax) — same path as shouldSyncFlatName
	incNorm, excNorm, _ := normalizedFilterPatterns(include, exclude)

	// 2. Check include first (matches shouldSyncFlatName precedence)
	if len(incNorm) > 0 && !matchesAnyPattern(flatName, incNorm) {
		return "not_included", ""
	}

	// 3. Check exclude
	if pattern, matched := firstMatchingPattern(flatName, excNorm); matched {
		return "excluded", pattern
	}

	return "synced", ""
}
