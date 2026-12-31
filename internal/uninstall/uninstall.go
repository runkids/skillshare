// Package uninstall moves resolved skills, tracked repos and agents out of
// their source directory into the trash and removes what the install recorded
// about them, keeping a copy of that record beside the trash entry so restore
// can put it back. Callers choose the mode and report the results.
package uninstall

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	gosync "sync"

	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/trash"
	"skillshare/internal/utils"
)

// Item is one resolved skill, group directory or tracked repo.
type Item struct {
	Name         string // source-relative slash path; its metadata key
	Path         string // logical path below the source
	TrashName    string // name of the trash entry, which decides where restore puts it
	Repo         bool   // tracked repo; like one inside a folder, refused while dirty unless forced
	MetadataOnly bool   // remove only the record; Path is ignored
	SkillRecord  bool   // the MetadataOnly record is of a plain skill without a folder
	Gitignore    string // .gitignore entry to drop once removed; "" for none
}

// Options describes the source the items live in.
type Options struct {
	SourceDir    string
	Follow       *sourcewalk.Follow
	TrashDir     string
	Store        *install.MetadataStore // pruned and saved to SourceDir
	GitignoreDir string                 // "" skips .gitignore cleanup
	Force        bool                   // skip the dirty check of tracked repos, nested ones too
	// BundleDeclared reports whether bundles: still declares the named unpacked
	// plugin bundle. It is called only for a skill that records an owner. Nil
	// skips the ownership check, which the bundle service itself relies on to
	// trash the skills it owns.
	BundleDeclared func(bundle string) bool
	// AdoptMoved makes the records of skills moved by hand follow them, so that
	// an uninstalled one takes its record along; nil skips it. It runs after the
	// metadata-only items, whose records must not move.
	AdoptMoved func() error
	agentRepo  bool // the item is a tracked agent repo, which its restore has to know
}

// ErrDirty refuses a tracked repo with uncommitted changes.
var ErrDirty = errors.New("uncommitted changes")

// ErrInsideRepo refuses a skill or folder inside a tracked repo's checkout.
var ErrInsideRepo = errors.New("inside a tracked repo; uninstall the repo instead")

// ErrNotDeclared refuses metadata-only removal when the declaration is gone.
var ErrNotDeclared = errors.New("no tracked repository declaration")

// ErrSkillRecordChanged refuses to forget a skill whose folder is back or
// whose record is gone.
var ErrSkillRecordChanged = errors.New("its folder exists again or its record is gone; run uninstall again")

// ErrCheckoutRestored refuses a stale metadata-only selection, even with force.
var ErrCheckoutRestored = errors.New("checkout now exists; refresh and confirm checkout removal")

// BundleSkillError refuses a skill that a declared unpacked plugin bundle owns:
// the next bundle update would install it again. Force does not override it.
type BundleSkillError struct {
	Name   string // source-relative slash path of the skill
	Bundle string
}

func (e *BundleSkillError) Error() string {
	return fmt.Sprintf("skill %q comes from unpacked plugin bundle %q and cannot be uninstalled; deselect it from the bundle with: skillshare plugin unpack <source> --name %s --skills <the skills to keep>",
		e.Name, e.Bundle, e.Bundle)
}

// StatusError refuses a tracked repo whose git status could not be read.
type StatusError struct{ Err error }

func (e *StatusError) Error() string { return fmt.Sprintf("failed to check git status: %v", e.Err) }
func (e *StatusError) Unwrap() error { return e.Err }

// NestedRepoError is the ErrDirty or *StatusError of a tracked repo inside the
// selected folder, which would go to the trash with it.
type NestedRepoError struct {
	Repo string // source-relative slash path
	Err  error
}

func (e *NestedRepoError) Error() string { return fmt.Sprintf("tracked repo %s: %v", e.Repo, e.Err) }
func (e *NestedRepoError) Unwrap() error { return e.Err }

// TrashError reports an item that passed its checks but could not be moved.
type TrashError struct{ Err error }

func (e *TrashError) Error() string { return fmt.Sprintf("failed to move to trash: %v", e.Err) }
func (e *TrashError) Unwrap() error { return e.Err }

// Result is the outcome for one item; a nil Err means it was trashed or its declaration was saved.
type Result struct {
	Item Item
	Err  error
}

// Outcome holds the per-item results in input order and the cleanup steps
// that failed after items were already removed.
type Outcome struct {
	Results      []Result
	AdoptErr     error
	GitignoreErr error
	SaveErr      error
	CommandErr   error // an unused install command may still be approved
}

