package bundle

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gofrs/flock"
	"gopkg.in/yaml.v3"
	"skillshare/internal/mcp"
	"skillshare/internal/utils"
)

type configDoc struct {
	raw           []byte
	node          yaml.Node
	bundles       []Bundle
	nativePlugins map[string]nativePluginRef
	preserveTilde bool
}

type nativePluginRef struct {
	Name   string
	Source string
	Plugin string
}

type localState struct {
	Version int                    `json:"version"`
	Bundles map[string]BundleState `json:"bundles"`
}

func hashString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func (s *Service) managedRoot() string {
	p, _ := filepath.Abs(s.ConfigPath)
	return filepath.Join(s.StateDir, "bundles", hashString(p)[:16])
}

func (s *Service) statePath() string {
	return filepath.Join(s.managedRoot(), "state.json")
}

func (s *Service) operationLockPath() string {
	return filepath.Join(s.managedRoot(), ".operation.lock")
}

// lock takes an exclusive cross-process lock for mutating bundle operations.
func (s *Service) lock() (func(), error) {
	p := s.operationLockPath()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return nil, err
	}
	fl := flock.New(p)
	if err := fl.Lock(); err != nil {
		return nil, fmt.Errorf("lock bundle state: %w", err)
	}
	return func() { _ = fl.Unlock() }, nil
}

func (s *Service) loadConfig() (*configDoc, error) {
	raw, err := os.ReadFile(s.ConfigPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	doc, err := decodeConfig(raw)
	if err != nil {
		return nil, err
	}
	if s.ProjectRoot != "" {
		for i := range doc.bundles {
			b := &doc.bundles[i]
			if strings.HasPrefix(b.Source, "./") && filepath.IsLocal(b.Source) {
				b.Source = filepath.Join(s.ProjectRoot, filepath.FromSlash(b.Source))
			}
		}
	}
	return doc, nil
}

// Validate checks the bundles section of a raw config.yaml document.
func Validate(raw []byte) error {
	_, err := decodeConfig(raw)
	return err
}

func decodeConfig(raw []byte) (*configDoc, error) {
	d := &configDoc{
		raw:           raw,
		bundles:       []Bundle{},
		nativePlugins: map[string]nativePluginRef{},
	}
	content := raw
	if len(content) == 0 {
		content = []byte("{}\n")
	}
	dec := yaml.NewDecoder(bytes.NewReader(content))
	if err := dec.Decode(&d.node); err != nil {
		return nil, err
	}
	if dec.Decode(new(yaml.Node)) != io.EOF {
		return nil, fmt.Errorf("configuration must contain one YAML document")
	}
	if len(d.node.Content) != 1 || d.node.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("configuration must be a YAML mapping")
	}

	var opts struct {
		PreserveTilde bool `yaml:"preserve_tilde_on_save"`
	}
	_ = d.node.Decode(&opts)
	d.preserveTilde = opts.PreserveTilde

	root := d.node.Content[0]
	for i := 0; i+1 < len(root.Content); i += 2 {
		switch root.Content[i].Value {
		case "bundles":
			val := root.Content[i+1]
			if val.Tag == "!!null" {
				continue
			}
			data, err := yaml.Marshal(val)
			if err != nil {
				return nil, err
			}
			bdec := yaml.NewDecoder(bytes.NewReader(data))
			bdec.KnownFields(true)
			var list []Bundle
			if err := bdec.Decode(&list); err != nil {
				return nil, fmt.Errorf("invalid bundles configuration: %w", err)
			}
			d.bundles = list
		case "plugins":
			var section struct {
				Packages map[string]struct {
					Source string `yaml:"source"`
					Plugin string `yaml:"plugin"`
				} `yaml:"packages"`
			}
			if err := root.Content[i+1].Decode(&section); err == nil {
				for pkgName, pkg := range section.Packages {
					d.nativePlugins[pkgName] = nativePluginRef{
						Name:   pkgName,
						Source: canonicalSource(pkg.Source),
						Plugin: pkg.Plugin,
					}
				}
			}
		}
	}

	seen := map[string]bool{}
	for i := range d.bundles {
		b := &d.bundles[i]
		b.Source = canonicalSource(strings.TrimSpace(b.Source))
		b.SourceRef = strings.TrimSpace(b.SourceRef)
		b.Plugin = strings.TrimSpace(b.Plugin)
		b.Name = strings.TrimSpace(b.Name)
		b.Into = strings.TrimSpace(b.Into)
		if err := validateBundle(*b); err != nil {
			return nil, err
		}
		eff := b.EffectiveName()
		if eff != "" {
			if seen[eff] {
				return nil, fmt.Errorf("duplicate bundle name %q", eff)
			}
			seen[eff] = true
		}
	}
	return d, nil
}

