package server

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/update"
	"skillshare/internal/utils"
)

type updateRequest struct {
	Name  string `json:"name"`
	Kind  string `json:"kind,omitempty"`
	Force bool   `json:"force"`
	// Merge 3-way merges upstream changes into a skill or agent with local
	// edits instead of skipping it.
	Merge     bool `json:"merge"`
	All       bool `json:"all"`
	SkipAudit bool `json:"skipAudit"`
	// Branch reinstalls one skill from this branch of its recorded source.
	Branch string `json:"branch,omitempty"`
}

type updateResultItem struct {
	Name           string `json:"name"`
	Action         string `json:"action"` // "updated", "up-to-date", "skipped", "error", "blocked"
	Message        string `json:"message,omitempty"`
	IsRepo         bool   `json:"isRepo"`
	AuditRiskScore int    `json:"auditRiskScore,omitempty"`
	AuditRiskLabel string `json:"auditRiskLabel,omitempty"`
	Kind           string `json:"kind,omitempty"`
	// Code is "command.failed", "command.missing" or "command.not_approved" for a skill its CLI's
	// command updates; Output is then the end of what the CLI printed.
	Code   string `json:"code,omitempty"`
	Output string `json:"output,omitempty"`
	// repoSkip says why a tracked repo was skipped: "off-branch" or "dirty". The ops log
	// counts these as the CLI does.
	repoSkip string
}

// updateAllLogOutcome is the ops log status and message for Update all. As in the CLI,
// a repo checked out off its recorded branch fails the run; a dirty one does not.
func updateAllLogOutcome(results []updateResultItem) (status, msg string, failed, blocked int) {
	offBranch := 0
	for _, item := range results {
		switch {
		case item.Action == "error":
			failed++
		case item.Action == "blocked":
			blocked++
		case item.repoSkip == "off-branch":
			offBranch++
		}
	}
	var parts []string
	if blocked > 0 {
		parts = append(parts, fmt.Sprintf("%d update(s) blocked by security audit", blocked))
	}
	if failed > 0 {
		parts = append(parts, fmt.Sprintf("%d update(s) failed", failed))
	}
	if offBranch > 0 {
		parts = append(parts, fmt.Sprintf("%d repo(s) not on the tracked branch", offBranch))
	}
	if len(parts) == 0 {
		return "ok", "", failed, blocked
	}
	return "partial", strings.Join(parts, ", "), failed, blocked
}

// locallyModifiedCommand is the reason for a skill a CLI's command provides, which
// has no earlier copy to merge from either.
const locallyModifiedCommand = "was edited since install, and the edits cannot be merged with what its CLI provides (try force update)"

// locallyModifiedMessage is the reason a skill or agent edited since install is skipped;
// the dashboard offers Force Retry on its "(try force update)" hint.
const locallyModifiedMessage = "has local changes since install (try force update)"

// locallyModifiedLocalSource is the reason for a skill or agent from a local folder. It
// has no recorded commit to merge from, so the dashboard must not offer Merge.
const locallyModifiedLocalSource = "was edited since install, and its source is a local folder, so the edits cannot be merged (try force update)"

// updateFailure reports a failed skill or agent update, or a folder of skills
// that Update all left as it is. A merge conflict keeps
// the force hint: discarding the local edits is the other way to update.
func updateFailure(name, kind string, err error) updateResultItem {
	var kept *install.FolderKeptError
	if errors.As(err, &kept) {
		return updateResultItem{Name: name, Kind: kind, Action: "skipped", Message: kept.Reason}
	}
	var failed *install.CommandError
	if errors.As(err, &failed) {
		return updateResultItem{Name: name, Kind: kind, Action: "error", Message: err.Error(), Code: commandErrorCode(failed), Output: failed.Output}
	}
	if errors.Is(err, install.ErrCommandNotApproved) {
		return updateResultItem{Name: name, Kind: kind, Action: "skipped", Message: err.Error(), Code: "command.not_approved"}
	}
	message := err.Error()
	var conflict *install.MergeConflictError
	if errors.As(err, &conflict) {
		message += "; kept the local version (try force update)"
	}
	return updateResultItem{Name: name, Kind: kind, Action: "error", Message: message}
}

// updatedMessage describes a successful reinstall or merge.
func updatedMessage(result *install.InstallResult) string {
	if result != nil && result.Action == "merged" {
		return "merged local changes"
	}
	return "reinstalled from source"
}

