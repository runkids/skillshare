package config

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
	"skillshare/internal/mcp"
	"skillshare/internal/utils"
)

// targetPathPair holds the global and project paths for a single resource kind.
type targetPathPair struct {
	Global  string `yaml:"global"`
	Project string `yaml:"project"`
}

// targetAlsoScans lists additional filesystem paths a target's runtime is
// known to scan beyond its primary skills path. Sourced from each tool's
// official documentation. Used by `skillshare doctor` to warn about
// cross-target discovery overlap (e.g. Codex's runtime scans ~/.agents/skills
// even though its primary skillshare path is ~/.codex/skills).
//
// In targets.yaml it is a list with one entry per scanned folder, so a
// folder's global and project paths and its env switches are written once.
type targetAlsoScans struct {
	Global  []string
	Project []string
	// DisabledByEnv maps an also_scans path to the environment variables that
	// make the runtime skip it.
	DisabledByEnv map[string][]string
}

type alsoScansEntry struct {
	Global  string `yaml:"global"`
	Project string `yaml:"project"`
	// OffWhenEnv lists the environment variables that make the runtime skip
	// this folder, most specific first (doctor suggests the first that applies).
	OffWhenEnv []string `yaml:"off_when_env"`
}

func (a *targetAlsoScans) UnmarshalYAML(node *yaml.Node) error {
	var entries []alsoScansEntry
	if err := node.Decode(&entries); err != nil {
		return err
	}
	a.DisabledByEnv = make(map[string][]string)
	for _, e := range entries {
		if e.Global != "" {
			a.Global = append(a.Global, e.Global)
		}
		if e.Project != "" {
			a.Project = append(a.Project, e.Project)
		}
		if len(e.OffWhenEnv) > 0 {
			a.DisabledByEnv[e.Global] = e.OffWhenEnv
			a.DisabledByEnv[e.Project] = e.OffWhenEnv
		}
	}
	return nil
}

// targetInstructions is the instruction file (CLAUDE.md, AGENTS.md, ...) a
// target's runtime reads. Import marks runtimes that follow an @path line, so a
// managed import line can replace a symlink.
type targetInstructions struct {
	Global  string `yaml:"global,omitempty"`
	Project string `yaml:"project,omitempty"`
	Import  bool   `yaml:"import,omitempty"`
	// SameAs names the target whose global file this one also reads.
	SameAs string `yaml:"same_as,omitempty"`
	// MaxChars is the length past which the runtime cuts the global file.
	MaxChars int `yaml:"max_chars,omitempty"`
	// Fallback files are read when the corresponding primary file is absent.
	GlobalFallback  string `yaml:"global_fallback,omitempty"`
	ProjectFallback string `yaml:"project_fallback,omitempty"`
	// ProjectOverrides are files that stop the runtime reading a project's
	// AGENTS.md, besides Project.
	ProjectOverrides []string `yaml:"project_overrides,omitempty"`
	// ProjectAgents marks a runtime that reads a project's AGENTS.md as well as Project.
	ProjectAgents bool `yaml:"project_agents,omitempty"`
	// Rules is a directory of extra .md files the runtime loads as well.
	Rules targetPathPair `yaml:"rules,omitempty"`
}

// InstructionsTarget is a target's instruction file. Paths are tilde-expanded
// in global mode and relative to the project root in project mode. Overrides
// and AdditionalPath are set in project mode only.
type InstructionsTarget struct {
	Path     string
	Import   bool
	ReadBy   []string // other tools reading this global instruction file
	NoImport string   // another target whose tool reads this file but not its @import lines; Import is then false
	SameAs   string
	MaxChars int
	Fallback string
	Rules    string

	Overrides      []string // files that hide the project's AGENTS.md, besides Path
	AdditionalPath string   // project AGENTS.md read alongside Path
}

type targetSpec struct {
	Name string `yaml:"name"`
	// Detect is the tool's install directory (e.g. ~/.codex). Only needed for
	// targets whose skills path is shared with another target, where the skills
	// path alone cannot tell the tools apart.
	Detect string `yaml:"detect,omitempty"`
	// ProjectDetect lists the project folders or files, relative to the project
	// root, that show the tool is set up in the repository (e.g. Codex's
	// .codex/). Without it, a project target is found through the parent of its
	// skills folder, which is too broad for .github/, a folder most repositories
	// have. A declared empty list turns that parent check off for a target whose
	// project skills folder belongs to another tool (xcode-codex).
	ProjectDetect []string `yaml:"project_detect,omitempty"`
	// ConfigDir is the directory the Agent keeps its files in, where the Agent can be told to
	// use another one (CLAUDE_CONFIG_DIR). A target may then be such another directory.
	ConfigDir string          `yaml:"config_dir,omitempty"`
	Skills    targetPathPair  `yaml:"skills"`
	Agents    targetPathPair  `yaml:"agents,omitempty"`
	AlsoScans targetAlsoScans `yaml:"also_scans,omitempty"`
	// OneSkillPerName marks a runtime that loads a single skill per name across
	// its own folder and the folders it also scans.
	OneSkillPerName bool               `yaml:"one_skill_per_name,omitempty"`
	Instructions    targetInstructions `yaml:"instructions,omitempty"`
	// Files are plain files the tool reads besides its instruction file,
	// relative to its file root (see TargetFileRoot).
	Files   []string `yaml:"files,omitempty"`
	Aliases []string `yaml:"aliases,omitempty"`
	// SkillListing is the documented limit of the skill listing the runtime
	// shows the model every turn (see skill_listing.go).
	SkillListing *skillListingSpec `yaml:"skill_listing,omitempty"`
}

type targetsFile struct {
	Targets []targetSpec `yaml:"targets"`
}

//go:embed targets.yaml
var defaultTargetsData []byte

var (
	loadedTargets   []targetSpec
	loadTargetsErr  error
	loadTargetsOnce sync.Once
)

func loadTargetTemplates() ([]targetSpec, error) {
	loadTargetsOnce.Do(func() {
		var file targetsFile
		if err := yaml.Unmarshal(defaultTargetsData, &file); err != nil {
			loadTargetsErr = err
			return
		}
		loadedTargets = file.Targets
	})

	return loadedTargets, loadTargetsErr
}

func loadTargetSpecs() ([]targetSpec, error) {
	templates, err := loadTargetTemplates()
	if err != nil {
		return nil, err
	}
	// Resolve native config homes per call, without changing the embedded defaults
	// or explicit paths saved in a user's config.
	specs := append([]targetSpec(nil), templates...)
	for i, spec := range specs {
		if home := targetConfigHome(spec.Name, runtime.GOOS); home != "" {
			specs[i].Skills.Global = filepath.Join(home, "skills")
		}
		specs[i] = specs[i].followingConfigEnv(runtime.GOOS, true)
		if spec.Name == "claw" {
			// loadTargetSpecs shallow-copies the templates, so copy nested scan
			// paths before adding environment-dependent entries.
			globalScans := append([]string(nil), specs[i].AlsoScans.Global...)
			// Claw always scans its default home in addition to CLAW_CONFIG_HOME.
			if custom := strings.TrimSpace(os.Getenv("CLAW_CONFIG_HOME")); custom != "" {
				globalScans = append(globalScans, "~/.claw/skills")
			}
			for _, env := range []string{"CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
				if value := strings.TrimSpace(os.Getenv(env)); value != "" {
					if absolute, err := filepath.Abs(expandPath(value)); err == nil {
						globalScans = append(globalScans, filepath.Join(absolute, "skills"))
						if env == "CLAUDE_CONFIG_DIR" {
							globalScans = append(globalScans, filepath.Join(absolute, "skills", "omc-learned"))
						}
					}
				}
			}
			specs[i].AlsoScans.Global = globalScans
		}
	}
	return specs, loadTargetsErr
}

