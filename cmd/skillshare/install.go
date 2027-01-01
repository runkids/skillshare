package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/clisource"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/skillmove"
	"skillshare/internal/sourcefs"
	"skillshare/internal/ui"
	"skillshare/internal/validate"
)

// installArgs holds parsed install command arguments
type installArgs struct {
	sourceArg   string
	opts        install.InstallOptions
	jsonOutput  bool
	frozen      bool
	fromCommand string // --from-command; sourceArg is then its source string
}

// installJSONOutput is the JSON representation for install --json output.
type installJSONOutput struct {
	Source   string                 `json:"source"`
	Tracked  bool                   `json:"tracked"`
	DryRun   bool                   `json:"dry_run"`
	Into     string                 `json:"into,omitempty"`
	Skills   []string               `json:"skills"`
	Skipped  []string               `json:"skipped"`
	Moved    []string               `json:"moved,omitempty"`
	Failed   []string               `json:"failed"`
	Duration string                 `json:"duration"`
	Error    string                 `json:"error,omitempty"`
	Warnings []string               `json:"warnings,omitempty"`
	Planned  *[]installPlannedSkill `json:"planned,omitempty"`
	CloneURL string                 `json:"clone_url,omitempty"`
	Branch   string                 `json:"branch,omitempty"`
	Frozen   []install.FrozenCheck  `json:"frozen,omitempty"`
}

type installLogSummary struct {
	Source          string
	Mode            string
	SkillCount      int
	InstalledSkills []string
	SkippedSkills   []string
	MovedSkills     []string // also in one of the lists above or below
	FailedSkills    []string
	Warnings        []string
	PlannedSkills   []installPlannedSkill
	CloneURL        string
	Branch          string
	TrackedRepo     string   // name of the repo a --track install added or found
	TrackedAgents   bool     // TrackedRepo is an agent repo
	SkillsOnly      []string // the skills in the two lists above, once WithAgents
	WithAgents      bool     // the lists above may also name agents
	DryRun          bool
	Tracked         bool
	Into            string
	SkipAudit       bool
	AuditVerbose    bool
	AuditThreshold  string
	FrozenMode      bool
	Frozen          []install.FrozenCheck
}

type installBatchSummary struct {
	InstalledSkills []string
	SkippedSkills   []string
	FailedSkills    []string
	Failures        []install.SkillFailure // why each FailedSkills entry failed
	Err             error                  // the batch could not start, e.g. a refused --into folder
}

// installFailureReason is why a skill failed to install, in one line, and
// whether the security audit blocked it.
func installFailureReason(err error) (reason string, blocked bool) {
	if errors.Is(err, audit.ErrBlocked) {
		return "blocked by security audit", true
	}
	return firstWarningLine(err.Error()), false
}

// A refused group must surface even on dry runs and partial installs.
func configSkillsFailedError(succeeded int, failures []install.SkillFailure) error {
	for _, f := range failures {
		if errors.As(f.Err, new(*install.DestinationError)) {
			return allSkillsFailedError(0, failures)
		}
	}
	return allSkillsFailedError(succeeded, failures)
}

// allSkillsFailedError reports an install in which every skill failed, so the
// exit code and --json show it. succeeded counts installed and skipped skills;
// any success makes the install partial, which still succeeds.
func allSkillsFailedError(succeeded int, failures []install.SkillFailure) error {
	if succeeded > 0 || len(failures) == 0 {
		return nil
	}
	reasons := make([]string, len(failures))
	blocked := false
	for i, f := range failures {
		reason, isBlocked := installFailureReason(f.Err)
		blocked = blocked || isBlocked
		reasons[i] = f.Name + ": " + reason
	}
	err := fmt.Errorf("%s failed to install: %s", plural(len(failures), "skill"), strings.Join(reasons, "; "))
	if blocked {
		err = fmt.Errorf("%w (use --force to override)", err)
	}
	return err
}

// agentsFailedError reports an install in which any selected agent failed, so
// the exit code and --json show it. Unlike skills, one failed agent is enough:
// agents are installed by name, and a script asking for them needs to know.
func agentsFailedError(failures []install.SkillFailure) error {
	if len(failures) == 0 {
		return nil
	}
	reasons := make([]string, len(failures))
	for i, f := range failures {
		reason := firstWarningLine(f.Err.Error())
		if errors.Is(f.Err, audit.ErrBlocked) {
			reason = "blocked by security audit"
		}
		reasons[i] = f.Name + ": " + reason
	}
	return fmt.Errorf("%s failed to install: %s", plural(len(failures), "agent"), strings.Join(reasons, "; "))
}

