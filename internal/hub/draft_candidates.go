package hub

import (
	"encoding/json"
	"path/filepath"
	"sort"

	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
)

// DraftCandidates offers installed skills without treating local relative paths
// as GitHub shorthand. Unknown origins stay local until the author supplies one.
func DraftCandidates(sourcePath string, walk ...sourcewalk.Options) ([]DraftEntry, error) {
	discovered, err := ssync.DiscoverSourceSkills(sourcePath, walk...)
	if err != nil {
		return nil, err
	}
	metadata := install.LoadMetadataOrNew(sourcePath)
	entries := make([]DraftEntry, 0, len(discovered))
	for _, skill := range discovered {
		data := make(map[string]json.RawMessage)
		setField(data, "name", filepath.Base(skill.SourcePath))
		setField(data, "source", skill.SourcePath)
		entry := metadata.GetByPath(skill.RelPath)
		selector := ""
		if entry == nil && skill.IsInRepo {
			for parent := filepath.Dir(skill.RelPath); parent != "."; parent = filepath.Dir(parent) {
				candidate := metadata.GetByPath(parent)
				if candidate == nil || !candidate.Tracked {
					continue
				}
				parsed, err := parseInstalled(candidate)
				if err == nil && parsed.Subdir == "" {
					entry = candidate
					relative, err := filepath.Rel(parent, skill.RelPath)
					if err == nil {
						selector = filepath.ToSlash(relative)
					}
				}
				break
			}
		}
		if entry != nil && entry.Source != "" && !isRelativeLocalSource(entry.Source) {
			setField(data, "source", installedSource(entry))
			if selector != "" {
				setField(data, "skill", selector)
			} else if parsed, err := parseInstalled(entry); err == nil && parsed.Subdir == "" && entry.Subdir != "" {
				setField(data, "skill", entry.Subdir)
			}
		}
		if desc, _ := readSkillDescription(skill.SourcePath); desc != "" {
			setField(data, "description", desc)
		}
		if tags := readSkillTags(skill.SourcePath); len(tags) > 0 {
			data["tags"], _ = json.Marshal(tags)
		}
		if SourceProblem(field(data, "source")) == "credentials" {
			setField(data, "source", "")
		}
		entries = append(entries, DraftEntry{ID: skill.RelPath, Data: data})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	return entries, nil
}

// parseInstalled parses the entry's source as it was installed, so a web URL
// whose ref contains "/" splits into ref and subdir as the install did.
func parseInstalled(entry *install.MetadataEntry) (*install.Source, error) {
	parsed, err := install.RecordedSource(entry, install.ParseOptions{})
	if err == nil && entry.Branch != "" {
		parsed.ApplyRecordedBranch(entry.Branch)
	}
	return parsed, err
}

// installedSource returns the entry's source pinned at the ref it was
// installed from, so the hub entry installs the same version. It holds no login:
// a hub is made to be shared.
func installedSource(entry *install.MetadataEntry) string {
	declared := *entry
	// Both, since a legacy source is repaired only when they name one repository.
	declared.Source, declared.RepoURL = install.DeclaredSource(entry.Source), install.DeclaredSource(entry.RepoURL)
	entry = &declared
	source := install.RecordedSourceString(entry, install.ParseOptions{})
	if entry.Branch == "" {
		return source
	}
	parsed, err := parseInstalled(entry)
	if err != nil {
		return source
	}
	if pinned, err := parsed.AtRef(entry.Branch); err == nil {
		return pinned
	}
	return source
}
