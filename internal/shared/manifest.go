// Package shared maintains portable declarations alongside the configured source.
package shared

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gofrs/flock"

	"skillshare/internal/config"
	"skillshare/internal/sourcefs"
)

type Manifest struct {
	Version  int                        `json:"version"`
	Extras   map[string]json.RawMessage `json:"extras,omitempty"`
	MCP      map[string]json.RawMessage `json:"mcp,omitempty"`
	Hooks    map[string]json.RawMessage `json:"hooks,omitempty"`
	Plugins  map[string]json.RawMessage `json:"plugins,omitempty"`
	Settings json.RawMessage            `json:"settings,omitempty"`
}

func (m *Manifest) Section(kind string) map[string]json.RawMessage {
	var entries *map[string]json.RawMessage
	switch kind {
	case "extras":
		entries = &m.Extras
	case "mcp":
		entries = &m.MCP
	case "hooks":
		entries = &m.Hooks
	case "plugins":
		entries = &m.Plugins
	default:
		return nil
	}
	if *entries == nil {
		*entries = make(map[string]json.RawMessage)
	}
	return *entries
}

// State belongs to one local config and source root. Only Extras uses bare names.
type State struct {
	Off        map[string]bool
	Approved   map[string]string
	Applied    map[string]string
	Extras     map[string]config.ExtraConfig
	Placements map[string]map[string]string
}