// Preflight reports why each item cannot be uninstalled, without changing
// anything and regardless of Force, so a caller can warn or confirm first.
// The error is a move-out refusal (including ErrInsideRepo), ErrDirty or a
// *StatusError, the last two in a *NestedRepoError when they concern a repo
// inside the item. Move-out comes first: a linked folder is never told to retry
// with force.
func Preflight(items []Item, o Options) []error {
	errs := make([]error, len(items))
	const maxDirtyWorkers = 8
	sem := make(chan struct{}, maxDirtyWorkers)
	var wg gosync.WaitGroup
	for i, item := range items {
		if item.MetadataOnly {
			continue
		}
		if errs[i] = checkMoveOut(item, o); errs[i] != nil {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			errs[i] = checkRepos(item)
		}()
	}
	wg.Wait()
	return errs
}

// checkRepos checks the item, or the tracked repos inside it when it is a
// plain folder or skill.
func checkRepos(item Item) error {
	if item.Repo {
		return checkDirty(item.Path)
	}
	// Only the link itself moves, not the checkouts behind it.
	if utils.IsSymlinkOrJunction(item.Path) {
		return nil
	}
	repos, err := install.AllTrackedRepos(item.Path)
	if err != nil {
		return &StatusError{Err: err}
	}
	for _, rel := range repos {
		if err := checkDirty(filepath.Join(item.Path, filepath.FromSlash(rel))); err != nil {
			return &NestedRepoError{Repo: path.Join(item.Name, rel), Err: err}
		}
	}
	return nil
}

func checkDirty(repoPath string) error {
	dirty, err := git.IsDirty(repoPath)
	if err != nil {
		return &StatusError{Err: err}
	}
	if dirty {
		return ErrDirty
	}
	return nil
}

// Run uninstalls the items: metadata-only items go first and forget a record;
// other items check move-out and git state, then move to trash. The pruned metadata is saved once at the end.
func Run(items []Item, o Options) Outcome {
	out := Outcome{Results: make([]Result, len(items))}
	names := map[string]bool{}
	var gitignore []string
	forgot := false
	commands := o.Store.Commands()
	for i, item := range items {
		if item.MetadataOnly {
			out.Results[i] = Result{Item: item}
			// Recheck the resolved name after confirmation, never the caller's Path.
			if err := CheckRecordOnly(o.SourceDir, item.Name); err != nil {
				out.Results[i].Err = err
			} else if item.SkillRecord {
				if owned := BundleSkills(item, o); len(owned) > 0 {
					out.Results[i].Err = &owned[0]
				} else if o.Store.ForgetSkillWithoutFolder(o.SourceDir, item.Name) {
					forgot = true
				} else {
					out.Results[i].Err = ErrSkillRecordChanged
				}
			} else if o.Store.ForgetTrackedRepo(item.Name) {
				forgot = true
			} else {
				out.Results[i].Err = ErrNotDeclared
			}
			if out.Results[i].Err == nil && item.Gitignore != "" {
				gitignore = append(gitignore, item.Gitignore)
			}
		}
	}
	if o.AdoptMoved != nil && slices.ContainsFunc(items, func(item Item) bool { return !item.MetadataOnly }) {
		out.AdoptErr = o.AdoptMoved()
	}
	for i, item := range items {
		if item.MetadataOnly {
			continue
		}
		out.Results[i] = Result{Item: item, Err: moveOut(item, o)}
		if out.Results[i].Err != nil {
			continue
		}
		names[item.Name] = true
		if item.Gitignore != "" {
			gitignore = append(gitignore, item.Gitignore)
			// Moving a folder also removes installed skills below it.
			for _, key := range o.Store.KeysUnder(item.Name) {
				rel := filepath.ToSlash(install.KeyToRelPath(key, o.Store.Get(key)))
				if suffix, ok := strings.CutPrefix(rel, item.Name+"/"); ok {
					gitignore = append(gitignore, path.Join(item.Gitignore, suffix))
				}
			}
		}
	}
	if len(names) == 0 && !forgot {
		return out
	}

	if o.GitignoreDir != "" && len(gitignore) > 0 {
		_, out.GitignoreErr = install.RemoveFromGitIgnoreBatch(o.GitignoreDir, gitignore)
	}
	o.Store.RemoveByNames(names)
	out.SaveErr = o.Store.Save(o.SourceDir)
	if out.SaveErr != nil {
		for i := range out.Results {
			if out.Results[i].Item.MetadataOnly && out.Results[i].Err == nil {
				out.Results[i].Err = out.SaveErr
			}
		}
		return out
	}
	out.CommandErr = config.ForgetUnusedCommands(commands, o.SourceDir)
	return out
}