// DefaultTargets returns the well-known CLI skills directories for global mode.
func DefaultTargets() map[string]TargetConfig {
	specs, err := loadTargetSpecs()
	if err != nil {
		return map[string]TargetConfig{}
	}

	targets := make(map[string]TargetConfig)
	for _, spec := range specs {
		if spec.Name == "" || spec.Skills.Global == "" {
			continue
		}
		path := normalizeTargetPath(spec.Skills.Global)
		targets[spec.Name] = TargetConfig{Path: path}
	}

	return targets
}

// DefaultTargets returns built-in defaults for this configuration. An account
// shell must not redirect the plain target into that account's directory.
func (c *Config) DefaultTargets() map[string]TargetConfig {
	defaults := DefaultTargets()
	for name, spec := range c.accountShellSpecs() {
		defaults[name] = TargetConfig{Path: normalizeTargetPath(spec.Skills.Global)}
	}
	return defaults
}

// DefaultAgentTargets is DefaultAgentTargets for this configuration; see DefaultTargets.
func (c *Config) DefaultAgentTargets() map[string]TargetConfig {
	defaults := DefaultAgentTargets()
	for name, spec := range c.accountShellSpecs() {
		if spec.Agents.Global != "" {
			defaults[name] = TargetConfig{Path: normalizeTargetPath(spec.Agents.Global)}
		}
	}
	return defaults
}

// LookupInstructions is LookupInstructions for this configuration; see DefaultTargets.
func (c *Config) LookupInstructions(name string, project bool) (InstructionsTarget, bool) {
	if spec, ok := globalSpec(name); ok && !project {
		if own, shell := c.accountShellSpecs()[spec.Name]; shell {
			return specInstructions(own, false)
		}
	}
	return LookupInstructions(name, project)
}

// AgentHomeOverride is AgentHomeOverride for this configuration; see DefaultTargets.
func (c *Config) AgentHomeOverride(name string) string {
	if spec, ok := globalSpec(name); ok {
		if own, shell := c.accountShellSpecs()[spec.Name]; shell {
			if dir := normalizeTargetPath(own.ConfigDir); dir != normalizeTargetPath(spec.ConfigDir) {
				return dir
			}
			return ""
		}
	}
	return AgentHomeOverride(name)
}

// accountShellSpecs are the specs plain targets keep while an account's shell points the
// Agent's variable at that account.
func (c *Config) accountShellSpecs() map[string]targetSpec {
	specs := map[string]targetSpec{}
	for _, name := range []string{"claude", "codex", "omp", "opencode", "pi"} {
		if spec, ok := globalSpec(name); ok && c.inAccountShell(name) {
			specs[name] = spec.followingConfigEnv(runtime.GOOS, false)
		}
	}
	return specs
}

// inAccountShell reports whether the variable that points name's CLI at another config
// directory points at one of c's accounts: the shell then belongs to that account, and
// the plain target keeps the Agent's own directory. Pi and OMP read the same variable, so
// an account of either keeps both out.
func (c *Config) inAccountShell(name string) bool {
	home := absEnv(mcp.AccountEnv[name])
	if home == "" {
		return false
	}
	for _, account := range c.Targets {
		if spec, ok := globalSpec(account.Agent); ok && mcp.AccountEnv[spec.Name] == mcp.AccountEnv[name] && account.ConfigDir != "" &&
			utils.SameDir(home, expandPath(account.ConfigDir)) {
			return true
		}
	}
	return false
}

// ProjectTargets returns the well-known CLI skills directories for project mode.
func ProjectTargets() map[string]TargetConfig {
	specs, err := loadTargetSpecs()
	if err != nil {
		return map[string]TargetConfig{}
	}

	targets := make(map[string]TargetConfig)
	for _, spec := range specs {
		if spec.Name == "" || spec.Skills.Project == "" {
			continue
		}
		path := normalizeTargetPath(spec.Skills.Project)
		targets[spec.Name] = TargetConfig{Path: path}
	}

	return targets
}

// DefaultAgentTargets returns the well-known agent directories for global mode.
// Only targets that define agent paths are included.
func DefaultAgentTargets() map[string]TargetConfig {
	specs, err := loadTargetSpecs()
	if err != nil {
		return map[string]TargetConfig{}
	}

	targets := make(map[string]TargetConfig)
	for _, spec := range specs {
		if spec.Name == "" || spec.Agents.Global == "" {
			continue
		}
		path := normalizeTargetPath(spec.Agents.Global)
		targets[spec.Name] = TargetConfig{Path: path}
	}

	return targets
}

// ProjectAgentTargets returns the well-known agent directories for project mode.
// Only targets that define agent paths are included.
func ProjectAgentTargets() map[string]TargetConfig {
	specs, err := loadTargetSpecs()
	if err != nil {
		return map[string]TargetConfig{}
	}

	targets := make(map[string]TargetConfig)
	for _, spec := range specs {
		if spec.Name == "" || spec.Agents.Project == "" {
			continue
		}
		path := normalizeTargetPath(spec.Agents.Project)
		targets[spec.Name] = TargetConfig{Path: path}
	}

	return targets
}

// LookupGlobalAgentTarget returns the known global agent target config for a
// target name or alias.
func LookupGlobalAgentTarget(name string) (TargetConfig, bool) {
	return lookupAgentTarget(name, false)
}

// LookupProjectAgentTarget returns the known project agent target config for a
// target name or alias.
func LookupProjectAgentTarget(name string) (TargetConfig, bool) {
	return lookupAgentTarget(name, true)
}

func lookupAgentTarget(name string, project bool) (TargetConfig, bool) {
	specs, err := loadTargetSpecs()
	if err != nil {
		return TargetConfig{}, false
	}
	for _, spec := range specs {
		if !targetSpecMatchesName(spec, name) {
			continue
		}
		path := spec.Agents.Global
		if project {
			path = spec.Agents.Project
		}
		if spec.Name == "" || path == "" {
			return TargetConfig{}, false
		}
		return TargetConfig{Path: normalizeTargetPath(path)}, true
	}
	return TargetConfig{}, false
}

// LookupInstructions returns the instruction file of a target name or alias.
// It reports false for unknown targets and targets without that file.
func LookupInstructions(name string, project bool) (InstructionsTarget, bool) {
	specs, err := loadTargetSpecs()
	if err != nil {
		return InstructionsTarget{}, false
	}
	for _, spec := range specs {
		if !targetSpecMatchesName(spec, name) {
			continue
		}
		return specInstructions(spec, project)
	}
	return InstructionsTarget{}, false
}