func validateBundle(b Bundle) error {
	if b.Source == "" {
		return fmt.Errorf("bundle requires a source")
	}
	if b.Name != "" && !namePattern.MatchString(b.Name) {
		return fmt.Errorf("invalid bundle name %q", b.Name)
	}
	if b.Plugin != "" && !namePattern.MatchString(b.Plugin) {
		return fmt.Errorf("invalid bundle plugin name %q", b.Plugin)
	}
	if b.Into != "" {
		clean := path.Clean(filepath.ToSlash(b.Into))
		if path.IsAbs(clean) || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
			return fmt.Errorf("invalid bundle into path %q", b.Into)
		}
	}
	if b.Skills != nil && b.Skills.Include != nil && b.Skills.Exclude != nil {
		return fmt.Errorf("bundle %q: skills cannot set both include and exclude", b.EffectiveName())
	}
	if b.MCP != nil {
		if b.MCP.Include != nil && b.MCP.Exclude != nil {
			return fmt.Errorf("bundle %q: mcp cannot set both include and exclude", b.EffectiveName())
		}
		for _, t := range b.MCP.Targets {
			c := mcp.CanonicalTarget(t)
			if !namePattern.MatchString(c) {
				return fmt.Errorf("bundle %q: invalid MCP target %q", b.EffectiveName(), t)
			}
		}
	}
	return nil
}

// hasNativeOverlap reports whether a native plugin entry under plugins: matches b.
func (d *configDoc) hasNativeOverlap(b Bundle, pluginName string) (string, bool) {
	if len(d.nativePlugins) == 0 {
		return "", false
	}
	eff := b.EffectiveName()
	bSource := normalizeCompareSource(b.Source)
	for pkgName, ref := range d.nativePlugins {
		if pkgName == eff || (pluginName != "" && pkgName == pluginName) {
			return pkgName, true
		}
		if ref.Plugin != "" && (ref.Plugin == b.Plugin || ref.Plugin == pluginName) && normalizeCompareSource(ref.Source) == bSource {
			return pkgName, true
		}
	}
	return "", false
}

func normalizeCompareSource(src string) string {
	src = strings.TrimSpace(src)
	if githubPattern.MatchString(src) {
		src = "https://github.com/" + src + ".git"
	}
	return strings.TrimSuffix(strings.ToLower(src), ".git")
}

// Keep the configured spelling even if a symlink target or submodule is
// temporarily absent when another bundle triggers a config write.
func projectPluginPath(root, source string) (string, bool) {
	rel, err := filepath.Rel(root, source)
	return "./" + filepath.ToSlash(rel), err == nil && filepath.IsLocal(rel)
}

// saveBundles reloads the latest config.yaml (preserving any concurrent MCP edits)
// and atomically updates or removes its bundles: section.
func (s *Service) saveBundles(bundles []Bundle) error {
	d, err := s.loadConfig()
	if err != nil {
		return err
	}
	home, _ := os.UserHomeDir()
	out := make([]Bundle, len(bundles))
	for i, b := range bundles {
		// Keep project sources portable without treating owner/repo as a local path.
		if s.ProjectRoot != "" && filepath.IsAbs(b.Source) {
			if rel, ok := projectPluginPath(s.ProjectRoot, b.Source); ok {
				b.Source = rel
			}
		}
		if d.preserveTilde {
			b.Source = utils.FoldHomePathWith(b.Source, home)
		}
		out[i] = b
	}

	root := d.node.Content[0]
	idx := -1
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == "bundles" {
			idx = i
			break
		}
	}

	if len(out) == 0 {
		if idx >= 0 {
			root.Content = append(root.Content[:idx], root.Content[idx+2:]...)
		}
	} else {
		var n yaml.Node
		if err := n.Encode(out); err != nil {
			return err
		}
		if idx >= 0 {
			root.Content[idx+1] = &n
		} else {
			root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "bundles"}, &n)
		}
	}

	data, err := utils.MarshalConfigYAML(&d.node)
	if err != nil {
		return err
	}
	writePath, err := utils.ConfigWritePath(s.ConfigPath, s.ProjectRoot != "")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(writePath), 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(writePath), ".bundles-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	mode := os.FileMode(0644)
	if info, err := os.Stat(writePath); err == nil {
		mode = info.Mode().Perm()
	}
	if err = f.Chmod(mode); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), writePath)
}

func (s *Service) loadState() (*localState, error) {
	st := &localState{Version: 1, Bundles: map[string]BundleState{}}
	data, err := os.ReadFile(s.statePath())
	if os.IsNotExist(err) {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, st); err != nil {
		return nil, fmt.Errorf("read bundle state: %w", err)
	}
	if st.Bundles == nil {
		st.Bundles = map[string]BundleState{}
	}
	return st, nil
}

func (s *Service) saveState(st *localState) error {
	st.Version = 1
	if st.Bundles == nil {
		st.Bundles = map[string]BundleState{}
	}
	p := s.statePath()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	f, err := os.CreateTemp(filepath.Dir(p), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), p)
}

// FindBundle returns the index and copy of a named bundle, or (-1, Bundle{}).
func FindBundle(bundles []Bundle, name string) (int, Bundle) {
	for i, b := range bundles {
		if b.EffectiveName() == name {
			return i, b
		}
	}
	return -1, Bundle{}
}

// SortedKeys returns the sorted keys of a string map.
func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
