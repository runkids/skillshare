package install

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"

	"skillshare/internal/gitenv"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// MetadataFileName is the centralized metadata file stored in each directory.
const MetadataFileName = ".metadata.json"

const metadataFileMode os.FileMode = 0644

// Metadata kind constants for LoadMetadataWithMigration.
const (
	MetadataKindSkill = ""      // default kind for skills directories
	MetadataKindAgent = "agent" // kind for agents directories
)

// MetadataStore holds all entries for a single directory (skills/ or agents/).
type MetadataStore struct {
	Version int                       `json:"version"`
	Entries map[string]*MetadataEntry `json:"entries"`
	// RegistryPending records that this file was first written while a legacy
	// registry.yaml still held entries nobody had read, so
	// LoadMetadataWithMigration merges them even though the file exists.
	RegistryPending bool `json:"registry_pending,omitempty"`
	// AuditAccepted maps a resource relPath to audit.AcceptKey values the user
	// accepted with --force or on the Audit page. Kept outside Entries so it survives entry rewrites
	// and works for tracked repos that have no entry of their own.
	AuditAccepted map[string][]string `json:"audit_accepted,omitempty"`
	// TargetOverrides covers tracked repos and legacy top-level _ folders. InstalledTargets
	// follows an installed skill even if it leaves its folder install or upgrade
	// drops the built-in skill's record. Empty lists mean all targets.
	TargetOverrides  map[string][]string `json:"target_overrides,omitempty"`
	InstalledTargets map[string][]string `json:"installed_targets,omitempty"`
	// Baselines record, per source repository, the skills it held the last
	// time the user installed or updated from it, so check can tell a skill
	// added upstream since from one the user chose not to install.
	Baselines []*SourceBaseline `json:"source_baselines,omitempty"`
}

// MetadataEntry merges the old SkillMeta + RegistryEntry fields.
type MetadataEntry struct {
	// Registry fields
	Source  string `json:"source"`
	Kind    string `json:"kind,omitempty"`
	Type    string `json:"type,omitempty"`
	Tracked bool   `json:"tracked,omitempty"`
	Group   string `json:"group,omitempty"`
	Branch  string `json:"branch,omitempty"`
	Into    string `json:"into,omitempty"`

	// Meta fields
	InstalledAt time.Time         `json:"installed_at,omitzero"`
	RepoURL     string            `json:"repo_url,omitempty"`
	SkillFilter string            `json:"skill_filter,omitempty"` // Discovered name of a skill with nested skills, before --name
	Subdir      string            `json:"subdir,omitempty"`
	Version     string            `json:"version,omitempty"`
	TreeHash    string            `json:"tree_hash,omitempty"`
	Commit      string            `json:"commit,omitempty"` // full SHA; the lockfile records it
	FileHashes  map[string]string `json:"file_hashes,omitempty"`
	Layout      string            `json:"layout,omitempty"` // one of the Layout constants
	Bundle      string            `json:"bundle,omitempty"` // logical name of the unpacked plugin bundle that owns this skill
	// ContentHash digests an archive skill's installed file hashes. Carried
	// FileHashes may change; this stays the upstream baseline.
	ContentHash string `json:"content_hash,omitempty"`
	// NotInstalled marks a skill without a folder that an install from the
	// config could not install: reconcile keeps its record for the next one.
	NotInstalled bool `json:"not_installed,omitempty"`
}

// NewMetadataStore returns an empty store with version 1.
func NewMetadataStore() *MetadataStore {
	return &MetadataStore{
		Version: 1,
		Entries: make(map[string]*MetadataEntry),
	}
}

// Get returns the entry for the given name, or nil if not found.
func (s *MetadataStore) Get(name string) *MetadataEntry {
	if s == nil {
		return nil
	}
	return s.Entries[name]
}

// Set adds or replaces an entry.
func (s *MetadataStore) Set(name string, entry *MetadataEntry) {
	s.Entries[name] = entry
}

// Remove deletes an entry by name.
func (s *MetadataStore) Remove(name string) {
	delete(s.Entries, name)
	delete(s.AuditAccepted, name)
}

// Has returns true if an entry exists for the given name.
func (s *MetadataStore) Has(name string) bool {
	if s == nil {
		return false
	}
	_, ok := s.Entries[name]
	return ok
}

// GetByPath looks up an entry by its full relative path (e.g. "mygroup/keep-nested").
func (s *MetadataStore) GetByPath(relPath string) *MetadataEntry {
	return s.GetExact(relPath)
}

// GetExact matches a full key or a short key with the corresponding group.
func (s *MetadataStore) GetExact(relPath string) *MetadataEntry {
	if s == nil {
		return nil
	}
	// Keys are slash-form; a path from the filesystem is OS-native.
	relPath = filepath.ToSlash(relPath)
	for _, key := range []string{relPath, filepath.Base(relPath)} {
		if e := s.Entries[key]; e != nil && KeyToRelPath(key, e) == relPath {
			return e
		}
	}
	return nil
}

// KeyToRelPath returns the effective relative path for a store entry.
// For full-path keys it returns the key as-is; for legacy basename keys
// it prepends the entry's Group.
func KeyToRelPath(key string, entry *MetadataEntry) string {
	if entry != nil && entry.Group != "" && !strings.HasPrefix(key, path.Clean(entry.Group)+"/") {
		return path.Join(entry.Group, key)
	}
	return key
}