func specInstructions(spec targetSpec, project bool) (InstructionsTarget, bool) {
	in := spec.Instructions
	it := InstructionsTarget{Path: in.Global, Fallback: in.GlobalFallback, Import: in.Import, SameAs: in.SameAs, MaxChars: in.MaxChars, Rules: in.Rules.Global}
	if project {
		it = InstructionsTarget{Path: in.Project, Import: in.Import, Fallback: in.ProjectFallback, Rules: in.Rules.Project}
		if in.ProjectAgents {
			it.AdditionalPath = "AGENTS.md"
		}
		for _, path := range in.ProjectOverrides {
			it.Overrides = append(it.Overrides, normalizeTargetPath(path))
		}
	}
	if it.Path == "" {
		return InstructionsTarget{}, false
	}
	it.Path, it.Rules, it.Fallback = normalizeTargetPath(it.Path), normalizeTargetPath(it.Rules), normalizeTargetPath(it.Fallback)
	return it, true
}

// TargetInstructions returns the instruction file of a configured target. A
// target that is another config directory of an Agent reads the Agent's file
// moved into that directory; a target expanded from projects has none.
func TargetInstructions(name string, tc TargetConfig, project bool) (InstructionsTarget, bool) {
	if tc.ProjectRoot() != "" {
		return InstructionsTarget{}, false
	}
	if tc.Instructions != nil && strings.TrimSpace(tc.Instructions.Path) != "" {
		return customInstructions(*tc.Instructions, project), true
	}
	if spec, ok := tc.ownSpec(name); ok && !project {
		return specInstructions(spec, false)
	}
	if tc.Agent == "" || tc.ConfigDir == "" || project {
		return LookupInstructions(name, project)
	}
	spec, ok := globalSpec(tc.Agent)
	if !ok || spec.ConfigDir == "" {
		return InstructionsTarget{}, false
	}
	it, ok := specInstructions(spec, false)
	if !ok {
		return InstructionsTarget{}, false
	}
	base, dir := normalizeTargetPath(spec.ConfigDir), expandPath(tc.ConfigDir)
	move := func(path string) string {
		rel, err := filepath.Rel(base, path)
		if path == "" || err != nil || strings.HasPrefix(rel, "..") {
			return ""
		}
		return filepath.Join(dir, rel)
	}
	if it.Path = move(it.Path); it.Path == "" {
		return InstructionsTarget{}, false
	}
	// An account's file is its own, never another target's.
	it.Rules, it.SameAs = move(it.Rules), ""
	return it, true
}

// customInstructions turns a user-set instruction file into an
// InstructionsTarget: tilde-expanded in global mode, left relative to the
// project root in project mode (instructions.Resolve joins it).
func customInstructions(ic TargetInstructionsConfig, project bool) InstructionsTarget {
	path := strings.TrimSpace(ic.Path)
	if project {
		path = filepath.Clean(filepath.FromSlash(path))
	} else {
		path = filepath.Clean(normalizeTargetPath(path))
	}
	return InstructionsTarget{Path: path, Import: ic.Import}
}

// AlsoScansGlobal returns the additional filesystem paths a target's runtime
// scans in global mode beyond its primary skills path. Paths are tilde-expanded
// and OS-normalised. Returns nil for unknown targets or targets without
// also_scans metadata.
func AlsoScansGlobal(name string) []string {
	specs, err := loadTargetSpecs()
	if err != nil {
		return nil
	}
	for _, spec := range specs {
		if spec.Name != name {
			continue
		}
		if len(spec.AlsoScans.Global) == 0 {
			return nil
		}
		paths := make([]string, len(spec.AlsoScans.Global))
		for i, p := range spec.AlsoScans.Global {
			paths[i] = normalizeTargetPath(p)
		}
		return paths
	}
	return nil
}

// AlsoScansProject returns the project-mode equivalent of AlsoScansGlobal.
func AlsoScansProject(name string) []string {
	specs, err := loadTargetSpecs()
	if err != nil {
		return nil
	}
	for _, spec := range specs {
		if spec.Name != name {
			continue
		}
		if len(spec.AlsoScans.Project) == 0 {
			return nil
		}
		paths := make([]string, len(spec.AlsoScans.Project))
		for i, p := range spec.AlsoScans.Project {
			paths[i] = normalizeTargetPath(p)
		}
		return paths
	}
	return nil
}

// LoadsOneSkillPerName reports whether a target's runtime loads a single skill
// per name across its own folder and the folders it also scans.
func LoadsOneSkillPerName(name string) bool {
	specs, err := loadTargetSpecs()
	if err != nil {
		return false
	}
	for _, spec := range specs {
		if spec.Name == name {
			return spec.OneSkillPerName
		}
	}
	return false
}

// ScanOff is an also_scans path a target's runtime skips because EnvVar is set.
type ScanOff struct {
	Path   string
	EnvVar string
}

// AlsoScansDisabledBy returns, per also_scans path (normalised like
// AlsoScansGlobal/AlsoScansProject), the environment variables that make the
// target's runtime skip it, most specific first.
func AlsoScansDisabledBy(name string, isProject bool) map[string][]string {
	specs, err := loadTargetSpecs()
	if err != nil {
		return nil
	}
	for _, spec := range specs {
		if spec.Name != name {
			continue
		}
		raw := spec.AlsoScans.Global
		if isProject {
			raw = spec.AlsoScans.Project
		}
		out := make(map[string][]string)
		for _, p := range raw {
			if vars := spec.AlsoScans.DisabledByEnv[p]; len(vars) > 0 {
				out[normalizeTargetPath(p)] = vars
			}
		}
		return out
	}
	return nil
}

// ScansTurnedOff returns the also_scans paths an environment variable of this
// process turns off. It assumes the runtime sees the same environment.
func ScansTurnedOff(name string, isProject bool) []ScanOff {
	var off []ScanOff
	for path, vars := range AlsoScansDisabledBy(name, isProject) {
		for _, v := range vars {
			if envTrue(os.Getenv(v)) {
				off = append(off, ScanOff{Path: path, EnvVar: v})
				break
			}
		}
	}
	sort.Slice(off, func(i, j int) bool { return off[i].Path < off[j].Path })
	return off
}

// envTrue reports whether v is a true value as OpenCode's flags read it
// (Effect's Config.boolean).
func envTrue(v string) bool {
	switch v {
	case "true", "yes", "on", "1", "y":
		return true
	}
	return false
}

// GeminiCLIInstalled checks for the command or Gemini CLI's runtime marker.
// Antigravity CLI also reads ~/.gemini/skills, and Skillshare can create
// settings.json itself. Neither proves that Gemini CLI is installed.
func GeminiCLIInstalled() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	// Discovery offers the built-in ~/.gemini/skills path. A CLI using
	// a different home is not evidence for that default destination.
	if custom := os.Getenv("GEMINI_CLI_HOME"); custom != "" && !utils.PathsEqual(filepath.Clean(custom), filepath.Clean(home)) {
		return false
	}
	if _, err := exec.LookPath("gemini"); err == nil {
		return true
	}
	info, err := os.Stat(filepath.Join(home, ".gemini", "installation_id"))
	return err == nil && info.Mode().IsRegular()
}