// firstError returns the first non-nil error.
func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// parseInstallArgs parses install command arguments
func parseInstallArgs(args []string) (*installArgs, bool, error) {
	result := &installArgs{}
	skillsOnly := false // --kind skill was given; -a sets the kind itself

	i := 0
	for i < len(args) {
		arg := args[i]
		switch {
		case arg == "--name":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--name requires a value")
			}
			i++
			result.opts.Name = args[i]
		case arg == "--force" || arg == "-f":
			result.opts.Force = true
			result.opts.AuditOverride = true
		case arg == "--update" || arg == "-u":
			result.opts.Update = true
		case arg == "--dry-run" || arg == "-n":
			result.opts.DryRun = true
		case arg == "--skip-audit":
			result.opts.SkipAudit = true
		case arg == "--audit-verbose":
			result.opts.AuditVerbose = true
		case arg == "--audit-threshold" || arg == "--threshold" || arg == "-T":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("%s requires a value", arg)
			}
			i++
			threshold, err := normalizeInstallAuditThreshold(args[i])
			if err != nil {
				return nil, false, err
			}
			result.opts.AuditThreshold = threshold
		case arg == "--branch" || arg == "-b":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--branch requires a value")
			}
			i++
			branch := strings.TrimSpace(args[i])
			if branch == "" {
				return nil, false, fmt.Errorf("--branch requires a non-empty value")
			}
			result.opts.Branch = branch
		case arg == "--track" || arg == "-t":
			result.opts.Track = true
		case arg == "--kind":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--kind requires a value (skill or agent)")
			}
			i++
			kind := strings.ToLower(args[i])
			if kind != "skill" && kind != "agent" {
				return nil, false, fmt.Errorf("--kind must be 'skill' or 'agent', got %q", args[i])
			}
			result.opts.Kind = kind
			skillsOnly = kind == "skill"
		case arg == "--agent" || arg == "-a":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("-a requires agent name(s)")
			}
			i++
			result.opts.AgentNames = append(result.opts.AgentNames, strings.Split(args[i], ",")...)
			result.opts.Kind = "agent"
		case arg == "--skill" || arg == "-s":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--skill requires a value")
			}
			i++
			result.opts.Skills = append(result.opts.Skills, strings.Split(args[i], ",")...)
		case arg == "--exclude":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--exclude requires a value")
			}
			i++
			result.opts.Exclude = append(result.opts.Exclude, strings.Split(args[i], ",")...)
		case arg == "--into":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--into requires a value")
			}
			i++
			result.opts.Into = args[i]
		case strings.HasPrefix(arg, "--into="):
			result.opts.Into = strings.TrimPrefix(arg, "--into=")
		case arg == "--all":
			result.opts.All = true
		case arg == "--yes" || arg == "-y":
			result.opts.Yes = true
		case arg == "--json":
			result.jsonOutput = true
		case arg == "--frozen":
			result.frozen = true
		case arg == "--from-command":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--from-command requires a value")
			}
			i++
			if _, err := clisource.Split(args[i]); err != nil {
				return nil, false, fmt.Errorf("--from-command: %w", err)
			}
			result.fromCommand = strings.TrimSpace(args[i])
		case arg == "--help" || arg == "-h":
			return nil, true, nil // showHelp = true
		case strings.HasPrefix(arg, "-"):
			return nil, false, fmt.Errorf("unknown option: %s", arg)
		default:
			if result.sourceArg != "" {
				return nil, false, fmt.Errorf("unexpected argument: %s", arg)
			}
			result.sourceArg = arg
		}
		i++
	}

	if result.fromCommand != "" {
		if result.sourceArg != "" {
			return nil, false, fmt.Errorf("--from-command cannot be used with a source argument")
		}
		result.sourceArg = install.CommandSource(result.fromCommand, "")
	}

	// Clean --skill input
	if len(result.opts.Skills) > 0 {
		cleaned := make([]string, 0, len(result.opts.Skills))
		for _, s := range result.opts.Skills {
			s = strings.TrimSpace(s)
			if s != "" {
				cleaned = append(cleaned, s)
			}
		}
		if len(cleaned) == 0 {
			return nil, false, fmt.Errorf("--skill requires at least one skill name")
		}
		result.opts.Skills = cleaned
	}

	// Clean --exclude input
	if len(result.opts.Exclude) > 0 {
		cleaned := make([]string, 0, len(result.opts.Exclude))
		for _, s := range result.opts.Exclude {
			s = strings.TrimSpace(s)
			if s != "" {
				cleaned = append(cleaned, s)
			}
		}
		result.opts.Exclude = cleaned
	}

	if result.frozen {
		switch {
		case result.sourceArg != "":
			return nil, false, fmt.Errorf("--frozen checks the project's lockfile and cannot be used with a source argument")
		case result.opts.DryRun:
			return nil, false, fmt.Errorf("--frozen cannot be used with --dry-run: it already writes nothing to the lockfile")
		case result.opts.Force:
			return nil, false, fmt.Errorf("--frozen cannot be used with --force: it never changes an installed skill")
		}
	}

	// Validate mutual exclusion
	if result.opts.HasSkillFilter() && result.opts.All {
		return nil, false, fmt.Errorf("--skill and --all cannot be used together")
	}
	if result.opts.HasSkillFilter() && result.opts.Yes {
		return nil, false, fmt.Errorf("--skill and --yes cannot be used together")
	}
	if result.opts.HasSkillFilter() && result.opts.Track {
		return nil, false, fmt.Errorf("--skill cannot be used with --track")
	}
	if result.opts.HasAgentFilter() && skillsOnly {
		return nil, false, fmt.Errorf("--agent cannot be used with --kind skill")
	}
	if result.opts.HasAgentFilter() && result.opts.Track {
		return nil, false, fmt.Errorf("--agent cannot be used with --track")
	}
	if result.opts.ShouldInstallAll() && result.opts.Track {
		return nil, false, fmt.Errorf("--all/--yes cannot be used with --track")
	}

	if result.opts.Branch != "" && result.sourceArg != "" {
		source, parseErr := install.ParseSource(result.sourceArg)
		trackableLocal := result.opts.Track && source != nil &&
			source.Type == install.SourceTypeLocalPath && install.IsLocalGitRepo(source.Path)
		if parseErr == nil && !source.IsGit() && !trackableLocal {
			return nil, false, fmt.Errorf("--branch can only be used with git repository sources")
		}
	}

	if result.opts.Into != "" {
		result.opts.Into = normalizeIntoPath(result.opts.Into)
		if err := validate.IntoPathSyntax(result.opts.Into); err != nil {
			return nil, false, err
		}
	}

	// On a terminal, findings at/above the threshold are put to the user
	// instead of only blocking; --force and --skip-audit keep their meaning.
	// --frozen refuses --force, and a yes would be the same override.
	if !result.frozen {
		result.opts.AuditConfirm = interactiveAuditConfirm(result.jsonOutput, "Install anyway?", "installed")
	}

	return result, false, nil
}

