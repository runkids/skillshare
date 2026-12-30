package mcp

import (
	"strings"

	"skillshare/internal/install"
	"skillshare/internal/textdiff"
)

// EntryChanges diffs each server entry the plan writes into the file at path,
// one change per entry, with credentials hidden. Nothing else in the file is
// shown. project picks Claude Code's off list for that project, which shares
// ~/.claude.json with the user-scope servers; empty picks the servers.
func (p *Plan) EntryChanges(path, project string) []install.FileChange {
	out := []install.FileChange{}
	for _, f := range p.files {
		off := strings.HasPrefix(f.target, claudeOffPrefix)
		if f.path != path || len(f.changes) == 0 || off != (project != "") || off && f.target != claudeOffPrefix+project && f.target != claudeOffPrefix+claudeProjectRoot(project) {
			continue
		}
		before, err := ParseNative(f.target, f.before)
		if err != nil {
			continue
		}
		after, err := ParseNative(f.target, f.after)
		if err != nil {
			continue
		}
		for _, name := range sortedKeys(f.changes) {
			if scope := f.switchRoots[name]; scope != "" && scope != project {
				continue
			}
			old, next := before.Entries[name], after.Entries[name]
			status := "modified"
			switch {
			case old == nil && next == nil:
				continue
			case old == nil:
				status = "added"
			case next == nil:
				status = "deleted"
			}
			out = append(out, install.FileChange{Path: name, Status: status, Diff: textdiff.Values(nilIfEmpty(old), nilIfEmpty(next))})
		}
	}
	return out
}

// nilIfEmpty keeps a missing entry from rendering as an empty object.
func nilIfEmpty(entry map[string]any) any {
	if entry == nil {
		return nil
	}
	return entry
}
