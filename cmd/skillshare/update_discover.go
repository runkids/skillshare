package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"skillshare/internal/check"
	"skillshare/internal/install"
	"skillshare/internal/ui"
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
	r, err := updateRegularSkill(uc, name)
	if len(uc.newUpstream) == 0 {
		return r, err
	}
	installed, upErr := uc.reportUpstream(&r)
	next := uc.upstreamNext()
	if r.updated > 0 || installed > 0 {
		next = append([]string{"skillshare sync", "link the changes into your targets"}, next...)
	}
	ui.Next(next...)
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
		return 0, nil
	}

	ui.Section("New upstream")
	results := uc.installNewUpstream()
	names := make([]string, len(results))
	for i, res := range results {
		names[i] = res.name
	}
	width := ui.RowWidth(names...)
	installed, blocked := 0, 0
	for _, res := range results {
		ui.Row(res.mark, res.name, res.detail, width)
		switch res.item.Status {
		case "installed":
			installed++
		case "security_blocked":
			blocked++
			r.newBlocked++
		case "skipped", "failed":
			r.skipped++
		}
		r.items = append(r.items, res.item)
	}
	fmt.Println()
	if installed > 0 && uc.reconcile != nil {
		if err := uc.reconcile(); err != nil {
			ui.Warning("Failed to record the new skills in the config: %v", err)
		}
	}
	if blocked > 0 {
		return installed, fmt.Errorf("%s blocked by security audit", plural(blocked, "new skill"))
	}
	return installed, nil
}

// upstreamNext is the Next row that installs the skills an update left. The
// update recorded them as seen, so it names an install: a later
// update --discover would not find them again.
func (uc *updateContext) upstreamNext() []string {
	if len(uc.newUpstream) == 0 || uc.opts.discover || uc.opts.dryRun {
		return nil
	}
	type repoKey struct{ url, branch string }
	var order []repoKey
	names := map[repoKey][]string{}
	for _, n := range uc.newUpstream {
		k := repoKey{n.RepoURL, n.Branch}
		if _, ok := names[k]; !ok {
			order = append(order, k)
		}
		names[k] = append(names[k], skillNameOf(n.RepoURL, n.Path))
	}
	store := install.LoadMetadataOrNew(uc.sourcePath)
	var next []string
	for _, k := range order {
		url, _ := install.RedactRepoURL(k.url)
		cmd := "skillshare install " + url + " --skill " + strings.Join(names[k], ",")
		if k.branch != "" {
			cmd += " --branch " + k.branch
		}
		if groups := store.InstalledGroups(k.url, k.branch); len(groups) == 1 {
			cmd += " --into " + groups[0]
		}
		next = append(next, cmd, "install "+plural(len(names[k]), "new skill"))
	}
	return next
}

// upstreamResult is one row of the New upstream section.
type upstreamResult struct {
	mark, name, detail string
	item               updateJSONItem
}

// installNewUpstream installs the skills the update found added upstream, each
// beside the skills already installed from its source and through the same
// install and audit as skillshare install. A skill whose name is taken is
// skipped.
func (uc *updateContext) installNewUpstream() []upstreamResult {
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
	for _, k := range order {
		results = append(results, uc.installFromRepo(k.url, k.branch, byRepo[k])...)
	}
	return results
}

func (uc *updateContext) installFromRepo(repoURL, branch string, paths []string) []upstreamResult {
	label := check.RepoLabel(repoURL)
	failAll := func(msg string) []upstreamResult {
		var out []upstreamResult
		for _, p := range paths {
			name := skillNameOf(repoURL, p)
			out = append(out, upstreamResult{
				mark: ui.MarkFail, name: name, detail: ui.DimText(label + " · " + p + " · " + msg),
				item: updateJSONItem{Name: name, Type: "skill", Status: "failed", Error: msg},
			})
		}
		return out
	}

	source, err := install.ParseSourceWithOptions(repoURL, uc.parseOpts)
	if err != nil {
		return failAll(err.Error())
	}
	source.ApplyRecordedBranch(branch)

	spinner := ui.StartSpinner("Fetching " + label + "...")
	discovery, err := install.DiscoverFromGit(source)
	spinner.Stop()
	if err != nil {
		_, redact := install.RedactRepoURL(repoURL)
		return failAll("could not fetch: " + redact.Replace(err.Error()))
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
	opts.AuditConfirm = interactiveAuditConfirm(uc.opts.jsonOutput, "Install anyway?", "Skill not installed")
	// Beside the skills already installed from this source, when they agree.
	if groups := install.LoadMetadataOrNew(uc.sourcePath).InstalledGroups(repoURL, branch); len(groups) == 1 {
		opts.Into = groups[0]
	}

	var out []upstreamResult
	for _, p := range paths {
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
		if _, err := os.Lstat(dest); err == nil {
			out = append(out, upstreamResult{
				mark: ui.MarkWarn, name: skill.Name, detail: where + " " + ui.DimText("· name already in use"),
				item: updateJSONItem{Name: skill.Name, Type: "skill", Status: "skipped", Error: "name already in use"},
			})
			continue
		}
		if err := ensureIntoDirExists(uc.sourcePath, opts); err != nil {
			out = append(out, upstreamResult{
				mark: ui.MarkFail, name: skill.Name, detail: where + " " + ui.DimText("· "+err.Error()),
				item: updateJSONItem{Name: skill.Name, Type: "skill", Status: "failed", Error: err.Error()},
			})
			continue
		}

		spinner := ui.StartSpinner("Installing " + skill.Name + "...")
		res, err := install.InstallFromDiscovery(discovery, skill, dest, opts)
		spinner.Stop()
		switch {
		case err == nil:
			out = append(out, upstreamResult{
				mark: ui.MarkOK, name: skill.Name, detail: where,
				item: updateJSONItem{Name: skill.Name, Type: "skill", Status: "installed"},
			})
			renderInstallWarningsWithResult("", res.Warnings, uc.opts.auditVerbose, res)
		case isSecurityError(err):
			out = append(out, upstreamResult{
				mark: ui.MarkFail, name: skill.Name, detail: where + " " + ui.DimText("· blocked by security audit"),
				item: updateJSONItem{Name: skill.Name, Type: "skill", Status: "security_blocked", Error: err.Error()},
			})
		default:
			out = append(out, upstreamResult{
				mark: ui.MarkFail, name: skill.Name, detail: where + " " + ui.DimText("· "+firstWarningLine(err.Error())),
				item: updateJSONItem{Name: skill.Name, Type: "skill", Status: "failed", Error: err.Error()},
			})
		}
	}
	return out
}

// skillNameOf names a skill that was not found again: its folder, or the
// repository for a root skill.
func skillNameOf(repoURL, p string) string {
	if p == "." {
		return check.RepoName(repoURL)
	}
	return path.Base(p)
}