func (s *Server) updateAuditThreshold() string {
	threshold, err := audit.NormalizeThreshold(s.auditThreshold())
	if err != nil {
		return audit.DefaultThreshold()
	}
	return threshold
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	var body updateRequest
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}

	if body.Force && body.Merge {
		writeError(w, http.StatusBadRequest, "force and merge cannot be combined")
		return
	}
	if body.Branch != "" && body.Merge {
		writeError(w, http.StatusBadRequest, "branch and merge cannot be combined")
		return
	}
	if body.Branch != "" && (body.All || body.Kind == "agent") {
		writeError(w, http.StatusBadRequest, "branch applies to a single skill only")
		return
	}

	defer s.trackProjectUpdate(body.Kind == "agent")()

	if body.All {
		results := s.updateAll(body.Force, body.SkipAudit, body.Merge)
		total := len(results)
		status, msg, failed, blocked := updateAllLogOutcome(results)
		s.writeOpsLog("update", status, start, map[string]any{
			"name":            "--all",
			"force":           body.Force,
			"merge":           body.Merge,
			"skip_audit":      body.SkipAudit,
			"results_total":   total,
			"results_failed":  failed,
			"results_blocked": blocked,
			"scope":           "ui",
		}, msg)
		writeJSON(w, map[string]any{"results": results})
		return
	}

	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required (or use all: true)")
		return
	}
	if body.Kind != "" && body.Kind != "skill" && body.Kind != "agent" {
		writeError(w, http.StatusBadRequest, "invalid kind: "+body.Kind)
		return
	}
	if body.Kind != "agent" && !validSourceName(body.Name) {
		writeError(w, http.StatusBadRequest, "invalid skill name: "+body.Name)
		return
	}

	var result updateResultItem
	if body.Branch != "" {
		result = s.switchSkillBranch(body.Name, body.Branch, body.Force, body.SkipAudit)
	} else {
		result = s.updateSingleByKind(body.Name, body.Kind, body.Force, body.SkipAudit, body.Merge)
	}
	status := "ok"
	msg := ""
	if result.Action == "error" {
		status = "error"
		msg = result.Message
	} else if result.Action == "blocked" {
		status = "error"
		msg = result.Message
	} else if result.Action == "skipped" {
		status = "partial"
		// The CLI fails on a repo it cannot pull: off its branch or with uncommitted changes.
		if result.repoSkip != "" {
			status = "error"
		}
		msg = result.Message
	}
	logArgs := map[string]any{
		"name":       body.Name,
		"force":      body.Force,
		"merge":      body.Merge,
		"skip_audit": body.SkipAudit,
		"scope":      "ui",
	}
	if body.Branch != "" {
		logArgs["branch"] = body.Branch
	}
	s.writeOpsLog("update", status, start, logArgs, msg)
	writeJSON(w, map[string]any{"results": []updateResultItem{result}})
}

func (s *Server) updateSingle(name string, force, skipAudit bool) updateResultItem {
	return s.updateSingleByKind(name, "", force, skipAudit, false)
}

func (s *Server) updateSingleByKind(name, kind string, force, skipAudit, merge bool) updateResultItem {
	name = path.Clean(filepath.ToSlash(name)) // "org/team/" names the same item as "org/team"
	if kind == "agent" {
		return s.updateAgent(name, force, skipAudit, merge)
	}
	walk := s.skillsWalk()
	// Try exact skill path first (prevents basename collision with nested repos)
	skillPath := filepath.Join(s.cfg.EffectiveSkillsSource(), name)
	if refusal := s.refuseFollowedCheckout(name, skillPath, []*sourcewalk.Follow{walk.Follow}); refusal != nil {
		return *refusal
	}
	// A tracked repo's own entry has a Source too; a reinstall would drop its
	// tracked state, so checkouts go to the tracked-repo update. A tracked repo
	// whose checkout is gone is not reinstalled, nor matched by basename.
	if entry := s.skillsStore.GetByPath(name); entry != nil && entry.Source != "" && !install.IsTrackedCheckout(skillPath) {
		return s.updateRegularSkill(name, skillPath, force, skipAudit, merge, walk.Follow)
	}

	// Try tracked repo (flat, nested, or basename fallback)
	repoName, repoPath, err := s.resolveTrackedRepo(name, walk)
	if err != nil {
		return updateResultItem{Name: name, Action: "error", Message: err.Error()}
	}
	if repoPath != "" {
		return s.updateTrackedRepo(repoName, repoPath, s.cfg.EffectiveSkillsSource(), force, skipAudit, walk.Follow)
	}

	return updateResultItem{
		Name:    name,
		Action:  "error",
		Message: fmt.Sprintf("'%s' not found as tracked repo or updatable skill", name),
	}
}

