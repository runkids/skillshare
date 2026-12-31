package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/utils"
)

// ProjectSchemaURL is the JSON Schema URL for the project config file.
const ProjectSchemaURL = "https://raw.githubusercontent.com/runkids/skillshare/main/schemas/project-config.schema.json"

// projectSchemaComment is the YAML Language Server directive prepended to saved project config files.
var projectSchemaComment = []byte("# yaml-language-server: $schema=" + ProjectSchemaURL + "\n")

// ProjectTargetEntry supports both string and object forms in YAML.
// String: "claude"
// Object: { name: "my-custom-ide", path: ".my-ide/skills/" }
// New format with resource sub-keys: { name: claude, skills: {mode: merge}, agents: {path: .claude/agents} }
type ProjectTargetEntry struct {
	Name    string
	Path    string   // legacy flat field; migrated to Skills on unmarshal
	Mode    string   // legacy flat field; migrated to Skills on unmarshal
	Include []string // legacy flat field; migrated to Skills on unmarshal
	Exclude []string // legacy flat field; migrated to Skills on unmarshal

	Skills *ResourceTargetConfig
	Agents *ResourceTargetConfig

	// Instructions is the user-set instruction file (relative to the project root).
	Instructions *TargetInstructionsConfig

	// Files are extra files the tool reads, relative to its file root.
	Files []string

	wasMigrated         bool   // true if flat fields were migrated during unmarshal; not serialized
	defaultTargetNaming string `yaml:"-"`
}

func (t *ProjectTargetEntry) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		t.Name = strings.TrimSpace(value.Value)
		return nil
	}

	var decoded struct {
		Name    string                `yaml:"name"`
		Path    string                `yaml:"path"`
		Mode    string                `yaml:"mode"`
		Include []string              `yaml:"include"`
		Exclude []string              `yaml:"exclude"`
		Skills  *ResourceTargetConfig `yaml:"skills"`
		Agents  *ResourceTargetConfig `yaml:"agents"`

		Instructions *TargetInstructionsConfig `yaml:"instructions"`
		Files        []string                  `yaml:"files"`
	}
	if err := value.Decode(&decoded); err != nil {
		return err
	}
	t.Name = strings.TrimSpace(decoded.Name)
	t.Path = strings.TrimSpace(decoded.Path)
	t.Mode = strings.TrimSpace(decoded.Mode)
	t.Include = decoded.Include
	t.Exclude = decoded.Exclude
	t.Skills = decoded.Skills
	t.Agents = decoded.Agents
	t.Instructions = decoded.Instructions
	t.Files = decoded.Files

	// Migrate legacy flat fields into Skills sub-key.
	hasFlatFields := t.Path != "" || t.Mode != "" || len(t.Include) > 0 || len(t.Exclude) > 0
	if hasFlatFields {
		if t.Skills == nil {
			t.Skills = &ResourceTargetConfig{
				Path:    t.Path,
				Mode:    t.Mode,
				Include: t.Include,
				Exclude: t.Exclude,
			}
		} else {
			// Mixed format: merge flat fields into existing Skills (don't overwrite)
			if t.Skills.Path == "" && t.Path != "" {
				t.Skills.Path = t.Path
			}
			if t.Skills.Mode == "" && t.Mode != "" {
				t.Skills.Mode = t.Mode
			}
			if len(t.Skills.Include) == 0 && len(t.Include) > 0 {
				t.Skills.Include = t.Include
			}
			if len(t.Skills.Exclude) == 0 && len(t.Exclude) > 0 {
				t.Skills.Exclude = t.Exclude
			}
		}
		t.Path = ""
		t.Mode = ""
		t.Include = nil
		t.Exclude = nil
		t.wasMigrated = true
	}
	return nil
}

