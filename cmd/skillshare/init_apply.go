package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"skillshare/internal/config"
	gitops "skillshare/internal/git"
	"skillshare/internal/gitenv"
	"skillshare/internal/install"
	"skillshare/internal/sourcefs"
	ssync "skillshare/internal/sync"
	"skillshare/internal/theme"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
	versionpkg "skillshare/internal/version"
)

// initResult is what applyInitPlan did, for the done screen and the oplog.
type initResult struct {
	cfg            *config.Config
	gitRoot        string
	gitInit        bool
	identitySet    bool // git had no identity, a local default was set
	linked         bool
	checkedOut     bool
	ignored        int
	pullErr        error
	replaced       replacedLocal
	existing       int
	imported       int
	skillInstalled bool
	skillFallback  bool // download failed, the minimal skill was written
	warnings       []string
}

// buildInitConfig is the config a plan writes. New installs use the
// `sources:` map (v0.19.16+).
func buildInitConfig(p *initPlan) *config.Config {
	defaults := config.DefaultTargets()
	targets := make(map[string]config.TargetConfig, len(p.targets))
	for _, name := range p.targets {
		targets[name] = defaults[name]
	}
	cfg := &config.Config{
		Sources: config.GlobalSources{
			Skills: p.source(),
			Agents: filepath.Join(filepath.Dir(p.base), "agents"),
		},
		Mode:    p.mode,
		Targets: targets,
		Ignore:  []string{".DS_Store", ".git/", "__pycache__/"},
		Audit:   config.AuditConfig{BlockThreshold: "CRITICAL"},
	}
	if p.git && p.gitScope != "" && p.gitScope != "skills" {
		cfg.GitRoot = p.gitScope
	}
	return cfg
}

// gitRootFor is the directory git versions. For the skills scope it is the
// source folder before --subdir, so a repo with a skills/ folder stays whole.
func gitRootFor(p *initPlan, cfg *config.Config) string {
	if p.gitScope == "" || p.gitScope == "skills" {
		return p.base
	}
	return config.ScopeDir(cfg, p.gitScope)
}

// applyInitPlan writes the plan in an order that lets the repo win: the
// remote is pulled before imports are copied, and copying skips folders
// that already exist.
func applyInitPlan(p *initPlan) (*initResult, error) {
	cfg := buildInitConfig(p)
	res := &initResult{cfg: cfg}

	// The agents folder is left for the first agent to create.
	for _, dir := range []string{p.base, p.source()} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return res, fmt.Errorf("failed to create %s: %w", dir, err)
		}
	}

	if p.git {
		res.gitRoot = gitRootFor(p, cfg)
		if p.gitScope == "root" && p.remoteURL != "" && utils.IsSymlinkOrJunction(filepath.Join(res.gitRoot, ".gitignore")) {
			return res, fmt.Errorf("refusing to use a linked .gitignore in %s", res.gitRoot)
		}
		hadRepo := hasGitDir(res.gitRoot)
		if hadRepo {
			if err := gitops.WriteScopeGitignore(res.gitRoot, p.gitScope); err != nil {
				res.warnings = append(res.warnings, fmt.Sprintf("Failed to update .gitignore: %v", err))
			}
		} else {
			remoteAttributes := p.remoteURL != "" && (p.pull || p.remote == nil || !p.remote.reachable || p.remote.hasAttributes)
			identitySet, err := gitops.InitScopeRepo(res.gitRoot, p.gitScope, remoteAttributes)
			if err != nil {
				return res, fmt.Errorf("failed to initialize git: %w", err)
			}
			res.gitInit, res.identitySet = true, identitySet
		}
		if p.remoteURL != "" {
			if err := applyRemote(p, res, hadRepo); err != nil {
				return res, err
			}
		}
	}

	// A checkout keeps local-only skills. Count the resulting source before
	// imports, separately from the inventory of the remote itself.
	if !p.connect || !res.checkedOut {
		discovered, stats, err := ssync.DiscoverSourceSkillsWithStats(p.source(), cfg.SkillsWalk())
		if err != nil {
			res.existing = -1
			res.warnings = append(res.warnings, fmt.Sprintf("Could not count existing skills: %v", err))
		} else {
			res.existing = ssync.CountSkills(discovered).Skills
			res.ignored = stats.IgnoredCount()
		}
	}

	for _, s := range p.imports {
		dst := filepath.Join(p.source(), s.name)
		if _, err := os.Lstat(dst); err == nil {
			continue // already there, e.g. pulled from the repo
		}
		src, err := filepath.EvalSymlinks(s.from)
		if err != nil {
			res.warnings = append(res.warnings, fmt.Sprintf("Skipped %s: %v", s.name, err))
			continue
		}
		// Copied whole or not at all: half a skill in the source would be taken
		// for the real one by the next init and by sync --force.
		if err := ssync.PullSkill(ssync.LocalSkillInfo{Name: s.name, Path: src}, p.source(), false); err != nil {
			res.warnings = append(res.warnings, fmt.Sprintf("Failed to copy %s: %v", s.name, err))
			continue
		}
		res.imported++
	}

	if err := cfg.Save(); err != nil {
		return res, err
	}

	if p.skill && !hasBuiltinSkill(p.source()) {
		fallback, err := installBuiltinSkill(p.source())
		if err != nil {
			res.warnings = append(res.warnings, fmt.Sprintf("Failed to install the skillshare skill: %v", err))
		} else {
			res.skillInstalled, res.skillFallback = true, fallback
		}
	}

	if p.git {
		if err := commitSourceFiles(res.gitRoot, cfg); err != nil {
			res.warnings = append(res.warnings, fmt.Sprintf("Failed to create initial commit: %v", err))
		}
	}
	return res, nil
}

