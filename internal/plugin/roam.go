package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Roam has one owner socket per instance. Only expose the fields needed for
// review. Native diagnostics and source URLs can contain private information.
type RoamSwitch struct {
	Kind string `json:"kind"`
	On   bool   `json:"on"`
	By   *struct {
		Kind string `json:"kind"`
	} `json:"by,omitempty"`
}

type RoamPlugin struct {
	Name     string      `json:"name"`
	State    string      `json:"state"`
	Origin   string      `json:"origin"`
	Needs    []string    `json:"needs"`
	Requires []string    `json:"requires"`
	Switch   *RoamSwitch `json:"switch"`
}
type RoamSource struct {
	Source  string   `json:"source"`
	Plugins []string `json:"plugins"`
	Listing struct {
		Layer   string            `json:"layer"`
		Shadows []json.RawMessage `json:"shadows,omitempty"`
	} `json:"listing"`
	State struct {
		Kind string `json:"kind"`
	} `json:"state"`
	Running *struct {
		Version string `json:"version,omitempty"`
		Commit  string `json:"commit,omitempty"`
	} `json:"running,omitempty"`
	Update *struct {
		Result struct {
			Kind string        `json:"kind"`
			To   *RoamArtifact `json:"to,omitempty"`
		} `json:"result"`
	} `json:"update,omitempty"`
	Pinned  bool            `json:"pinned"`
	Managed bool            `json:"managed"`
	Desired map[string]bool `json:"desired,omitempty"`
	Changes []string        `json:"changes,omitempty"`
}
type RoamInventory struct {
	Instance string       `json:"instance"`
	Version  string       `json:"version"`
	Sources  []RoamSource `json:"sources"`
	Plugins  []RoamPlugin `json:"plugins"`
	identity string
	dataDir  string
}
type RoamPlan struct {
	Action   string   `json:"action"`
	Argument string   `json:"argument"`
	Affected []string `json:"affected"`
	Source   string   `json:"source"`
}

var roamVersion = regexp.MustCompile(`^1\.12\.[0-9]+$`)
var roamName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)
var roamRef = regexp.MustCompile(`^(dir:/|/|git:[A-Za-z0-9.-]+(:[0-9]+)?/|npm:|https://[A-Za-z0-9.-]+/)[A-Za-z0-9@._/+~-]+$`)

func validRoamRef(value string) bool {
	if path := strings.TrimPrefix(value, "dir:"); filepath.IsAbs(path) {
		return strings.IndexFunc(path, unicode.IsControl) < 0
	}
	return roamRef.MatchString(value)
}

func (inv RoamInventory) Plan(action, arg string) (RoamPlan, error) {
	p := RoamPlan{Action: action, Argument: arg}
	switch action {
	case "list", "check":
		if arg != "" {
			return p, fmt.Errorf("Roam %s takes no argument", action)
		}
		return p, nil
	case "add":
		if !validRoamRef(arg) || strings.HasPrefix(arg, "dir:") {
			return p, fmt.Errorf("use an absolute folder, npm: package or credential-free git: source")
		}
		return p, nil
	case "enable", "disable", "update", "remove", "retry", "import", "unimport", "inspect":
	default:
		return p, fmt.Errorf("unsupported Pi Roam operation")
	}
	toggle := action == "enable" || action == "disable"
	var source *RoamSource
	for i, row := range inv.Sources {
		if toggle && slices.Contains(row.Plugins, arg) || !toggle && row.Source == arg {
			if source != nil {
				return p, fmt.Errorf("ambiguous Pi Roam source")
			}
			source = &inv.Sources[i]
		}
	}
	if source == nil || !validRoamRef(source.Source) {
		return p, fmt.Errorf("use an exact source key or installed plugin name from the default instance")
	}
	p.Source = source.Source
	p.Affected = slices.Clone(source.Plugins)
	if action == "inspect" || action == "unimport" {
		return p, nil
	}
	if source.Listing.Layer != "app" || len(source.Listing.Shadows) > 0 || source.Plugins == nil {
		return p, fmt.Errorf("unknown or overridden source; review in Roam")
	}
	if !source.Managed && action != "import" {
		return p, fmt.Errorf("import this Roam source before changing it")
	}
	if action == "retry" {
		if source.State.Kind != "failed" && source.State.Kind != "missing" {
			return p, fmt.Errorf("retry requires a failed or missing source")
		}
		return p, nil
	}
	if source.State.Kind != "ready" {
		return p, fmt.Errorf("source is not ready; review in Roam")
	}
	if action == "update" && source.Pinned {
		return p, fmt.Errorf("source is pinned")
	}
	if action == "remove" || action == "update" {
		if len(source.Plugins) == 0 {
			return p, fmt.Errorf("no verified plugins in this source; inspect in Roam")
		}
		for _, name := range source.Plugins {
			matches := 0
			for _, pl := range inv.Plugins {
				if pl.Name != name {
					continue
				}
				if pl.Origin != "installed" && pl.Origin != "yours" || pl.Switch == nil || pl.Switch.Kind != "free" || pl.State != "loaded" && pl.State != "off" {
					return p, fmt.Errorf("review unavailable, locked or pending plugin %s in Roam", name)
				}
				matches++
			}
			if matches != 1 {
				return p, fmt.Errorf("ambiguous or missing plugin %s; inspect in Roam", name)
			}
		}
		for _, pl := range inv.Plugins {
			if slices.Contains(source.Plugins, pl.Name) {
				continue
			}
			for _, dep := range pl.Requires {
				if slices.Contains(source.Plugins, dep) {
					return p, fmt.Errorf("%s depends on %s; review this source in Roam", pl.Name, dep)
				}
			}
		}
	}
	if toggle {
		p.Affected = []string{arg}
		var found bool
		for _, pl := range inv.Plugins {
			if pl.Name == arg {
				if found || pl.Origin != "yours" && pl.Origin != "installed" || pl.Switch == nil || pl.Switch.Kind != "free" || !roamName.MatchString(arg) {
					return p, fmt.Errorf("plugin is locked or ambiguous")
				}
				found = true
				// Roam may also switch dependencies or dependents. Do not use --only.
				if action == "enable" && len(pl.Needs) > 0 {
					return p, fmt.Errorf("review dependency switches in Roam")
				}
			}
			if action == "disable" && slices.Contains(pl.Requires, arg) {
				return p, fmt.Errorf("review dependent plugins in Roam")
			}
		}
		if !found {
			return p, fmt.Errorf("plugin is unavailable")
		}
	}
	return p, nil
}