func (t ProjectTargetEntry) MarshalYAML() (interface{}, error) {
	hasSkills := t.Skills != nil && !t.Skills.IsEmpty()
	hasAgents := t.Agents != nil && !t.Agents.IsEmpty()
	hasPath := strings.TrimSpace(t.Path) != ""
	hasMode := strings.TrimSpace(t.Mode) != ""
	hasInclude := len(t.Include) > 0
	hasExclude := len(t.Exclude) > 0
	hasInstructions := t.Instructions != nil
	hasFiles := len(t.Files) > 0

	// New format: write skills/agents sub-keys
	if hasSkills || hasAgents || hasInstructions || hasFiles {
		obj := map[string]any{"name": t.Name}
		if hasSkills {
			obj["skills"] = t.Skills
		}
		if hasAgents {
			obj["agents"] = t.Agents
		}
		if hasInstructions {
			obj["instructions"] = t.Instructions
		}
		if hasFiles {
			obj["files"] = t.Files
		}
		return obj, nil
	}

	// Legacy flat fields (backward compat for pre-migration data)
	if hasPath || hasMode || hasInclude || hasExclude {
		obj := map[string]any{"name": t.Name}
		if hasPath {
			obj["path"] = t.Path
		}
		if hasMode {
			obj["mode"] = t.Mode
		}
		if hasInclude {
			obj["include"] = t.Include
		}
		if hasExclude {
			obj["exclude"] = t.Exclude
		}
		return obj, nil
	}

	// String format: no extra config
	return t.Name, nil
}

// SkillsConfig returns the effective skills configuration.
// If Skills sub-key is set, it is returned directly.
// Otherwise the legacy flat fields are returned for backward compatibility.
func (t *ProjectTargetEntry) SkillsConfig() ResourceTargetConfig {
	if t.Skills != nil {
		sc := *t.Skills
		if sc.TargetNaming == "" {
			sc.TargetNaming = t.defaultTargetNaming
		}
		return sc
	}
	return ResourceTargetConfig{
		Path:         t.Path,
		Mode:         t.Mode,
		TargetNaming: t.defaultTargetNaming,
		Include:      t.Include,
		Exclude:      t.Exclude,
	}
}

// AgentsConfig returns the agents configuration, or an empty value if not set.
func (t *ProjectTargetEntry) AgentsConfig() ResourceTargetConfig {
	var ac ResourceTargetConfig
	if t.Agents != nil {
		ac = t.Agents.withExtensionMode()
	}
	ac.ProjectScope = true
	return ac
}

// EnsureSkills returns the Skills sub-key, creating it from legacy flat fields if nil.
func (t *ProjectTargetEntry) EnsureSkills() *ResourceTargetConfig {
	if t.Skills == nil {
		sc := ResourceTargetConfig{
			Path:    t.Path,
			Mode:    t.Mode,
			Include: t.Include,
			Exclude: t.Exclude,
		}
		t.Skills = &sc
		t.Path = ""
		t.Mode = ""
		t.Include = nil
		t.Exclude = nil
	}
	return t.Skills
}

// EnsureAgents returns the Agents sub-key, creating it if nil.
func (t *ProjectTargetEntry) EnsureAgents() *ResourceTargetConfig {
	if t.Agents == nil {
		t.Agents = &ResourceTargetConfig{}
	}
	return t.Agents
}

// ResourceEntry represents a remote resource entry in config (shared by global and project).
// Used for both skills and agents.
type ResourceEntry struct {
	Name    string `yaml:"name"`
	Kind    string `yaml:"kind,omitempty"`
	Source  string `yaml:"source"`
	Tracked bool   `yaml:"tracked,omitempty"`
	Group   string `yaml:"group,omitempty"`
	Branch  string `yaml:"branch,omitempty"`
}

// SkillEntry is an alias for backward compatibility.
type SkillEntry = ResourceEntry

// EffectiveKind returns the resource kind for this entry.
// Returns "skill" if Kind is empty (backward compatibility).
func (s ResourceEntry) EffectiveKind() string {
	if s.Kind == "" {
		return "skill"
	}
	return s.Kind
}

// FullName returns the full relative path for the skill entry.
// If Group is set, returns "group/name"; otherwise returns Name.
// For backward compatibility, if Name already contains "/" and Group is empty,
// returns Name as-is (legacy format).
func (s SkillEntry) FullName() string {
	if s.Group != "" {
		return s.Group + "/" + s.Name
	}
	return s.Name
}