func (s *Server) updateAgent(name string, force, skipAudit, merge bool) updateResultItem {
	agentsSource := s.agentsSource()
	if agentsSource == "" {
		return updateResultItem{Name: name, Kind: "agent", Action: "error", Message: "agents source is not configured"}
	}

	// The dashboard names an agent repo by its folder.
	if validSourceName(name) {
		if repoPath := filepath.Join(agentsSource, filepath.FromSlash(name)); install.IsTrackedCheckout(repoPath) {
			item := s.updateTrackedRepo(name, repoPath, agentsSource, force, skipAudit)
			item.Kind = "agent"
			return item
		}
	}

	localAgent, err := resolveAgentResource(agentsSource, name)
	if err != nil {
		return updateResultItem{Name: name, Kind: "agent", Action: "error", Message: err.Error()}
	}

	if localAgent.RepoRelPath != "" {
		repoPath := filepath.Join(agentsSource, filepath.FromSlash(localAgent.RepoRelPath))
		item := s.updateTrackedRepo(agentMetaKey(localAgent.RelPath), repoPath, agentsSource, force, skipAudit)
		item.Kind = "agent"
		return item
	}

	metaKey := agentMetaKey(localAgent.RelPath)
	entry := s.agentsStore.GetByPath(metaKey)
	if entry == nil || entry.Source == "" {
		return updateResultItem{
			Name:    metaKey,
			Kind:    "agent",
			Action:  "skipped",
			Message: "agent is local and has no update source",
		}
	}

	discovery, err := install.DiscoverAgentSource(entry, s.projectRoot, s.parseOpts())
	if err != nil {
		return updateResultItem{Name: metaKey, Kind: "agent", Action: "error", Message: err.Error()}
	}
	defer install.CleanupDiscovery(discovery)

	if discovery.CommitHash != "" && discovery.CommitHash == entry.Version {
		return updateResultItem{Name: metaKey, Kind: "agent", Action: "up-to-date"}
	}

	target := discovery.InstalledAgent(s.agentsStore, metaKey, s.parseOpts())
	if target == nil {
		if entry.IsLocalSource() {
			return updateResultItem{Name: metaKey, Kind: "agent", Action: "error", Message: "local source not found: " + entry.Source}
		}
		return updateResultItem{
			Name:    metaKey,
			Kind:    "agent",
			Action:  "error",
			Message: fmt.Sprintf("agent path %q not found in repository", entry.Subdir),
		}
	}
	// A newer commit that left the agent's file alone has nothing to apply.
	if entry.TreeHash != "" && install.DiscoveredAgentBlobHash(discovery, *target) == entry.TreeHash {
		return updateResultItem{Name: metaKey, Kind: "agent", Action: "up-to-date"}
	}

	if path, ok := install.RecordedLocalPath(entry.Source, s.projectRoot); ok {
		hash, err := utils.FileHashFormatted(path)
		if err == nil && hash == entry.FileHashes[filepath.Base(localAgent.SourcePath)] {
			return updateResultItem{Name: metaKey, Kind: "agent", Action: "up-to-date"}
		}
	}

	// The record comes from a project config that has no pin.
	if !force && entry.Version == "" && len(entry.FileHashes) == 0 {
		return updateResultItem{Name: metaKey, Kind: "agent", Action: "skipped", Message: "installed version unknown, so it may hold edits (try force update)"}
	}

	// Checked only once there is a new version to write over the local edits.
	modified := !force && entry.AgentLocallyModified(localAgent.SourcePath)
	if modified && !merge {
		message := locallyModifiedMessage
		if entry.IsLocalSource() {
			message = locallyModifiedLocalSource
		}
		return updateResultItem{Name: metaKey, Kind: "agent", Action: "skipped", Message: message}
	}

	opts := install.InstallOptions{
		Kind:           "agent",
		Force:          force,
		Update:         true,
		SkipAudit:      skipAudit,
		AuditThreshold: s.updateAuditThreshold(),
		ParseOptions:   s.parseOpts(),
	}
	if s.IsProjectMode() {
		opts.AuditProjectRoot = s.projectRoot
	}
	if modified {
		opts.MergeBase = entry
	}
	res, err := install.UpdateInstalledAgent(discovery, s.agentsStore, agentsSource, metaKey, opts)
	if err != nil {
		return updateFailure(metaKey, "agent", err)
	}

	if st, loadErr := install.LoadMetadataWithMigration(agentsSource, install.MetadataKindAgent); loadErr == nil && st != nil {
		s.agentsStore = st
	}

	if res.Action == "up-to-date" {
		return updateResultItem{Name: metaKey, Kind: "agent", Action: "up-to-date"}
	}
	message := res.Action
	if message == "merged" {
		message = updatedMessage(res)
	} else if message == "" {
		message = "updated"
	}
	return updateResultItem{
		Name:    metaKey,
		Kind:    "agent",
		Action:  "updated",
		Message: message,
	}
}