func roamCommand(ctx context.Context, args ...string) (*exec.Cmd, error) {
	bin, err := exec.LookPath("pi-roam")
	if err == nil && filepath.IsAbs(bin) {
		return exec.CommandContext(ctx, bin, args...), nil
	}
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		for _, base := range []string{filepath.Join(home, "Applications"), "/Applications"} {
			root := filepath.Join(base, "Pi Roam.app/Contents/Resources/runtime")
			node := filepath.Join(root, "node/bin/node")
			script := filepath.Join(root, "pi-roam/node_modules/@earendil-works/pi-roam/dist/pi-roam.js")
			if info, err := os.Stat(script); err == nil && info.Mode().IsRegular() && filepath.IsAbs(node) {
				return exec.CommandContext(ctx, node, append([]string{script}, args...)...), nil
			}
		}
	}
	return nil, fmt.Errorf("install Pi Roam 1.12 or make pi-roam available on PATH")
}

// ErrRoamNotRunning means Pi Roam is installed, but its default instance is stopped.
var ErrRoamNotRunning = errors.New("Pi Roam is installed but not running. Start Pi Roam, then try again")

func roamRead(ctx context.Context, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd, err := roamCommand(ctx, args...)
	if err != nil {
		return nil, err
	}
	data, err := cmd.Output()
	if err != nil {
		// The CLI prints this refusal on stdout. A server that runs but does not answer gets another one.
		if bytes.HasPrefix(data, []byte("pi-roam: not running")) {
			return nil, ErrRoamNotRunning
		}
		return nil, fmt.Errorf("cannot query Pi Roam; start the default instance and check owner access")
	}
	return data, nil
}

func (inv RoamInventory) selection(src RoamSource) map[string]bool {
	out := map[string]bool{}
	for _, pl := range inv.Plugins {
		if slices.Contains(src.Plugins, pl.Name) {
			out[pl.Name] = pl.Switch != nil && (pl.Switch.On || pl.Switch.Kind == "required")
		}
	}
	return out
}
func RoamChanges(before, after RoamInventory, old, current RoamSource) []string {
	return selectionChanges(before.selection(old), after.selection(current))
}
func selectionChanges(desired, current map[string]bool) []string {
	var changes []string
	for name, on := range current {
		if was, ok := desired[name]; !ok {
			changes = append(changes, "+ "+name)
		} else if was != on {
			changes = append(changes, fmt.Sprintf("%s on=%t", name, on))
		}
	}
	for name := range desired {
		if _, ok := current[name]; !ok {
			changes = append(changes, "- "+name)
		}
	}
	slices.Sort(changes)
	return changes
}