// EffectiveParts returns the effective (group, bareName) for this skill entry.
// If Group is set, returns (Group, Name).
// For backward compat, if Name contains "/" and Group is empty,
// splits at the last "/" to derive group and bare name.
func (s SkillEntry) EffectiveParts() (group, name string) {
	if s.Group != "" {
		return s.Group, s.Name
	}
	if idx := strings.LastIndex(s.Name, "/"); idx >= 0 {
		return s.Name[:idx], s.Name[idx+1:]
	}
	return "", s.Name
}

// PruneStaleSkills removes registry entries not present in the live set.
// When skillsOnly is true, non-skill entries (e.g. agents) are preserved.
func PruneStaleSkills(skills []SkillEntry, live map[string]bool, skillsOnly bool) ([]SkillEntry, bool) {
	pruned := make([]SkillEntry, 0, len(skills))
	changed := false
	for _, s := range skills {
		if (skillsOnly && s.EffectiveKind() != "skill") || live[s.FullName()] {
			pruned = append(pruned, s)
		} else {
			changed = true
		}
	}
	return pruned, changed
}

// ProjectSources overrides default source directories for project resources.
// Relative paths resolve from the project root, not from the project directory,
// except mcp, which resolves from the directory containing config.yaml.
type ProjectSources struct {
	MCP    string `yaml:"mcp,omitempty"`
	Skills string `yaml:"skills,omitempty"`
	Agents string `yaml:"agents,omitempty"`
	Extras string `yaml:"extras,omitempty"`
}

// ProjectDir returns the active project directory for the given root.
func ProjectDir(projectRoot string) string {
	return projectdir.Resolve(projectRoot)
}

// ProjectConfig holds project-level config (<project-dir>/config.yaml).
type ProjectConfig struct {
	Plugins       yaml.Node            `yaml:"plugins,omitempty"`
	Bundles       yaml.Node            `yaml:"bundles,omitempty"`
	Hooks         yaml.Node            `yaml:"hooks,omitempty"`
	MCP           *MCPConfig           `yaml:"mcp,omitempty"`
	Sources       ProjectSources       `yaml:"sources,omitempty"`
	Targets       []ProjectTargetEntry `yaml:"targets"`
	Skills        []SkillEntry         `yaml:"skills,omitempty"`
	Agents        []ResourceEntry      `yaml:"agents,omitempty"`
	TargetNaming  string               `yaml:"target_naming,omitempty"`
	Extras        []ExtraConfig        `yaml:"extras,omitempty"`
	Ignore        []string             `yaml:"ignore,omitempty"`
	Audit         AuditConfig          `yaml:"audit,omitempty"`
	ContextBudget ContextBudgetConfig  `yaml:"context_budget,omitempty"`
	Hub           HubConfig            `yaml:"hub,omitempty"`
	GitLabHosts   []string             `yaml:"gitlab_hosts,omitempty"`
	AzureHosts    []string             `yaml:"azure_hosts,omitempty"`
	CNBHosts      []string             `yaml:"cnb_hosts,omitempty"`
	GiteaHosts    []string             `yaml:"gitea_hosts,omitempty"`

	// FollowSourceLinks is Config.FollowSourceLinks for the project's skills source.
	FollowSourceLinks bool `yaml:"follow_source_links,omitempty"`
}

// EffectiveSkillsSource returns the resolved skills source directory.
func (c *ProjectConfig) EffectiveSkillsSource(projectRoot string) string {
	if c.Sources.Skills != "" {
		return resolveProjectSourcePath(projectRoot, c.Sources.Skills)
	}
	return filepath.Join(projectdir.Resolve(projectRoot), "skills")
}

// EffectiveAgentsSource returns the resolved agents source directory.
func (c *ProjectConfig) EffectiveAgentsSource(projectRoot string) string {
	if c.Sources.Agents != "" {
		return resolveProjectSourcePath(projectRoot, c.Sources.Agents)
	}
	return filepath.Join(projectdir.Resolve(projectRoot), "agents")
}

// EffectiveExtrasSource returns the resolved extras parent directory.
func (c *ProjectConfig) EffectiveExtrasSource(projectRoot string) string {
	if c.Sources.Extras != "" {
		return resolveProjectSourcePath(projectRoot, c.Sources.Extras)
	}
	return filepath.Join(projectdir.Resolve(projectRoot), "extras")
}

