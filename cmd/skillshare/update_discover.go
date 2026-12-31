package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/check"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// noteNewUpstream remembers skills an update found added upstream, once each.
func (uc *updateContext) noteNewUpstream(fresh []install.NewUpstreamSkill) {
	for _, n := range fresh {
		if !slices.Contains(uc.newUpstream, n) {
			uc.newUpstream = append(uc.newUpstream, n)
		}
	}
}

// updateSingleSkill is updateRegularSkill that also reports the skills added
// upstream: it holds back the sync hint, which reportUpstream folds into one
// Next block with its own.
func updateSingleSkill(uc *updateContext, name string) (updateResult, error) {
	defer func() { uc.commands.Close() }()
	r, err := updateRegularSkill(uc, name)
	r.addSingleItem(name, "skill", err)
	if len(uc.newUpstream) == 0 {
		return r, err
	}
	installed, upErr := uc.reportUpstream(&r)
	next := uc.upstreamNext()
	if r.updated > 0 || installed > 0 {
		next = append([]string{"skillshare sync", "link the changes into your targets"}, next...)
	}
	scopedNext(next...)
	return r, errors.Join(err, upErr)
}

// reportUpstream is the end of an update that found skills added upstream:
// with --discover it installs them and lists the outcome, without it says how
// many were left. It returns how many it installed, and an error when the
// audit blocked any. It runs before the closing summary.
func (uc *updateContext) reportUpstream(r *updateResult) (int, error) {
	if len(uc.newUpstream) == 0 || uc.opts.dryRun {
		return 0, nil
	}
	if !uc.opts.discover {
		n := len(uc.newUpstream)
		verb := "were"
		if n == 1 {
			verb = "was"
		}
		ui.Note(fmt.Sprintf("%s upstream %s not installed", plural(n, "new skill"), verb))
		r.newSkills = uc.newSkillsJSON()
		return 0, nil
	}

	ui.Section("New upstream")
	results, batchErr := uc.installNewUpstream()
	names := make([]string, len(results))
	for i, res := range results {
		names[i] = res.name
	}
	width := ui.RowWidth(names...)
	blocked := 0
	var installed []string
	for _, res := range results {
		ui.Row(res.mark, res.name, res.detail, width)
		if uc.opts.auditVerbose {
			for _, line := range res.findings {
				fmt.Println("  " + line)
			}
		}
		switch res.item.Status {
		case "installed":
			installed = append(installed, res.path)
		case "security_blocked":
			blocked++
			r.newBlocked++
		case "skipped", "failed":
			r.skipped++
		}
		if res.left != nil {
			uc.newLeft = append(uc.newLeft, *res.left)
		}
		r.items = append(r.items, res.item)
	}
	batchErr = uc.discoverStopError(batchErr, false)
	r.newSkills = uc.newSkillsJSON()
	// Findings below the threshold, under the rows they belong to, as a batch
	// install shows them.
	for _, res := range results {
		if len(res.warnings) > 0 {
			renderInstallWarningsWithResult(res.name, res.warnings, uc.opts.auditVerbose, res.result)
		}
	}
	fmt.Println()
	if len(installed) > 0 && uc.reconcile != nil {
		if err := uc.reconcile(installed...); err != nil {
			ui.Warning("Failed to record the new skills in the config: %v", err)
		}
	}
	if blocked > 0 {
		return len(installed), errors.Join(batchErr, fmt.Errorf("%s blocked by security audit", plural(blocked, "new skill")))
	}
	return len(installed), batchErr
}

// newSkillsLeft is the new skills an update left uninstalled. The update
// recorded them as seen, so a later update --discover would not find them
// again: without --discover that is every new skill, with it the ones the
// audit blocked or whose install failed. A dry run records nothing.
func (uc *updateContext) newSkillsLeft() []install.NewUpstreamSkill {
	switch {
	case uc.opts.dryRun:
		return nil
	case uc.opts.discover:
		return uc.newLeft
	default:
		return uc.newUpstream
	}
}

