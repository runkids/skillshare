package shared

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
	"skillshare/internal/config"
)

// NativeSave wraps the service's own file writer. Only previously published,
// unchanged global declarations participate. Project edits, migrations and
// private machine state never opt a new name into publication.
func NativeSave(kind string) func([]byte, *yaml.Node, func() error) error {
	return func(before []byte, after *yaml.Node, write func() error) error {
		path := config.ConfigPath()
		old, err := config.DecodeReadOnly(path, before)
		if err != nil {
			return write()
		}
		if _, err := os.Lstat(filepath.Join(old.EffectiveGitRoot(), filename)); os.IsNotExist(err) {
			return write()
		}
		previous, err := nativeEntries(old, kind, false)
		if err != nil || previous == nil {
			return write()
		}
		var next config.Config
		if err := after.Decode(&next); err != nil {
			return fmt.Errorf("cannot read updated %s declarations", kind)
		}
		entries, err := nativeEntries(&next, kind, false)
		if err != nil {
			return err
		}
		saved := false
		err = update(old, false, func(m *Manifest, s *State) error {
			for key, applied := range s.Applied {
				name, ok := strings.CutPrefix(key, kind+"/")
				if !ok || s.Off[key] {
					continue
				}
				original, err := localNative(previous, name)
				if err != nil || original == nil || digest(original) != applied {
					continue
				}
				raw, err := localNative(entries, name)
				if err != nil {
					return err
				}
				if digest(raw) == applied {
					continue
				}
				if digest(m.Section(kind)[name]) != applied {
					return fmt.Errorf("%s changed in the repository; sync before editing", key)
				}
				if raw == nil {
					delete(m.Section(kind), name)
					delete(s.Applied, key)
					delete(s.Approved, key)
				} else if err := publishNative(&next, m, s, kind, name); err != nil {
					return err
				}
			}
			return nil
		}, func() error {
			current, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, current) {
				return fmt.Errorf("configuration changed; preview again")
			}
			if err := write(); err != nil {
				return err
			}
			saved = true
			return nil
		})
		if saved && err != nil {
			return fmt.Errorf("local %s saved, sharing failed: %w", kind, err)
		}
		return err
	}
}