// updateTrackedRepo runs the shared tracked-repo update and reports it as a
// result item. sourceDir is the skills or agents source root that holds the
// repo's metadata and accepted findings, as the CLI passes it.
func (s *Server) updateTrackedRepo(name, repoPath, sourceDir string, force, skipAudit bool, follow ...*sourcewalk.Follow) updateResultItem {
	if refusal := s.refuseFollowedCheckout(name, repoPath, follow); refusal != nil {
		return *refusal
	}
	opts := update.TrackedRepoOptions{
		ParseOptions: s.parseOpts(),
		SourceDir:    sourceDir,
		Force:        force,
		SkipAudit:    skipAudit,
		Threshold:    s.updateAuditThreshold(),
	}
	if len(follow) > 0 {
		opts.Follow = follow[0]
	}
	if s.IsProjectMode() {
		opts.ProjectRoot = s.projectRoot
	}
	res, err := update.TrackedRepo(repoPath, opts)

	item := updateResultItem{Name: name, IsRepo: true}
	var blocked *install.AuditGateError
	var opErr *update.Error
	switch {
	case errors.As(err, &blocked):
		item.Action = "blocked"
		item.Message = trackedBlockMessage(blocked)
		if res.InPlace {
			item.Message += "; the files are already in the checkout, put there by another tool"
		}
		return item
	case errors.As(err, &opErr) && opErr.Stage == update.StagePull:
		item.Action = "error"
		item.Message = opErr.Err.Error()
		var conflict *update.CommitsConflictError
		if !force && !errors.Is(err, install.ErrLinkOutside) && !errors.Is(err, install.ErrLoginRefused) && !errors.As(err, &conflict) {
			item.Message += " (try force update)"
		}
		return item
	case err != nil:
		item.Action = "error"
		item.Message = err.Error()
		return item
	}

	if res.MetadataErr != nil {
		log.Printf("warning: failed to refresh metadata for %s: %v", name, res.MetadataErr)
	}
	if res.MetadataChanged {
		if sourceDir == s.agentsSource() {
			if st, loadErr := install.LoadMetadataWithMigration(sourceDir, install.MetadataKindAgent); loadErr == nil {
				s.agentsStore = st
			}
		} else {
			s.reloadSkillsStore()
		}
	}
	switch res.Status {
	case update.StatusOffBranch:
		item.Action, item.repoSkip = "skipped", "off-branch"
		item.Message = install.OffBranchReason(res.Branch, res.TrackedBranch) + "; switch back to update it"
	case update.StatusDirty:
		item.Action, item.repoSkip = "skipped", "dirty"
		item.Message = "has uncommitted changes (use force to discard)"
		if detail := res.DirtyDetail(); detail != "" {
			item.Message += "; " + detail
		}
	case update.StatusUpToDate:
		item.Action = "up-to-date"
	default:
		item.Action = "updated"
		item.Message = fmt.Sprintf("%d commits, %d files changed", len(res.Info.Commits), res.Info.Stats.FilesChanged)
		for _, w := range res.Warnings {
			item.Message += "; " + w
		}
		if res.RecordErr != nil {
			item.Message += "; failed to record accepted findings: " + res.RecordErr.Error()
		}
		if res.Audit != nil {
			item.AuditRiskScore = res.Audit.RiskScore
			item.AuditRiskLabel = res.Audit.RiskLabel
		}
	}
	return item
}

