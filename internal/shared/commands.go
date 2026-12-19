package shared

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"skillshare/internal/config"
)

type Entry struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// List exposes membership without printing any command arguments.
func List(cfg *config.Config) ([]Entry, error) {
	m, s, err := Read(cfg)
	if err != nil {
		return nil, err
	}
	out := []Entry{}
	for _, kind := range kinds {
		for _, name := range slices.Sorted(maps.Keys(m.Section(kind))) {
			raw := m.Section(kind)[name]
			key := kind + "/" + name
			status := "enabled"
			if s.Off[key] {
				status = "disabled"
			} else if (kind != "extras" || NeedsExtraReview(raw)) && s.Approved[key] != digest(raw) {
				status = "pending"
			}
			out = append(out, Entry{kind, name, status})
		}
	}
	return out, nil
}

// Change asks for confirmation without holding the writer lock. The approved
// revision must still be the one on disk when we record the decision.
func Change(cfg *config.Config, action, kind, name string, confirm func(json.RawMessage) (bool, error)) (bool, error) {
	if !slices.Contains(kinds, kind) {
		return false, fmt.Errorf("kind must be extras, mcp, hooks or plugins")
	}
	var reviewed json.RawMessage
	if action == "review" {
		m, _, err := Read(cfg)
		if err != nil {
			return false, err
		}
		reviewed = m.Section(kind)[name]
		if reviewed == nil {
			return false, fmt.Errorf("unknown shared %s entry %q", kind, name)
		}
		if ok, err := confirm(reviewed); err != nil || !ok {
			return false, err
		}
	}
	err := Update(cfg, func(m *Manifest, s *State) error {
		key := kind + "/" + name
		raw := m.Section(kind)[name]
		if action == "publish" {
			if raw != nil && s.Applied[key] != digest(raw) {
				return fmt.Errorf("%s already shared or changed remotely, sync first", key)
			}
			if kind == "extras" {
				return publishExtra(cfg, m, s, name)
			}
			return publishNative(cfg, m, s, kind, name)
		}
		if raw == nil {
			return fmt.Errorf("unknown shared %s entry %q", kind, name)
		}
		switch action {
		case "disable":
			s.Off[key] = true
		case "enable":
			delete(s.Off, key)
		case "review":
			if !bytes.Equal(raw, reviewed) {
				return fmt.Errorf("definition changed, review it again")
			}
			s.Approved[key] = digest(raw)
		default:
			return fmt.Errorf("unknown shared action %q", action)
		}
		return nil
	})
	return err == nil, err
}