// applyRemote links origin and, when chosen, moves the new repo onto the
// remote's history. A repo that existed before init keeps its history; its
// owner pulls by hand.
func applyRemote(p *initPlan, res *initResult, hadRepo bool) error {
	if out, err := gitOutput(res.gitRoot, "remote", "get-url", "origin"); err == nil && out != "" {
		if out != p.remoteURL {
			res.warnings = append(res.warnings, fmt.Sprintf("Git remote already exists: %s (to change: git remote set-url origin %s)", out, p.remoteURL))
			return nil
		}
	} else if err := gitops.SetOrAddRemote(res.gitRoot, p.remoteURL); err != nil {
		res.warnings = append(res.warnings, fmt.Sprintf("Failed to add remote: %v", err))
		return nil
	}
	res.linked = true
	if !p.pull {
		return nil
	}
	if hadRepo {
		res.warnings = append(res.warnings, fmt.Sprintf("%s already had a git repo, so the remote was not pulled", utils.FoldHomePath(res.gitRoot)))
		return nil
	}
	var localIgnore []byte
	var err error
	if p.gitScope == "root" {
		localIgnore, err = os.ReadFile(filepath.Join(res.gitRoot, ".gitignore"))
		if err != nil {
			return err
		}
	}
	if res.replaced, err = pullRemote(res.gitRoot, p.source(), p.remote, parseOptsFromConfig(res.cfg), p.gitScope == "root"); err != nil {
		res.pullErr = err
		return nil
	}
	if p.gitScope == "root" {
		if err := mergeRootIgnore(res.gitRoot, localIgnore); err != nil {
			return fmt.Errorf("cannot protect the local config before committing: %w", err)
		}
	}
	res.checkedOut = true
	return nil
}

// Keep each file's patterns in order, with local rules last. A negation
// must never let the initial commit include this machine's configuration.
func mergeRootIgnore(dir string, local []byte) error {
	root, err := sourcefs.Open(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.CheckNoLink(".gitignore"); err != nil {
		return err
	}
	remote, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		return err
	}
	if !bytes.Equal(local, remote) && !bytes.HasSuffix(remote, append([]byte("\n"), local...)) {
		data := append(bytes.TrimSuffix(remote, []byte("\n")), '\n')
		if err := root.WriteFileAtomic(".gitignore", append(data, local...), 0644); err != nil {
			return err
		}
	}
	_, err = gitops.EnsureConfigUntracked(dir)
	return err
}