// ProjectGitignoreTarget returns the directory containing the .gitignore to
// manage and the entry prefix for skills inside sourcePath. When sourcePath is
// under the project directory, it returns (project-dir, "skills"). When
// sourcePath is elsewhere inside projectRoot, it returns (projectRoot,
// relative-path). When sourcePath is outside projectRoot (e.g. absolute
// external path), both return values are empty — callers must skip gitignore
// management.
func ProjectGitignoreTarget(projectRoot, sourcePath string) (gitignoreDir, entryPrefix string) {
	skillshareDir := projectdir.Resolve(projectRoot)
	if rel, err := filepath.Rel(skillshareDir, sourcePath); err == nil && !strings.HasPrefix(rel, "..") {
		if rel == "." {
			return skillshareDir, ""
		}
		return skillshareDir, filepath.ToSlash(rel)
	}
	if rel, err := filepath.Rel(projectRoot, sourcePath); err == nil && !strings.HasPrefix(rel, "..") {
		if rel == "." {
			return projectRoot, ""
		}
		return projectRoot, filepath.ToSlash(rel)
	}
	return "", ""
}

func resolveProjectSourcePath(projectRoot, path string) string {
	path = expandPath(path)
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(projectRoot, filepath.FromSlash(path))
}

// EffectiveGitLabHosts returns GitLabHosts merged with SKILLSHARE_GITLAB_HOSTS env var.
func (c *ProjectConfig) EffectiveGitLabHosts() []string {
	return mergeGitLabHostsFromEnv(c.GitLabHosts)
}

// EffectiveAzureHosts returns AzureHosts merged with SKILLSHARE_AZURE_HOSTS env var.
func (c *ProjectConfig) EffectiveAzureHosts() []string {
	return mergeAzureHostsFromEnv(c.AzureHosts)
}

// EffectiveCNBHosts returns CNBHosts merged with SKILLSHARE_CNB_HOSTS env var.
func (c *ProjectConfig) EffectiveCNBHosts() []string {
	return mergeCNBHostsFromEnv(c.CNBHosts)
}

// EffectiveGiteaHosts returns GiteaHosts merged with SKILLSHARE_GITEA_HOSTS env var.
func (c *ProjectConfig) EffectiveGiteaHosts() []string {
	return mergeGiteaHostsFromEnv(c.GiteaHosts)
}

// ProjectConfigPath returns the project config path for the given root.
func ProjectConfigPath(projectRoot string) string {
	return projectdir.ConfigPath(projectRoot)
}

// LoadProject loads the project config from the given root. A config in an older
// format is rewritten in the current one.
func LoadProject(projectRoot string) (*ProjectConfig, error) {
	return loadProject(projectRoot, true)
}

// LoadProjectReadOnly reads the same view without writing files, for a caller
// that only looks at a project the user did not ask to change.
func LoadProjectReadOnly(projectRoot string) (*ProjectConfig, error) {
	return loadProject(projectRoot, false)
}