// projectToolDetected reports whether one built-in tool spec is set up in the
// project at root. A spec that declares project_detect is found through its
// project skills folder and those project folders and files; without it, the
// parent of the skills folder counts too (e.g. .claude for .claude/skills),
// which is too broad for .github/ and .codex/ that other tools own.
func projectToolDetected(root string, spec targetSpec) bool {
	rel := normalizeTargetPath(spec.Skills.Project)
	if rel == "" || filepath.IsAbs(rel) {
		return false
	}
	if info, err := os.Stat(filepath.Join(root, rel)); err == nil && info.IsDir() {
		return true
	}
	if spec.ProjectDetect != nil {
		for _, d := range spec.ProjectDetect {
			d = normalizeTargetPath(strings.TrimSpace(d))
			if d == "" || d == "." || filepath.IsAbs(d) || strings.HasPrefix(d, "..") {
				continue
			}
			if _, err := os.Stat(filepath.Join(root, d)); err == nil {
				return true
			}
		}
		return false
	}
	parent := filepath.Dir(rel)
	if parent == "." || parent == rel || filepath.IsAbs(parent) {
		return false
	}
	info, err := os.Stat(filepath.Join(root, parent))
	return err == nil && info.IsDir()
}

// ProjectGroupDetected reports whether a project target group from
// GroupedProjectTargets (its canonical name, project skills path and the other
// member names sharing that path) is set up in the project at root. exists is
// true when the group's skills folder itself is present; found is true when
// any tool of the group is set up there.
func ProjectGroupDetected(root, name, projectPath string, members []string) (exists, found bool) {
	rel := normalizeTargetPath(projectPath)
	if rel == "" || filepath.IsAbs(rel) {
		return false, false
	}
	if info, err := os.Stat(filepath.Join(root, rel)); err == nil && info.IsDir() {
		exists = true
	}
	names := make([]string, 0, 1+len(members))
	names = append(names, name)
	names = append(names, members...)
	specs, err := loadTargetSpecs()
	if err != nil {
		return exists, exists
	}
	for _, spec := range specs {
		if spec.Name == "" || !slices.Contains(names, spec.Name) {
			continue
		}
		if projectToolDetected(root, spec) {
			return exists, true
		}
	}
	return exists, exists
}

// ProjectTargetDetected reports whether the built-in target name is set up in
// the project at root, where projectPath is its project skills path. A target
// is judged by its own project_detect metadata. The canonical target of a
// shared project skills folder (universal for codex) is also found when one of
// the tools sharing the folder marks it, as init -p offers the folder once.
func ProjectTargetDetected(root, name, projectPath string) bool {
	specs, err := loadTargetSpecs()
	if err != nil {
		return false
	}
	rel := normalizeTargetPath(projectPath)
	for _, spec := range specs {
		if spec.Name == name {
			if spec.Skills.Project != "" && normalizeTargetPath(spec.Skills.Project) != rel {
				spec.Skills.Project = projectPath // the configured path may be custom
			}
			if projectToolDetected(root, spec) {
				return true
			}
			break
		}
	}
	for _, g := range GroupedProjectTargets() {
		if g.Name != name || normalizeTargetPath(g.Path) != rel {
			continue
		}
		_, found := ProjectGroupDetected(root, g.Name, g.Path, g.Members)
		return found
	}
	return false
}

// DetectDir returns the install directory that identifies a target's tool,
// tilde-expanded and OS-normalised. Returns "" for unknown targets or targets
// without detect metadata (their skills path already identifies them).
func DetectDir(name string) string {
	specs, err := loadTargetSpecs()
	if err != nil {
		return ""
	}
	for _, spec := range specs {
		if spec.Name != name {
			continue
		}
		if name == "pi-roam" {
			return roamDetectDir(runtime.GOOS, normalizeTargetPath(spec.Detect))
		}
		return normalizeTargetPath(spec.Detect)
	}
	return ""
}

// A desktop install may have neither a server directory nor a CLI on PATH.
// Only server discovery follows XDG. Roam reads skills under ~/.config/pi.
func roamDetectDir(goos, fallback string) string {
	switch goos {
	case "darwin":
		for _, app := range []string{"~/Applications/Pi Roam.app", "/Applications/Pi Roam.app"} {
			dir := normalizeTargetPath(app)
			if info, err := os.Stat(filepath.Join(dir, "Contents", "MacOS", "Pi Roam")); err == nil && info.Mode().IsRegular() {
				return dir
			}
		}
	case "linux":
		if root := absEnv("XDG_CONFIG_HOME"); root != "" {
			return filepath.Join(root, "pi", "server")
		}
	}
	return fallback
}

// RuntimeScanPaths returns every path a target's runtime reads: its also_scans
// paths plus its built-in default skills path. Callers stay correct when a
// default path moves into also_scans (or back), and when the user has pinned
// the target to a different path in their config.
func RuntimeScanPaths(name string, isProject bool) []string {
	var scans []string
	var primary string
	if isProject {
		scans = AlsoScansProject(name)
		primary = ProjectTargets()[name].Path
	} else {
		scans = AlsoScansGlobal(name)
		primary = DefaultTargets()[name].Path
	}
	off := make(map[string]bool)
	for _, s := range ScansTurnedOff(name, isProject) {
		off[s.Path] = true
	}

	paths := make([]string, 0, len(scans)+1)
	seen := make(map[string]bool, len(scans)+1)
	for _, p := range scans {
		if p == "" || seen[p] || off[p] {
			continue
		}
		seen[p] = true
		paths = append(paths, p)
	}
	if primary != "" && !seen[primary] {
		paths = append(paths, primary)
	}
	return paths
}

// ownInstructionsPath is the instruction file of a global target in its tool's own
// folder, whatever the tool's folder variable says. path is the one the target has now,
// which an account and an instructions path of the user's own keep.
func ownInstructionsPath(name string, tc TargetConfig, path string) string {
	if tc.Instructions != nil && strings.TrimSpace(tc.Instructions.Path) != "" {
		return path
	}
	spec, ok := globalSpec(name)
	if !ok {
		return path
	}
	if it, ok := specInstructions(spec.followingConfigEnv(runtime.GOOS, false), false); ok {
		return it.Path
	}
	return path
}

// TargetScanPaths returns every path a target's runtime reads: for a built-in
// target, its also_scans paths plus its built-in default skills path; for an
// account target, config-root scan paths remapped to the account directory
// while preserving external scan paths (such as Codex's ~/.agents/skills),
// plus its account primary skills path.
// ownSpec is the global spec a plain target keeps in an account's shell (ownFolders):
// its Agent's own, which the tool's variable, set for the account, does not move.
func (tc TargetConfig) ownSpec(name string) (targetSpec, bool) {
	if !tc.ownFolders {
		return targetSpec{}, false
	}
	spec, ok := globalSpec(name)
	return spec.followingConfigEnv(runtime.GOOS, false), ok
}

// ScanAgent returns the name a target's scan rules are kept under: its own
// name, or for an account target its Agent's, an alias such as oh-my-pi
// resolved to the Agent's own name.
func ScanAgent(name string, target TargetConfig) string {
	if target.Agent == "" {
		return name
	}
	return cmp.Or(CanonicalTargetName(target.Agent), target.Agent)
}