func gitOutput(dir string, args ...string) (string, error) {
	cmd := gitenv.Command(args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func hasBuiltinSkill(sourcePath string) bool {
	_, ok := versionpkg.FindLocalSkill(sourcePath)
	return ok
}

// installBuiltinSkill downloads the skillshare skill, falling back to a
// minimal copy when GitHub can't be reached. Both paths write through the
// source handle, so a skillshare folder that is a link is refused instead of
// replaced, and the fallback cannot write through it either.
func installBuiltinSkill(sourcePath string) (fallback bool, err error) {
	src, err := sourcefs.Create(sourcePath)
	if err != nil {
		return false, err
	}
	defer src.Close()
	if err := src.CheckNoLink("skillshare"); err != nil {
		return false, err
	}
	dir := filepath.Join(sourcePath, "skillshare")
	source, err := install.ParseSource(skillshareSkillSource)
	if err == nil {
		source.Name = "skillshare"
		// init commits what it writes, so a leftover entry is left as it is for
		// upgrade to remove rather than becoming an unpushed commit here.
		localOnly, _ := builtinSkillLocalOnly(sourcePath, dir)
		_, err = install.Install(source, dir, install.InstallOptions{Force: true, NoMetadata: localOnly})
	}
	if err == nil {
		return false, nil
	}
	if err := src.MkdirAll("skillshare", 0o755); err != nil {
		return true, err
	}
	return true, src.WriteFile(filepath.Join("skillshare", "SKILL.md"), []byte(fallbackSkillContent), 0o644)
}

// printInitDone prints what was set up.
func printInitDone(p *initPlan, res *initResult) {
	dim := theme.Dim()
	ui.Answered("Config", utils.FoldHomePath(config.ConfigPath()))

	var skills []string
	if p.connect && res.checkedOut {
		skills = append(skills, fmt.Sprintf("%d from the repo", p.remote.skills))
		skills = append(skills, fmt.Sprintf("%d kept from this machine", res.imported))
	} else {
		switch {
		case res.existing < 0:
			skills = append(skills, "count unavailable")
		case res.existing > 0 && res.checkedOut:
			skills = append(skills, fmt.Sprintf("%d in source", res.existing))
		case res.existing > 0:
			skills = append(skills, fmt.Sprintf("%d existing", res.existing))
		}
		if res.ignored > 0 {
			skills = append(skills, fmt.Sprintf("%d ignored", res.ignored))
		}
		if res.imported > 0 {
			skills = append(skills, fmt.Sprintf("%d imported", res.imported))
		}
	}
	if res.skillInstalled {
		note := "skillshare skill installed"
		if res.skillFallback {
			note += " " + dim.Render("(minimal; run skillshare upgrade --skill)")
		}
		skills = append(skills, note)
	}
	if len(skills) == 0 {
		skills = append(skills, "empty "+dim.Render("(add some: skillshare install <repo>)"))
	}
	ui.Answered("Skills", strings.Join(skills, " · "))

	if p.git {
		ui.Answered("Git", "history on: "+describeGit(p))
	}
	if res.linked {
		ui.Answered("Remote", "linked "+p.remoteURL)
	}
	if res.checkedOut && p.remote.skills == 0 {
		ui.Answered("Pulled", describeRemote(p.remote)+" from the repo")
	} else if res.checkedOut && !p.connect {
		pulled := plural(p.remote.skills, "skill") + " from the repo"
		if same := p.sameNameAsRemote(); len(same) > 0 {
			pulled += " " + dim.Render(fmt.Sprintf("(repo version used for %s)", strings.Join(same, ", ")))
		}
		ui.Answered("Pulled", pulled)
	}
	if names := res.replaced.skills; len(names) > 0 {
		ui.Answered("Replaced", strings.Join(names, ", ")+" "+dim.Render("(repo version used; yours is in the trash: skillshare trash list)"))
	}
	if names := res.replaced.files; len(names) > 0 {
		ui.Answered("Replaced", strings.Join(names, ", ")+" "+dim.Render("(repo version used; yours is saved: skillshare backup files)"))
	}
	if res.pullErr != nil {
		ui.Warning("Could not pull the repo: %v", res.pullErr)
		ui.Note("Try again: skillshare pull")
	}
	for _, w := range res.warnings {
		ui.Warning("%s", w)
	}
	if res.identitySet {
		printGitIdentityNote(res.gitRoot)
	}
	fmt.Println()
}

// firstSync replaces target copies identical to the source with links, then
// syncs skills (and agents, if any) quietly. warnings are what a plain sync
// would have printed under each tool, such as the entries it kept because
// skillshare did not create them, plus the copies the trash could not take
// and the agent files each tool kept.
func firstSync(cfg *config.Config) (skills int, warnings []string, err error) {
	cfg.Targets = config.WithSharedSkillsTargets(cfg.Targets, cfg.Mode)
	start := time.Now()
	spinner := ui.StartSpinner("Syncing…")
	discovered, err := ssync.DiscoverSourceSkills(cfg.EffectiveSkillsSource(), cfg.SkillsWalk())
	if err != nil {
		spinner.Fail("Sync failed")
		return 0, nil, err
	}
	for _, failure := range replaceIdenticalCopies(cfg, discovered) {
		warnings = append(warnings, "kept a local copy that matches the source, because it could not be moved to the trash: "+failure)
	}

	var entries []syncTargetEntry
	for name, target := range cfg.Targets {
		entries = append(entries, syncTargetEntry{name: name, target: target, mode: getTargetMode(target.SkillsConfig().Mode, cfg.Mode)})
	}
	results, failed := runParallelSyncQuiet(entries, cfg.EffectiveSkillsSource(), discovered, ssync.EffectiveFileIgnorePatterns(cfg.Ignore), false, false, "")
	agentStats, agentErr := syncAgentsGlobal(cfg, nil, false, false, true, start, nil)
	if agentErr != nil && err == nil {
		err = agentErr
	}
	spinner.Stop()
	if failed > 0 {
		err = fmt.Errorf("%s failed to sync; run skillshare sync for details", plural(failed, "tool"))
	}
	counts := ssync.CountSkills(discovered)
	ui.Answered("Synced", fmt.Sprintf("%s to %s", sourceSkillCountText(counts.Skills, counts.Variants), plural(len(cfg.Targets), "tool"))+ui.Took(time.Since(start)))
	sort.Slice(results, func(i, j int) bool { return results[i].name < results[j].name })
	for _, r := range results {
		for _, w := range r.warnings {
			if !strings.HasPrefix(w, r.name+": ") {
				w = r.name + ": " + w
			}
			warnings = append(warnings, w)
		}
	}
	warnings = append(warnings, agentStats.warnings...)
	return counts.Skills, warnings, err
}

// replaceIdenticalCopies moves real skill folders in merge-mode targets whose
// content matches the source byte for byte to the trash, so sync can link them.
// Folders that differ are left for sync, which keeps and reports them. So is a
// Git checkout: the source has no copy of its history, nor of unpushed commits.
// notTrashed holds "tool/name: error" for identical folders the trash could
// not take; sync keeps those as local copies too.
func replaceIdenticalCopies(cfg *config.Config, skills []ssync.DiscoveredSkill) (notTrashed []string) {
	for name, target := range cfg.Targets {
		sc := target.SkillsConfig()
		if !sc.IsEnabled() || getTargetMode(sc.Mode, cfg.Mode) != "merge" {
			continue
		}
		// A flattened name can match another source skill, not just itself.
		if utils.SameDir(sc.Path, cfg.EffectiveSkillsSource()) {
			continue
		}
		resolved, err := ssync.ResolveTargetSkillsForTarget(name, sc, skills)
		if err != nil {
			continue // sync will report the resolution failure
		}
		for _, s := range resolved.Skills {
			for _, place := range originalCopies(sc.Path, s) {
				dst := filepath.Join(sc.Path, place)
				info, err := os.Lstat(dst)
				if err != nil || !info.IsDir() {
					continue // missing, or already a link
				}
				if ssync.HoldsSource(dst, s.Skill.SourcePath) {
					continue // the skill itself, not a copy; sync refuses the shared folder
				}
				if !sameTree(s.Skill.SourcePath, dst) || holdsGit(dst) {
					continue
				}
				// Move the copy to the trash rather than deleting it, so it can be
				// copied back by hand. A nested original (mlops/axolotl) is not the
				// flattened link (mlops__axolotl), so both have to be compared.
				if _, err := trash.MoveToTrash(dst, filepath.ToSlash(place), filepath.Join(trash.TrashDir(), trash.ReplacedByInitDir, name)); err != nil {
					notTrashed = append(notTrashed, fmt.Sprintf("%s/%s: %v", name, place, err))
				}
			}
		}
	}
	return notTrashed
}

// originalCopies is where a target may still hold this skill as a real folder.
// The flattened name is the one sync writes. A skill imported from a subfolder
// also keeps its original path (mlops/axolotl beside the link mlops__axolotl).
func originalCopies(targetPath string, s ssync.ResolvedTargetSkill) []string {
	places := []string{s.TargetName}
	nested := filepath.FromSlash(s.Skill.RelPath)
	if !filepath.IsLocal(nested) || filepath.Dir(nested) == "." || nested == s.TargetName {
		return places
	}
	// Lstat on the final directory alone follows links in its parents.
	parent := targetPath
	for _, part := range strings.Split(filepath.Dir(nested), string(filepath.Separator)) {
		parent = filepath.Join(parent, part)
		info, err := os.Lstat(parent)
		if err != nil || !info.IsDir() || utils.IsLinkMode(parent, info.Mode()) {
			return places
		}
		if _, err := os.Lstat(filepath.Join(parent, ".git")); !os.IsNotExist(err) {
			return places
		}
	}
	if _, err := os.Stat(filepath.Join(targetPath, nested, "SKILL.md")); err != nil {
		return places
	}
	return append(places, nested)
}

// holdsGit reports whether dir is or contains a Git checkout. A folder that
// cannot be read counts as one.
func holdsGit(dir string) bool {
	found := false
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == ".git" {
			found = true
			return filepath.SkipAll
		}
		return err
	})
	return found || err != nil
}

