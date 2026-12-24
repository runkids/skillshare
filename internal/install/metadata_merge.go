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
// is the union of both sides. Accepted audit findings and target choices merge per
// key like entries; changed on both, findings are united and the remote choice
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

	merged.AuditAccepted = mergeLists(b.AuditAccepted, o.AuditAccepted, th.AuditAccepted, func(mine, remote []string) []string {
		all := slices.Concat(mine, remote)
		slices.Sort(all)
		return slices.Compact(all)
	})
	merged.TargetOverrides = mergeLists(b.TargetOverrides, o.TargetOverrides, th.TargetOverrides, func(_, remote []string) []string {
		return remote
	})

	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal metadata: %w", err)
	}
	return append(data, '\n'), nil
}

// mergeLists three-way merges lists by key. A key changed on one side only
// takes that side, and an edit beats a delete; both settles a key that both
// sides changed. An empty list is a value, not a missing key.
func mergeLists(base, ours, theirs map[string][]string, both func(mine, remote []string) []string) map[string][]string {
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
		remote, onRemote := theirs[key]
		switch {
		case same(ours, base, key): // unchanged here: the remote side stands
		case !onRemote || same(theirs, base, key):
			merged[key] = mine
		default:
			merged[key] = both(mine, remote)
		}
	}
	return merged
}