// newSkillsJSON is newSkillsLeft in the form check --json reports new skills.
func (uc *updateContext) newSkillsJSON() []checkNewSkill {
	var out []checkNewSkill
	for _, n := range uc.newSkillsLeft() {
		src, _ := install.RedactRepoURL(n.RepoURL)
		out = append(out, checkNewSkill{Name: skillNameOf(n.RepoURL, n.Path), Source: src, Branch: n.Branch, Path: n.Path})
	}
	return out
}

// upstreamNext is the Next rows that install the skills newSkillsLeft names.
func (uc *updateContext) upstreamNext() []string {
	verb := "install "
	if uc.opts.discover {
		verb = "review and install "
	}
	store := install.LoadMetadataOrNew(uc.sourcePath)
	var next []string
	for _, n := range uc.newSkillsLeft() {
		// The path selects exactly the skill; --skill matches the name in
		// SKILL.md, which the update has not read.
		src := n.RepoURL
		if source, err := install.ParseSourceWithOptions(n.RepoURL, uc.parseOpts); err == nil {
			source.ApplyRecordedBranch(n.Branch)
			src = install.UpstreamSkillSource(source, n.Path)
		}
		src, _ = install.RedactRepoURL(src)
		cmd := "skillshare install " + src
		if n.Branch != "" {
			cmd += " --branch " + n.Branch
		}
		if groups := store.InstalledGroups(n.RepoURL, n.Branch); len(groups) == 1 && groups[0] != "" {
			cmd += " --into " + groups[0]
		}
		next = append(next, cmd, verb+skillNameOf(n.RepoURL, n.Path))
	}
	return next
}

// installLeftHint says how to get the new skills an interrupted --discover left:
// their baseline has moved, so another run does not find them.
const installLeftHint = "install each remaining new skill from its listed source, since another run does not offer them again"

// discoverStopError words an interrupt for a --discover that left new skills.
// updates says whether updates were left too, which another run does finish.
func (uc *updateContext) discoverStopError(err error, updates bool) error {
	if !errors.Is(err, install.ErrInterrupted) || !uc.opts.discover || len(uc.newLeft) == 0 {
		return err
	}
	if updates {
		return errors.New("install interrupted; run it again to finish the updates, and " + installLeftHint)
	}
	return errors.New("install interrupted; " + installLeftHint)
}

// upstreamResult is one row of the New upstream section.
type upstreamResult struct {
	mark, name, detail string
	item               updateJSONItem
	// left is the skill when the audit blocked it or its install failed.
	left *install.NewUpstreamSkill
	// findings are the lines of a blocked audit, shown with --audit-verbose.
	findings []string
	// path is where an installed skill is, below the source.
	path string
	// warnings and result are an installed skill's audit below the threshold.
	warnings []string
	result   *install.InstallResult
}

// installNewUpstream installs the skills the update found added upstream, each
// beside the skills already installed from its source and through the same
// install and audit as skillshare install. A skill whose name is taken is
// skipped.
func (uc *updateContext) installNewUpstream() ([]upstreamResult, error) {
	type repoKey struct{ url, branch string }
	var order []repoKey
	byRepo := map[repoKey][]string{}
	for _, n := range uc.newUpstream {
		k := repoKey{n.RepoURL, n.Branch}
		if _, ok := byRepo[k]; !ok {
			order = append(order, k)
		}
		byRepo[k] = append(byRepo[k], n.Path)
	}

	var results []upstreamResult
	var batchErr error
	for _, k := range order {
		paths := byRepo[k]
		if batchErr == nil {
			var rows []upstreamResult
			rows, batchErr = installUpstreamFromRepo(uc, k.url, k.branch, paths)
			results = append(results, rows...)
			paths = paths[len(rows):]
		}
		// The baseline has moved, so keep a retry hint for every unattempted path.
		for _, p := range paths {
			uc.newLeft = append(uc.newLeft, install.NewUpstreamSkill{RepoURL: k.url, Branch: k.branch, Path: p})
		}
	}
	return results, batchErr
}

// installUpstreamFromRepo is replaced in tests.
var installUpstreamFromRepo = (*updateContext).installFromRepo