// sameTree reports whether two folders hold the same files with the same
// bytes. Ignore .git files and directories in the source (a), but preserve any
// Git metadata in the target (b).
func sameTree(a, b string) bool {
	files := func(root string) (map[string]string, error) {
		out := map[string]string{}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			switch {
			case d.IsDir() && d.Name() == ".git":
				return filepath.SkipDir
			case !d.IsDir() && d.Name() != ".git":
				rel, _ := filepath.Rel(root, path)
				out[rel] = path
			}
			return nil
		})
		return out, err
	}
	fa, errA := files(a)
	fb, errB := files(b)
	if errA != nil || errB != nil || len(fa) != len(fb) {
		return false
	}
	for rel, pa := range fa {
		pb, ok := fb[rel]
		if !ok {
			return false
		}
		da, errA := os.ReadFile(pa)
		db, errB := os.ReadFile(pb)
		if errA != nil || errB != nil || !bytes.Equal(da, db) {
			return false
		}
	}
	return true
}

// printInitNext prints the commands to try next and, on platforms with a
// build, the desktop app.
func printInitNext(p *initPlan, res *initResult, synced bool, interactive bool) {
	cmd := func(c, note string) {
		fmt.Printf("  %s %s\n", theme.Accent().Render(fmt.Sprintf("%-27s", c)), theme.Dim().Render(note))
	}
	fmt.Println()
	fmt.Println(theme.Primary().Bold(true).Render("Next"))
	if !synced && len(p.targets) > 0 {
		cmd("skillshare sync", "sync skills to your tools")
	}
	switch {
	case p.remote != nil && p.remote.branch != "" && !res.checkedOut:
		if res.linked && res.pullErr == nil {
			cmd("skillshare pull", "merge the remote history before pushing")
		}
	case p.connect && len(p.imports) > 0:
		cmd("skillshare push", fmt.Sprintf("upload the %s you kept to the repo", plural(len(p.imports), "skill")))
	case p.remoteURL != "":
		cmd("skillshare push", "upload this machine's skills to the repo")
	}
	cmd("skillshare install <repo>", "add skills from GitHub")
	cmd("skillshare ui", "open the dashboard")
	if !interactive {
		return
	}
	if hint := desktopAppHint(); hint != "" {
		fmt.Println()
		fmt.Println(theme.Primary().Bold(true).Render("Desktop app") + " " + theme.Dim().Render("— manage skills without the terminal"))
		fmt.Println("  " + theme.Accent().Render(hint))
	}
}