func loadProject(projectRoot string, persist bool) (*ProjectConfig, error) {
	path := ProjectConfigPath(projectRoot)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("project not initialized: run 'skillshare init -p' first")
		}
		return nil, fmt.Errorf("failed to read project config: %w", err)
	}

	var cfg ProjectConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse project config: %w", err)
	}
	cfg.slashPaths()

	threshold, err := normalizeAuditBlockThreshold(cfg.Audit.BlockThreshold)
	if err != nil {
		return nil, fmt.Errorf("project config has invalid audit.block_threshold: %w", err)
	}
	cfg.Audit.BlockThreshold = threshold

	// Validate and normalize gitlab_hosts (config file only; env var merged at read time)
	hosts, err := normalizeGitLabHosts(cfg.GitLabHosts)
	if err != nil {
		return nil, fmt.Errorf("project config: %w", err)
	}
	cfg.GitLabHosts = hosts

	// Validate and normalize azure_hosts
	azureHosts, err := normalizeAzureHosts(cfg.AzureHosts)
	if err != nil {
		return nil, fmt.Errorf("project config: %w", err)
	}
	cfg.AzureHosts = azureHosts

	// Validate and normalize cnb_hosts
	cnbHosts, err := normalizeCNBHosts(cfg.CNBHosts)
	if err != nil {
		return nil, fmt.Errorf("project config: %w", err)
	}
	cfg.CNBHosts = cnbHosts

	// Validate and normalize gitea_hosts
	giteaHosts, err := normalizeGiteaHosts(cfg.GiteaHosts)
	if err != nil {
		return nil, fmt.Errorf("project config: %w", err)
	}
	cfg.GiteaHosts = giteaHosts

	for _, target := range cfg.Targets {
		if strings.TrimSpace(target.Name) == "" {
			return nil, fmt.Errorf("project config has target with empty name")
		}
	}
	for i := range cfg.Targets {
		cfg.Targets[i].defaultTargetNaming = cfg.TargetNaming
	}

	// Persist migrated format if the skills were in registry.yaml, or if any
	// target had legacy flat fields.
	// UnmarshalYAML sets wasMigrated on each entry it migrated.
	migrated := cfg.adoptRegistry(projectRoot)
	for _, t := range cfg.Targets {
		if t.wasMigrated {
			migrated = true
			break
		}
	}
	if migrated && persist {
		if mdata, merr := marshalConfig(&cfg, projectSchemaComment, data); merr == nil {
			// Write a symlinked config's target so the link survives. A link out of
			// the project is left alone; the next save reports it.
			if dest, err := utils.ConfigWritePath(path, true); err == nil {
				// A fresh temp file: a predictable name could be a link the repository planted.
				if f, err := os.CreateTemp(filepath.Dir(dest), ".config-*.tmp"); err == nil {
					_, writeErr := f.Write(mdata)
					if closeErr := f.Close(); writeErr == nil {
						writeErr = closeErr
					}
					if writeErr == nil {
						writeErr = os.Chmod(f.Name(), 0644)
					}
					if writeErr == nil {
						writeErr = os.Rename(f.Name(), dest)
					}
					if writeErr != nil {
						os.Remove(f.Name())
					}
				}
			}
		}
	}

	return &cfg, nil
}

// adoptRegistry declares the skills that v0.16 to v0.18 listed in registry.yaml
// beside the project config, because a skill that config.yaml does not declare
// counts as removed by a teammate. The file is the list only until its entries
// are in the install records: one that is there later, such as from an old
// commit, must not bring back what was uninstalled.
func (c *ProjectConfig) adoptRegistry(projectRoot string) (adopted bool) {
	if len(c.Skills) > 0 {
		return false
	}
	store, legacy, err := install.ReadMetadata(c.EffectiveSkillsSource(projectRoot))
	if err != nil || (!legacy && !store.RegistryPending) {
		return false
	}
	reg, err := LoadRegistry(ProjectDir(projectRoot))
	if err != nil {
		return false // may be the user's own file of that name
	}
	c.Skills = reg.Skills
	return len(reg.Skills) > 0
}

// slashPaths respells the relative and ~ paths of c with /, so a config edited on
// Windows works for everyone who clones the project. Absolute paths belong to one
// machine and stay as typed. It changes nothing outside Windows.
func (c *ProjectConfig) slashPaths() {
	paths := []*string{&c.Sources.MCP, &c.Sources.Skills, &c.Sources.Agents, &c.Sources.Extras}
	for i := range c.Targets {
		t := &c.Targets[i]
		paths = append(paths, &t.Path)
		for _, rc := range []*ResourceTargetConfig{t.Skills, t.Agents} {
			if rc != nil {
				paths = append(paths, &rc.Path, &rc.Extension)
			}
		}
		if t.Instructions != nil {
			paths = append(paths, &t.Instructions.Path)
		}
		for j := range t.Files {
			paths = append(paths, &t.Files[j])
		}
	}
	for i := range c.Extras {
		paths = append(paths, &c.Extras[i].Source)
		for j := range c.Extras[i].Targets {
			t := &c.Extras[i].Targets[j]
			paths = append(paths, &t.Path, &t.Extension)
		}
	}
	for _, p := range paths {
		// Write only on a change: another goroutine may be reading the same config.
		if slashed := filepath.ToSlash(*p); slashed != *p && !filepath.IsAbs(*p) {
			*p = slashed
		}
	}
}

