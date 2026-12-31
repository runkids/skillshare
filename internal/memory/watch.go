package memory

import (
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"
	"unicode/utf8"
)

type sourceWatch struct {
	note, target string
	line         int
	saved        time.Time
}

// watches lists the project files a note asks to be compared with. Neither
// sources nor ordinary links are permission to inspect a file.
func watches(n Note) []sourceWatch {
	if n.Metadata == nil || n.Archived != "" {
		return nil
	}
	saved, _ := time.Parse(time.RFC3339Nano, n.ModifiedAt)
	var found []sourceWatch
	for _, entry := range n.Metadata.watch {
		found = append(found, sourceWatch{n.Path, entry.target, entry.line, saved})
	}
	return found
}

func validWatch(target string) bool {
	file, heading, hasHeading := strings.Cut(target, "#")
	if !fs.ValidPath(file) || strings.HasPrefix(file, ".") || strings.Contains(file, "/.") || strings.ContainsAny(file, "\\:\x00") {
		return false
	}
	return !hasHeading || heading != "" && strings.EqualFold(path.Ext(file), ".md")
}

type sourceState struct {
	modified     time.Time
	headings     map[string]bool
	headingsRead bool
}

// Resolve within the selected project, never the process working directory.
// Do not follow links, even links whose destination is in the project.
func inspectSource(root *os.Root, file string, checkHeadings bool) sourceState {
	if root == nil {
		return sourceState{}
	}
	var info os.FileInfo
	var err error
	for i := 0; i <= len(file); i++ {
		if i != len(file) && file[i] != '/' {
			continue
		}
		info, err = root.Lstat(file[:i])
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return sourceState{}
		}
	}
	if !info.Mode().IsRegular() {
		return sourceState{}
	}
	state := sourceState{modified: info.ModTime()}
	if !checkHeadings {
		return state
	}
	// Cache even a failed read, but only report a missing heading after parsing the file.
	state.headings = map[string]bool{}
	if info.Size() > MaxNoteBytes {
		return state
	}
	f, err := root.Open(file)
	if err != nil {
		return state
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxNoteBytes+1))
	if err != nil || len(data) > MaxNoteBytes || !utf8.Valid(data) {
		return state
	}
	state.headingsRead = true
	_, text, _ := parseMeta(string(data))
	for _, section := range markdownSections(string(data[text:]), 6) {
		state.headings[section.Heading] = true
	}
	return state
}

func checkSources(project string, watches []sourceWatch, catalog noteCatalog) []Finding {
	if project == "" || len(watches) == 0 {
		return nil
	}
	root, err := os.OpenRoot(project)
	if err == nil {
		defer root.Close()
	}
	files := map[string]sourceState{}
	var findings []Finding
	for _, w := range watches {
		if catalog.targets[w.note] != "" {
			continue
		}
		file, heading, hasHeading := strings.Cut(w.target, "#")
		state, ok := files[file]
		if !ok || hasHeading && state.headings == nil && !state.modified.IsZero() {
			state = inspectSource(root, file, hasHeading)
			files[file] = state
		}
		f := Finding{Path: w.note, Paths: []string{w.note}, Start: w.line, Target: w.target}
		switch {
		case state.modified.IsZero() || hasHeading && !state.headingsRead:
			f.Code, f.Reason = "source_missing", "file_unavailable"
			f.Detail = "Cannot check the referenced file: " + w.target
		case hasHeading && !state.headings[heading]:
			f.Code, f.Reason = "source_missing", "heading_missing"
			f.Detail = "Heading not found in " + file + ": " + heading
		case state.modified.After(w.saved):
			f.Code = "source_changed"
			f.Detail = "Source file is newer than the note: " + w.target + ". Check whether the advice still applies."
		default:
			continue
		}
		findings = append(findings, f)
	}
	return findings
}
