package server

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"

	"skillshare/internal/check"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/sourcewalk"
)

type repoCheckResult struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Behind  int    `json:"behind"`
	Message string `json:"message,omitempty"`
}

type skillCheckResult struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	InstalledAt string `json:"installed_at,omitempty"`
	Kind        string `json:"kind,omitempty"`
	Message     string `json:"message,omitempty"`
	// DefaultBranch names the branch the remote HEAD points at, so a source
	// link can open that branch instead of HEAD.
	DefaultBranch string `json:"default_branch,omitempty"`
}

// newSkillResult is a skill added to a source repository since the user last
// installed or updated from it, and not installed. Source is the clone URL
// and Branch is set when it is not the default: what install takes. Into is
// the folder the skills already installed from the source share.
type newSkillResult struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Branch string `json:"branch,omitempty"`
	Path   string `json:"path"`
	Into   string `json:"into,omitempty"`
}

// dashboardNewSkills converts what a run of plan found added upstream.
func dashboardNewSkills(plan *check.Resolution) []newSkillResult {
	out := []newSkillResult{}
	for _, n := range plan.NewSkills() {
		out = append(out, newSkillResult{Name: n.Name, Source: n.RepoURL, Branch: n.Branch, Path: n.Path, Into: n.Group})
	}
	return out
}

// checkNames reads the names query param (comma-separated): the tracked repos
// and skills a check is limited to. Without it, nil: everything is checked.
func checkNames(r *http.Request) map[string]bool {
	param := r.URL.Query().Get("names")
	if param == "" {
		return nil
	}
	only := map[string]bool{}
	for name := range strings.SplitSeq(param, ",") {
		if name = strings.TrimSpace(name); name != "" {
			only[name] = true
		}
	}
	return only
}

// planSkillCheck plans the update check of every installed skill outside a
// followed checkout, or of those in only when it is not nil. It takes
// s.mu.RLock, so the caller must not hold s.mu.
func (s *Server) planSkillCheck(sourceDir, projectRoot string, walk sourcewalk.Options, only map[string]bool) *check.Resolution {
	names, _ := install.GetUpdatableSkills(sourceDir)
	var skills []check.Skill
	for _, name := range names {
		if only != nil && !only[name] {
			continue
		}
		if install.FollowedCheckout(filepath.Join(sourceDir, name), walk.Follow) != "" {
			continue
		}
		skills = append(skills, check.Skill{Name: name, Entry: s.skillEntry(name), Dir: filepath.Join(sourceDir, name), Follow: walk.Follow})
	}
	plan := check.Plan(skills, projectRoot)
	// From disk: installs and updates record their baselines there.
	plan.FindNew(install.LoadMetadataOrNew(sourceDir))
	return plan
}

// dashboardSkillResults converts resolved statuses to the dashboard payload,
// which is narrower than the CLI's: a skill without a remote carries only its
// name, status and message.
func dashboardSkillResults(results []check.SkillResult) []skillCheckResult {
	out := make([]skillCheckResult, 0, len(results))
	for _, r := range results {
		if r.Local {
			out = append(out, skillCheckResult{Name: r.Name, Status: r.Status, Message: r.Message})
			continue
		}
		out = append(out, skillCheckResult{
			Name:          r.Name,
			Source:        r.Source,
			Version:       r.Version,
			Status:        r.Status,
			InstalledAt:   r.InstalledAt,
			Message:       r.Message,
			DefaultBranch: r.DefaultBranch,
		})
	}
	return out
}

// dashboardAgentResults converts agent statuses to the dashboard payload.
func dashboardAgentResults(results []check.AgentCheckResult) []skillCheckResult {
	out := make([]skillCheckResult, 0, len(results))
	for _, r := range results {
		out = append(out, skillCheckResult{Name: r.Name, Source: r.Source, Version: r.Version, Status: r.Status, Message: r.Message, DefaultBranch: r.DefaultBranch})
	}
	return out
}

// checkTrackedRepo checks one tracked repo with the same logic as the CLI:
// auth-aware fetch and a reported dirty-check error.
func checkTrackedRepo(sourceDir, name string, parseOpts install.ParseOptions) repoCheckResult {
	out := check.ParallelCheckRepos([]check.RepoCheckInput{{Name: name, RepoPath: filepath.Join(sourceDir, name), SourceDir: sourceDir, ParseOptions: parseOpts}}, nil)[0]
	return repoCheckResult{Name: out.Name, Status: out.Status, Behind: out.Behind, Message: out.Message}
}

// checkInstallRecords reports install records or a project lockfile that cannot
// be read, as the check command does before it checks anything.
func checkInstallRecords(sourceDir, projectRoot string) error {
	if err := install.CheckMetadata(sourceDir); err != nil || projectRoot == "" {
		return err
	}
	_, err := install.LoadLock(projectdir.Resolve(projectRoot))
	return err
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before the check.
	s.mu.RLock()
	sourceDir := s.skillsSource()
	projectRoot := s.projectRoot
	walk := s.skillsWalk()
	parseOpts := s.parseOpts()
	// An update writes these files under the lock.
	recordsErr := checkInstallRecords(sourceDir, projectRoot)
	s.mu.RUnlock()

	if recordsErr != nil {
		writeError(w, http.StatusInternalServerError, recordsErr.Error())
		return
	}
	repos, linked := dashboardRepos(sourceDir, walk)
	plan := s.planSkillCheck(sourceDir, projectRoot, walk, nil)

	var repoResults []repoCheckResult
	for _, repo := range repos {
		repoResults = append(repoResults, checkTrackedRepo(sourceDir, repo, parseOpts))
	}

	// Without a context the check runs to completion, so the error is always nil.
	resolved, _ := plan.Run(context.Background(), check.Options{ParseOptions: parseOpts})
	skillResults := dashboardSkillResults(resolved)

	if repoResults == nil {
		repoResults = []repoCheckResult{}
	}
	writeJSON(w, map[string]any{
		"tracked_repos": repoResults,
		"linked_repos":  linked,
		"skills":        skillResults,
		"new_skills":    dashboardNewSkills(plan),
	})
}
