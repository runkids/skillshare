package config

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"

	"gopkg.in/yaml.v3"
)

type sharedFileState struct {
	Version int               `yaml:"version"`
	Paths   []string          `yaml:"paths"`
	Extras  []SharedPlacement `yaml:"extras,omitempty"`
}

// SharedPlacement records one shared delivery and its placed links and copy hashes.
type SharedPlacement struct {
	Extra  ExtraConfig       `yaml:"extra"`
	Placed map[string]string `yaml:"placed,omitempty"`
}

// SharedPlacements reads the machine-local delivery records.
func (c *Config) SharedPlacements() ([]SharedPlacement, error) {
	state, err := readSharedFileState(ConfigPath())
	return state.Extras, err
}

// SaveSharedPlacements preserves shared path history while replacing records.
func (c *Config) SaveSharedPlacements(extras []SharedPlacement) error {
	state, err := readSharedFileState(ConfigPath())
	if err != nil {
		return err
	}
	path, err := SharedFileStatePath(ConfigPath())
	if err != nil {
		return err
	}
	root, err := resolvedAbsolutePath(c.EffectiveGitRoot())
	if err != nil {
		return err
	}
	names := append([]string(nil), state.Paths...)
	if status := c.SharedFileStatus(); status != nil {
		current, err := sharedNames(status.Path)
		if err != nil {
			return err
		}
		names = append(names, current...)
	}
	if err := checkSharedStateDir(path, root, names); err != nil {
		return err
	}
	state.Version, state.Extras = 2, extras
	data, err := yaml.Marshal(state)
	if err != nil {
		return err
	}
	return (&SaveCandidate{path: path, Bytes: data, private: true}).Write()

}

func SharedFileStatePath(configPath string) (string, error) {
	return sharedFileStatePath(configPath, runtime.GOOS)
}

func sharedFileStatePath(configPath, goos string) (string, error) {
	id, err := projectConfigIdentity(configPath, goos)
	if err != nil {
		return "", err
	}
	return filepath.Join(projectStateDir(goos), "shared", id+".yaml"), nil
}

func readSharedFileState(configPath string) (sharedFileState, error) {
	state := sharedFileState{Version: 1}
	path, err := SharedFileStatePath(configPath)
	if err != nil {
		return state, err
	}
	raw, err := readStateFile(path, "shared file state")
	if err != nil || raw == nil {
		return state, err
	}
	var header struct {
		Version int `yaml:"version"`
	}
	if yaml.Unmarshal(raw, &header) == nil && header.Version > 2 {
		return state, fmt.Errorf("shared file state %s has newer version %d", path, header.Version)
	}
	if decodeStateYAML(raw, &state) != nil {
		return state, fmt.Errorf("cannot read shared file state %s: fix or delete it (deleting forgets earlier shared file names and what shared extras placed on this machine, so extras that no longer apply are not removed from their targets)", path)
	}
	return state, nil
}

func rememberSharedNames(configPath, root string, names []string) (sharedFileState, error) {
	state, err := readSharedFileState(configPath)
	if err != nil {
		return state, err
	}
	resolvedRoot, err := resolvedAbsolutePath(root)
	if err != nil {
		return state, err
	}
	changed := false
	for _, name := range names {
		if name == "" {
			continue
		}
		resolvedName, err := resolvedParentPath(name)
		if err != nil {
			return state, err
		}
		if withinDir(resolvedRoot, resolvedName) && !slices.Contains(state.Paths, name) {
			state.Paths = append(state.Paths, name)
			changed = true
		}
	}
	path, err := SharedFileStatePath(configPath)
	if err != nil {
		return state, err
	}
	if err := checkSharedStateDir(path, root, names); err != nil {
		return state, err
	}
	if !changed {
		return state, nil
	}
	data, err := yaml.Marshal(state)
	if err != nil {
		return state, err
	}
	return state, (&SaveCandidate{path: path, Bytes: data, private: true}).Write()
}

// checkSharedStateDir refuses a state directory inside the git root or the folder of any shared file name.
func checkSharedStateDir(path, root string, names []string) error {
	dir, err := resolvedAbsolutePath(filepath.Dir(path))
	if err != nil {
		return err
	}
	folders := []string{root}
	for _, name := range names {
		folders = append(folders, filepath.Dir(name))
	}
	for _, folder := range folders {
		resolvedFolder, err := resolvedAbsolutePath(folder)
		if err != nil {
			return err
		}
		if withinDir(resolvedFolder, dir) {
			return fmt.Errorf("cannot save shared file state: state directory %s is inside %s, where it could be published; set XDG_STATE_HOME to a folder outside it", filepath.Dir(path), folder)
		}
	}
	return nil
}