// MigrateLegacyKey promotes a legacy basename key to a full-path key.
// Returns true if migration occurred. No-op if the key is already full-path.
func (s *MetadataStore) MigrateLegacyKey(fullPath string, existing *MetadataEntry) bool {
	if s.Has(fullPath) {
		return false
	}
	s.Remove(filepath.Base(fullPath))
	s.Set(fullPath, existing)
	return true
}

// belowUnavailableLink reports whether rel lies below a link whose target
// cannot be read, such as an unmounted drive.
func belowUnavailableLink(sourcePath, rel string) bool {
	for dir := path.Dir(rel); dir != "." && dir != "/"; dir = path.Dir(dir) {
		full := filepath.Join(sourcePath, filepath.FromSlash(dir))
		if _, err := os.Lstat(full); err == nil {
			_, err := os.Stat(full)
			return err != nil
		}
	}
	return false
}

// MovedEntryKey returns the key of the recorded skill that dir, found at
// relPath under sourcePath, is a moved copy of: a plain skill of the same name
// whose recorded directory is gone and whose recorded file hashes match dir.
// It returns "" unless exactly one entry matches, and an error when dir cannot
// be hashed: it might be a copy, so a search that hit one is incomplete.
func (s *MetadataStore) MovedEntryKey(sourcePath, relPath, dir string, follow *sourcewalk.Follow) (string, error) {
	relPath = filepath.ToSlash(relPath)
	// A directory with a record of its own is that skill, not a moved copy.
	owner := s.GetByPath(relPath)
	var hashes map[string]string
	found := ""
	for _, key := range s.List() {
		e := s.Entries[key]
		if owner != nil && owner != e {
			continue
		}
		old := filepath.ToSlash(KeyToRelPath(key, e))
		if e.Tracked || len(e.FileHashes) == 0 || old == relPath || path.Base(old) != path.Base(relPath) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(sourcePath, filepath.FromSlash(old))); !os.IsNotExist(err) {
			continue
		}
		// Below a source link that cannot be read, the skill may still exist.
		if belowUnavailableLink(sourcePath, old) {
			continue
		}
		if hashes == nil {
			var err error
			if hashes, err = ComputeFileHashes(dir, follow); err != nil {
				return "", err
			}
		}
		if !maps.Equal(hashes, e.FileHashes) {
			continue
		}
		if found != "" {
			return "", nil
		}
		found = key
	}
	return found, nil
}

// Release makes a plugin's skill the user's own. A copy from a remote source keeps
// its record, so update still protects the edits and can bring upstream back. A copy
// from a local plugin keeps only its place: update has nothing to overwrite it from,
// and the folder still counts as a separate skill.
func (e *MetadataEntry) Release() {
	e.Bundle = ""
	if e.RepoURL == "" && !e.IsPackage() {
		*e = MetadataEntry{Group: e.Group, Into: e.Into}
	}
}

// LocallyModified reports whether an installed skill's files at dir differ from
// the hashes recorded at install or update time. Tracked repos, local folder collections,
// entries without recorded hashes and missing directories are never reported;
// a directory that cannot be hashed is, so update does not overwrite it.
func (e *MetadataEntry) LocallyModified(dir string, follow ...*sourcewalk.Follow) bool {
	if !e.hasSkillBaseline() {
		return false
	}
	if _, err := os.Stat(dir); err != nil {
		return false
	}
	hashes, err := ComputeFileHashes(dir, follow...)
	return err != nil || !maps.Equal(hashes, e.FileHashes)
}

// AgentLocallyModified reports whether the agent at file differs from the hash
// recorded for it at install or update time. An entry without a recorded hash
// and a missing file are never reported; a file that cannot be hashed is, so
// update does not overwrite it.
func (e *MetadataEntry) AgentLocallyModified(file string) bool {
	if e == nil || e.FileHashes[filepath.Base(file)] == "" {
		return false
	}
	if _, err := os.Stat(file); err != nil {
		return false
	}
	hash, err := utils.FileHashFormatted(file)
	return err != nil || hash != e.FileHashes[filepath.Base(file)]
}

// IsArchive reports whether the entry was installed from an HTTPS archive.
func (e *MetadataEntry) IsArchive() bool {
	return e != nil && (e.Type == "archive" || e.Type == "archive-subdir")
}

// IsCommand reports whether the entry was installed by a CLI's own command.
func (e *MetadataEntry) IsCommand() bool {
	return e != nil && (e.Type == "command" || e.Type == "command-subdir")
}

// IsPackage reports whether the entry came from a SourceType.IsPackage source.
func (e *MetadataEntry) IsPackage() bool { return e.IsArchive() || e.IsCommand() }

// Local collections use the folder update checks instead. Check the recorded
// root so deleting SKILL.md cannot turn an edited skill into a collection.
func (e *MetadataEntry) hasSkillBaseline() bool {
	if !e.IsLocalSource() {
		return e.hasRemoteFileHashes()
	}
	if e.Tracked || e.Source == "" {
		return false
	}
	// A case-insensitive disk accepts skill.md but records its actual spelling.
	for name := range e.FileHashes {
		if strings.EqualFold(name, "SKILL.md") {
			return true
		}
	}
	return false
}