// approveCommand records the command typed after --from-command: typing it is
// the consent. A preview does not run it.
func (a *installArgs) approveCommand() error {
	if a.fromCommand == "" || a.opts.DryRun {
		return nil
	}
	return a.opts.Commands.Approve(a.fromCommand)
}

func applyInstallJSONDefaults(parsed *installArgs) {
	if !parsed.jsonOutput {
		return
	}
	// Output format grants neither overwrite consent nor an audit override.
	if !parsed.opts.HasSkillFilter() && !parsed.opts.HasAgentFilter() {
		parsed.opts.All = true
	}
}

// normalizeIntoPath trims trailing path separators from a relative --into
// value while leaving absolute paths untouched so validate.IntoPath rejects them.
func normalizeIntoPath(p string) string {
	if filepath.IsAbs(p) || strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\") {
		return p
	}
	return strings.TrimRight(filepath.ToSlash(p), "/")
}

// destWithInto returns the destination path, prepending opts.Into if set.
func destWithInto(sourceDir string, opts install.InstallOptions, skillName string) string {
	if opts.Into != "" {
		return filepath.Join(sourceDir, opts.Into, skillName)
	}
	return filepath.Join(sourceDir, skillName)
}

// agentsDirWithInto returns agentsDir joined with opts.Into (if set).
func agentsDirWithInto(agentsDir string, opts install.InstallOptions) string {
	if opts.Into != "" {
		return filepath.Join(agentsDir, opts.Into)
	}
	return agentsDir
}

// ensureIntoDirExists validates --into and creates it only on apply. It
// first refuses a folder an install must not land in: inside a skill or inside
// a tracked checkout. Links are sourcefs's to follow or refuse.
func ensureIntoDirExists(sourceDir string, opts install.InstallOptions) error {
	if opts.Into == "" {
		return nil
	}
	if err := checkIntoFolder(sourceDir, opts); err != nil {
		return err
	}
	if opts.DryRun {
		root, err := sourcefs.Open(sourceDir, opts.SourceFollow)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer root.Close()
		// Check the group as a parent so a followed top-level link stays valid.
		return root.CheckParent(filepath.Join(opts.Into, "SKILL.md"))
	}
	return sourcefs.MkdirAllIn(sourceDir, filepath.FromSlash(opts.Into), opts.SourceFollow)
}

// checkIntoFolder reports why opts.Into is no place for an install, with the
// code move uses for it; nil when it is fine or unset.
func checkIntoFolder(sourceDir string, opts install.InstallOptions) error {
	return skillmove.CheckInstallGroup(sourceDir, opts.Into, opts.SourceFollow)
}

// parseOptsFromConfig builds install.ParseOptions from the global config.
func parseOptsFromConfig(cfg *config.Config) install.ParseOptions {
	return install.ParseOptions{
		GitLabHosts: cfg.EffectiveGitLabHosts(),
		AzureHosts:  cfg.EffectiveAzureHosts(),
		CNBHosts:    cfg.EffectiveCNBHosts(),
		GiteaHosts:  cfg.EffectiveGiteaHosts(),
	}
}

// parseOptsFromProjectConfig builds install.ParseOptions from a project config.
func parseOptsFromProjectConfig(cfg *config.ProjectConfig) install.ParseOptions {
	return install.ParseOptions{
		GitLabHosts: cfg.EffectiveGitLabHosts(),
		AzureHosts:  cfg.EffectiveAzureHosts(),
		CNBHosts:    cfg.EffectiveCNBHosts(),
		GiteaHosts:  cfg.EffectiveGiteaHosts(),
	}
}

