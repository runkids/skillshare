package projects

// Resource is one resource kind of a project. nil means it is not sent.
type Resource struct {
	// Disabled preserves config state for text adapters without changing the wire DTO.
	Disabled     bool     `json:"-"`
	Mode         string   `json:"mode"`
	TargetNaming string   `json:"targetNaming,omitempty"`
	Include      []string `json:"include"`
	Exclude      []string `json:"exclude"`
}

type Group struct {
	Target     string   `json:"target"` // target name, as the sync and target lists show it
	Tools      []string `json:"tools"`
	SkillsPath string   `json:"skillsPath"`
	AgentsPath string   `json:"agentsPath"`
}

// Extra is one extra declared inside a project.
type Extra struct {
	Name    string   `json:"name"`
	File    string   `json:"file,omitempty"`
	Source  string   `json:"source"`
	Targets []string `json:"targets"`
}

type Item struct {
	Origin     string `json:"origin"`
	OriginPath string `json:"originPath"`
	// SharedCopy marks a local project that config.yaml also declares.
	SharedCopy bool      `json:"sharedCopy"`
	Root       string    `json:"root"` // as written in config.yaml
	Path       string    `json:"path"` // absolute
	Name       string    `json:"name"`
	CustomName string    `json:"customName,omitempty"`
	Targets    []string  `json:"targets"`
	Skills     *Resource `json:"skills"`
	Agents     *Resource `json:"agents"`
	// GitExclude is the project's own git_exclude; null takes projects_git_exclude.
	GitExclude *bool `json:"gitExclude"`
	// GitExcludeOn is the value in effect, GitExclude or projects_git_exclude.
	GitExcludeOn bool    `json:"gitExcludeOn"`
	Groups       []Group `json:"groups"`
	// Extras are the extras declared in the project, with absolute paths.
	Extras       []Extra `json:"extras"`
	Missing      bool    `json:"missing"`
	HasOwnConfig bool    `json:"hasOwnConfig"`
}