func (uc *updateContext) installFromRepo(repoURL, branch string, paths []string) ([]upstreamResult, error) {
	label := check.RepoLabel(repoURL)
	failAll := func(msg string) []upstreamResult {
		var out []upstreamResult
		for _, p := range paths {
			name := skillNameOf(repoURL, p)
			out = append(out, upstreamResult{
				mark: ui.MarkFail, name: name, detail: ui.DimText(label + " · " + p + " · " + msg),
				item: updateJSONItem{Name: name, Type: "skill", Status: "failed", Error: msg},
				left: &install.NewUpstreamSkill{RepoURL: repoURL, Branch: branch, Path: p},
			})
		}
		return out
	}

	source, err := install.ParseSourceWithOptions(repoURL, uc.parseOpts)
	if err != nil {
		return failAll(err.Error()), nil
	}
	source.ApplyRecordedBranch(branch)

	spinner := ui.StartSpinner("Fetching " + label + "...")
	discovery, err := install.DiscoverFromGit(source)
	spinner.Stop()
	if err != nil {
		_, redact := install.RedactRepoURL(repoURL)
		return failAll("could not fetch: " + redact.Replace(err.Error())), nil
	}
	defer install.CleanupDiscovery(discovery)

	found := map[string]install.SkillInfo{}
	for _, s := range discovery.Skills {
		found[s.Path] = s
	}

	opts := uc.makeInstallOpts()
	// A skill the user has never seen has no earlier trust that --force could
	// carry over: the audit stays on unless --skip-audit says otherwise.
	opts.Force, opts.Update, opts.Reinstall, opts.AuditOverride = false, false, false, false
	opts.AuditConfirm = interactiveAuditConfirm(uc.opts.jsonOutput, "Install anyway?", "installed")
	// Beside the skills already installed from this source, when they agree.
	if groups := install.LoadMetadataOrNew(uc.sourcePath).InstalledGroups(repoURL, branch); len(groups) == 1 {
		opts.Into = groups[0]
	}
	taken := installedSkillNames(uc.sourcePath, uc.follow)

	var out []upstreamResult
	saved := 0
	batch := newMetadataBatch(uc.sourcePath, install.MetadataBatchOptions{
		CatchSignals: true,
		Discovery:    discovery,
		OnFlush:      func() { saved = len(out) },
	})
	defer func() { _ = batch.Close() }()
	batchOpts := batch.InstallOptions(opts)

	for _, p := range paths {
		if batch.Halted() {
			break
		}
		skill, ok := found[p]
		if !ok {
			name := skillNameOf(repoURL, p)
			out = append(out, upstreamResult{
				mark: ui.MarkWarn, name: name, detail: ui.DimText(label + " · " + p + " · no longer in the repository"),
				item: updateJSONItem{Name: name, Type: "skill", Status: "skipped", Error: "no longer in the repository"},
			})
			continue
		}
		dest := destWithInto(uc.sourcePath, opts, skill.Name)
		where := ui.DimText(label + " · " + p)
		if _, err := os.Lstat(dest); err == nil || incomingNameTaken(taken, discovery, skill) {
			out = append(out, upstreamResult{
				mark: ui.MarkWarn, name: skill.Name, detail: where + " " + ui.DimText("· name already in use"),
				item: updateJSONItem{Name: skill.Name, Type: "skill", Status: "skipped", Error: "name already in use"},
			})
			continue
		}
		left := &install.NewUpstreamSkill{RepoURL: repoURL, Branch: branch, Path: p}
		if err := ensureIntoDirExists(uc.sourcePath, opts); err != nil {
			out = append(out, upstreamResult{
				mark: ui.MarkFail, name: skill.Name, detail: where + " " + ui.DimText("· "+err.Error()),
				item: updateJSONItem{Name: skill.Name, Type: "skill", Status: "failed", Error: err.Error()},
				left: left,
			})
			continue
		}

		spinner := ui.StartSpinner("Installing " + skill.Name + "...")
		res, err := install.InstallFromDiscovery(discovery, skill, dest, batchOpts)
		spinner.Stop()
		if errors.Is(err, install.ErrNotAttempted) {
			break // the batch stopped during its audit
		}
		switch {
		case err == nil:
			out = append(out, upstreamResult{
				mark: ui.MarkOK, name: skill.Name, detail: where,
				item:     updateJSONItem{Name: skill.Name, Type: "skill", Status: "installed"},
				path:     path.Join(filepath.ToSlash(opts.Into), skill.Name),
				warnings: res.Warnings, result: res,
			})
			// The names this skill took stay taken for the rest of the batch.
			addSkillNames(taken, discovery, skill)
			_ = batch.FlushIfFull()
		case isSecurityError(err):
			// The same digest a batch install shows for a blocked skill.
			blocked := skillInstallResult{skill: skill, message: err.Error(), err: err}
			out = append(out, upstreamResult{
				mark: ui.MarkFail, name: skill.Name, detail: where + " " + ui.DimText("· "+compactInstallFailureMessage(blocked)),
				item:     updateJSONItem{Name: skill.Name, Type: "skill", Status: "security_blocked", Error: err.Error()},
				left:     left,
				findings: parseAuditBlockedFailure(err.Error()).findings,
			})
		default:
			out = append(out, upstreamResult{
				mark: ui.MarkFail, name: skill.Name, detail: where + " " + ui.DimText("· "+firstWarningLine(err.Error())),
				item: updateJSONItem{Name: skill.Name, Type: "skill", Status: "failed", Error: err.Error()},
				left: left,
			})
		}
	}
	err = batch.Close()
	if err != nil {
		for i := saved; i < len(out); i++ {
			if out[i].item.Status == "installed" {
				out[i].mark, out[i].detail = ui.MarkFail, err.Error()
				out[i].item.Status, out[i].item.Error = "failed", err.Error()
				out[i].left = &install.NewUpstreamSkill{RepoURL: repoURL, Branch: branch, Path: paths[i]}
			}
		}
	}
	return out, err
}