// resolveSkillFromName resolves a skill name to source using metadata
func resolveSkillFromName(skillName string, cfg *config.Config) (*install.Source, error) {
	store, err := install.LoadMetadataWithMigration(cfg.EffectiveSkillsSource(), "")
	if err != nil {
		return nil, fmt.Errorf("skill '%s' not found or has no metadata", skillName)
	}

	skillPath, err := installedSkillPath(store, skillName)
	if err != nil {
		return nil, err
	}
	entry := store.GetByPath(skillPath)
	if entry == nil || entry.Source == "" {
		return nil, fmt.Errorf("skill '%s' has no metadata, cannot update", skillName)
	}

	source, err := install.RecordedSource(entry, parseOptsFromConfig(cfg))
	if err != nil {
		return nil, fmt.Errorf("invalid source in metadata: %w", err)
	}

	source.ApplyRecordedBranch(entry.Branch)
	source.Name = skillPath
	return source, nil
}

// useRecordedFolder installs a skill resolved from metadata into the folder it
// is in: source.Name is its whole path, and an install takes folder and name.
func useRecordedFolder(source *install.Source, opts *install.InstallOptions) {
	if dir, name := path.Split(source.Name); dir != "" {
		source.Name = name
		if opts.Into == "" {
			opts.Into = strings.TrimSuffix(dir, "/")
		}
	}
}