// trackedBlockMessage words a blocked update for the dashboard, which offers
// Force Retry only for messages containing "blocked by security audit".
func trackedBlockMessage(e *install.AuditGateError) string {
	switch {
	case e.Rollback == install.RollbackUnavailable:
		return "security audit failed (" + e.RollbackNote() + ")"
	case e.ScanErr != nil:
		return "security audit failed: " + e.ScanErr.Error() + " (" + e.RollbackNote() + ")"
	case e.Rollback == install.RolledBack:
		return fmt.Sprintf("blocked by security audit — findings at/above %s detected, rolled back", e.Threshold)
	}
	return fmt.Sprintf("blocked by security audit — findings at/above %s detected (%s)", e.Threshold, e.RollbackNote())
}

// switchSkillBranch reinstalls a skill from another branch of its recorded
// source. Tracked repos change branch with git checkout instead.
func (s *Server) switchSkillBranch(name, branch string, force, skipAudit bool) updateResultItem {
	name = path.Clean(filepath.ToSlash(name))
	skillPath := filepath.Join(s.cfg.EffectiveSkillsSource(), name)
	if entry := s.skillsStore.GetByPath(name); entry == nil || entry.Source == "" || entry.Tracked || install.IsTrackedCheckout(skillPath) {
		return updateResultItem{Name: name, Action: "error", Message: "only a skill installed from a remote source can switch branch"}
	}
	walk := s.skillsWalk()
	opts := s.skillUpdateOpts(force, skipAudit)
	opts.SourceFollow = walk.Follow
	result := s.reinstallRegularSkill(name, skillPath, branch, false, opts)
	if result.Action == "updated" && s.IsProjectMode() {
		// config.yaml declares the branch teammates install from, so it follows
		// the switch; other declarations stay as the shared file has them.
		for i := range s.projectCfg.Skills {
			if skill := &s.projectCfg.Skills[i]; skill.FullName() == name {
				skill.Branch = branch
				if err := s.projectCfg.Save(s.projectRoot); err != nil {
					result.Message += "; failed to record the branch in config.yaml: " + err.Error()
				}
				break
			}
		}
	}
	return result
}

func (s *Server) updateRegularSkill(name, skillPath string, force, skipAudit, merge bool, follow ...*sourcewalk.Follow) updateResultItem {
	opts := s.skillUpdateOpts(force, skipAudit)
	if len(follow) > 0 {
		opts.SourceFollow = follow[0]
	}
	opts.Commands = approvedCommands()
	defer opts.Commands.Close()
	return s.reinstallRegularSkill(name, skillPath, "", merge, opts)
}

// reinstallRefusal says why name must not be reinstalled from its record, or
// returns nil when it may be.
func (s *Server) reinstallRefusal(name, skillPath string, entry *install.MetadataEntry) *updateResultItem {
	refuse := func(message string) *updateResultItem {
		return &updateResultItem{Name: name, Action: "error", Message: message}
	}
	// A reinstall would replace a tracked repo's folder, local edits included.
	if entry.Tracked && utils.IsTrackedRepoDir(filepath.Base(name)) && !install.IsTrackedCheckout(skillPath) {
		if install.CanRestoreGit(skillPath) {
			scope := "-g"
			if s.IsProjectMode() {
				scope = "-p"
			}
			return refuse(fmt.Sprintf("tracked repo '%s': %s; run 'skillshare install %s' to restore it", name, install.MissingGitReason, scope))
		}
		return refuse(fmt.Sprintf("tracked repo '%s' is declared in metadata but missing on disk", name))
	}
	// A reinstall would drop the bundle ownership; the bundle updates its skills.
	if bErr := install.BundleSkillError(name, entry); bErr != nil {
		return refuse(bErr.Error())
	}
	return nil
}

