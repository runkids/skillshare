package config

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"

	"gopkg.in/yaml.v3"
)

type sharedFileState struct {
	Version int      `yaml:"version"`
	Paths   []string `yaml:"paths"`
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
	if yaml.Unmarshal(raw, &header) == nil && header.Version > 1 {
		return state, fmt.Errorf("shared file state %s has newer version %d", path, header.Version)
	}
	if decodeStateYAML(raw, &state) != nil {
		return state, fmt.Errorf("cannot read shared file state %s: fix or delete it (deleting forgets earlier shared file names)", path)
	}
	return state, nil
}

func rememberSharedNames(configPath, root string, names []string) (sharedFileState, error) {
	state, err := readSharedFileState(configPath)
	if err != nil {
		return state, err
	}
	root, err = resolvedAbsolutePath(root)
	if err != nil {
		return state, err
	}
	changed := false
	for _, name := range names {
		if name != "" && withinDir(root, name) && !slices.Contains(state.Paths, name) {
			state.Paths = append(state.Paths, name)
			changed = true
		}
	}
	if !changed {
		return state, nil
	}
	path, err := SharedFileStatePath(configPath)
	if err != nil {
		return state, err
	}
	dir, err := resolvedAbsolutePath(filepath.Dir(path))
	if err != nil {
		return state, err
	}
	if withinDir(root, dir) {
		return state, fmt.Errorf("cannot remember shared file names: state directory %s is inside %s, where it could be published; set XDG_STATE_HOME to a folder outside it", dir, root)
	}
	data, err := yaml.Marshal(state)
	if err != nil {
		return state, err
	}
	return state, (&SaveCandidate{path: path, Bytes: data, private: true}).Write()
}
