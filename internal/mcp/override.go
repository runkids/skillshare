package mcp

import (
	"fmt"
	"maps"
	"slices"
)

// Override is what one mcp.projects root changes in a shared server it uses. The
// connection (command, url, headers, env) stays the shared server's, so it is defined once.
type Override struct {
	Targets   TargetList                `yaml:"targets,omitempty" json:"targets,omitzero"`
	Tools     ToolPolicy                `yaml:"tools,omitempty" json:"tools,omitzero"`
	PiOptions PiOptions                 `yaml:"piOptions,omitempty" json:"piOptions,omitempty"`
	Options   map[string]map[string]any `yaml:"options,omitempty" json:"options,omitempty"`
}

// IsZero reports an override that changes nothing.
func (o Override) IsZero() bool {
	return o.Targets == nil && o.Tools.IsZero() && len(o.PiOptions) == 0 && len(o.Options) == 0
}

// piGlobalFields are what a root may change in a global server: since Pi 1.0.1, a project
// entry without command, url or type changes only these (and enabled) of the global server.
var piGlobalFields = []string{"exposure", "toolExposure"}

// piExposureOnly reports an override that changes only piGlobalFields, the one kind a
// root can make to a global server.
func (o Override) piExposureOnly() bool {
	if o.Targets != nil || !o.Tools.IsZero() || len(o.Options) > 0 {
		return false
	}
	for key := range o.PiOptions {
		if !slices.Contains(piGlobalFields, key) {
			return false
		}
	}
	return true
}

// piGlobalEntry is the Pi project entry that loads a global server as the root overrides
// it: its exposure and toolExposure as the whole entry would carry them there, so the
// allowed tools of a tool policy follow the root's exposure too.
func piGlobalEntry(server Server) map[string]any {
	entry := map[string]any{}
	for _, key := range piGlobalFields {
		if value, set := server.PiOptions[key]; set {
			entry[key] = value
		}
	}
	piToolPolicy(entry, server.Tools)
	return entry
}

// setOverride sets one server's override, or removes it when the override is empty. It
// returns nil rather than an empty map, so the root saves no empty overrides.
func setOverride(overrides map[string]Override, name string, o Override) map[string]Override {
	overrides = maps.Clone(overrides)
	if o.IsZero() {
		delete(overrides, name)
	} else {
		if overrides == nil {
			overrides = map[string]Override{}
		}
		overrides[name] = o
	}
	if len(overrides) == 0 {
		return nil
	}
	return overrides
}

// apply is the shared server as the root loads it. Targets and tools replace the server's;
// piOptions and options are merged key by key, so a root changes one field and inherits the
// rest. The shared server itself is left as it was.
func (o Override) apply(s Server) Server {
	if o.Targets != nil {
		s.Targets = slices.Clone(o.Targets)
	}
	if !o.Tools.IsZero() {
		s.Tools = o.Tools
	}
	if len(o.PiOptions) > 0 {
		merged := PiOptions{}
		maps.Copy(merged, s.PiOptions)
		maps.Copy(merged, o.PiOptions)
		s.PiOptions = merged
	}
	if len(o.Options) > 0 {
		merged := map[string]map[string]any{}
		for agent, fields := range s.Options {
			merged[agent] = maps.Clone(fields)
		}
		for agent, fields := range o.Options {
			if merged[agent] == nil {
				merged[agent] = map[string]any{}
			}
			maps.Copy(merged[agent], fields)
		}
		s.Options = merged
	}
	return s
}

// overrideReachesPi reports whether root's override of the global server name has a Pi
// entry to change: Pi loads the server globally and the root uses Pi.
func (s *Source) overrideReachesPi(root, name string) bool {
	pi := func(target string) bool { return target == "pi" || s.Accounts[target].Agent == "pi" }
	return slices.ContainsFunc(s.Servers[name].Targets.orDefault(s.Targets), pi) && slices.ContainsFunc(s.Projects[root].defaults(s), pi)
}

// declaredGlobally reports a root's entry that stands for a server of the global list: a
// shared server the root uses, or a global server it overrides for Pi. Such a server is
// checked and counted once, in the global list.
func (s *Source) declaredGlobally(root, name string) bool {
	project := s.Projects[root]
	_, overridden := project.Overrides[name]
	_, global := s.globalServer(name)
	return root != "" && (slices.Contains(project.Use, name) || global && overridden)
}

// overrideNotices name each override of a global server that changes nothing, because Pi
// does not load the server or the root does not use Pi.
func (s *Source) overrideNotices() []string {
	var notices []string
	for _, root := range sortedKeys(s.Projects) {
		for _, name := range sortedKeys(s.Projects[root].Overrides) {
			if _, global := s.globalServer(name); global && !s.overrideReachesPi(root, name) {
				notices = append(notices, fmt.Sprintf("mcp.projects: %s overrides Pi's exposure of %s, but Pi does not load it there; nothing is written for it", root, name))
			}
		}
	}
	return notices
}

// inRoot is a shared server as one root that uses it loads it: the root's override
// applied, and the targets it goes to there.
func (s *Source) inRoot(root, name string, server Server) Server {
	project := s.Projects[root]
	server = project.Overrides[name].apply(server)
	server.Targets = slices.Clone(server.Targets.orDefault(project.defaults(s)))
	return server
}