// Save writes the project config to the active project directory under root.
func (c *ProjectConfig) Save(projectRoot string) error {
	return c.SaveIn(ProjectDir(projectRoot))
}

// SaveIn writes the project config into an explicit project directory. Use it
// during init, when the directory is chosen rather than discovered.
func (c *ProjectConfig) SaveIn(projectDir string) error {
	c.slashPaths()
	path := filepath.Join(projectDir, projectdir.ConfigFileName)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create project config directory: %w", err)
	}

	data, err := marshalConfigFile(path, c, projectSchemaComment)
	if err != nil {
		return fmt.Errorf("failed to marshal project config: %w", err)
	}

	path, err = utils.ConfigWritePath(path, true)
	if err != nil {
		return err
	}
	if err := WriteFile(path, data); err != nil {
		return fmt.Errorf("failed to save project config: %w", err)
	}

	return nil
}

// needsTargetMigration detects if a project config still uses legacy flat
// target format by re-parsing targets and checking for flat fields.

// ResolveProjectTargets converts project config targets into absolute target paths.
// It fails on the first target that cannot resolve.
func ResolveProjectTargets(projectRoot string, cfg *ProjectConfig) (map[string]TargetConfig, error) {
	resolved, unresolved := ResolveValidProjectTargets(projectRoot, cfg)
	for _, entry := range cfg.Targets {
		if name := strings.TrimSpace(entry.Name); unresolved[name] != nil {
			return nil, fmt.Errorf("unknown target '%s' (missing path)", name)
		}
	}
	return resolved, nil
}

// ResolveValidProjectTargets is ResolveProjectTargets for callers that keep
// working when a target cannot resolve: a custom target without a path is left
// out of resolved and returned in unresolved with the reason.
func ResolveValidProjectTargets(projectRoot string, cfg *ProjectConfig) (resolved map[string]TargetConfig, unresolved map[string]error) {
	resolved = make(map[string]TargetConfig)
	unresolved = make(map[string]error)
	for _, entry := range cfg.Targets {
		name := strings.TrimSpace(entry.Name)
		if name == "" {
			continue
		}

		sc := entry.SkillsConfig()

		var targetPath string
		if strings.TrimSpace(sc.Path) != "" {
			targetPath = sc.Path
		} else if known, ok := LookupProjectTarget(name); ok {
			targetPath = known.Path
		} else {
			unresolved[name] = errors.New("missing path (custom targets require skills.path)")
			continue
		}

		absPath := resolveProjectTargetPath(projectRoot, targetPath, "")

		tc := TargetConfig{
			defaultTargetNaming: cfg.TargetNaming,
			Skills: &ResourceTargetConfig{
				ProjectScope:  true,
				Path:          absPath,
				Mode:          sc.Mode,
				TargetNaming:  sc.TargetNaming,
				Include:       append([]string(nil), sc.Include...),
				Exclude:       append([]string(nil), sc.Exclude...),
				Enabled:       sc.Enabled,
				ListingBudget: sc.ListingBudget,
			},
		}
		if entry.Instructions != nil {
			ic := *entry.Instructions
			tc.Instructions = &ic
		}
		tc.Files = append([]string(nil), entry.Files...)

		// Resolve Agents sub-key: from entry config or builtin defaults.
		ac := entry.AgentsConfig()
		agentPath := strings.TrimSpace(ac.Path)
		if agentPath == "" {
			if builtin, ok := LookupProjectAgentTarget(name); ok {
				agentPath = builtin.Path
			}
		}
		if agentPath != "" {
			absAgentPath := resolveProjectTargetPath(projectRoot, agentPath, "")
			tc.Agents = &ResourceTargetConfig{
				ProjectScope: true,
				Path:         absAgentPath,
				Mode:         ac.Mode,
				Include:      append([]string(nil), ac.Include...),
				Exclude:      append([]string(nil), ac.Exclude...),
				Extension:    ac.Extension,
			}
		}

		resolved[name] = tc
	}

	return WithSharedSkillsTargets(resolved, "merge"), unresolved
}