// installedSkillPath returns the recorded path that name stands for: the path
// itself, or the only installed skill in a folder with that name.
func installedSkillPath(store *install.MetadataStore, name string) (string, error) {
	name = strings.TrimRight(filepath.ToSlash(name), "/")
	if store.GetByPath(name) != nil || strings.Contains(name, "/") {
		return name, nil
	}
	found := skillsNamed(store, name)
	switch len(found) {
	case 0:
		return name, nil
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("'%s' matches several installed skills: %s; update one with: skillshare install %s --update", name, strings.Join(found, ", "), found[0])
}

// skillsNamed lists the recorded paths of the installed skills with that name.
func skillsNamed(store *install.MetadataStore, name string) []string {
	var found []string
	for key, entry := range store.Entries {
		if rel := install.KeyToRelPath(key, entry); path.Base(rel) == name && entry.Source != "" {
			found = append(found, rel)
		}
	}
	sort.Strings(found)
	return found
}

// checkUpdateFolder refuses a GitHub shorthand whose last part is the name of a
// skill installed in another folder: tols/docx, when tools/docx was meant, would
// bring in someone else's repo. A skill that came from that repo is no mistake.
func checkUpdateFolder(store *install.MetadataStore, sourceArg string, source *install.Source) error {
	dir, name, ok := strings.Cut(strings.TrimRight(sourceArg, "/"), "/")
	if !ok || dir == "" || strings.ContainsAny(dir, ".:") || strings.Contains(name, "/") {
		return nil
	}
	installed := skillsNamed(store, name)
	if len(installed) == 0 || slices.Contains(installed, name) {
		return nil
	}
	for _, rel := range installed {
		if repoAddress(store.GetByPath(rel).RepoURL) == repoAddress(source.CloneURL) {
			return nil
		}
	}
	return fmt.Errorf("no skill is installed at '%s'; '%s' is installed at '%s'. For the GitHub repository, use its URL: %s", sourceArg, name, strings.Join(installed, "', '"), source.CloneURL)
}

// repoAddress is install.CloneURLKey for a URL that may also be an ssh:// one.
func repoAddress(cloneURL string) string {
	if u, err := url.Parse(cloneURL); err == nil && u.Scheme == "ssh" {
		cloneURL = "https://" + u.Hostname() + u.Path
	}
	return install.CloneURLKey(cloneURL)
}

// resolveInstallSource parses and resolves the install source
func resolveInstallSource(sourceArg string, opts install.InstallOptions, cfg *config.Config) (*install.Source, bool, error) {
	var store *install.MetadataStore
	if opts.Update || opts.Force || opts.DryRun {
		store, _ = install.LoadMetadataWithMigration(cfg.EffectiveSkillsSource(), "")
	}
	// A bundle skill's name, such as aws/aws-cdk, can also parse as a GitHub
	// shorthand, so refuse it before parsing.
	if store != nil {
		if installed, nameErr := installedSkillPath(store, sourceArg); nameErr == nil {
			if bErr := install.BundleSkillError(installed, store.GetByPath(installed)); bErr != nil {
				return nil, false, bErr
			}
		}
	}
	source, err := install.ParseSourceWithOptions(sourceArg, parseOptsFromConfig(cfg))
	// The path of an installed skill, such as tools/docx, also parses as a GitHub
	// shorthand. An update means the skill, never someone else's repo. The flags
	// that pick something out of a repo say that the repo is meant.
	picksFromRepo := opts.Track || opts.HasSkillFilter() || opts.HasAgentFilter() || opts.IsAgentMode()
	if err == nil && store != nil && opts.Update && !picksFromRepo && source.IsGit() {
		resolved, resolveErr := resolveSkillFromName(sourceArg, cfg)
		if resolveErr == nil {
			ui.Note(fmt.Sprintf("Resolved '%s' from installed skill metadata", sourceArg))
			return resolved, true, nil
		}
		// A skill released from a local plugin has a record but no source.
		if entry := store.GetByPath(strings.TrimRight(sourceArg, "/")); entry != nil && entry.Source == "" {
			return nil, false, resolveErr
		}
		if opts.Into == "" {
			if err := checkUpdateFolder(store, sourceArg, source); err != nil {
				return nil, false, err
			}
		}
	}
	if err == nil {
		return source, false, nil
	}

	// Try resolving from installed skill metadata if update/force/dry-run
	if opts.Update || opts.Force || opts.DryRun {
		resolvedSource, resolveErr := resolveSkillFromName(sourceArg, cfg)
		if resolveErr != nil {
			return nil, false, fmt.Errorf("invalid source: %w; %w", err, resolveErr)
		}
		ui.Note(fmt.Sprintf("Resolved '%s' from installed skill metadata", sourceArg))
		return resolvedSource, true, nil // resolvedFromMeta = true
	}

	return nil, false, fmt.Errorf("invalid source: %w", err)
}

// dispatchInstall routes to the appropriate install handler
func dispatchInstall(source *install.Source, cfg *config.Config, opts install.InstallOptions) (installLogSummary, error) {
	if source.Type.IsPackage() && (opts.Track || opts.Branch != "" || opts.IsAgentMode() || opts.HasAgentFilter()) {
		return installLogSummary{}, fmt.Errorf("archive and command sources support skills only, without Git tracking or refs")
	}
	if opts.Track {
		return handleTrackedRepoInstall(source, cfg, opts)
	}

	// A local folder is copied as one skill, unless the flags pick something out of it.
	picks := opts.HasSkillFilter() || opts.HasAgentFilter() || opts.IsAgentMode()
	if source.IsGit() || source.Type.IsPackage() || source.Type == install.SourceTypeLocalPath && picks {
		return handleGitInstall(source, cfg, opts)
	}

	if source.Type == install.SourceTypeLocalPath {
		skill := install.SkillInfo{Name: install.DefaultSkillName(source.Path, source.Name), Path: "."}
		name, err := install.ExistingSkillInstallName(cfg.EffectiveSkillsSource(), source, skill, opts)
		if err != nil {
			return installLogSummary{}, err
		}
		source.Name = name
	}
	return handleDirectInstall(source, cfg, opts)
}

func cmdInstall(args []string) error {
	start := time.Now()

	mode, rest, err := parseModeArgs(args, "--from-command", "--name", "--audit-threshold", "--threshold", "-T", "--branch", "-b", "--kind", "--agent", "-a", "--skill", "-s", "--exclude", "--into")
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}

	mode = resolveAutoMode(mode, cwd)

	applyModeLabel(mode)

	if mode == modeProject {
		parsed, showHelp, parseErr := parseInstallArgs(rest)
		if showHelp {
			printInstallHelp()
			return parseErr
		}
		if parseErr != nil {
			return parseErr
		}
		applyInstallJSONDefaults(parsed)

		jsonUI := newJSONUISuppressor(parsed.jsonOutput)
		defer jsonUI.Flush()

		jsonWriteResult := func(summary installLogSummary, cmdErr error) error {
			jsonUI.Flush()
			return installOutputJSON(summary, start, cmdErr)
		}

		summary, err := cmdInstallProjectParsed(parsed, cwd)
		if summary.Mode == "" {
			summary.Mode = "project"
		}
		logInstallOp(config.ProjectConfigPath(cwd), parsed.sourceArg, start, err, summary)
		if parsed.jsonOutput {
			if errors.As(err, new(projectSetupError)) {
				jsonUI.Flush()
				return writeJSONError(err)
			}
			return jsonWriteResult(summary, err)
		}
		return err
	}

	parsed, showHelp, parseErr := parseInstallArgs(rest)
	if showHelp {
		printInstallHelp()
		return parseErr
	}
	if parseErr != nil {
		return parseErr
	}
	applyInstallJSONDefaults(parsed)

	// When no source is given, only bare "install" is valid — reject incompatible flags
	if parsed.sourceArg == "" {
		hasSourceFlags := parsed.opts.Name != "" || parsed.opts.Into != "" ||
			parsed.opts.Track || parsed.opts.HasSkillFilter() || parsed.opts.HasAgentFilter() ||
			len(parsed.opts.Exclude) > 0 || parsed.opts.Update || parsed.opts.Branch != "" ||
			parsed.opts.Kind != ""
		if hasSourceFlags || ((parsed.opts.All || parsed.opts.Yes) && !parsed.jsonOutput) {
			return fmt.Errorf("flags --name, --into, --track, --skill, --agent, --kind, --exclude, --all, --yes, --branch, and --update require a source argument")
		}
	}

	// In JSON mode, redirect all UI output to stderr early so the
	// logo, spinner, step, and handler output don't corrupt stdout.
	jsonUI := newJSONUISuppressor(parsed.jsonOutput)
	defer jsonUI.Flush()

	jsonWriteError := func(err error) error {
		jsonUI.Flush()
		return writeJSONError(err)
	}
	jsonWriteResult := func(summary installLogSummary, cmdErr error) error {
		jsonUI.Flush()
		return installOutputJSON(summary, start, cmdErr)
	}

	if parsed.frozen {
		err := fmt.Errorf("--frozen checks the project's lockfile, and global mode has none: use -p or run inside the project")
		if parsed.jsonOutput {
			return jsonWriteError(err)
		}
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		if parsed.jsonOutput {
			return jsonWriteError(err)
		}
		return fmt.Errorf("failed to load config: %w", err)
	}
	if parsed.opts.AuditThreshold == "" {
		parsed.opts.AuditThreshold = resolveAuditPolicy(cfg.Audit, auditOptions{}).Threshold
	}

	parsed.opts.SourceFollow = cfg.SkillsWalk().Follow

	parsed.opts.Commands = newCommandRunner(parsed.jsonOutput)
	defer parsed.opts.Commands.Close()
	parsed.opts.KeepCopy = keepCopyInTrash("")
	defer parsed.forgetReplacedCommands(cfg.EffectiveSkillsSource())()
	if err := parsed.approveCommand(); err != nil {
		if parsed.jsonOutput {
			return jsonWriteError(err)
		}
		return err
	}

	// No source argument: install from global config
	if parsed.sourceArg == "" {
		summary, err := installFromGlobalConfig(cfg, parsed.opts)
		logInstallOp(config.ConfigPath(), parsed.sourceArg, start, err, summary)
		if parsed.jsonOutput {
			return jsonWriteResult(summary, err)
		}
		return err
	}

	parsed.opts.SourceDir = cfg.EffectiveSkillsSource()
	if parsed.opts.Into != "" {
		if err := validate.InstallIntoPath(parsed.opts.Into, parsed.opts.SourceDir, parsed.opts.SourceFollow); err != nil {
			if parsed.jsonOutput {
				return jsonWriteError(err)
			}
			return err
		}
	}
	source, resolvedFromMeta, err := resolveInstallSource(parsed.sourceArg, parsed.opts, cfg)
	if err == nil && parsed.opts.Branch != "" {
		source.Branch = parsed.opts.Branch
	}
	// Global metadata has no fixed base for a relative path, so `update` and
	// `check` would resolve it against whatever directory they run in.
	// Project mode keeps relative sources: they are relative to the project
	// root and the project config is shared across machines.
	if err == nil && source.Type == install.SourceTypeLocalPath {
		source.Raw = source.Path
	}
	if err != nil {
		logInstallOp(config.ConfigPath(), parsed.sourceArg, start, err, installLogSummary{
			Source: parsed.sourceArg,
			Mode:   "global",
		})
		if parsed.jsonOutput {
			return jsonWriteError(err)
		}
		return err
	}

	summary := installLogSummary{
		Source:         parsed.sourceArg,
		Mode:           "global",
		DryRun:         parsed.opts.DryRun,
		Tracked:        parsed.opts.Track,
		Into:           parsed.opts.Into,
		SkipAudit:      parsed.opts.SkipAudit,
		AuditVerbose:   parsed.opts.AuditVerbose,
		AuditThreshold: parsed.opts.AuditThreshold,
	}

	// If resolved from metadata with update/force, go directly to install
	if resolvedFromMeta {
		useRecordedFolder(source, &parsed.opts)
		summary, err = handleDirectInstall(source, cfg, parsed.opts)
		if summary.Mode == "" {
			summary.Mode = "global"
		}
		if summary.Source == "" {
			summary.Source = parsed.sourceArg
		}
		if err == nil && !parsed.opts.DryRun {
			store, storeErr := install.LoadMetadataWithMigration(cfg.EffectiveSkillsSource(), "")
			if storeErr != nil {
				ui.Warning("Failed to load metadata: %v", storeErr)
			} else if rErr := config.ReconcileGlobalSkills(cfg, store); rErr != nil {
				ui.Warning("Failed to reconcile global skills config: %v", rErr)
			}
		}
		logInstallOp(config.ConfigPath(), parsed.sourceArg, start, err, summary)
		if parsed.jsonOutput {
			return jsonWriteResult(summary, err)
		}
		return err
	}

	summary, err = dispatchInstall(source, cfg, parsed.opts)
	if summary.Mode == "" {
		summary.Mode = "global"
	}
	if summary.Source == "" {
		summary.Source = parsed.sourceArg
	}
	if !parsed.opts.DryRun && (err == nil || len(summary.InstalledSkills) > 0) {
		store, storeErr := install.LoadMetadataWithMigration(cfg.EffectiveSkillsSource(), "")
		if storeErr != nil {
			ui.Warning("Failed to load metadata: %v", storeErr)
		} else if rErr := config.ReconcileGlobalSkills(cfg, store); rErr != nil {
			ui.Warning("Failed to reconcile global skills config: %v", rErr)
		}
		if err == nil && (summary.TrackedAgents || parsed.opts.IsAgentMode()) {
			if rErr := recordGlobalAgentRepos(cfg.EffectiveAgentsSource(), source, summary); rErr != nil {
				ui.Warning("Failed to record tracked agent repos: %v", rErr)
			}
		}
	}
	logInstallOp(config.ConfigPath(), parsed.sourceArg, start, err, summary)
	if parsed.jsonOutput {
		return jsonWriteResult(summary, err)
	}
	return err
}