func (e *MetadataEntry) hasRemoteFileHashes() bool {
	return e != nil && !e.Tracked && (e.RepoURL != "" || e.IsPackage()) && len(e.FileHashes) > 0
}

// MatchesDeclaration reports whether this plain-skill record still installs
// what skill declares, so a moved copy of it can stand in for skill.
func (e *MetadataEntry) MatchesDeclaration(skill SkillEntryDTO) bool {
	return !e.Tracked && !skill.Tracked && SameSource(e.Source, skill.Source) && e.Branch == skill.Branch
}

// MoveEntry re-keys the entry at oldKey to newKey, with its accepted audit
// findings and dashboard target overrides.
func (s *MetadataStore) MoveEntry(oldKey, newKey string) {
	entry := s.Entries[oldKey]
	oldPath := filepath.ToSlash(KeyToRelPath(oldKey, entry))
	rekeyPathPrefix(s.TargetOverrides, oldPath, newKey)
	rekeyPathPrefix(s.InstalledTargets, oldPath, newKey)
	accepted, ok := s.AuditAccepted[oldPath]
	s.Remove(oldKey)
	delete(s.AuditAccepted, oldPath)
	delete(s.AuditAccepted, newKey)
	s.Set(newKey, entry)
	if ok {
		s.AuditAccepted[newKey] = accepted
	}
}

// KeysUnder returns the sorted keys of the entries recorded for relPath or for
// a path below it, whether keyed by full path or by a legacy basename with a
// Group.
func (s *MetadataStore) KeysUnder(relPath string) []string {
	var keys []string
	for _, key := range s.List() {
		rel := filepath.ToSlash(KeyToRelPath(key, s.Entries[key]))
		if rel == relPath || strings.HasPrefix(rel, relPath+"/") {
			keys = append(keys, key)
		}
	}
	return keys
}

// MovePath re-keys what the store holds for the directory from, and for
// everything below it, to the same places below to: the entries with their
// Group, the accepted audit findings, and the target overrides. It returns
// how many entries moved.
func (s *MetadataStore) MovePath(from, to string) int {
	if from == to {
		return 0
	}
	keys := s.KeysUnder(from)
	type movedEntry struct {
		oldKey string
		newKey string
		entry  *MetadataEntry
	}
	moved := make([]movedEntry, 0, len(keys))
	for _, key := range keys {
		entry := s.Entries[key]
		newKey := to + strings.TrimPrefix(filepath.ToSlash(KeyToRelPath(key, entry)), from)
		moved = append(moved, movedEntry{oldKey: key, newKey: newKey, entry: entry})
		delete(s.Entries, key)
	}
	for _, m := range moved {
		m.entry.Group = ""
		if idx := strings.LastIndex(m.newKey, "/"); idx >= 0 {
			m.entry.Group = m.newKey[:idx]
		}
		s.Set(m.newKey, m.entry)
	}

	movedAudit := make(map[string][]string)
	for old, val := range s.AuditAccepted {
		if old == from || strings.HasPrefix(old, from+"/") {
			movedAudit[to+strings.TrimPrefix(old, from)] = val
			delete(s.AuditAccepted, old)
		}
	}
	for _, m := range moved {
		delete(s.AuditAccepted, m.oldKey)
		delete(s.AuditAccepted, m.newKey)
	}
	for dst, val := range movedAudit {
		s.AuditAccepted[dst] = val
	}

	rekeyPathPrefix(s.TargetOverrides, from, to)
	rekeyPathPrefix(s.InstalledTargets, from, to)
	return len(keys)
}

func rekeyPathPrefix(m map[string][]string, from, to string) {
	if len(m) == 0 || from == to {
		return
	}
	moved := make(map[string][]string)
	for old, val := range m {
		if old == from || strings.HasPrefix(old, from+"/") {
			moved[to+strings.TrimPrefix(old, from)] = val
			delete(m, old)
		}
	}
	for dst, val := range moved {
		m[dst] = val
	}
}

// Extract returns a copy of what RemoveByNames drops for relPath: the
// entries, the baselines of their sources, the accepted audit findings and the
// target overrides. Legacy basename keys become full paths, so a later Merge
// cannot mistake them for another skill of the same name.
func (s *MetadataStore) Extract(relPath string) *MetadataStore {
	return s.extract(relPath, removedWith)
}

// ExtractUnlinkedName copies exactly what ForgetUnlinkedName removes.
func (s *MetadataStore) ExtractUnlinkedName(rel string) *MetadataStore {
	rel = cleanName(rel)
	out := s.extract(rel, unlinkedWith)
	for key, entry := range s.Entries {
		if accepted, ok := s.AuditAccepted[key]; ok && unlinkedWith(key, entry, rel) {
			if out.AuditAccepted == nil {
				out.AuditAccepted = map[string][]string{}
			}
			out.AuditAccepted[key] = accepted // Remove also drops the raw key's acceptance.
		}
	}
	return out
}

