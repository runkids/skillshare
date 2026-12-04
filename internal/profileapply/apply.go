// Package profileapply provides the small, shared read/switch adapter used by
// the dashboard. It owns local profile state; ordinary target synchronization
// remains the existing sync command's responsibility.
package profileapply

import (
	"context"
	"errors"
	"fmt"

	"skillshare/internal/config"
	"skillshare/internal/profile"
	"skillshare/internal/sync"
)

var ErrRefused = errors.New("profile switch refused")
var ErrIncomplete = errors.New("profile switch not fully applied")

type Scope struct{ ConfigPath, ProjectRoot string }

func (s Scope) Path() string {
	if s.ProjectRoot != "" {
		return config.ProjectConfigPath(s.ProjectRoot)
	}
	return s.ConfigPath
}

type View struct {
	Scope   Scope
	Catalog profile.Catalog
	State   profile.State
	Config  *config.Config
	Project *config.ProjectConfig
}
type Discovery struct {
	Skills           []sync.DiscoveredSkill
	SourceIncomplete bool
}

func (v *View) Discover() (Discovery, error) {
	var source string
	if v.Project != nil {
		source = v.Project.EffectiveSkillsSource(v.Scope.ProjectRoot)
	} else {
		source = v.Config.EffectiveSkillsSource()
	}
	skills, err := sync.DiscoverSourceSkillsAll(source)
	return Discovery{Skills: skills}, err
}

func Load(scope Scope) (*View, error) {
	v := &View{Scope: scope}
	if scope.ProjectRoot != "" {
		pc, err := config.LoadProject(scope.ProjectRoot)
		if err != nil {
			return nil, err
		}
		v.Project = pc
		v.Catalog = profile.Parse(&pc.Profiles)
		v.State = pc.ProfileState()
		return v, nil
	}
	c, err := config.Load()
	if err != nil {
		return nil, err
	}
	v.Config = c
	v.Catalog = profile.Parse(&c.Profiles)
	v.State = c.ProfileState()
	return v, nil
}

type Info struct {
	Name            string `json:"name"`
	State           string `json:"state"`
	Pending         bool   `json:"pending"`
	Selected, Total int
}

func (v *View) Info(names []sync.DiscoveredSkill) *Info {
	i := &Info{Name: v.State.Active, Pending: v.State.Pending, State: "none"}
	if v.State.Active != "" {
		i.State = "active"
	}
	if _, err := v.Selector().Selects(""); err != nil {
		i.State = "unavailable"
	}
	for _, n := range names {
		if !n.Disabled {
			i.Total++
			if ok, _ := v.Selector().Selects(n.FlatName); ok {
				i.Selected++
			}
		}
	}
	return i
}
func enabledNames(ds []sync.DiscoveredSkill) []string {
	out := make([]string, 0, len(ds))
	for _, d := range ds {
		if !d.Disabled {
			out = append(out, d.FlatName)
		}
	}
	return out
}
func (v *View) Selector() profile.Selector {
	if v.Project != nil {
		return v.Project.ProfileSelector()
	}
	return v.Config.ProfileSelector()
}
func (v *View) Candidate(name string) profile.Selector {
	if v.Project != nil {
		return v.Project.WithActiveProfile(name).ProfileSelector()
	}
	return v.Config.WithActiveProfile(name).ProfileSelector()
}

type Request struct {
	Scope                                  Scope
	Name                                   string
	None, DryRun, DiscardEdits, AllowEmpty bool
}
type Selection struct {
	Previous string `json:"previous"`
	Active   string `json:"active"`
	Pending  bool   `json:"pending"`
}
type Target struct {
	Name                                 string   `json:"name"`
	State                                string   `json:"state"`
	Added, Refreshed, Removed, Converted []string `json:"added,omitempty"`
}
type Result struct {
	Profile        *Info     `json:"-"`
	Selection      Selection `json:"profile"`
	Complete       bool      `json:"complete"`
	Targets        []Target  `json:"targets"`
	Blocked        []any     `json:"blocked"`
	SymlinkTargets []string  `json:"symlink_targets"`
	Snapshot       []any     `json:"snapshot"`
}

func Apply(_ context.Context, req Request) (Result, error) {
	out := Result{Targets: []Target{}, Blocked: []any{}, SymlinkTargets: []string{}, Snapshot: []any{}}
	v, err := Load(req.Scope)
	if err != nil {
		return out, err
	}
	name := req.Name
	if req.None {
		name = ""
	}
	if !req.None {
		if err := profile.ValidateName(name); err != nil {
			return out, fmt.Errorf("%w: %v", ErrRefused, err)
		}
	}
	if name != "" {
		d, ok := v.Catalog.Definitions[name]
		if !ok || !d.Usable {
			return out, fmt.Errorf("%w: profile %q is unavailable", ErrRefused, name)
		}
	}
	out.Selection = Selection{Previous: v.State.Active, Active: name, Pending: false}
	out.Complete = true
	if req.DryRun {
		return out, nil
	}
	statePath, _, err := config.ProfilePaths(req.Scope.Path())
	if err != nil {
		return out, err
	}
	if err := profile.WriteState(statePath, profile.State{Version: 1, Active: name}); err != nil {
		return out, err
	}
	return out, nil
}