func TargetScanPaths(name string, target TargetConfig, isProject bool) []string {
	agent := ScanAgent(name, target)
	isAccount := target.Agent != ""

	var candidatePaths []string
	if own, ok := target.ownSpec(name); ok && !isProject {
		for _, path := range append(slices.Clone(own.AlsoScans.Global), own.Skills.Global) {
			candidatePaths = append(candidatePaths, normalizeTargetPath(path))
		}
	} else if isProject {
		candidatePaths = append(candidatePaths, AlsoScansProject(agent)...)
		if isAccount {
			if primary := ProjectTargets()[agent].Path; primary != "" {
				candidatePaths = append(candidatePaths, primary)
			}
		} else if primary := ProjectTargets()[name].Path; primary != "" {
			candidatePaths = append(candidatePaths, primary)
		}
	} else {
		if isAccount {
			// Accounts remap the canonical paths, independent of runtime overrides.
			if spec, ok := globalSpec(agent); ok {
				for _, path := range append(slices.Clone(spec.AlsoScans.Global), spec.Skills.Global) {
					candidatePaths = append(candidatePaths, normalizeTargetPath(path))
				}
			}
		} else {
			candidatePaths = append(candidatePaths, AlsoScansGlobal(agent)...)
			if primary := DefaultTargets()[name].Path; primary != "" {
				candidatePaths = append(candidatePaths, primary)
			}
		}
	}

	off := make(map[string]bool)
	for _, s := range ScansTurnedOff(agent, isProject) {
		off[s.Path] = true
	}

	baseConfigDir := ""
	accountDir := ""
	if isAccount {
		baseConfigDir = AgentConfigDir(agent)
		if target.ConfigDir != "" {
			accountDir = normalizeTargetPath(ExpandPath(target.ConfigDir))
		}
	}

	remapPath := func(p string) string {
		norm := normalizeTargetPath(p)
		if !isAccount || baseConfigDir == "" || accountDir == "" {
			return norm
		}
		rel, err := filepath.Rel(baseConfigDir, norm)
		if err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.Join(accountDir, rel)
		}
		return norm
	}

	paths := make([]string, 0, len(candidatePaths)+1)
	seen := make(map[string]bool, len(candidatePaths)+1)
	for _, p := range candidatePaths {
		remapped := remapPath(p)
		if remapped == "" || seen[remapped] || off[p] {
			continue
		}
		seen[remapped] = true
		paths = append(paths, remapped)
	}

	if isAccount {
		if raw := target.SkillsConfig().Path; raw != "" {
			p := normalizeTargetPath(ExpandPath(raw))
			if p != "" && !seen[p] {
				seen[p] = true
				paths = append(paths, p)
			}
		}
	}

	return paths
}

// LookupProjectTarget returns the known project target config for a name.
// It first checks canonical project names, then falls back to aliases.
func LookupProjectTarget(name string) (TargetConfig, bool) {
	targets := ProjectTargets()
	if target, ok := targets[name]; ok {
		return target, true
	}

	// Fallback: check aliases (backward compat — remove once safe)
	specs, err := loadTargetSpecs()
	if err != nil {
		return TargetConfig{}, false
	}
	for _, spec := range specs {
		if targetSpecMatchesName(spec, name) && spec.Name != "" && spec.Skills.Project != "" {
			return TargetConfig{Path: normalizeTargetPath(spec.Skills.Project)}, true
		}
	}
	return TargetConfig{}, false
}

// LookupGlobalTarget returns the known global target config for a name.
func LookupGlobalTarget(name string) (TargetConfig, bool) {
	targets := DefaultTargets()
	target, ok := targets[name]
	return target, ok
}

// GroupedProjectTarget represents a project target, optionally grouped with
// other targets that share the same project path.
type GroupedProjectTarget struct {
	Name    string   // canonical name (alphabetically first among members)
	Path    string   // normalized project path
	Members []string // other project names sharing this path (nil if unique)
}

// GroupedProjectTargets returns project targets deduplicated by path.
// When multiple targets share the same project path, they are merged into a
// single entry whose Name is the alphabetically-first member. Members lists
// all other project names that share the path. Single-path targets have nil Members.
func GroupedProjectTargets() []GroupedProjectTarget {
	specs, err := loadTargetSpecs()
	if err != nil {
		return nil
	}

	// Group by normalized project path, preserving insertion order.
	type pathGroup struct {
		path  string
		names []string
	}
	pathMap := make(map[string]*pathGroup)
	var pathOrder []string

	for _, spec := range specs {
		if spec.Name == "" || spec.Skills.Project == "" {
			continue
		}
		path := normalizeTargetPath(spec.Skills.Project)
		if pg, ok := pathMap[path]; ok {
			pg.names = append(pg.names, spec.Name)
		} else {
			pathMap[path] = &pathGroup{path: path, names: []string{spec.Name}}
			pathOrder = append(pathOrder, path)
		}
	}

	var result []GroupedProjectTarget
	for _, path := range pathOrder {
		pg := pathMap[path]
		sort.Strings(pg.names)

		if len(pg.names) == 1 {
			result = append(result, GroupedProjectTarget{
				Name: pg.names[0],
				Path: pg.path,
			})
			continue
		}

		// Prefer "universal" as canonical name for shared-path groups.
		canonical := pg.names[0]
		for _, name := range pg.names {
			if name == "universal" {
				canonical = name
				break
			}
		}
		members := make([]string, 0, len(pg.names)-1)
		for _, name := range pg.names {
			if name != canonical {
				members = append(members, name)
			}
		}
		result = append(result, GroupedProjectTarget{
			Name:    canonical,
			Path:    pg.path,
			Members: members,
		})
	}

	return result
}

var canonicalTargetNamesOnce sync.Once
var canonicalTargetNames map[string]string

// CanonicalTargetName resolves registry names and aliases without treating a
// shared destination path as agent identity. Unknown names return empty.
func CanonicalTargetName(name string) string {
	if _, tool, ok := SplitProjectTarget(name); ok {
		name = tool
	}
	canonicalTargetNamesOnce.Do(func() {
		specs, err := loadTargetSpecs()
		if err != nil {
			return
		}
		canonicalTargetNames = make(map[string]string)
		for _, spec := range specs {
			for _, alias := range append([]string{spec.Name}, spec.Aliases...) {
				if _, exists := canonicalTargetNames[alias]; !exists {
					canonicalTargetNames[alias] = spec.Name
				}
			}
		}
	})
	return canonicalTargetNames[name]
}

// TargetKey normalizes only the tool part of a managed project key.
// Unknown names belong to the user and keep their spelling.
func TargetKey(name string) string {
	project, tool, qualified := SplitProjectTarget(name)
	canonical := CanonicalTargetName(tool)
	if canonical == "" {
		return name
	}
	if qualified {
		return ProjectTargetName(project, canonical)
	}
	return canonical
}

// SupportedTargetName preserves client-specific IDs (factory is both an MCP
// client and a skill alias for droid). Leave unsupported names for validation.
func SupportedTargetName(name string, supported []string) string {
	if slices.Contains(supported, name) {
		return name
	}
	if key := TargetKey(name); slices.Contains(supported, key) {
		return key
	}
	return name
}

