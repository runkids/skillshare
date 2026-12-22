package hooks

import (
	"path/filepath"
	"reflect"
	"sort"

	"skillshare/internal/install"
	"skillshare/internal/textdiff"
)

// FileChanges diffs what the plan writes into the file at path, with
// credentials hidden. A JSON hooks file shows one change per event it alters,
// and nothing else in the file; a whole file Skillshare writes shows as one.
// Git's hooks are not shown.
func (p *Plan) FileChanges(path string) []install.FileChange {
	out := []install.FileChange{}
	for _, f := range p.files {
		if f.path != path || f.target == "git" || !f.changed() {
			continue
		}
		if f.kind == kindJSON || f.target == "copilot" {
			out = append(out, eventChanges(hookEvents(f.target, f.before), hookEvents(f.target, f.after))...)
			continue
		}
		if f.kind == kindFile {
			status := "modified"
			switch {
			case !f.exists:
				status = "added"
			case f.remove:
				status = "deleted"
			}
			out = append(out, install.FileChange{Path: filepath.Base(f.path), Status: status, Diff: textdiff.Scrubbed(string(f.before), string(f.after))})
		}
	}
	return out
}

func hookEvents(target string, data []byte) map[string][]any {
	if len(data) == 0 {
		return nil
	}
	doc, err := parseNative(target, data)
	if err != nil {
		return nil
	}
	return doc.events
}

func eventChanges(before, after map[string][]any) []install.FileChange {
	names := make([]string, 0, len(before)+len(after))
	for name := range before {
		names = append(names, name)
	}
	for name := range after {
		if _, ok := before[name]; !ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	var out []install.FileChange
	for _, name := range names {
		old, had := before[name]
		next, has := after[name]
		if reflect.DeepEqual(old, next) {
			continue
		}
		var a, b any
		status := "modified"
		if had {
			a = old
		} else {
			status = "added"
		}
		if has {
			b = next
		} else {
			status = "deleted"
		}
		out = append(out, install.FileChange{Path: name, Status: status, Diff: textdiff.Values(a, b)})
	}
	return out
}
