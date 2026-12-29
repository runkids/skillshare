package install

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
)

// MergeMetadata three-way merges .metadata.json contents per entry, for a git
// merge where two machines both installed or updated skills. An entry changed
// on one side only takes that side; changed on both, the later installed_at
// wins (the remote on a tie), and an edit beats a delete. An empty base means
// the file did not exist in the common ancestor. A source's upstream baseline
// is the union of both sides. Accepted audit findings merge one by one, and
// target choices per key like entries; changed on both, the remote choice
// stands. The Herdr panel mirrors this
// rule in herdr/skillshare/mods/skillshare/model.js (mergeMetadata); keep both in step.
func MergeMetadata(base, ours, theirs []byte) ([]byte, error) {
	parse := func(data []byte, side string) (*MetadataStore, error) {
		store := NewMetadataStore()
		if len(data) == 0 {
			return store, nil
		}
		if err := json.Unmarshal(data, store); err != nil {
			return nil, fmt.Errorf("parse %s metadata: %w", side, err)
		}
		if store.Entries == nil {
			store.Entries = make(map[string]*MetadataEntry)
		}
		return store, nil
	}
	b, err := parse(base, "base")
	if err != nil {
		return nil, err
	}
	o, err := parse(ours, "local")
	if err != nil {
		return nil, err
	}
	th, err := parse(theirs, "remote")
	if err != nil {
		return nil, err
	}

	merged := th
	for name, mine := range o.Entries {
		old, remote := b.Entries[name], th.Entries[name]
		switch {
		case reflect.DeepEqual(mine, old): // unchanged here: the remote side stands
		case reflect.DeepEqual(remote, old) || remote == nil || mine.InstalledAt.After(remote.InstalledAt):
			merged.Entries[name] = mine
		}
	}
	for name := range th.Entries {
		if _, kept := o.Entries[name]; !kept && b.Entries[name] != nil && reflect.DeepEqual(th.Entries[name], b.Entries[name]) {
			delete(merged.Entries, name) // deleted here, untouched remotely
		}
	}

	// A baseline only grows: a skill either side has absorbed stays absorbed,
	// so a merge never offers an upstream skill as new again.
	for _, mine := range o.Baselines {
		skills := slices.Clone(mine.Skills)
		if have := merged.Baseline(mine.RepoURL, mine.Branch); have != nil {
			skills = append(skills, have.Skills...)
		}
		merged.SetBaseline(mine.RepoURL, mine.Branch, skills)
	}

	merged.AuditAccepted = mergeAccepted(b.AuditAccepted, o.AuditAccepted, th.AuditAccepted)
	merged.TargetOverrides = mergeLists(b.TargetOverrides, o.TargetOverrides, th.TargetOverrides)
	merged.InstalledTargets = mergeLists(b.InstalledTargets, o.InstalledTargets, th.InstalledTargets)

	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal metadata: %w", err)
	}
	return append(data, '\n'), nil
}

// mergeAccepted three-way merges accepted findings one by one: what either side
// accepted is kept, and what either side took back stays gone, or a pull would
// accept it again.
func mergeAccepted(base, ours, theirs map[string][]string) map[string][]string {
	merged := make(map[string][]string)
	for _, side := range []map[string][]string{ours, theirs} {
		for rel, keys := range side {
			for _, key := range keys {
				tookBack := slices.Contains(base[rel], key) && !(slices.Contains(ours[rel], key) && slices.Contains(theirs[rel], key))
				if !tookBack && !slices.Contains(merged[rel], key) {
					merged[rel] = append(merged[rel], key)
				}
			}
		}
	}
	for _, keys := range merged {
		slices.Sort(keys)
	}
	return merged
}

// mergeLists three-way merges lists by key. A key changed on one side only
// takes that side, and an edit beats a delete; the remote side stands for a key
// that both sides changed. An empty list is a value, not a missing key.
func mergeLists(base, ours, theirs map[string][]string) map[string][]string {
	same := func(a, b map[string][]string, key string) bool {
		x, inA := a[key]
		y, inB := b[key]
		return inA == inB && slices.Equal(x, y)
	}
	merged := make(map[string][]string)
	for key, remote := range theirs {
		if _, kept := ours[key]; kept || !same(theirs, base, key) {
			merged[key] = remote
		} // else deleted here, untouched remotely
	}
	for key, mine := range ours {
		_, onRemote := theirs[key]
		if !same(ours, base, key) && (!onRemote || same(theirs, base, key)) {
			merged[key] = mine
		}
	}
	return merged
}
