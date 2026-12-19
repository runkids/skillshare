package install

import "strings"

// SkillEntryDTO is a dependency-free copy of config.SkillEntry, used to avoid
// a circular import between install and config.  The cmd layer converts
// config.SkillEntry → SkillEntryDTO before passing data through InstallContext.
type SkillEntryDTO struct {
	Name    string
	Source  string
	Tracked bool
	Group   string
	Branch  string
}

// FullName returns the full relative path for the skill entry.
// If Group is set, returns "group/name"; otherwise returns Name.
func (s SkillEntryDTO) FullName() string {
	if s.Group != "" {
		return s.Group + "/" + s.Name
	}
	return s.Name
}

// EffectiveParts returns the effective (group, bareName) for this entry.
// If Group is set, returns (Group, Name).
// For backward compat, if Name contains "/" and Group is empty,
// splits at the last "/" to derive group and bare name.
func (s SkillEntryDTO) EffectiveParts() (group, name string) {
	if s.Group != "" {
		return s.Group, s.Name
	}
	if idx := strings.LastIndex(s.Name, "/"); idx >= 0 {
		return s.Name[:idx], s.Name[idx+1:]
	}
	return "", s.Name
}

// TrackedInstallCommand is the install --track command that installs the
// tracked repo recorded in s despite audit findings. It uses only what the
// record holds, each value shell-quoted when needed.
func (s SkillEntryDTO) TrackedInstallCommand() string {
	group, name := s.EffectiveParts()
	cmd := "skillshare install " + shellArg(s.Source) + " --track --kind skill --name " + shellArg(name)
	if group != "" {
		cmd += " --into " + shellArg(group)
	}
	if s.Branch != "" {
		cmd += " --branch " + shellArg(s.Branch)
	}
	return cmd + " --force -g"
}

// shellArg single-quotes value unless every byte is safe unquoted.
func shellArg(value string) string {
	if value != "" && strings.Trim(value, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@%+=:,./_~-") == "" {
		return value
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// InstallContext abstracts the behavioral differences between global and
// project install modes so that InstallFromConfig can be written once.
type InstallContext interface {
	// SourcePath returns the skills directory
	// (e.g. ~/.config/skillshare/skills or .skillshare/skills).
	SourcePath() string

	// ConfigSkills returns the remote skill entries from the config file.
	ConfigSkills() []SkillEntryDTO

	// Reconcile performs post-install config reconciliation
	// (e.g. ReconcileGlobalSkills or ReconcileProjectSkills).
	Reconcile() error

	// PostInstallSkill is a per-skill hook called after a successful install.
	// For example, project mode uses this to update .skillshare/.gitignore.
	PostInstallSkill(displayName string) error

	// Mode returns "global" or "project".
	Mode() string

	// GitLabHosts returns extra hostnames to treat as GitLab instances.
	GitLabHosts() []string

	// AzureHosts returns extra hostnames to treat as Azure DevOps on-premises instances.
	AzureHosts() []string

	// CNBHosts returns extra hostnames to treat as CNB instances.
	CNBHosts() []string

	// GiteaHosts returns extra hostnames to treat as Gitea instances.
	GiteaHosts() []string
}

// ConfigInstallResult summarises the outcome of InstallFromConfig.
type ConfigInstallResult struct {
	Installed int
	Skipped   int
	// Tracked repos counted within Installed/Skipped, so the summary can tell
	// a whole repo apart from a single skill.
	InstalledRepos      int
	InstalledRepoSkills int // skills inside InstalledRepos
	SkippedRepos        int
	InstalledSkills     []string
	SkippedSkills       []string
	FailedSkills        []string
	Failures            []SkillFailure // why each FailedSkills entry failed
}

// SkillFailure is one skill that failed to install and the reason.
type SkillFailure struct {
	Name string
	Err  error
}