func digest(raw json.RawMessage) string {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) == nil {
		raw, _ = json.Marshal(v)
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

const filename = ".skillshare.json"
const limit = 8 << 20

var kinds = []string{"extras", "mcp", "hooks", "plugins"}

// Refuse duplicate object keys before a decoder can silently drop one of
// the values shown at review. The input has already passed json.Valid.
func uniqueKeys(dec *json.Decoder, top bool) bool {
	token, err := dec.Token()
	if err != nil {
		return false
	}
	switch token {
	case json.Delim('{'):
		seen := map[string]bool{}
		for dec.More() {
			name, _ := dec.Token()
			key := name.(string)
			if top && key != "version" && key != "settings" && new(Manifest).Section(key) == nil {
				return false
			}
			if seen[key] || !uniqueKeys(dec, false) {
				return false
			}
			seen[key] = true
		}
	case json.Delim('['):
		for dec.More() {
			if !uniqueKeys(dec, false) {
				return false
			}
		}
	default:
		return true
	}
	_, err = dec.Token()
	return err == nil
}

func readFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file", filepath.Base(path))
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if current, err := f.Stat(); err != nil || !os.SameFile(info, current) {
		return nil, fmt.Errorf("%s changed while reading", filepath.Base(path))
	}
	if filepath.Base(path) != filename {
		return io.ReadAll(f)
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if len(b) > limit {
		return nil, fmt.Errorf("%s exceeds 8 MiB", filepath.Base(path))
	}
	return b, err
}

func statePath(cfg *config.Config) (string, error) {
	id, err := config.ProjectConfigIdentity(config.ConfigPath())
	if err != nil {
		return "", err
	}
	root, err := filepath.Abs(cfg.EffectiveGitRoot())
	if err != nil {
		return "", err
	}
	return filepath.Join(config.ProjectStateDir(), "shared", fmt.Sprintf("%s-%x.json", id, sha256.Sum256([]byte(root)))), nil
}

func decode(cfg *config.Config, raw []byte, path string) (*Manifest, *State, error) {
	m := &Manifest{Version: 1}
	for _, k := range kinds {
		m.Section(k)
	}
	if raw != nil {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		m.Version = 0
		if !utf8.Valid(raw) || !json.Valid(raw) || !uniqueKeys(dec, true) || json.Unmarshal(raw, m) != nil || m.Version != 1 || m.Extras == nil || m.Hooks == nil || m.Plugins == nil || m.MCP == nil {
			return nil, nil, fmt.Errorf("invalid or unsupported %s (expected version 1)", filename)
		}
		if err := m.validate(cfg); err != nil {
			return nil, nil, err
		}
	}
	s := &State{Off: map[string]bool{}, Approved: map[string]string{}, Applied: map[string]string{}, Extras: map[string]config.ExtraConfig{}, Placements: map[string]map[string]string{}}
	b, err := readFile(path)
	if err != nil {
		return nil, nil, err
	}
	if b != nil && (json.Unmarshal(b, s) != nil || s.Off == nil || s.Applied == nil || s.Approved == nil || s.Extras == nil || s.Placements == nil) {
		return nil, nil, fmt.Errorf("invalid local sharing state")
	}
	return m, s, nil
}

func (m *Manifest) validate(cfg *config.Config) error {
	for _, kind := range kinds {
		for name, raw := range m.Section(kind) {
			if strings.TrimSpace(name) == "" || strings.ContainsFunc(name, unicode.IsControl) || len(raw) == 0 || raw[0] != '{' {
				return fmt.Errorf("invalid shared %s entry", kind)
			}
		}
	}
	if err := validateExtras(cfg, m); err != nil {
		return err
	}
	return validateNative(cfg, m)
}

// Read never creates files or takes a write lock.
func Read(cfg *config.Config) (*Manifest, *State, error) {
	path, err := statePath(cfg)
	if err != nil {
		return nil, nil, err
	}
	raw, err := readFile(filepath.Join(cfg.EffectiveGitRoot(), filename))
	if err != nil {
		return nil, nil, err
	}
	return decode(cfg, raw, path)
}

type edit func(*Manifest, *State) error

// Update serializes edits to the same root and writes only changed files.
func Update(cfg *config.Config, fn func(*Manifest, *State) error) error {
	return update(cfg, false, fn, nil)
}

func update(cfg *config.Config, dryRun bool, fn edit, save func() error) error {
	return transact(cfg, dryRun, false, fn, save)
}

func transact(cfg *config.Config, dryRun, requireManifest bool, fn edit, save func() error) error {
	path, err := statePath(cfg)
	if err != nil {
		return err
	}
	root := cfg.EffectiveGitRoot()
	if !dryRun {
		dir, err := sourcefs.Create(filepath.Dir(path))
		if err != nil {
			return err
		}
		defer dir.Close()
		lock := flock.New(filepath.Join(dir.Dir(), fmt.Sprintf("%x.lock", sha256.Sum256([]byte(root)))))
		if err := lock.Lock(); err != nil {
			return err
		}
		defer lock.Unlock()
	}
	manifestPath := filepath.Join(root, filename)
	raw, err := readFile(manifestPath)
	if err != nil || raw == nil && requireManifest {
		return err
	}
	m, s, err := decode(cfg, raw, path)
	if err != nil {
		return err
	}
	before, _ := json.Marshal(m)
	previous, _ := json.Marshal(s)
	if err := fn(m, s); err != nil {
		return err
	}
	if dryRun {
		return nil
	}
	next, err := json.Marshal(m)
	if err != nil {
		return err
	}
	var data []byte
	changed := !bytes.Equal(next, before)
	if changed {
		if err := m.validate(cfg); err != nil {
			return err
		}
		data, _ = json.MarshalIndent(m, "", "  ")
		if len(data) >= limit {
			return fmt.Errorf("%s exceeds 8 MiB", filename)
		}
	}
	latest, err := readFile(manifestPath)
	if err != nil {
		return err
	}
	if !bytes.Equal(latest, raw) {
		return fmt.Errorf("%s changed during operation, retry", filename)
	}
	if save != nil {
		if err := save(); err != nil {
			return err
		}
	}
	if changed {
		dir, err := sourcefs.Create(root)
		if err != nil {
			return err
		}
		defer dir.Close()
		if err := dir.WriteFileAtomic(filename, append(data, '\n'), 0644); err != nil {
			return err
		}
	}
	state, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if !bytes.Equal(previous, state) {
		dir, err := sourcefs.Open(filepath.Dir(path))
		if err != nil {
			return err
		}
		defer dir.Close()
		if err := dir.WriteFileAtomic(filepath.Base(path), state, 0600); err != nil {
			return fmt.Errorf("could not save local sharing state: %w", err)
		}
	}
	return nil
}

// Reconcile refreshes cfg for the current sync. Preview uses the same
// in-memory edits but never saves config, state, or the source document.
func Reconcile(cfg *config.Config, dryRun bool, selected ...string) ([]string, error) {
	notes, _, err := reconcile(cfg, dryRun, selected, "", nil)
	return notes, err
}

// ReconcileSync also returns the extras owned by this revision, so plain
// sync can deliver them without opting in unrelated local or project extras.
func ReconcileSync(cfg *config.Config, dryRun bool, preflight func([]byte) error) ([]string, map[string]bool, error) {
	return reconcile(cfg, dryRun, nil, "", preflight)
}

// ReconcileExtra restricts import and cleanup to the requested extra.
// Return the current spelling for callers selecting a renamed entry.
// An empty name selects all global extras.
func ReconcileExtra(cfg *config.Config, dryRun bool, name string) ([]string, string, error) {
	notes, managed, err := reconcile(cfg, dryRun, []string{"extras"}, name, nil)
	if name != "" && err == nil {
		if idx := extraIndex(cfg, name); idx >= 0 && managed[cfg.Extras[idx].Name] {
			name = cfg.Extras[idx].Name
		}
	}
	return notes, name, err
}

// ReconcileNative previews a scoped sync against the proposed config before saving it.
func ReconcileNative(cfg *config.Config, dryRun bool, kind string, preflight func([]byte) error) ([]string, error) {
	notes, _, err := reconcile(cfg, dryRun, []string{kind}, "", preflight)
	return notes, err
}

func reconcile(cfg *config.Config, dryRun bool, selected []string, onlyExtra string, preflight func([]byte) error) ([]string, map[string]bool, error) {
	var managed map[string]bool
	if _, err := os.Lstat(filepath.Join(cfg.EffectiveGitRoot(), filename)); os.IsNotExist(err) {
		return nil, nil, nil
	} else if err != nil {
		return nil, nil, err
	}
	var notes []string
	var candidate *config.SaveCandidate
	var original []byte
	var beforeExtras map[string]config.ExtraConfig
	var state *State
	var next *config.Config
	err := transact(cfg, dryRun, true, func(m *Manifest, s *State) error {
		var err error
		original, err = os.ReadFile(config.ConfigPath())
		if err != nil {
			return err
		}
		next, err = config.LoadReadOnly()
		if err != nil {
			return err
		}
		if next.EffectiveGitRoot() != cfg.EffectiveGitRoot() {
			return fmt.Errorf("git root changed, reload configuration")
		}
		before, err := config.PrepareSave(config.ConfigPath(), next)
		if err != nil {
			return err
		}
		if len(selected) == 0 || slices.Contains(selected, "extras") {
			beforeExtras = maps.Clone(s.Extras)
			state = s
			notes, err = reconcileExtras(next, m, s, dryRun, onlyExtra)
			if err != nil {
				return err
			}
			managed = map[string]bool{}
			for name := range s.Extras {
				if m.Extras[name] != nil && !s.Off["extras/"+name] {
					managed[name] = true
				}
			}
		}
		more, err := reconcileNative(next, m, s, dryRun, selected...)
		notes = append(notes, more...)
		if err != nil {
			return err
		}
		after, err := config.PrepareSave(config.ConfigPath(), next)
		if err != nil {
			return err
		}
		if !bytes.Equal(before.Bytes, after.Bytes) {
			candidate = after
			if beforeExtras != nil {
				if err := candidate.Expanded.ValidateExtras(); err != nil {
					return err
				}
			}
			if preflight != nil {
				return preflight(candidate.Bytes)
			}
		}
		return nil
	}, func() error {
		if candidate == nil {
			return nil
		}
		latest, err := os.ReadFile(config.ConfigPath())
		if err != nil {
			return err
		}
		if !bytes.Equal(latest, original) {
			return fmt.Errorf("config changed during sync, retry")
		}
		if beforeExtras != nil {
			if err := cleanupExtras(next, state, beforeExtras); err != nil {
				return err
			}
		}
		return candidate.Write()
	})
	if err == nil && next != nil {
		*cfg = *next
	}
	return notes, managed, err
}