func (s *MetadataStore) extract(relPath string, matches func(string, *MetadataEntry, string) bool) *MetadataStore {
	out := NewMetadataStore()
	for key, entry := range s.Entries {
		if entry != nil && matches(key, entry, relPath) {
			e := *entry
			if !inLegacyRepoGroup(key, entry, relPath) { // its Group is not its path
				key = KeyToRelPath(key, entry)
			}
			out.Entries[key] = &e
			if b := s.Baseline(e.RepoURL, e.Branch); b != nil && !e.Tracked {
				out.addBaseline(b)
			}
		}
	}
	under := func(k string) bool { return k == relPath || strings.HasPrefix(k, relPath+"/") }
	for k, v := range s.AuditAccepted {
		if under(k) {
			if out.AuditAccepted == nil {
				out.AuditAccepted = map[string][]string{}
			}
			out.AuditAccepted[k] = v
		}
	}
	for k, v := range s.TargetOverrides {
		if under(k) {
			out.SetTargetOverride(k, v)
		}
	}
	for k, v := range s.InstalledTargets {
		if under(k) {
			out.SetInstalledTargets(k, v)
		}
	}
	return out
}

// IsEmpty reports whether the store records nothing.
func (s *MetadataStore) IsEmpty() bool {
	return len(s.Entries) == 0 && len(s.AuditAccepted) == 0 && len(s.TargetOverrides) == 0 && len(s.InstalledTargets) == 0
}

// Merge copies other's entries, accepted audit findings and target overrides
// into s, replacing what s holds under the same keys. An entry of s whose key
// names a different path, such as a legacy basename key, is kept. So is a
// baseline of s: it was recorded later than the one other holds.
func (s *MetadataStore) Merge(other *MetadataStore) {
	for key, entry := range other.Entries {
		if live := s.Entries[key]; live != nil && KeyToRelPath(key, live) != KeyToRelPath(key, entry) {
			continue
		}
		s.Entries[key] = entry
	}
	for _, b := range other.Baselines {
		s.addBaseline(b)
	}
	if len(other.AuditAccepted) > 0 && s.AuditAccepted == nil {
		s.AuditAccepted = map[string][]string{}
	}
	maps.Copy(s.AuditAccepted, other.AuditAccepted)
	if len(other.TargetOverrides) > 0 && s.TargetOverrides == nil {
		s.TargetOverrides = map[string][]string{}
	}
	maps.Copy(s.TargetOverrides, other.TargetOverrides)
	for k, v := range other.InstalledTargets {
		s.SetInstalledTargets(k, v)
	}
}

