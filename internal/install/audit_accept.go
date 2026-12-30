package install

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"skillshare/internal/audit"
)

// acceptedKeyPath returns the .metadata.json key under which accepted findings
// for the resource at path are stored. Mirrors WriteMetaToStore's path logic.
func acceptedKeyPath(sourceDir, path string) (string, string, bool) {
	if sourceDir == "" {
		sourceDir = filepath.Dir(path)
	}
	rel, err := filepath.Rel(sourceDir, path)
	if err == nil && strings.HasPrefix(rel, "..") {
		// Agents are listed by their resolved path when their folder is a link.
		if real, evalErr := filepath.EvalSymlinks(sourceDir); evalErr == nil {
			rel, err = filepath.Rel(real, path)
		}
	}
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return "", "", false
	}
	return sourceDir, filepath.ToSlash(rel), true
}

// acceptance is one place in audit_accepted that accepts a finding.
type acceptance struct{ rel, key string }

// acceptancesOf lists the places that accept f, a finding of the resource at
// target, recorded as rel. An acceptance names the file relative to the resource
// it was recorded for, so every folder from the file outwards is one: that of
// the tracked repository a skill is in, and that of a skill in the folder being
// scanned.
func acceptancesOf(target, rel string, f audit.Finding) []acceptance {
	as := func(dir, file string) acceptance {
		g := f
		g.File = file
		return acceptance{dir, audit.AcceptKey(g)}
	}
	// Findings name files relative to the scanned directory; a single-file
	// scan names them relative to the file's own directory.
	scanned := rel
	if info, err := os.Stat(target); err == nil && !info.IsDir() {
		scanned = path.Dir(rel)
	}
	file := path.Join(scanned, f.File)
	found := []acceptance{as(rel, f.File)}
	for dir := file; dir != "."; dir = path.Dir(dir) {
		switch dir {
		case rel:
		case file: // an agent, which is a single file, or a finding about a folder as a whole
			found = append(found, as(dir, path.Base(file)), as(dir, "."))
		default:
			found = append(found, as(dir, strings.TrimPrefix(file, dir+"/")))
		}
	}
	return found
}

// ApplyAcceptedFindings marks findings accepted earlier for the resource at
// path so they no longer block. No-op when nothing was recorded.
func ApplyAcceptedFindings(sourceDir, target string, res *audit.Result) int {
	if res == nil || len(res.Findings) == 0 {
		return 0
	}
	dir, rel, ok := acceptedKeyPath(sourceDir, target)
	if !ok {
		return 0
	}
	store, err := loadMetadataFile(dir)
	if err != nil || len(store.AuditAccepted) == 0 {
		return 0
	}
	return res.Acknowledge(func(f audit.Finding) bool {
		return slices.ContainsFunc(acceptancesOf(target, rel, f), func(a acceptance) bool {
			return slices.Contains(store.AuditAccepted[a.rel], a.key)
		})
	})
}

// AcceptFinding records one finding of the resource at target as accepted.
func AcceptFinding(sourceDir, target string, f audit.Finding) error {
	return changeAccepted(sourceDir, target, func(store *MetadataStore, rel string) {
		store.AcceptFindings(rel, []string{audit.AcceptKey(f)})
	})
}

// RevokeFinding drops the acceptance of one finding of the resource at target,
// wherever it was recorded.
func RevokeFinding(sourceDir, target string, f audit.Finding) error {
	return changeAccepted(sourceDir, target, func(store *MetadataStore, rel string) {
		for _, a := range acceptancesOf(target, rel, f) {
			kept := slices.DeleteFunc(slices.Clone(store.AuditAccepted[a.rel]), func(k string) bool { return k == a.key })
			if len(kept) == 0 {
				delete(store.AuditAccepted, a.rel)
			} else {
				store.AuditAccepted[a.rel] = kept
			}
		}
	})
}

func changeAccepted(sourceDir, target string, change func(store *MetadataStore, rel string)) error {
	dir, rel, ok := acceptedKeyPath(sourceDir, target)
	if !ok {
		return fmt.Errorf("%s is not inside %s", target, sourceDir)
	}
	store, err := LoadMetadata(dir)
	if err != nil {
		return err
	}
	change(store, rel)
	return store.Save(dir)
}

// RecordAcceptedFindings persists the keys of unacknowledged findings at/above
// threshold — the ones the user just overrode — merged with earlier records.
// Returns the number of newly recorded keys.
func RecordAcceptedFindings(sourceDir, path string, res *audit.Result, threshold string) (int, error) {
	if res == nil {
		return 0, nil
	}
	keys := res.AcceptKeysAtOrAbove(threshold)
	if len(keys) == 0 {
		return 0, nil
	}
	dir, rel, ok := acceptedKeyPath(sourceDir, path)
	if !ok {
		return 0, nil
	}
	store, err := LoadMetadata(dir)
	if err != nil {
		return 0, err
	}
	added := store.AcceptFindings(rel, keys)
	if added == 0 {
		return 0, nil
	}
	return added, store.Save(dir)
}

// AcceptFindings merges keys into the acceptances recorded for rel in this
// in-memory store, without saving it. A caller that saves its own loaded copy
// later uses this instead of RecordAcceptedFindings, whose separate save that
// copy would overwrite. Returns the number of newly recorded keys.
func (s *MetadataStore) AcceptFindings(rel string, keys []string) int {
	if len(keys) == 0 {
		return 0
	}
	if s.AuditAccepted == nil {
		s.AuditAccepted = make(map[string][]string)
	}
	existing := make(map[string]bool, len(s.AuditAccepted[rel]))
	for _, k := range s.AuditAccepted[rel] {
		existing[k] = true
	}
	added := 0
	for _, k := range keys {
		if !existing[k] {
			existing[k] = true
			added++
		}
	}
	if added == 0 {
		return 0
	}
	merged := make([]string, 0, len(existing))
	for k := range existing {
		merged = append(merged, k)
	}
	sort.Strings(merged)
	s.AuditAccepted[rel] = merged
	return added
}