type roamRegistry struct {
	Version int                        `json:"version"`
	Sources map[string]map[string]bool `json:"sources"`
}

func (s *Service) roamRegistry() (roamRegistry, string, error) {
	path := filepath.Join(s.managedRoot(), "pi-roam.json")
	r := roamRegistry{1, map[string]map[string]bool{}}
	if err := noSymlink(s.StateDir, path); err != nil {
		return r, path, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return r, path, nil
	}
	if err != nil {
		return r, path, err
	}
	r = roamRegistry{}
	if json.Unmarshal(data, &r) != nil || r.Version != 1 || r.Sources == nil {
		return r, path, fmt.Errorf("invalid Pi Roam binding registry")
	}
	return r, path, nil
}
func (inv RoamInventory) key(source string) string {
	return hash([]byte(inv.identity + "\x00" + source))
}
func (s *Service) RoamList(ctx context.Context, check bool) (RoamInventory, error) {
	inv := RoamInventory{Instance: "default"}
	if s.ProjectRoot != "" {
		return inv, fmt.Errorf("Pi Roam plugins require global mode")
	}
	var version, data []byte
	var err, pathErr error
	var probes sync.WaitGroup
	probes.Go(func() { version, err = roamRead(ctx, "--version") })
	probes.Go(func() { data, pathErr = roamRead(ctx, "--pi", "default", "paths", "--json") })
	probes.Wait()
	if err != nil {
		return inv, err
	}
	inv.Version = strings.TrimSpace(string(version))
	if !roamVersion.MatchString(inv.Version) {
		return inv, fmt.Errorf("Pi Roam 1.12.x required")
	}
	if pathErr != nil {
		return inv, pathErr
	}
	var paths struct{ Config, Data string }
	if json.Unmarshal(data, &paths) != nil || !filepath.IsAbs(paths.Config) || !filepath.IsAbs(paths.Data) || filepath.Base(paths.Config) != "default" || filepath.Base(paths.Data) != "default" {
		return inv, fmt.Errorf("cannot identify default Roam instance")
	}
	inv.identity = hash(data)
	inv.dataDir = paths.Data
	registry, _, err := s.roamRegistry()
	if err != nil {
		return inv, err
	}
	op := "sources"
	if check {
		op = "check-updates"
	}
	for _, action := range []string{op, "list"} {
		// The running owner serves the same reports as the CLI. Avoid starting
		// two more Node processes per inventory, including each mutation check.
		var response struct {
			V       int
			Sources []RoamSource
			Plugins []RoamPlugin
		}
		var args any = struct{}{}
		if action == "list" {
			// The 1.12 CLI adds v:1 to the unversioned plugin-list reply.
			args = nil
			response.V = 1
		}
		readCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		err = roamOwner(readCtx, inv.dataDir, "plugin-"+action, args, &response)
		cancel()
		if err == ErrRoamOwnerUnavailable {
			data, err = roamRead(ctx, "--pi", "default", "plugin", action, "--json")
			if err == nil {
				response.V = 0
				err = json.Unmarshal(data, &response)
			}
		}
		if err == ErrRoamNotRunning {
			return inv, err
		}
		if err != nil || response.V != 1 {
			return inv, fmt.Errorf("cannot read Pi Roam inventory; check the running instance")
		}
		if action == "list" {
			inv.Plugins = response.Plugins
		} else {
			inv.Sources = response.Sources
		}
	}
	if inv.Plugins == nil || inv.Sources == nil {
		return inv, fmt.Errorf("incomplete Roam inventory")
	}
	for i := range inv.Sources {
		row := &inv.Sources[i]
		if !validRoamRef(row.Source) || row.Plugins == nil || row.State.Kind == "" || row.Listing.Layer == "" {
			return inv, fmt.Errorf("unsafe or incomplete source metadata; inspect in Roam")
		}
		for _, name := range row.Plugins {
			if !roamName.MatchString(name) {
				return inv, fmt.Errorf("invalid plugin name")
			}
		}
		row.Desired, row.Managed = registry.Sources[inv.key(row.Source)]
		row.Changes = nil
		if row.Managed {
			row.Changes = selectionChanges(row.Desired, inv.selection(*row))
		}
		if len(row.Listing.Shadows) > 0 {
			row.Listing.Shadows = []json.RawMessage{json.RawMessage("true")}
		}
	}
	for _, pl := range inv.Plugins {
		if !roamName.MatchString(pl.Name) || !roamName.MatchString(pl.State) || !roamName.MatchString(pl.Origin) || pl.Requires == nil || pl.Needs == nil {
			return inv, fmt.Errorf("incomplete Roam plugin metadata")
		}
	}
	return inv, nil
}