// installedSkillNames returns the lowercase names of the skills already in
// the source, each skill's folder name and the name in its SKILL.md. A new
// skill that would introduce one of them is skipped wherever it would go, so
// installing it in another folder cannot leave two skills of one name that a
// tool may load either of.
func installedSkillNames(sourcePath string, follow *sourcewalk.Follow) map[string]bool {
	names := map[string]bool{}
	skills, err := ssync.DiscoverSourceSkillsAll(sourcePath, sourcewalk.Options{Follow: follow})
	if err != nil {
		return names
	}
	for _, skill := range skills {
		if base := path.Base(skill.RelPath); base != "" && base != "." {
			names[strings.ToLower(base)] = true
		}
		if name := skillNameOfDir(skill.SourcePath); name != "" {
			names[strings.ToLower(name)] = true
		}
	}
	return names
}

// incomingNameTaken reports whether a skill about to be installed uses a name
// in taken: its install name (the folder it would get) or the name in its
// SKILL.md frontmatter, which a tool that loads skills by name also sees.
func incomingNameTaken(taken map[string]bool, discovery *install.DiscoveryResult, skill install.SkillInfo) bool {
	return taken[strings.ToLower(skill.Name)] || taken[skillNameOfDir(discovery.SkillDir(skill))]
}

// addSkillNames records the names skill introduces, so a later skill of this
// batch cannot take them.
func addSkillNames(taken map[string]bool, discovery *install.DiscoveryResult, skill install.SkillInfo) {
	taken[strings.ToLower(skill.Name)] = true
	if name := skillNameOfDir(discovery.SkillDir(skill)); name != "" {
		taken[name] = true
	}
}

// skillNameOfDir reads the name in dir's SKILL.md; "" when it has none.
func skillNameOfDir(dir string) string {
	name, err := utils.ParseSkillName(dir)
	if err != nil {
		return ""
	}
	return strings.ToLower(name)
}

// skillNameOf names a skill that was not found again: its folder, or the
// repository for a root skill.
func skillNameOf(repoURL, p string) string {
	if p == "." {
		return check.RepoName(repoURL)
	}
	return path.Base(p)
}