// reinstallRegularSkill reinstalls a skill from its recorded source, from
// branch when set and from the recorded branch otherwise.
func (s *Server) reinstallRegularSkill(name, skillPath, branch string, merge bool, opts install.InstallOptions) updateResultItem {
	if refusal := s.refuseFollowedCheckout(name, skillPath, []*sourcewalk.Follow{opts.SourceFollow}); refusal != nil {
		return *refusal
	}
	entry := s.skillsStore.GetByPath(name)
	if entry == nil {
		return updateResultItem{Name: name, Action: "error", Message: "no metadata found"}
	}
	if refusal := s.reinstallRefusal(name, skillPath, entry); refusal != nil {
		return *refusal
	}
	modified := !opts.Reinstall && entry.LocallyModified(skillPath, opts.SourceFollow)
	if modified && entry.IsLocalSource() {
		return updateResultItem{Name: name, Action: "skipped", Message: locallyModifiedLocalSource}
	}
	if modified && entry.IsCommand() {
		return updateResultItem{Name: name, Action: "skipped", Message: locallyModifiedCommand}
	}
	if modified && !merge {
		return updateResultItem{Name: name, Action: "skipped", Message: locallyModifiedMessage}
	}
	source, err := install.RecordedSource(entry, s.parseOpts())
	if err != nil {
		return updateResultItem{
			Name:    name,
			Action:  "error",
			Message: "invalid source: " + err.Error(),
		}
	}
	if branch == "" {
		branch = entry.Branch
	}
	source.ApplyRecordedBranch(branch)

	sourceDir := s.cfg.EffectiveSkillsSource()
	if modified {
		opts.MergeBase = entry
	}
	result, err := install.Install(source, skillPath, opts)
	if err != nil {
		return updateFailure(name, "", err)
	}

	if st, loadErr := install.LoadMetadataWithMigration(sourceDir, ""); loadErr == nil && st != nil {
		s.skillsStore = st
	}

	if result != nil && result.Action == "up-to-date" {
		return updateResultItem{Name: name, Action: "up-to-date"}
	}
	item := updateResultItem{
		Name:    name,
		Action:  "updated",
		Message: updatedMessage(result),
	}
	if result != nil && result.AuditRiskLabel != "" {
		item.AuditRiskScore = result.AuditRiskScore
		item.AuditRiskLabel = result.AuditRiskLabel
	}
	return item
}

func (s *Server) updateAll(force, skipAudit, merge bool) []updateResultItem {
	var results []updateResultItem

	// Update tracked repos
	walk := s.skillsWalk()
	repos, err := install.GetTrackedRepos(s.cfg.EffectiveSkillsSource(), walk)
	if err == nil {
		for _, repo := range repos {
			if s.stopping.Load() {
				results = append(results, notAttempted(repo))
				continue
			}
			repoPath := filepath.Join(s.cfg.EffectiveSkillsSource(), repo)
			results = append(results, s.updateTrackedRepo(repo, repoPath, s.cfg.EffectiveSkillsSource(), force, skipAudit, walk.Follow))
		}
	}

	// Update regular skills with source metadata
	skills, skipped, err := getServerUpdatableSkills(s.cfg.EffectiveSkillsSource(), s.skillsStore, walk, repos, s.projectRoot)
	results = append(results, skipped...)
	if err == nil {
		batch := s.newSkillBatch(skills, force, skipAudit, merge, walk.Follow)
		batch.all = true
		defer batch.commands.Close()
		for _, skill := range skills {
			results = append(results, batch.update(skill))
		}
	}

	return results
}

// notAttempted reports an item left out because the server is stopping.
func notAttempted(name string) updateResultItem {
	return updateResultItem{Name: name, Action: "error", Message: install.NotAttempted(install.ErrStopping).Error()}
}

// skillUpdateOpts returns the install options every regular-skill update uses.
func (s *Server) skillUpdateOpts(force, skipAudit bool) install.InstallOptions {
	opts := install.InstallOptions{
		ParseOptions:   s.parseOpts(),
		Force:          true,
		AuditOverride:  force,
		Reinstall:      force,
		Update:         true,
		SkipAudit:      skipAudit,
		AuditThreshold: s.updateAuditThreshold(),
		SourceDir:      s.cfg.EffectiveSkillsSource(),
	}
	if s.IsProjectMode() {
		opts.AuditProjectRoot = s.projectRoot
	}
	return opts
}

// skillBatch updates the regular skills of one request. Skills installed from
// the same repository and branch share one fetch, and a skill that already
// matches the fetched state is reported up to date instead of reinstalled, as
// `skillshare update` does. Callers hold s.mu for every update call.
type skillBatch struct {
	s         *Server
	names     []string // every regular skill the request updates
	force     bool
	skipAudit bool
	merge     bool
	all       bool // everything is updated, not the skills someone named
	follow    *sourcewalk.Follow
	done      map[string]updateResultItem // results of the repositories already fetched
	commands  *install.CommandRunner      // one per batch, so a CLI that provides several skills runs once
}

func (s *Server) newSkillBatch(names []string, force, skipAudit, merge bool, follow *sourcewalk.Follow) *skillBatch {
	return &skillBatch{s: s, names: names, force: force, skipAudit: skipAudit, merge: merge, follow: follow, done: make(map[string]updateResultItem), commands: approvedCommands()}
}