// BundleSkills lists the skills the item removes that a still-declared
// unpacked plugin bundle owns. A skill whose bundle is no longer declared, for
// example after plugin remove kept an edited copy, is not listed.
func BundleSkills(item Item, o Options) []BundleSkillError {
	if item.MetadataOnly && !item.SkillRecord || o.Store == nil || o.BundleDeclared == nil {
		return nil
	}
	var owned []BundleSkillError
	declared := map[string]bool{}
	for _, key := range o.Store.KeysUnder(item.Name) {
		entry := o.Store.Get(key)
		if entry == nil || entry.Bundle == "" {
			continue
		}
		if item.SkillRecord && filepath.ToSlash(install.KeyToRelPath(key, entry)) != item.Name {
			continue // only the skill itself goes
		}
		d, ok := declared[entry.Bundle]
		if !ok {
			d = o.BundleDeclared(entry.Bundle)
			declared[entry.Bundle] = d
		}
		if d {
			owned = append(owned, BundleSkillError{Name: filepath.ToSlash(install.KeyToRelPath(key, entry)), Bundle: entry.Bundle})
		}
	}
	return owned
}

// checkMoveOut refuses an item that may not leave the source: one behind a
// link the policy does not allow, one inside a tracked repo's checkout, or one
// that holds a skill an unpacked plugin bundle owns. Force skips none.
func checkMoveOut(item Item, o Options) error {
	if owned := BundleSkills(item, o); len(owned) > 0 {
		return &owned[0]
	}
	if err := sourcefs.CheckSkillMoveOut(o.SourceDir, item.Path, o.Follow); err != nil {
		return err
	}
	rel, err := filepath.Rel(o.SourceDir, item.Path)
	if err != nil {
		return nil
	}
	// A tracked repo is a _-prefixed git checkout; removing part of it would
	// leave it dirty for update. A followed source link is the user's own
	// checkout, whose skills may go one at a time.
	if _, inside := install.TrackedAncestor(o.SourceDir, filepath.ToSlash(rel), o.Follow); inside {
		return ErrInsideRepo
	}
	return nil
}

func moveOut(item Item, o Options) error {
	if err := checkMoveOut(item, o); err != nil {
		return err
	}
	if !o.Force {
		if err := checkRepos(item); err != nil {
			return err
		}
	}
	saved := o.Store.Extract(item.Name)
	if item.TrashName != item.Name {
		saved.MovePath(item.Name, item.TrashName) // restore puts it at TrashName
	}
	trashPath, err := trash.MoveToTrash(item.Path, item.TrashName, o.TrashDir)
	if err != nil {
		return &TrashError{Err: err}
	}
	// On failure the item reports an error and keeps its metadata, so a
	// restore from the trash still finds it in the store.
	if err := saveMetadata(trashPath, trashedMetadata{*saved, o.agentRepo}); err != nil {
		return &TrashError{Err: err}
	}
	sourcefs.RemoveEmptyParents(o.SourceDir, item.Path, o.Follow)
	return nil
}

// ForgetUnlinkedName keeps undo metadata for an already trashed source link
// before pruning its records. store must be freshly loaded from sourceDir.
func ForgetUnlinkedName(sourceDir, trashPath, name string, store *install.MetadataStore) error {
	saved := store.ExtractUnlinkedName(name)
	if saved.IsEmpty() {
		return nil
	}
	if err := saveMetadata(trashPath, trashedMetadata{MetadataStore: *saved}); err != nil {
		return err
	}
	store.ForgetUnlinkedName(name)
	return store.Save(sourceDir)
}

// Agent is one resolved agent file or tracked repo.
type Agent struct {
	Name string // source-relative slash path without ".md"; its metadata key
	File string // the agent file, or the folder of a repo
	Repo bool   // tracked repo; refused while dirty unless forced
	Gone bool   // nothing is left at File; only its record is removed
}

func (a Agent) item() Item {
	return Item{Name: a.Name, Path: a.File, TrashName: a.Name, Repo: true}
}

// CheckAgent reports why the agent cannot be uninstalled: ErrInsideRepo for a
// file of a tracked repo's checkout, and unless force is set ErrDirty or a
// *StatusError for a repo.
func CheckAgent(a Agent, sourceDir string, force bool) error {
	if a.Gone {
		if _, err := os.Lstat(a.File); !os.IsNotExist(err) {
			return fmt.Errorf("%s is back; run the command again", a.Name)
		}
		return nil
	}
	if a.Repo {
		if err := checkMoveOut(a.item(), Options{SourceDir: sourceDir}); err != nil || force {
			return err
		}
		return checkDirty(a.File)
	}
	if rel, err := filepath.Rel(sourceDir, a.File); err == nil {
		repo, inside := install.TrackedAncestor(sourceDir, filepath.ToSlash(rel), nil)
		if inside && install.IsAgentCheckout(filepath.Join(sourceDir, filepath.FromSlash(repo))) {
			return ErrInsideRepo
		}
	}
	return nil
}