// ResolveTargetKey prefers an exact configured name, then the registry name,
// then a unique legacy alias. Never infer identity from paths.
func ResolveTargetKey(targets map[string]TargetConfig, name string) string {
	return resolveTargetKey(name, func(key string) bool {
		_, ok := targets[key]
		return ok
	})
}

func (c *ProjectConfig) ResolveTargetKey(name string) string {
	return resolveTargetKey(name, func(key string) bool {
		return slices.ContainsFunc(c.Targets, func(entry ProjectTargetEntry) bool { return entry.Name == key })
	})
}

func resolveTargetKey(name string, exists func(string) bool) string {
	if name == "" || exists(name) {
		return name
	}
	key := TargetKey(name)
	if exists(key) {
		return key
	}
	project, tool, qualified := SplitProjectTarget(key)
	spec, _ := globalSpec(tool)
	match := name
	for _, alias := range spec.Aliases {
		if qualified {
			alias = ProjectTargetName(project, alias)
		}
		if exists(alias) {
			if match != name {
				return name // Multiple legacy entries require an exact name.
			}
			match = alias
		}
	}
	return match
}

// MatchesTargetName checks explicit target declarations, including aliases and
// targets sharing a folder for this resource and scope.
func MatchesTargetName(skillTarget, configTarget string, agents, project bool) bool {
	if skillTarget == configTarget {
		return true
	}
	// A skill for claude also belongs in a project's claude target.
	if _, tool, ok := SplitProjectTarget(configTarget); ok {
		project = true
		configTarget = tool
		if skillTarget == tool {
			return true
		}
	}

	specs, err := loadTargetSpecs()
	if err != nil {
		return false
	}

	for _, spec := range specs {
		if targetSpecMatchesName(spec, skillTarget) && targetSpecMatchesName(spec, configTarget) {
			return true
		}
	}

	skillPaths := resolveTargetPaths(specs, skillTarget, agents, project)
	configPaths := resolveTargetPaths(specs, configTarget, agents, project)
	for _, sp := range skillPaths {
		for _, cp := range configPaths {
			if sp == cp {
				return true
			}
		}
	}

	return false
}

// KnownTargetNames returns all known target names (both global and project).
func KnownTargetNames() []string {
	specs, err := loadTargetSpecs()
	if err != nil {
		return nil
	}

	seen := make(map[string]bool)
	var names []string
	for _, spec := range specs {
		candidates := make([]string, 0, 1+len(spec.Aliases))
		candidates = append(candidates, spec.Name)
		candidates = append(candidates, spec.Aliases...)
		for _, n := range candidates {
			if n != "" && !seen[n] {
				seen[n] = true
				names = append(names, n)
			}
		}
	}
	return names
}

// resolveTargetPaths collects matching built-in folders, including aliases.
func resolveTargetPaths(specs []targetSpec, name string, agents, project bool) []string {
	var paths []string
	for _, spec := range specs {
		if !targetSpecMatchesName(spec, name) {
			continue
		}
		pair := spec.Skills
		if agents {
			pair = spec.Agents
		}
		path := pair.Global
		if project {
			path = pair.Project
		}
		if path != "" {
			paths = append(paths, normalizeTargetPath(path))
		}
	}
	return paths
}

func targetSpecMatchesName(spec targetSpec, name string) bool {
	if spec.Name == name {
		return true
	}
	for _, alias := range spec.Aliases {
		if alias == name {
			return true
		}
	}
	return false
}

// ProjectTargetDotDirs returns the set of hidden directory names (e.g. ".claude",
// ".cursor") that are first path segments in any project target path. These are
// well-known AI-tool config directories that should be skipped during skill
// discovery to avoid counting target-synced copies as source skills.
// ".skillshare" is always included.
func ProjectTargetDotDirs() map[string]bool {
	specs, err := loadTargetSpecs()
	if err != nil {
		return map[string]bool{".skillshare": true}
	}

	dirs := map[string]bool{".skillshare": true}
	for _, spec := range specs {
		// Collect dot-dirs from skill, agent and also-scanned project paths.
		projectPaths := []string{spec.Skills.Project, spec.Agents.Project}
		projectPaths = append(projectPaths, spec.AlsoScans.Project...)
		for _, p := range projectPaths {
			if p == "" {
				continue
			}
			first := strings.SplitN(p, "/", 2)[0]
			if strings.HasPrefix(first, ".") {
				dirs[first] = true
			}
		}
	}
	return dirs
}

func normalizeTargetPath(path string) string {
	if path == "" {
		return path
	}
	if utils.HasTildePrefix(path) {
		path = expandPath(path)
	}
	return filepath.FromSlash(path)
}

// xdgConfigFolders lists, per target, the folders under ~/.config its tool moves to
// $XDG_CONFIG_HOME when that is set, and the GOOS values where it does (none: all).
// Only folders the tool's source or docs show moving are listed. A shared folder such
// as ~/.config/agents moves only for Crush, which reads it through XDG; Amp, Goose and
// Kimi read the fixed path. Checked 2026-12-09:
//   - crush: internal/home/home.go and docs/integrations/03-skills.md
//   - goose: crates/goose/src/config/paths.rs (etcetera's XDG strategy, Windows aside)
//   - kilocode: packages/core/src/global.ts (xdg-basedir)
//   - muse: dev.meta.ai/docs/muse-code/extending and /agents
//   - opencode: packages/util/src/global-roots.ts
//   - zed: crates/paths/src/paths.rs (~/.config/zed is fixed on macOS)
var xdgConfigFolders = map[string]struct{ dirs, goos []string }{
	"crush":    {dirs: []string{"crush", "agents"}},
	"goose":    {dirs: []string{"goose"}, goos: []string{"linux", "darwin"}},
	"kilocode": {dirs: []string{"kilo"}},
	"muse":     {dirs: []string{"muse"}},
	"opencode": {dirs: []string{"opencode"}},
	"zed":      {dirs: []string{"zed"}, goos: []string{"linux"}},
}

// xdgMove returns what moves a target's ~/.config folders under XDG_CONFIG_HOME on goos,
// or nil when none move.
func xdgMove(name, goos string) func(string) string {
	rule, ok := xdgConfigFolders[name]
	if !ok || len(rule.goos) > 0 && !slices.Contains(rule.goos, goos) {
		return nil
	}
	// The XDG spec says a relative XDG_CONFIG_HOME is invalid and must be ignored.
	home := absEnv("XDG_CONFIG_HOME")
	if home == "" {
		return nil
	}
	return func(path string) string {
		for _, dir := range rule.dirs {
			if rest, ok := inFolder(path, "~/.config/"+dir); ok {
				return filepath.Join(home, dir, rest)
			}
		}
		return path
	}
}

// inFolder reports whether path lies in folder, both as targets.yaml writes them, and
// where in it.
func inFolder(path, folder string) (string, bool) {
	rest, ok := strings.CutPrefix(path, folder)
	return filepath.FromSlash(rest), ok && (rest == "" || rest[0] == '/')
}