// alone updates one skill without the fetch its repository's other skills share.
func (b *skillBatch) alone(name, skillPath string) updateResultItem {
	if b.s.stopping.Load() {
		return notAttempted(name)
	}
	opts := b.s.skillUpdateOpts(b.force, b.skipAudit)
	opts.SourceFollow = b.follow
	opts.UpdateAll = b.all
	opts.Commands = b.commands
	return b.s.reinstallRegularSkill(name, skillPath, "", b.merge, opts)
}

// update returns the result for one skill. The first skill of a repository
// fetches it and settles every other skill of the request that shares it.
func (b *skillBatch) update(name string) updateResultItem {
	if item, ok := b.done[name]; ok {
		return item
	}
	entry := b.s.skillsStore.GetByPath(name)
	// In a batch a bundle skill is skipped like a modified one; its bundle updates it.
	if bErr := install.BundleSkillError(name, entry); bErr != nil {
		return updateResultItem{Name: name, Action: "skipped", Message: bErr.Error()}
	}
	if entry == nil || entry.RepoURL == "" {
		skillPath := filepath.Join(b.s.cfg.EffectiveSkillsSource(), name)
		return b.alone(name, skillPath)
	}
	if b.s.stopping.Load() {
		return notAttempted(name) // without the fetch
	}
	b.updateRepo(entry.RepoURL, entry.Branch)
	return b.done[name]
}

// updateRepo fetches one repository and updates the request's skills recorded
// from it at branch.
func (b *skillBatch) updateRepo(repoURL, branch string) {
	s := b.s
	sourceDir := s.cfg.EffectiveSkillsSource()
	targets := make(map[string]string) // repo subdir → skill path
	owners := make(map[string]string)  // repo subdir → skill name
	sources := make(map[string]string) // skill name → the source its record keeps
	for _, name := range b.names {
		if _, ok := b.done[name]; ok {
			continue
		}
		entry := s.skillsStore.GetByPath(name)
		if entry == nil || entry.Bundle != "" || entry.RepoURL != repoURL || entry.Branch != branch {
			continue
		}
		skillPath := filepath.Join(sourceDir, name)
		if install.IsGitRepo(skillPath) {
			// A skill kept as a checkout updates by pulling; a copy from the
			// shared fetch would replace its repository.
			b.done[name] = b.alone(name, skillPath)
			continue
		}
		if refusal := s.refuseFollowedCheckout(name, skillPath, []*sourcewalk.Follow{b.follow}); refusal != nil {
			b.done[name] = *refusal
			continue
		}
		if install.IsFolderInstall(skillPath, entry) || !b.force && entry.LocallyModified(skillPath, b.follow) {
			// A merge needs this skill's own base, not the shared fetch, which
			// does not know folders either.
			b.done[name] = b.alone(name, skillPath)
			continue
		}
		subdir := entry.Subdir
		if subdir == "" {
			subdir = "."
		}
		if owners[subdir] == name {
			continue // named twice in the request
		}
		if _, taken := targets[subdir]; taken {
			// A second local copy of the same repo path updates on its own.
			b.done[name] = b.alone(name, skillPath)
			continue
		}
		targets[subdir] = skillPath
		owners[subdir] = name
		sources[name] = install.RecordedSourceString(entry, s.parseOpts())
	}
	if len(targets) == 0 {
		return
	}

	opts := s.skillUpdateOpts(b.force, b.skipAudit)
	opts.SourceFollow = b.follow
	opts.StopBatch = s.stopping.Load
	res, err := install.UpdateSkillsFromRepo(repoURL, branch, targets, opts)
	for subdir, name := range owners {
		item := updateResultItem{Name: name}
		switch {
		case err != nil && res == nil:
			item.Action, item.Message = "error", err.Error()
		case res.Errors[subdir] != nil:
			item.Action, item.Message = "error", res.Errors[subdir].Error()
		case res.Results[subdir] != nil:
			item.Action, item.Message = "updated", "reinstalled from source"
			if label := res.Results[subdir].AuditRiskLabel; label != "" {
				item.AuditRiskScore = res.Results[subdir].AuditRiskScore
				item.AuditRiskLabel = label
			}
		case res.Current[subdir]:
			item.Action = "up-to-date"
		default:
			item.Action = "skipped"
		}
		b.done[name] = item
	}
	if res == nil || s.reloadSkillsStore() != nil {
		return
	}
	// The shared fetch records each source in the repository's canonical
	// spelling. Declarations match the spelling a skill was installed with, so
	// the record keeps it, as updating one skill does.
	respelled := false
	for name, source := range sources {
		if entry := s.skillsStore.GetByPath(name); entry != nil && entry.Source != source && b.done[name].Action == "updated" {
			entry.Source = source
			respelled = true
		}
	}
	if respelled {
		if saveErr := s.skillsStore.Save(sourceDir); saveErr != nil {
			log.Printf("warning: failed to keep recorded sources: %v", saveErr)
		}
	}
}