// Agents moves each agent file, with its legacy sidecar, or tracked repo to the
// agent trash and removes its metadata entry, a repo's .gitignore line and the
// folders it leaves empty. errs holds one entry per agent in input order. store
// may be nil; it is saved to sourceDir when anything was removed. saveErr is
// what failed after items were already removed.
func Agents(agents []Agent, sourceDir, trashDir string, store *install.MetadataStore, force bool) (errs []error, saveErr error) {
	errs = make([]error, len(agents))
	removed := false
	var gitignore []string
	forget := func(name string, repo bool) {
		if repo {
			if store != nil {
				store.RemoveByNames(map[string]bool{name: true})
			}
			gitignore = append(gitignore, name)
		} else if store != nil {
			// An agent owns no folder: foo/bar is another agent than foo.
			for _, key := range store.List() {
				if filepath.ToSlash(install.KeyToRelPath(key, store.Get(key))) == name {
					store.Remove(key)
				}
			}
			delete(store.AuditAccepted, name+".md")
		}
		removed = true
	}
	for i, a := range agents {
		if errs[i] = CheckAgent(a, sourceDir, force); errs[i] != nil {
			continue
		}
		if a.Gone {
			forget(a.Name, a.Repo)
			continue
		}
		// The record of an agent moved by hand stays under its old name, where it
		// would bring the agent back. It goes to the trash with the agent.
		var old string
		if store != nil {
			if old = store.MovedAgentRecord(sourceDir, a.Name, a.Repo); old != "" {
				store.MoveAgentRecord(old, a.Name)
			}
		}
		if a.Repo {
			records := store
			if records == nil {
				records = install.NewMetadataStore()
			}
			// CheckAgent already refused or waived a dirty repo.
			if errs[i] = moveOut(a.item(), Options{SourceDir: sourceDir, TrashDir: trashDir, Store: records, Force: true, agentRepo: true}); errs[i] == nil {
				forget(a.Name, true)
				if old != "" {
					gitignore = append(gitignore, old)
				}
			}
		} else {
			errs[i] = trashAgentFile(a, sourceDir, trashDir, store)
		}
		if errs[i] == nil {
			removed = true
		} else if old != "" {
			store.MoveAgentRecord(a.Name, old)
		}
	}
	if len(gitignore) > 0 {
		_, err := install.RemoveFromGitIgnoreBatch(sourceDir, gitignore)
		saveErr = errors.Join(saveErr, err)
	}
	if removed && store != nil {
		saveErr = errors.Join(saveErr, store.Save(sourceDir))
	}
	for i, a := range agents {
		if a.Gone && errs[i] == nil {
			errs[i] = saveErr // its record was all there was to remove
		}
	}
	return errs, saveErr
}

func trashAgentFile(a Agent, sourceDir, trashDir string, store *install.MetadataStore) error {
	sidecar := filepath.Join(filepath.Dir(a.File), filepath.Base(a.Name)+install.MetaFileName)
	saved := install.NewMetadataStore()
	var file string // the agent's key for accepted findings, which keeps ".md"
	if store != nil {
		if store.Has(a.Name) {
			saved.Set(a.Name, store.Get(a.Name))
		}
		if rel, err := filepath.Rel(sourceDir, a.File); err == nil {
			file = filepath.ToSlash(rel)
			saved.AcceptFindings(file, store.AuditAccepted[file])
		}
	}
	trashPath, err := trash.MoveAgentToTrash(a.File, sidecar, a.Name, trashDir)
	if err != nil {
		return err
	}
	if err := saveMetadata(trashPath, trashedMetadata{MetadataStore: *saved}); err != nil {
		return err
	}
	sourcefs.RemoveEmptyParents(sourceDir, a.File)
	if store != nil {
		store.Remove(a.Name)
		delete(store.AuditAccepted, file)
	}
	return nil
}

// Restore moves a trashed skill, folder or tracked repo back into destDir and
// records again what its uninstall removed from the store. store may be nil;
// it is then loaded from destDir.
func Restore(entry *trash.TrashEntry, destDir string, follow *sourcewalk.Follow, store *install.MetadataStore) error {
	if err := trash.Restore(entry, destDir, follow); err != nil {
		return err
	}
	return restoreMetadata(entry.Path, destDir, store)
}