// toolConfigDirs lists, per target, the variable its tool reads in place of its own
// folder, and where under it that folder's files go. A path outside the folder stays, such
// as Codex's ~/.agents/skills. Goose, Kilo and OpenCode checked 2026-12-09, the others
// 2026-12-28; closed tools by running them with marker files in both folders:
//   - claude: CLAUDE_CONFIG_DIR replaces ~/.claude for skills, agents, CLAUDE.md and rules
//     (ran 2.1.358)
//   - codex: CODEX_HOME replaces ~/.codex (codex-rs/utils/home-dir/src/lib.rs)
//   - continue: CONTINUE_GLOBAL_DIR replaces ~/.continue (core/util/paths.ts)
//   - copilot: COPILOT_HOME replaces ~/.copilot for skills, agents and
//     copilot-instructions.md (ran 1.0.129)
//   - freebuff: FREEBUFF_CONFIG_DIR replaces ~/.config/manicode for detection only (cli/src/utils/config-dir.ts)
//   - goose: GOOSE_PATH_ROOT holds config/, data/ and state/; ~/.agents/skills stays
//     (crates/goose/src/config/paths.rs, crates/goose/src/skills/mod.rs)
//   - grok: GROK_HOME replaces ~/.grok for skills, AGENTS.md and rules (ran 1.0.116)
//   - hermes: HERMES_HOME replaces ~/.hermes (hermes_constants.py)
//   - kilocode: KILO_CONFIG_DIR replaces ~/.config/kilo for the global AGENTS.md, the only
//     file skillshare keeps there; skills and config it reads in addition
//     (packages/core/src/global.ts, packages/opencode/src/session/instruction.ts)
//   - kimi-code: KIMI_CODE_HOME replaces ~/.kimi-code
//     (packages/agent-core-v2/src/app/bootstrap/bootstrap.ts)
//   - letta: LETTA_CONFIG_DIR replaces ~/.letta (settings-path.ts)
//   - omp, pi: PI_CODING_AGENT_DIR replaces ~/.omp/agent (packages/utils/src/dirs.ts) and
//     ~/.pi/agent (packages/coding-agent/src/config.ts)
//   - opencode: OPENCODE_CONFIG_DIR replaces ~/.config/opencode (packages/util/src/global.ts,
//     packages/core/src/config/discovery.ts); 1.x read skills and agents from both
//   - vibe: VIBE_HOME replaces ~/.vibe (utils/vibe_home.py)
var toolConfigDirs = map[string]struct{ env, folder, sub string }{
	"claude":    {env: "CLAUDE_CONFIG_DIR", folder: "~/.claude"},
	"codex":     {env: "CODEX_HOME", folder: "~/.codex"},
	"continue":  {env: "CONTINUE_GLOBAL_DIR", folder: "~/.continue"},
	"copilot":   {env: "COPILOT_HOME", folder: "~/.copilot"},
	"freebuff":  {env: "FREEBUFF_CONFIG_DIR", folder: "~/.config/manicode"},
	"goose":     {env: "GOOSE_PATH_ROOT", folder: "~/.config/goose", sub: "config"},
	"grok":      {env: "GROK_HOME", folder: "~/.grok"},
	"hermes":    {env: "HERMES_HOME", folder: "~/.hermes"},
	"kilocode":  {env: "KILO_CONFIG_DIR", folder: "~/.config/kilo"},
	"kimi-code": {env: "KIMI_CODE_HOME", folder: "~/.kimi-code"},
	"letta":     {env: "LETTA_CONFIG_DIR", folder: "~/.letta"},
	"omp":       {env: "PI_CODING_AGENT_DIR", folder: "~/.omp/agent"},
	"opencode":  {env: "OPENCODE_CONFIG_DIR", folder: "~/.config/opencode"},
	"pi":        {env: "PI_CODING_AGENT_DIR", folder: "~/.pi/agent"},
	"vibe":      {env: "VIBE_HOME", folder: "~/.vibe"},
}

// absEnv is the variable's value when it is an absolute path. Goose ignores a relative one,
// and the other tools resolve it against wherever they start, which skillshare cannot know.
func absEnv(name string) string {
	if value := strings.TrimSpace(os.Getenv(name)); filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return ""
}

// toolMove returns the tool's relocation of its global paths, or nil for the defaults.
func toolMove(name string) func(string) string {
	if name == "forgecode" {
		// Without FORGE_CONFIG, ForgeCode prefers its legacy directory.
		// Creating it on a fresh install would hide the user's current settings.
		if os.Getenv("FORGE_CONFIG") == "" && dirExists(normalizeTargetPath("~/forge")) {
			return func(path string) string {
				return strings.Replace(path, "~/.forge/", "~/forge/", 1)
			}
		}
		return nil
	}
	rule, ok := toolConfigDirs[name]
	root := absEnv(rule.env)
	if !ok || root == "" {
		return nil
	}
	dir := filepath.Join(root, rule.sub)
	return func(path string) string {
		if rest, ok := inFolder(path, rule.folder); ok {
			return filepath.Join(dir, rest)
		}
		return path
	}
}

// crushSkillsDirs is the global skills folders Crush reads in place of its defaults, from
// CRUSH_SKILLS_DIR or else the global_skills_paths its global config files add wherever
// it starts (internal/config/load.go, GlobalSkillsDirs): crush.json files, and the option
// lines of its crushrc and plugins (see readCrushScript). A project's own files apply only
// where Crush starts, so they are not read. nil when nothing replaces the defaults.
func crushSkillsDirs() []string {
	if dir := strings.TrimSpace(os.Getenv("CRUSH_SKILLS_DIR")); dir != "" {
		if dir = crushPath(dir); filepath.IsAbs(dir) {
			return []string{filepath.Clean(dir)}
		}
		return nil
	}
	files := crushConfigFiles()
	// Target specs are loaded many times per command; read the files again only once
	// they change.
	var key strings.Builder
	for _, file := range files {
		key.WriteString(file)
		if info, err := os.Stat(file); err == nil {
			fmt.Fprintf(&key, ":%d:%d", info.Size(), info.ModTime().UnixNano())
		}
		key.WriteByte(0)
	}
	crushDirs.Lock()
	defer crushDirs.Unlock()
	if crushDirs.key != key.String() {
		crushDirs.key, crushDirs.dirs = key.String(), readCrushSkillsPaths(files)
	}
	return slices.Clone(crushDirs.dirs)
}

var crushDirs struct {
	sync.Mutex
	key  string
	dirs []string
}

// readCrushSkillsPaths joins the global_skills_paths of files, as Crush merges its config
// layers. A file that is missing or cannot be read adds none.
func readCrushSkillsPaths(files []string) []string {
	var dirs []string
	for _, file := range files {
		if isCrushScript(file) {
			if data, err := os.ReadFile(file); err == nil {
				dirs = append(dirs, readCrushScript(data)...)
			}
			continue
		}
		var config struct {
			Options struct {
				GlobalSkillsPaths []string `json:"global_skills_paths"`
			} `json:"options"`
		}
		if data, err := os.ReadFile(file); err != nil || json.Unmarshal(data, &config) != nil {
			continue
		}
		for _, dir := range config.Options.GlobalSkillsPaths {
			if dir = crushPath(dir); filepath.IsAbs(dir) {
				dirs = append(dirs, filepath.Clean(dir))
			}
		}
	}
	return dirs
}

