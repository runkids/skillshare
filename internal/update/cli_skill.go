package update

import (
	"fmt"
	"path/filepath"
	"strings"

	"skillshare/internal/clisource"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/trash"
)

// CLISkill is a skill in the source that a CLI on this machine provides, but
// that has no recorded source, so an update never reaches it.
type CLISkill struct {
	Path     string // relative to the source, with forward slashes
	Provider clisource.Provider
}

// Source is the source that keeps the skill up to date.
func (s CLISkill) Source() string {
	name := s.Path[strings.LastIndex(s.Path, "/")+1:]
	if s.Provider.Repo != "" {
		return s.Provider.Repo + "/" + name
	}
	return install.CommandSource(s.Provider.Command, name)
}

// FindCLISkills lists the skills in sourceDir that only need a source record.
func FindCLISkills(sourceDir string, store *install.MetadataStore, walk sourcewalk.Options) ([]CLISkill, error) {
	skills, _, err := ssync.DiscoverSourceSkillsLite(sourceDir, walk)
	if err != nil {
		return nil, err
	}
	installed := map[string]bool{}
	var found []CLISkill
	for _, skill := range skills {
		rel := filepath.ToSlash(skill.RelPath)
		provider, ok := clisource.ForSkill(rel[strings.LastIndex(rel, "/")+1:])
		if !ok || skill.IsInRepo {
			continue
		}
		if entry := store.GetByPath(rel); entry != nil && (entry.Source != "" || entry.Tracked || entry.Bundle != "") {
			continue
		}
		if _, seen := installed[provider.ID]; !seen {
			installed[provider.ID] = provider.Installed()
		}
		// A checkout the user links in is theirs to update.
		if installed[provider.ID] && install.FollowedCheckout(filepath.Join(sourceDir, skill.RelPath), walk.Follow) == "" {
			found = append(found, CLISkill{Path: rel, Provider: provider})
		}
	}
	return found, nil
}

// ReplaceSkill installs source over the skill at rel and records it, keeping
// the previous copy in trashDir. A failed or blocked install changes nothing.
func ReplaceSkill(rel, source, trashDir string, opts install.InstallOptions) (*install.InstallResult, error) {
	parsed, err := install.ParseSourceWithOptions(source, opts.ParseOptions)
	if err != nil {
		return nil, err
	}
	dest := filepath.Join(opts.SourceDir, filepath.FromSlash(rel))
	kept, err := trash.CopyToTrash(dest, rel, trashDir)
	if err != nil {
		return nil, fmt.Errorf("cannot keep a copy of %s: %w", rel, err)
	}
	opts.Force, opts.Update = true, false
	result, err := install.Install(parsed, dest, opts)
	if err != nil {
		_ = trash.Delete(kept) // the skill itself is still there
		return nil, err
	}
	return result, nil
}