// IgnoreRestoredRepos adds the .gitignore lines of the tracked repos restored
// at name back to the global source, where uninstall removed them. Without
// them the next push commits each repo as an empty submodule. A project's lines
// come back when its config is reconciled.
func IgnoreRestoredRepos(sourceDir, name string) error {
	if trash.IsPluginCopy(name) {
		return nil // not in the source
	}
	dest := filepath.Join(sourceDir, filepath.FromSlash(name))
	if utils.IsSymlinkOrJunction(dest) {
		return nil
	}
	var repos []string
	if utils.IsTrackedRepoDir(path.Base(name)) && install.IsGitRepo(dest) {
		repos = []string{name}
	} else {
		inside, err := install.AllTrackedRepos(dest)
		if err != nil {
			return fmt.Errorf("restored but failed to look for tracked repos: %w", err)
		}
		for _, rel := range inside {
			repos = append(repos, path.Join(name, filepath.ToSlash(rel)))
		}
	}
	if len(repos) == 0 {
		return nil
	}
	if err := install.UpdateGitIgnoreBatch(sourceDir, repos); err != nil {
		return fmt.Errorf("restored but failed to update .gitignore: %w", err)
	}
	return nil
}

// RestoreAgent is Restore for a trashed agent or tracked agent repo.
func RestoreAgent(entry *trash.TrashEntry, destDir string, store *install.MetadataStore) error {
	if utils.IsTrackedRepoDir(path.Base(entry.Name)) && install.IsGitRepo(entry.Path) {
		// A skill repo from a source folder named "agents" lands among the
		// trashed agents, with its record if it had one. An agent repo can have
		// lost its agents upstream, so what it holds decides only without a mark.
		saved := readTrashedMetadata(entry)
		if !saved.AgentRepo && (saved.Has("agents/"+entry.Name) || install.HoldsOnlySkills(entry.Path)) {
			return fmt.Errorf("'%s' holds skills, not agents; copy it back by hand from %s", entry.Name, entry.Path)
		}
		if err := Restore(entry, destDir, nil, store); err != nil {
			return err
		}
		return IgnoreRestoredRepos(destDir, entry.Name)
	}
	if err := trash.RestoreAgent(entry, destDir); err != nil {
		return err
	}
	return restoreMetadata(entry.Path, destDir, store)
}

// trashedMetadata is the file kept beside a trashed item for its restore.
type trashedMetadata struct {
	install.MetadataStore
	AgentRepo bool `json:"agent_repo,omitempty"` // uninstalled as a tracked agent repo
}

// readTrashedMetadata returns what is known of entry, which may be nothing;
// restoreMetadata reports a file that it cannot read.
func readTrashedMetadata(entry *trash.TrashEntry) (saved trashedMetadata) {
	if data, err := os.ReadFile(trash.MetadataFile(entry.Path)); err == nil {
		_ = json.Unmarshal(data, &saved)
	}
	return saved
}

func saveMetadata(trashPath string, saved trashedMetadata) error {
	if saved.IsEmpty() && !saved.AgentRepo {
		return nil
	}
	data, err := json.Marshal(saved)
	if err != nil {
		return err
	}
	if err := os.WriteFile(trash.MetadataFile(trashPath), data, 0o644); err != nil {
		return fmt.Errorf("moved to trash but failed to save its metadata: %w", err)
	}
	return nil
}

func restoreMetadata(trashPath, sourceDir string, store *install.MetadataStore) error {
	file := trash.MetadataFile(trashPath)
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil // trashed as a local item or before metadata was kept
	}
	if err != nil {
		return fmt.Errorf("restored but failed to read its metadata: %w", err)
	}
	var saved install.MetadataStore
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("restored but failed to parse its metadata: %w", err)
	}
	if !saved.IsEmpty() { // it can be just the mark of an agent repo
		if store == nil {
			if store, err = install.LoadMetadata(sourceDir); err != nil {
				return fmt.Errorf("restored but failed to load metadata: %w", err)
			}
		}
		// Restoring files does not reselect them in the plugin. Stale ownership
		// would let the next bundle update trash the restored skills again.
		for _, entry := range saved.Entries {
			if entry != nil && entry.Bundle != "" {
				entry.Release()
			}
		}
		store.Merge(&saved)
		if err := store.Save(sourceDir); err != nil {
			return fmt.Errorf("restored but failed to save its metadata: %w", err)
		}
	}
	return os.Remove(file)
}