// installOutputJSON converts an install summary to JSON and writes to stdout.
func installOutputJSON(summary installLogSummary, start time.Time, installErr error) error {
	output := installJSONOutput{
		Source:   summary.Source,
		Tracked:  summary.Tracked,
		DryRun:   summary.DryRun,
		Into:     summary.Into,
		Skills:   summary.InstalledSkills,
		Skipped:  summary.SkippedSkills,
		Moved:    summary.MovedSkills,
		Warnings: summary.Warnings,
		Failed:   summary.FailedSkills,
		Duration: formatDuration(start),
	}
	if summary.PlannedSkills != nil {
		output.Planned = &summary.PlannedSkills
	}
	output.CloneURL = summary.CloneURL
	output.Branch = summary.Branch
	output.Frozen = summary.Frozen
	if installErr != nil {
		output.Error = installErr.Error()
	}
	return writeJSONResult(&output, installErr)
}

// logInstallOp logs sourceArg, the source as typed, or summary.Source when
// none was given.
func logInstallOp(cfgPath, sourceArg string, start time.Time, cmdErr error, summary installLogSummary) {
	status := statusFromErr(cmdErr)
	if len(summary.InstalledSkills) > 0 && len(summary.FailedSkills) > 0 {
		status = "partial"
	}
	e := oplog.NewEntry("install", status, time.Since(start))
	fields := map[string]any{}
	source := summary.Source
	if sourceArg != "" {
		source = sourceArg
	}
	if source != "" {
		fields["source"] = source
	}
	if summary.Mode != "" {
		fields["mode"] = summary.Mode
	}
	if summary.DryRun {
		fields["dry_run"] = true
	}
	if summary.Tracked {
		fields["tracked"] = true
	}
	if summary.Into != "" {
		fields["into"] = summary.Into
	}
	if summary.SkipAudit {
		fields["skip_audit"] = true
	}
	if summary.FrozenMode {
		fields["frozen"] = true
		if failed := frozenFailedNames(summary.Frozen, true); len(failed) > 0 {
			fields["frozen_mismatched"] = failed
		}
	}
	if summary.AuditVerbose {
		fields["audit_verbose"] = true
	}
	if summary.AuditThreshold != "" {
		fields["threshold"] = strings.ToUpper(summary.AuditThreshold)
	}
	if summary.SkillCount > 0 {
		fields["skill_count"] = summary.SkillCount
	}
	if len(summary.InstalledSkills) > 0 {
		fields["installed_skills"] = summary.InstalledSkills
		if _, ok := fields["skill_count"]; !ok {
			fields["skill_count"] = len(summary.InstalledSkills)
		}
	}
	if len(summary.SkippedSkills) > 0 {
		fields["skipped_skills"] = summary.SkippedSkills
	}
	if len(summary.MovedSkills) > 0 {
		fields["moved_skills"] = summary.MovedSkills
	}
	if len(summary.FailedSkills) > 0 {
		fields["failed_skills"] = summary.FailedSkills
	}
	if len(fields) > 0 {
		e.Args = fields
	}
	if cmdErr != nil {
		e.Message = cmdErr.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

func printInstallHelp() {
	printHelp("skillshare install [source|skill-name] [options]", "Install skills from a local path, git repository, or global config.\nWhen run with no arguments, installs the recorded skills and agents that are missing.\nWhen using --update or --force with a skill name, skillshare uses stored metadata to resolve the source.",
		helpGroup{title: "Sources", rows: []helpRow{
			{"user/repo", "GitHub shorthand (expands to github.com/user/repo)"},
			{"user/repo/path/to/skill", "GitHub shorthand with subdirectory"},
			{"github.com/user/repo", "Full GitHub URL (discovers skills)"},
			{"github.com/user/repo/path", "Subdirectory in GitHub repo (direct install)"},
			{"https://github.com/...", "HTTPS git URL"},
			{"git@github.com:...", "SSH git URL"},
			{"--from-command \"<command>\"", "Skills a CLI ships: runs its install command in a temporary home,\nand again on update"},
			{"~/path/to/skill", "Local directory, copied as one skill; --skill, --agent and\n--kind agent pick from inside it"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"--name <name>", "Override installed name when exactly one skill is installed"},
			{"--kind <kind>", "Restrict discovery/install to skill or agent"},
			{"--into <dir>", "Install into subdirectory (e.g. \"frontend\" or \"frontend/react\")"},
			{"-f, --force", "Overwrite existing skill; also continue if audit findings would block"},
			{"-u, --update", "Update existing (git pull if possible, else reinstall)"},
			{"-b, --branch <ref>", "Git branch, tag, or commit SHA to install from (default: remote default)"},
			{"-t, --track", "Keep a Git checkout for updates; no selection prompt.\nCannot combine with --all, --yes, --skill, or --agent"},
			{"-a, --agent <names>", "Select specific agents from a repo or local folder (comma-separated);\ninstalls no skills unless --skill is given too"},
			{"-s, --skill <names>", "Select specific skills from a repo or local folder (comma-separated;\nsupports glob patterns like \"core-*\" and paths relative\nto the source like skills/pdf)"},
			{"--exclude <names>", "Skip specific skills during install (comma-separated;\nsupports glob patterns like \"test-*\")"},
			{"--all", "Install all discovered skills without the selection prompt"},
			{"-y, --yes", "Auto-accept all prompts (equivalent to --all for multi-skill repos); audit findings are still asked about"},
			{"-n, --dry-run", "Preview the installation without making changes"},
			{"--skip-audit", "Skip security audit entirely for this install"},
			{"--audit-verbose", "Show full audit finding lines (default: compact summary)"},
			{"-T, --audit-threshold, --threshold <t>", ""},
			{"", "Block install by severity at/above: critical|high|medium|low|info\n(also supports c|h|m|l|i)"},
			{"--frozen", "With -p and no source: fail unless every remote skill and tracked agent repo\nmatches its lock in .skillshare, and never write one"},
			{"--json", "Noninteractive JSON; selects all unless --skill/--agent is given.\nExisting items require --force to overwrite; audit blocking still applies"},
			{"-p, --project", "Use project-level config in current directory"},
			{"-g, --global", "Use global config (~/.config/skillshare)"},
		}},
		helpExamples(
			helpRow{"skillshare install anthropics/skills", ""},
			helpRow{"skillshare install anthropics/skills/skills/pdf", ""},
			helpRow{"skillshare install ComposioHQ/awesome-claude-skills", ""},
			helpRow{"skillshare install ~/my-skill", ""},
			helpRow{"skillshare install github.com/user/repo --force", ""},
			helpRow{"skillshare install --from-command \"yaak agent install\"", "Skills that come with a CLI"},
			helpRow{"skillshare install ~/my-skill --skip-audit", "Bypass scan (no findings generated)"},
			helpRow{"skillshare install user/repo --all --audit-verbose", ""},
			helpRow{"skillshare install ~/my-skill -T high", "Override block threshold for this run"},
		),
		helpGroup{title: "Selective install (non-interactive)", examples: true, rows: []helpRow{
			{"skillshare install org/agents --kind agent", "Agents only"},
			{"skillshare install org/agents -a reviewer,tutor", "Specific agents"},
			{"skillshare install anthropics/skills -s pdf,commit", "Specific skills"},
			{"skillshare install anthropics/skills -s \"core-*\"", "Glob pattern"},
			{"skillshare install anthropics/skills --all", "All skills"},
			{"skillshare install anthropics/skills -y", "Auto-accept"},
			{"skillshare install anthropics/skills -s pdf --dry-run", "Preview selection"},
			{"skillshare install repo --all --exclude cli-sentry", "All except specific"},
			{"skillshare install repo --all --exclude \"test-*\"", "Exclude by pattern"},
		}},
		helpGroup{title: "Organize into subdirectories", examples: true, rows: []helpRow{
			{"skillshare install anthropics/skills -s pdf --into frontend", ""},
			{"skillshare install user/repo --track --into devops", ""},
			{"skillshare install ~/my-skill --into frontend/react", ""},
		}},
		helpGroup{title: "Track an upstream collection", examples: true, rows: []helpRow{
			{"skillshare install owner/repo --track --name team -g --dry-run", "Preview checkout"},
			{"skillshare install owner/repo --track --name team -g", "Track as _team (no --all/--yes needed)"},
			{"skillshare list -g --json", "Inspect installed names before setting target filters"},
			{"skillshare sync -g --dry-run", "Preview target exposure; then run sync -g"},
			{"skillshare check _team -g --json", "Check upstream changes"},
			{"skillshare update _team -g", "Update source; then run sync -g again"},
		}},
		helpNotes("Workflow notes",
			"Use -g for user-wide resources or -p for a project; keep the scope on each command.",
			"--skill rejects --all/--yes. --track keeps the collection as one unit.",
			"With a plain owner/repo source (no URL ref), omit --branch to start on its default branch.",
			"Tracked repositories follow branches; omit --track to pin a tag or commit.",
			"Target include/exclude filters control exposure; sync never fetches upstream updates.",
			"Complete native plugins use plugin discover/add/check/update, not install --track.",
		),
		helpGroup{title: "Install from config (no arguments)", examples: true, rows: []helpRow{
			{"skillshare install", "Install the skills and agents of config.yaml that are missing"},
			{"skillshare install --dry-run", "Preview config-based install"},
			{"skillshare install -p --frozen", "CI: fail if something does not match its lockfile"},
		}},
		helpGroup{title: "Update existing skills", examples: true, rows: []helpRow{
			{"skillshare install my-skill --update", "Update using stored source"},
			{"skillshare install my-skill --force", "Reinstall using stored source"},
			{"skillshare install my-skill --update -n", "Preview update"},
		}},
	)
}