// crushPath expands a skills folder as Crush does (internal/skills/manager.go): a leading
// ~, and variables when the path starts with $.
func crushPath(dir string) string {
	if dir = strings.TrimSpace(dir); strings.HasPrefix(dir, "$") {
		dir = os.ExpandEnv(dir)
	}
	return expandPath(dir)
}

// crushSystemConfig is Crush's machine-wide config file outside Windows.
var crushSystemConfig = "/etc/crush/crush.json"

// crushConfigFiles are the global config files Crush reads in its order (lookupConfigs):
// the system, global and data crush.json files, the crushrc beside the global one, and
// the plugins in the plugins folder beside it, found as Crush finds them (GlobalConfig and
// GlobalConfigData).
func crushConfigFiles() []string {
	home, _ := os.UserHomeDir()
	var files []string
	if runtime.GOOS != "windows" {
		files = append(files, crushSystemConfig)
	}
	config := cmp.Or(os.Getenv("CRUSH_GLOBAL_CONFIG"), filepath.Join(cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config")), "crush"))
	data := filepath.Join(home, ".local", "share", "crush")
	if runtime.GOOS == "windows" {
		data = filepath.Join(cmp.Or(os.Getenv("LOCALAPPDATA"), filepath.Join(home, "AppData", "Local")), "crush")
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		data = filepath.Join(xdg, "crush")
	}
	data = cmp.Or(os.Getenv("CRUSH_GLOBAL_DATA"), data)
	files = append(files, filepath.Join(config, "crush.json"), filepath.Join(config, "crushrc"), filepath.Join(data, "crush.json"))
	return append(files, crushPlugins(filepath.Join(config, "plugins"))...)
}

// followingConfigEnv moves the spec's global folders where its tool's own variables put
// them (when tool is set; an account's shell sets them for the account), then where
// XDG_CONFIG_HOME does. Crush's own folders replace its defaults: skills go to its own
// folder when listed, else the first, and the rest are the folders it scans.
func (s targetSpec) followingConfigEnv(goos string, tool bool) targetSpec {
	if move := toolMove(s.Name); move != nil && tool {
		detect := s.Detect
		s = s.movedBy(move)
		if s.Name == "pi" {
			// OMP reads the same variable, so its folder does not show that Pi is installed.
			s.Detect = detect
		}
	}
	if move := xdgMove(s.Name, goos); move != nil {
		s = s.movedBy(move)
	}
	if s.Name == "crush" && tool {
		if dirs := crushSkillsDirs(); len(dirs) > 0 {
			own := filepath.Clean(normalizeTargetPath(s.Skills.Global))
			i := max(0, slices.Index(dirs, own))
			s.Skills.Global = dirs[i]
			s.AlsoScans.Global = slices.Delete(dirs, i, i+1)
		}
	}
	return s
}

// followsConfigEnv reports whether the environment decides where name's global folders are.
func followsConfigEnv(name string) bool {
	return toolMove(name) != nil || xdgMove(name, runtime.GOOS) != nil || name == "crush" && len(crushSkillsDirs()) > 0
}

// movedDefault is where the environment moves one of name's folders, picked from its spec,
// when path is the one targets.yaml names, which init and the dashboard write out; "" when
// it does not move.
func movedDefault(name, path string, tool bool, folder func(targetSpec) string) string {
	spec, ok := globalSpec(name)
	if !ok || folder(spec) == "" || spec.Name == "omp" { // A saved OMP path stays pinned.
		return ""
	}
	from, to := normalizeTargetPath(folder(spec)), normalizeTargetPath(folder(spec.followingConfigEnv(runtime.GOOS, tool)))
	if from == to || !utils.PathsEqual(filepath.Clean(normalizeTargetPath(path)), filepath.Clean(from)) {
		return ""
	}
	return to
}

// withoutMovedDefaults drops a skills or agents path written since the config was read
// that an omitted path loads back to, where a variable moved it from the template, as
// init, target add and the dashboard write it: saved as the default, it keeps following
// the variable. A path read from the file stays as written.
func (tc TargetConfig) withoutMovedDefaults(name, skills, agents string) TargetConfig {
	spec, ok := globalSpec(name)
	if !ok {
		return tc
	}
	same := func(a, b string) bool {
		return utils.PathsEqual(filepath.Clean(normalizeTargetPath(a)), filepath.Clean(normalizeTargetPath(b)))
	}
	isMoved := func(path, loaded, template, moved string) bool {
		return path != "" && path != loaded && moved != "" && !same(moved, template) && same(path, moved)
	}
	if tc.Skills == nil && isMoved(tc.Path, tc.loadedSkills, spec.Skills.Global, skills) {
		tc.Path = ""
	}
	strip := func(rc *ResourceTargetConfig, loaded, template, moved string) *ResourceTargetConfig {
		if rc == nil || !isMoved(rc.Path, loaded, template, moved) {
			return rc
		}
		out := *rc
		if out.Path = ""; out.IsEmpty() {
			return nil
		}
		return &out
	}
	tc.Skills = strip(tc.Skills, tc.loadedSkills, spec.Skills.Global, skills)
	tc.Agents = strip(tc.Agents, tc.loadedAgents, spec.Agents.Global, agents)
	return tc
}

// movedBy passes the spec's global paths through move. The scan list is copied, since
// specs share it with the embedded templates; no off_when_env entry names a moved folder.
func (s targetSpec) movedBy(move func(string) string) targetSpec {
	s.ConfigDir, s.Detect = move(s.ConfigDir), move(s.Detect)
	s.Skills.Global, s.Agents.Global = move(s.Skills.Global), move(s.Agents.Global)
	s.Instructions.Global, s.Instructions.Rules.Global = move(s.Instructions.Global), move(s.Instructions.Rules.Global)
	scans := make([]string, len(s.AlsoScans.Global))
	for i, path := range s.AlsoScans.Global {
		scans[i] = move(path)
	}
	s.AlsoScans.Global = scans
	return s
}

func targetConfigHome(name, goos string) string {
	switch name {
	case "claw":
		// Claw Code resolves CLAW_CONFIG_HOME as its user-level config root.
		// Match its relative-path behavior while returning an absolute target
		// path, as the other environment-controlled targets do.
		if home := strings.TrimSpace(os.Getenv("CLAW_CONFIG_HOME")); home != "" {
			if path, err := filepath.Abs(expandPath(home)); err == nil {
				return filepath.Clean(path)
			}
		}
	case "deepseek-harness":
		if home := os.Getenv("DSH_HOME"); strings.TrimSpace(home) != "" {
			// Harness resolves relative overrides against the current directory.
			if path, err := filepath.Abs(expandPath(home)); err == nil {
				return path
			}
		}
	case "gitlab-duo":
		if home := os.Getenv("GLAB_CONFIG_DIR"); home != "" {
			return home
		}
		if home := os.Getenv("XDG_CONFIG_HOME"); home != "" {
			return filepath.Join(home, "gitlab", "duo")
		}
		if goos == "windows" {
			if home := os.Getenv("APPDATA"); home != "" {
				return filepath.Join(home, "GitLab", "duo")
			}
		}
	}
	return ""
}