// A skipped parent must not hide independently installed children.
func getServerUpdatableSkills(sourceDir string, store *install.MetadataStore, walk sourcewalk.Options, repos []string, projectRoot string) ([]string, []updateResultItem, error) {
	var skills []string
	var skipped []updateResultItem
	nested := install.NestedInstalls(sourceDir, store, repos)
	walkRoot := utils.ResolveSymlink(sourceDir)
	err := sourcewalk.WalkDir(walkRoot, walk, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path == walkRoot {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		name := d.Name()
		// Skip hidden directories and .git
		if name == ".git" || (len(name) > 0 && name[0] == '.') {
			return filepath.SkipDir
		}
		// Skip tracked repos (_ prefix with .git inside)
		if len(name) > 0 && name[0] == '_' {
			return filepath.SkipDir
		}
		// Check if this directory has updatable metadata
		relName := filepath.Base(path)
		if relP, relErr2 := filepath.Rel(walkRoot, path); relErr2 == nil {
			relName = filepath.ToSlash(relP)
		}
		entry := store.GetByPath(relName)
		if entry == nil || entry.Source == "" {
			return nil // continue walking into subdirectories
		}
		if entry.Bundle != "" {
			return filepath.SkipDir // an unpacked plugin bundle updates its own skills
		}
		var reason string
		if child := nested[relName]; child != nil {
			reason = child.Error()
		} else if install.IsFolderInstall(path, entry) {
			from, ok := "", true // a repository's folder is compared again once it is fetched
			if entry.IsLocalSource() {
				from, ok = install.RecordedLocalPath(entry.Source, projectRoot)
			}
			if !ok {
				reason = "cannot resolve local source"
			} else {
				reason, _ = install.FolderInstallChanged(relName, path, from, entry, walk.Follow, nil, "")
			}
		}
		if reason != "" {
			skipped = append(skipped, updateResultItem{Name: relName, Action: "skipped", Message: reason})
			return nil
		}
		skills = append(skills, relName)
		return filepath.SkipDir // don't recurse into skill directories
	})
	return skills, skipped, err
}

// trackProjectUpdate returns a function to call after the update, holding s.mu:
// the project config follows the records the update rewrote because their source
// did not parse (config.FollowRepairedSources), then the lockfile pins of the
// skills it changed move. With agents the same goes for its agents. Global mode
// has neither.
func (s *Server) trackProjectUpdate(agents bool) func() {
	if !s.IsProjectMode() {
		return func() {}
	}
	sourceDir := s.cfg.EffectiveSkillsSource()
	before := install.LoadMetadataOrNew(sourceDir)
	trackLock := s.trackProjectLock()
	agentsDone, _, err := s.trackProjectAgents(agents)
	if err != nil {
		log.Printf("warning: failed to read the project's agents: %v", err)
		agentsDone = func(...string) []string { return nil }
	}
	return func() {
		// Another request or a CLI command can have changed the config meanwhile.
		if err := s.reloadConfig(); err != nil {
			log.Printf("warning: failed to reload project config: %v", err)
		}
		if err := config.FollowRepairedSources(s.projectRoot, s.projectCfg, before, install.LoadMetadataOrNew(sourceDir), s.parseOpts()); err != nil {
			log.Printf("warning: failed to update project config: %v", err)
		}
		trackLock()
		agentsDone()
	}
}

// trackProjectLock returns a function for defer: it moves the lockfile pins of
// the skills the request changed. Global mode has no lockfile.
func (s *Server) trackProjectLock() func() {
	if !s.IsProjectMode() {
		return func() {}
	}
	done := config.TrackProjectLock(s.projectRoot, s.projectCfg, s.cfg.EffectiveSkillsSource())
	return func() {
		if err := done(s.projectCfg); err != nil {
			log.Printf("warning: failed to update %s: %v", install.LockFileName, err)
		}
	}
}
