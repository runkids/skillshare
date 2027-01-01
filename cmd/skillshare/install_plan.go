package main

import (
	"path/filepath"

	"skillshare/internal/install"
)

// installPlannedSkill identifies a selected skill or agent without claiming it was installed.
// Git paths are relative to the repository root, including an explicit subdirectory.
type installPlannedSkill struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Kind string `json:"kind,omitempty"` // "agent"; empty for a skill
}

// planAgents adds the selected agents to the plan, after the skills.
func (s *installLogSummary) planAgents(source *install.Source, agents []install.AgentInfo) {
	for _, agent := range agents {
		s.PlannedSkills = append(s.PlannedSkills, installPlannedSkill{Name: agent.Name, Path: plannedPath(source, agent.Path), Kind: "agent"})
	}
}

func plannedPath(source *install.Source, path string) string {
	if (source.IsGit() || source.Type.IsPackage()) && source.HasSubdir() {
		return filepath.ToSlash(filepath.Join(source.Subdir, path))
	}
	return path
}

func (s *installLogSummary) planSkills(source *install.Source, skills []install.SkillInfo) {
	if !s.DryRun {
		return
	}
	if source != nil && source.IsGit() {
		s.CloneURL = source.CloneURL
		s.Branch = source.Branch
	}
	s.PlannedSkills = make([]installPlannedSkill, 0, len(skills))
	for _, skill := range skills {
		s.PlannedSkills = append(s.PlannedSkills, installPlannedSkill{Name: skill.Name, Path: plannedPath(source, skill.Path)})
	}
}