// List returns sorted entry names.
func (s *MetadataStore) List() []string {
	names := make([]string, 0, len(s.Entries))
	for name := range s.Entries {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// TrackedDeclarations lists repository declaration keys, excluding recorded members.
// A missing checkout does not change the intent of a sourced, prefixed record.
func (s *MetadataStore) TrackedDeclarations() []string {
	if s == nil {
		return nil
	}
	var keys []string
	for _, key := range s.List() {
		entry := s.Get(key)
		if entry == nil || !entry.Tracked || entry.Source == "" {
			continue
		}
		rel := filepath.ToSlash(KeyToRelPath(key, entry))
		if !utils.IsTrackedRepoDir(path.Base(rel)) {
			continue
		}
		member := false
		for parent := path.Dir(rel); parent != "."; parent = path.Dir(parent) {
			owner := s.GetExact(parent)
			if owner != nil && owner.Tracked && owner.Source != "" && utils.IsTrackedRepoDir(path.Base(parent)) &&
				filepath.ToSlash(KeyToRelPath(parent, owner)) == parent {
				member = true
				break
			}
		}
		if !member {
			keys = append(keys, key)
		}
	}
	return keys
}

// EffectiveKind returns "skill" if Kind is empty.
func (e *MetadataEntry) EffectiveKind() string {
	if e.Kind == "" {
		return "skill"
	}
	return e.Kind
}

// RemoveByNames removes what the store holds for uninstalled skills, groups
// and tracked repos. names are their resolved source-relative paths: an entry
// goes when it is one of them or lies below one, whether its key is a full
// path or a legacy basename with a Group. A basename alone never matches, so
// "foo" and "frontend/foo" stay independent. Accepted findings go with them even
// without an entry, as for a skill written by hand.
func (s *MetadataStore) RemoveByNames(names map[string]bool) {
	s.removeByNames(names, removedWith)
	for name := range names {
		s.removeAccepted(name)
	}
}

// removeAccepted drops the acceptances recorded for rel and below it.
func (s *MetadataStore) removeAccepted(rel string) {
	for key := range s.AuditAccepted {
		if key == rel || strings.HasPrefix(key, rel+"/") {
			delete(s.AuditAccepted, key)
		}
	}
}

func (s *MetadataStore) removeByNames(names map[string]bool, matches func(string, *MetadataEntry, string) bool) {
	for name := range names {
		s.RemoveTargetOverrides(name)
	}
	for _, key := range s.List() {
		for name := range names {
			if matches(key, s.Get(key), name) {
				s.Remove(key)
				break
			}
		}
	}
	s.pruneBaselines()
}

// ForgetEntry removes the entries RemoveByNames would for rel, and nothing
// else: the skill stays installed, so its accepted audit findings and target
// overrides still apply.
func (s *MetadataStore) ForgetEntry(rel string) {
	rel = cleanName(rel)
	for _, key := range s.List() {
		if removedWith(key, s.Get(key), rel) {
			delete(s.Entries, key)
		}
	}
}

// ForgetTrackedRepo removes a repository declaration and its source-relative
// audit acceptances. It never reads or changes the path on disk.
func (s *MetadataStore) ForgetTrackedRepo(rel string) bool {
	rel = cleanName(rel)
	for _, key := range s.TrackedDeclarations() {
		if filepath.ToSlash(KeyToRelPath(key, s.Get(key))) != rel {
			continue
		}
		s.forgetName(rel)
		return true
	}
	return false
}

// ForgetSkillWithoutFolder removes what the store holds for a plain skill whose
// folder is gone, preserving skills below it with records of their own.
// It reports false when the folder is back.
func (s *MetadataStore) ForgetSkillWithoutFolder(sourceDir, rel string) bool {
	rel = cleanName(rel)
	key := SkillRecordWithoutFolder(sourceDir, s, rel)
	if key == "" {
		return false
	}
	s.Remove(key)
	delete(s.AuditAccepted, rel)
	delete(s.TargetOverrides, rel)
	delete(s.InstalledTargets, rel)
	// A folder install owns its members until a nested install takes over.
	for child := range s.InstalledTargets {
		if !strings.HasPrefix(child, rel+"/") {
			continue
		}
		owner := child
		for strings.HasPrefix(owner, rel+"/") && s.GetByPath(owner) == nil {
			owner = path.Dir(owner)
		}
		if owner == rel {
			delete(s.InstalledTargets, child)
		}
	}
	s.pruneBaselines()
	return true
}

// ForgetUnlinkedName removes records and acceptances at or below a removed
// source link, including ordinary records normalized by reconcile. It never
// reads the link's referent. Removal uses the existing resolved/legacy paths.
func (s *MetadataStore) ForgetUnlinkedName(rel string) bool {
	return s.forgetName(rel)
}

func (s *MetadataStore) forgetName(rel string) bool {
	rel = cleanName(rel)
	before := len(s.Entries) + len(s.AuditAccepted) + len(s.TargetOverrides) + len(s.InstalledTargets)
	s.removeByNames(map[string]bool{rel: true}, unlinkedWith)
	s.removeAccepted(rel)
	return before != len(s.Entries)+len(s.AuditAccepted)+len(s.TargetOverrides)+len(s.InstalledTargets)
}

// unlinkedWith reports whether forgetting a declaration or unlinking name
// removes the entry at key.
func unlinkedWith(key string, entry *MetadataEntry, name string) bool {
	full := filepath.ToSlash(KeyToRelPath(key, entry))
	return full == name || strings.HasPrefix(full, name+"/") || inLegacyRepoGroup(key, entry, name)
}

// removedWith reports whether uninstalling name removes the entry at key.
func removedWith(key string, entry *MetadataEntry, name string) bool {
	full := KeyToRelPath(key, entry)
	return full == name ||
		strings.HasPrefix(key, name+"/") || strings.HasPrefix(full, name+"/") ||
		inLegacyRepoGroup(key, entry, name)
}

// inLegacyRepoGroup matches entries written when a top-level tracked repo
// "_team" grouped its skills as "team". Untracked entries and nested repos are
// left out: a plain group or a sibling repo may share that name. So is a repo
// installed into the group, such as team/_b, which is independent of _team.
func inLegacyRepoGroup(key string, entry *MetadataEntry, repo string) bool {
	return entry != nil && entry.Tracked && entry.Group != "" &&
		!strings.Contains(repo, "/") && repo == "_"+entry.Group &&
		!utils.IsTrackedRepoDir(path.Base(filepath.ToSlash(KeyToRelPath(key, entry))))
}

// WriteMetaToStore writes a SkillMeta to the centralized .metadata.json store.
// sourceDir is the skills root (if empty, defaults to parent of destPath).
// destPath is the installed skill path.
func WriteMetaToStore(sourceDir, destPath string, meta *SkillMeta) error {
	if sourceDir == "" {
		sourceDir = filepath.Dir(destPath)
	}
	return writeMetadataBatch(sourceDir, []metadataWrite{{destPath, meta}})
}

type metadataWrite struct {
	destPath string
	meta     *SkillMeta
}

type upstreamBaseline struct {
	repoURL string
	branch  string
	paths   []string
}

func writeMetadataBatch(sourceDir string, writes []metadataWrite) error {
	return writeMetadataBatchWithBaseline(sourceDir, writes, nil)
}

func writeMetadataBatchWithBaseline(sourceDir string, writes []metadataWrite, baseline *upstreamBaseline) error {
	if len(writes) == 0 {
		return nil
	}
	// Reload at flush time to retain audit acceptances and upstream baselines.
	store, err := LoadMetadata(sourceDir)
	if err != nil {
		return err
	}
	changed := false
	updatedRepos := make(map[string]bool)
	for _, w := range writes {
		applied, err := applyMetadata(store, sourceDir, w.destPath, w.meta)
		if err != nil {
			return err
		}
		changed = changed || applied
		if applied && w.meta.Kind != MetadataKindAgent && w.meta.RepoURL != "" {
			updatedRepos[w.meta.RepoURL] = true
		}
	}
	// The last skill using a replaced URL can be in a later chunk.
	for repoURL := range updatedRepos {
		if store.dropReplacedBaselines(repoURL) {
			changed = true
		}
	}
	if baseline != nil && baseline.repoURL != "" {
		if store.SetBaseline(baseline.repoURL, baseline.branch, baseline.paths) {
			changed = true
		}
	}
	if changed {
		return store.Save(sourceDir)
	}
	return nil
}

// markNotInstalled notes which of the skills an install from the config handled
// have no folder. A skill the user declined, true in declined, is let go.
func markNotInstalled(sourceDir string, declined map[string]bool) error {
	store, err := LoadMetadata(sourceDir)
	if err != nil {
		return err
	}
	repos := store.TrackedDeclarations()
	changed := false
	for _, key := range store.List() {
		entry := store.Get(key)
		rel := filepath.ToSlash(KeyToRelPath(key, entry))
		no, handled := declined[rel]
		// A member an older version recorded as its own repo is not worth retrying.
		if !handled || entry.Source == "" || entry.Tracked && !slices.Contains(repos, key) {
			continue
		}
		_, err := os.Stat(filepath.Join(sourceDir, filepath.FromSlash(rel)))
		if missing := err != nil && !no; entry.NotInstalled != missing {
			entry.NotInstalled = missing
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return store.Save(sourceDir)
}

// ClearInstalledMarks drops the not-installed mark of each skill that has a
// folder by now. It reports whether it dropped any.
func (s *MetadataStore) ClearInstalledMarks(sourceDir string) bool {
	changed := false
	for key, entry := range s.Entries {
		if !entry.NotInstalled {
			continue
		}
		if _, err := os.Stat(filepath.Join(sourceDir, filepath.FromSlash(KeyToRelPath(key, entry)))); err == nil {
			entry.NotInstalled = false
			changed = true
		}
	}
	return changed
}

func applyMetadata(store *MetadataStore, sourceDir, destPath string, meta *SkillMeta) (bool, error) {
	rel, err := filepath.Rel(sourceDir, destPath)
	if err != nil {
		return false, fmt.Errorf("relative path: %w", err)
	}
	rel = filepath.ToSlash(rel)
	if meta.Kind == MetadataKindAgent {
		rel = strings.TrimSuffix(rel, ".md")
	}

	// Extract group from relative path (e.g. "frontend/foo" → group "frontend").
	group := ""
	if idx := strings.LastIndex(rel, "/"); idx >= 0 {
		group = rel[:idx]
	}

	// Use full relative path as key to avoid collisions between grouped
	// skills with the same basename (e.g. "frontend/foo" vs "backend/foo").
	// Remove any legacy basename-only key for this group+basename pair.
	if group != "" {
		basename := rel[strings.LastIndex(rel, "/")+1:]
		if old := store.Get(basename); old != nil && old.Group == group {
			store.Remove(basename)
		}
	}

	entry := &MetadataEntry{
		Source:      meta.Source,
		Kind:        meta.Kind,
		Type:        meta.Type,
		Group:       group,
		InstalledAt: meta.InstalledAt,
		RepoURL:     meta.RepoURL,
		Subdir:      meta.Subdir,
		SkillFilter: meta.SkillFilter,
		Version:     meta.Version,
		TreeHash:    meta.TreeHash,
		FileHashes:  meta.FileHashes,
		Layout:      meta.Layout,
		Branch:      meta.Branch,
		Commit:      meta.Commit,
		ContentHash: meta.ContentHash,
	}
	if !meta.Locked && sameSubdirFiles(store.Get(rel), entry) {
		return false, nil
	}
	store.Set(rel, entry)
	return true, nil
}

// sameSubdirFiles reports whether entry reinstalled the files old recorded
// from the same repository subdir, so the store is not rewritten: a source
// under version control must not change when nothing upstream did (#1041).
// The subdir tree hash lets check see the skill as current at a later commit;
// an install from a repository root has none, and an entry without a commit
// lacks the project lock pin, so both record the new commit.
func sameSubdirFiles(old, entry *MetadataEntry) bool {
	if old == nil || old.Subdir == "" || old.TreeHash == "" || old.Commit == "" || len(old.FileHashes) == 0 {
		return false
	}
	kept := *entry
	kept.InstalledAt, kept.Version, kept.Commit = old.InstalledAt, old.Version, old.Commit
	return reflect.DeepEqual(old, &kept)
}

// loadMetadataFile reads .metadata.json from the given directory (pure read, no migration).
// Returns an empty store (version 1) if the file does not exist.
func loadMetadataFile(dir string) (*MetadataStore, error) {
	path := filepath.Join(dir, MetadataFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewMetadataStore(), nil
		}
		return nil, fmt.Errorf("failed to read metadata %s: %w", path, err)
	}

	var store MetadataStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, fmt.Errorf("failed to parse metadata %s: %w; fix the file or restore an earlier version of it", path, err)
	}
	if store.Entries == nil {
		store.Entries = make(map[string]*MetadataEntry)
	}
	store.dropOSMetadataHashes()
	store.releaseLocalPluginSkills()
	// Older reconciles cleared Tracked when file sync omitted .git.
	for key, entry := range store.Entries {
		if entry != nil && !entry.Tracked && entry.Type == "" && entry.Source != "" && CanRestoreGit(filepath.Join(dir, KeyToRelPath(key, entry))) {
			entry.Tracked = true
		}
	}
	return &store, nil
}

// releaseLocalPluginSkills finishes the release of skills an earlier version let go:
// it cleared Bundle but kept the plugin's source, from which update overwrote the
// user's edits. Only plugins record type "local" with a subdirectory.
func (s *MetadataStore) releaseLocalPluginSkills() {
	for _, e := range s.Entries {
		if e != nil && !e.Tracked && e.Bundle == "" && e.Type == "local" && e.Subdir != "" {
			e.Release()
		}
	}
}

// dropOSMetadataHashes removes OS metadata files from recorded hashes. Hashes
// recorded before ComputeFileHashes skipped them would otherwise always differ
// from the current ones (#743).
func (s *MetadataStore) dropOSMetadataHashes() {
	for _, e := range s.Entries {
		if e != nil {
			maps.DeleteFunc(e.FileHashes, func(file, _ string) bool { return utils.IsOSMetadataFile(filepath.Base(file)) })
		}
	}
}

// LoadMetadata reads .metadata.json and cleans up any lingering sidecar files.
// Sidecar migration is idempotent — if no sidecars exist, it's a fast no-op
// (one ReadDir per call). This ensures sidecars created after initial migration
// (e.g. by agent install) are always cleaned up regardless of which command runs.
func LoadMetadata(dir string) (*MetadataStore, error) {
	store, err := loadMetadataFile(dir)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(dir, MetadataFileName)); os.IsNotExist(err) {
		store.RegistryPending = len(legacyRegistryDirs(dir)) > 0
	}
	if cleanupSidecars(store, dir) {
		store.Save(dir) //nolint:errcheck
	}
	return store, nil
}

// ReadMetadata loads .metadata.json without migrating or cleaning up legacy
// files. legacy reports a registry.yaml that a migration would still read,
// because no .metadata.json exists yet.
func ReadMetadata(dir string) (store *MetadataStore, legacy bool, err error) {
	if store, err = loadMetadataFile(dir); err != nil {
		return nil, false, err
	}
	if _, err := os.Stat(filepath.Join(dir, MetadataFileName)); os.IsNotExist(err) {
		for _, d := range []string{dir, filepath.Dir(dir)} {
			if _, err := os.Stat(filepath.Join(d, "registry.yaml")); err == nil {
				legacy = true
			}
		}
	}
	return store, legacy, nil
}

// LoadMetadataOrNew loads metadata from dir, returning an empty store on error.
func LoadMetadataOrNew(dir string) *MetadataStore {
	store, _ := LoadMetadata(dir)
	if store == nil {
		return NewMetadataStore()
	}
	return store
}

// CheckMetadata returns why the .metadata.json in dir cannot be read, or nil.
// Commands that go on to record something call it before they change anything.
func CheckMetadata(dir string) error {
	_, err := loadMetadataFile(dir)
	return err
}

// Save writes .metadata.json atomically (temp file → rename). It refuses to
// replace a file it cannot read: s would lack the records in there.
func (s *MetadataStore) Save(dir string) error {
	if err := CheckMetadata(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}
	data = append(data, '\n')

	target := filepath.Join(dir, MetadataFileName)
	tmp, err := os.CreateTemp(dir, ".metadata-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	if err := tmp.Chmod(metadataFileMode); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("failed to chmod temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("failed to close temp file: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("failed to rename temp file: %w", err)
	}
	return nil
}

// MetadataPath returns the .metadata.json path for the given directory.
func MetadataPath(dir string) string {
	return filepath.Join(dir, MetadataFileName)
}

// SetFromSource creates an entry from a Source and stores it. Returns the entry.
func (s *MetadataStore) SetFromSource(name string, src *Source) *MetadataEntry {
	entry := &MetadataEntry{InstalledAt: time.Now()}
	entry.SetSource(src)
	s.Entries[name] = entry
	return entry
}

// SetSource replaces source identity and invalidates its old remote baselines.
// Installed file hashes, time and placement still describe the installed copy.
func (e *MetadataEntry) SetSource(src *Source) {
	if e.Source == src.Raw {
		return
	}
	e.Source, e.Type = src.Raw, src.MetaType()
	e.SkillFilter = ""
	e.RepoURL = src.recordedRepoURL()
	e.Subdir = strings.ReplaceAll(src.Subdir, "\\", "/")
	e.Branch, e.Commit = src.Branch, src.Commit
	e.Version, e.TreeHash, e.Layout, e.ContentHash = "", "", "", ""
}

// ComputeEntryHashes walks skillPath and populates FileHashes with sha256 digests.
// Delegates to ComputeFileHashes in meta.go.
func (e *MetadataEntry) ComputeEntryHashes(skillPath string, follow ...*sourcewalk.Follow) error {
	hashes, err := ComputeFileHashes(skillPath, follow...)
	if err != nil {
		return err
	}
	e.FileHashes = hashes
	return nil
}

// RefreshHashes recomputes file hashes for an entry that already has them.
// No-op if entry doesn't exist or has no FileHashes.
func (s *MetadataStore) RefreshHashes(relPath, skillPath string, follow ...*sourcewalk.Follow) {
	entry := s.GetByPath(relPath)
	if entry == nil || entry.FileHashes == nil {
		return
	}
	hashes, err := ComputeFileHashes(skillPath, follow...)
	if err != nil {
		return
	}
	entry.FileHashes = hashes
}

// CarryFileHash records after as the hash of file, a file skillshare itself
// rewrote, when its recorded hash was before. A file the user had already
// edited keeps its recorded hash, so the edit still counts as a local change.
// It reports whether the entry changed.
func (s *MetadataStore) CarryFileHash(relPath, file, before, after string) bool {
	entry := s.GetByPath(relPath)
	if entry == nil || before == "" || entry.FileHashes[file] != before || before == after {
		return false
	}
	entry.FileHashes[file] = after
	return true
}

// RefreshTrackedRootSkillHashes recomputes file hashes for tracked repositories
// that expose a SKILL.md at the repository root.
func (s *MetadataStore) RefreshTrackedRootSkillHashes(relPath, repoPath string, follow ...*sourcewalk.Follow) (bool, error) {
	if _, err := os.Stat(filepath.Join(repoPath, "SKILL.md")); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	entry := s.GetByPath(relPath)
	if entry == nil {
		return false, nil
	}

	hashes, err := ComputeFileHashes(repoPath, follow...)
	if err != nil {
		return false, err
	}
	if stringMapsEqual(entry.FileHashes, hashes) {
		return false, nil
	}
	entry.FileHashes = hashes
	return true, nil
}

// trackedRepoBranch returns the branch recorded for the tracked repo at
// relPath under sourceDir, or "" when none is recorded. It only reads: check
// runs it on parallel workers.
func trackedRepoBranch(sourceDir, relPath string) (string, error) {
	store, _, err := ReadMetadata(sourceDir)
	if err != nil {
		return "", err
	}
	if entry := store.GetByPath(filepath.ToSlash(relPath)); entry != nil {
		return entry.Branch, nil
	}
	return "", nil
}

// OffTrackedBranch reports whether the tracked repo at repoPath under
// sourceDir has another branch checked out than the one its metadata records,
// and returns both (branch is "HEAD" when detached). A repo without a recorded
// branch follows whatever it has checked out, as does one recorded as "HEAD",
// which reconcile writes for a checkout it found detached. A metadata file or
// HEAD that cannot be read is left to the steps that use it.
func OffTrackedBranch(sourceDir, repoPath string) (branch, tracked string, off bool) {
	rel, err := filepath.Rel(sourceDir, repoPath)
	if err != nil {
		return "", "", false
	}
	tracked, err = trackedRepoBranch(sourceDir, rel)
	if err != nil || tracked == "" || tracked == "HEAD" {
		return "", "", false
	}
	// Reconcile once recorded the branch with rev-parse --abbrev-ref, which writes
	// "heads/main" when a tag is also named main; that record means main unless a
	// branch is really named heads/main.
	if short, ok := strings.CutPrefix(tracked, "heads/"); ok &&
		gitenv.Command("-C", repoPath, "show-ref", "--verify", "--quiet", "refs/heads/"+tracked).Run() != nil {
		tracked = short
	}
	branch, err = currentBranch(repoPath)
	if err != nil {
		return "", "", false
	}
	return branch, tracked, branch != tracked
}

// OffBranchReason words OffTrackedBranch's result for the CLI and dashboard.
func OffBranchReason(branch, tracked string) string {
	if branch == "HEAD" {
		return "detached HEAD, tracking " + tracked
	}
	return "checked out " + branch + ", tracking " + tracked
}

// RefreshTrackedRepoMetadata refreshes a tracked repo's metadata entry and
// reports whether it saved a change. It restores an entry that the old
// dashboard update rewrote as a regular install (#473), but only for a
// tracked checkout, and refreshes root-skill hashes.
func RefreshTrackedRepoMetadata(sourceDir, relPath, repoPath string, follow ...*sourcewalk.Follow) (bool, error) {
	relPath = filepath.ToSlash(relPath)
	store, err := LoadMetadataWithMigration(sourceDir, "")
	if err != nil {
		return false, err
	}
	entry := store.GetByPath(relPath)
	if entry == nil {
		return false, nil
	}
	// Reconcile may already have set tracked again, leaving the other fields.
	repaired := false
	if (!entry.Tracked || entry.Type != "" || entry.RepoURL != "") && IsTrackedCheckout(repoPath) {
		// Keep only what install --track and reconcile record.
		*entry = MetadataEntry{Source: entry.Source, Kind: entry.Kind, Tracked: true, Group: entry.Group, Branch: entry.Branch}
		repaired = true
	}
	changed, err := store.RefreshTrackedRootSkillHashes(relPath, repoPath, follow...)
	if err != nil || !(changed || repaired) {
		return false, err
	}
	return true, store.Save(sourceDir)
}

func stringMapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, aValue := range a {
		if b[key] != aValue {
			return false
		}
	}
	return true
}
