package sync

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"skillshare/internal/sourcefs"
)

// Managed content block markers. prepend and append write the source file's
// content between them, for tools that do not follow @path lines. The source
// is named so several extras can share one target file, and the hash tells a
// hand edit from a source update.
const contentBlockEnd = "<!-- /skillshare:extra -->"

var contentBlockBeginRe = regexp.MustCompile(`^<!-- skillshare:extra src="([^"]+)" sha256=([0-9a-f]{16}) -->$`)

func contentBlockBegin(src, body string) string {
	return fmt.Sprintf(`<!-- skillshare:extra src="%s" sha256=%s -->`, filepath.ToSlash(src), contentBlockHash(body))
}

func contentBlockHash(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])[:16]
}

// isContentBlockMode reports a mode that keeps a managed content block.
func isContentBlockMode(mode string) bool { return mode == "prepend" || mode == "append" }

// contentBlock is one parsed block: its line range [start, end] and body.
type contentBlock struct {
	src, hash  string
	start, end int
	body       string
}

func (b contentBlock) sourcePath(target string) string {
	name := filepath.FromSlash(b.src)
	if !filepath.IsAbs(name) {
		return filepath.Join(filepath.Dir(target), name)
	}
	return name
}

func (b contentBlock) edited() bool {
	return contentBlockHash(b.body) != b.hash
}

// parseContentBlocks finds managed blocks outside Markdown code: fenced
// blocks and lines indented four or more spaces are examples, not markers. Any
// marker problem makes the whole file malformed, so nothing in it is rewritten.
func parseContentBlocks(lines []string) ([]contentBlock, bool) {
	var out []contentBlock
	var open *contentBlock
	fenceChar, fenceLen := byte(0), 0
	for i, raw := range lines {
		raw = strings.TrimSuffix(raw, "\r")
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		line := strings.TrimSpace(raw)
		// Fences are tracked inside a block too: a source may quote a marker in an example.
		if indent < 4 && !strings.HasPrefix(raw, "\t") {
			if c, n := fenceRun(line); n >= 3 {
				switch {
				case fenceLen == 0:
					fenceChar, fenceLen = c, n
					continue
				case c == fenceChar && n >= fenceLen && strings.TrimLeft(line, string(c)) == "":
					fenceChar, fenceLen = 0, 0
					continue
				}
			}
		}
		// Inside a fence a marker is text, except the end marker of an open block
		// whose source left that fence open: the body so far matches the hash the
		// block was written with, or (an edited block) the fence never closes.
		if fenceLen > 0 && open != nil && line == contentBlockEnd &&
			(contentBlockHash(blockBodyOf(lines[open.start+1:i])) == open.hash || !fenceCloses(lines[i+1:], fenceChar, fenceLen)) {
			fenceChar, fenceLen = 0, 0
		}
		if fenceLen > 0 || indent >= 4 || strings.HasPrefix(raw, "\t") {
			continue
		}
		switch {
		case line == contentBlockEnd:
			if open == nil {
				return nil, false
			}
			open.end = i
			open.body = blockBodyOf(lines[open.start+1 : i])
			out = append(out, *open)
			open = nil
		case strings.HasPrefix(line, "<!-- skillshare:extra "):
			m := contentBlockBeginRe.FindStringSubmatch(line)
			if m == nil || open != nil {
				return nil, false
			}
			open = &contentBlock{src: m[1], start: i, hash: m[2]}
		}
	}
	return out, open == nil
}

// SplitContentBlocks separates a target's own lines from embedded copies
// for inspection. The returned source names are labels, never paths to open.
func SplitContentBlocks(target, content string) (string, map[string]string, bool) {
	lines := strings.Split(content, "\n")
	blocks, ok := parseContentBlocks(lines)
	if !ok {
		return "", nil, false
	}
	copies := make(map[string]string, len(blocks))
	for _, block := range blocks {
		name := block.sourcePath(target)
		if _, exists := copies[name]; exists {
			return "", nil, false
		}
		copies[name] = block.body
		clear(lines[block.start : block.end+1])
	}
	return strings.Join(lines, "\n"), copies, true
}

// blockBodyOf joins the lines between a block's markers as its body.
func blockBodyOf(lines []string) string {
	body := make([]string, len(lines))
	for i, l := range lines {
		body[i] = strings.TrimSuffix(l, "\r")
	}
	return strings.Join(body, "\n")
}

// endsInOpenFence reports whether content leaves a Markdown code fence open, so
// a block appended after it would be read as part of that code.
func endsInOpenFence(content string) bool {
	fenceChar, fenceLen := byte(0), 0
	for _, raw := range strings.Split(content, "\n") {
		raw = strings.TrimSuffix(raw, "\r")
		if len(raw)-len(strings.TrimLeft(raw, " ")) >= 4 || strings.HasPrefix(raw, "\t") {
			continue
		}
		line := strings.TrimSpace(raw)
		c, n := fenceRun(line)
		switch {
		case n < 3:
		case fenceLen == 0:
			fenceChar, fenceLen = c, n
		case c == fenceChar && n >= fenceLen && strings.TrimLeft(line, string(c)) == "":
			fenceChar, fenceLen = 0, 0
		}
	}
	return fenceLen > 0
}

// fenceCloses reports whether a fence of c repeated at least n times is closed
// somewhere in lines.
func fenceCloses(lines []string, c byte, n int) bool {
	for _, raw := range lines {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if fc, fn := fenceRun(line); fc == c && fn >= n && strings.TrimLeft(line, string(c)) == "" {
			return true
		}
	}
	return false
}

// fenceRun returns the fence character and run length a line starts with.
func fenceRun(line string) (byte, int) {
	if line == "" || (line[0] != '`' && line[0] != '~') {
		return 0, 0
	}
	n := len(line) - len(strings.TrimLeft(line, line[:1]))
	if line[0] == '`' && strings.Contains(line[n:], "`") {
		return 0, 0 // a backtick fence's info string cannot contain backticks
	}
	return line[0], n
}

// blockSrc is the source name written into the block: the same path the
// import line would use, so the two modes name a source alike.
func (f ExtraFile) blockSrc() string {
	return filepath.ToSlash(f.importPath())
}

// ownsContentBlock matches a block written for this source by either of the
// names importPath can produce.
func (f ExtraFile) ownsContentBlock(b contentBlock) bool {
	if f.matchesBlockSource(b) {
		return true
	}
	old := f.beforeMove()
	return old.Source != "" && old.matchesBlockSource(b)
}

func (f ExtraFile) matchesBlockSource(b contentBlock) bool {
	return b.src == filepath.ToSlash(f.Source) || b.src == f.relativeImportPath()
}

// blockBody is the source content as it is written between the markers,
// without trailing line breaks so the end marker always sits on its own line.
func (f ExtraFile) blockBody() (string, error) {
	data, err := os.ReadFile(f.Source)
	if err != nil {
		return "", fmt.Errorf("failed to read source: %w", err)
	}
	return strings.TrimRight(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"), nil
}

// Older versions could write a second block after a project move. Only
// discard the former block if it still contains exactly what we wrote.
func (f ExtraFile) removeDuplicateOldBlock(content string) string {
	old := f.beforeMove()
	if old.Source == "" {
		return content
	}
	blocks, ok := parseContentBlocks(strings.Split(content, "\n"))
	if !ok {
		return content
	}
	var current, uneditedOld bool
	for _, b := range blocks {
		if f.matchesBlockSource(b) {
			current = true
		}
		if old.matchesBlockSource(b) && !b.edited() {
			uneditedOld = true
		}
	}
	if current && uneditedOld {
		content, _ = old.removeContentBlock(content)
	}
	return content
}

// findContentBlock returns this source's block in lines. It fails on damaged
// markers and when the source has more than one block.
func (f ExtraFile) findContentBlock(lines []string) (*contentBlock, error) {
	blocks, ok := parseContentBlocks(lines)
	if !ok {
		return nil, fmt.Errorf("%s has a damaged managed block; restore or repair it before syncing", f.Target)
	}
	var found *contentBlock
	for i := range blocks {
		if !f.ownsContentBlock(blocks[i]) {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("%s holds the block of %s twice; remove one before syncing", f.Target, f.Source)
		}
		found = &blocks[i]
	}
	return found, nil
}

func renderContentBlock(src, body, eol string) string {
	lines := append([]string{contentBlockBegin(src, body)}, strings.Split(body, "\n")...)
	lines = append(lines, contentBlockEnd)
	return strings.Join(lines, eol) + eol
}

// syncExtraBlock writes the source's content into the target's managed block:
// inserted at the top (prepend) or bottom (append) when absent, replaced in
// place when the source changed. Content outside the block is kept byte for
// byte. A block edited by hand is refused.
func syncExtraBlock(f ExtraFile, dryRun bool) (*ExtraResult, error) {
	return applyExtraBlock(f, dryRun, false)
}

func (f ExtraFile) editedBlockError() error {
	return fmt.Errorf("the managed block of %s in %s was edited by hand; copy the edit into the source to keep it, then remove the block and sync again", f.Source, f.Target)
}

// applyExtraBlock is syncExtraBlock; with overwriteEdited a hand-edited block
// is rewritten from the source instead of refused.
func applyExtraBlock(f ExtraFile, dryRun, overwriteEdited bool) (*ExtraResult, error) {
	result := &ExtraResult{Synced: 1}
	body, err := f.blockBody()
	if err != nil {
		return nil, err
	}
	attached := extraAttached(f.Target)

	// A link to the source is left over from symlink mode; writing through it
	// would edit the source, so it is replaced by a new file.
	ourLink := f.ownsFileLink()
	var data []byte
	if dryRun && f.previewBase != nil {
		data, ourLink, attached = []byte(*f.previewBase), false, false
	} else if ourLink {
		data = []byte(extraRestoreBase(f.Target))
	} else {
		data, err = os.ReadFile(f.Target)
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to read target: %w", err)
		}
	}
	exists := ourLink || err == nil
	content := string(data)

	// A whole-file copy is left over from copy mode: unedited when it is what
	// skillshare wrote or the source itself; edited when a written record remains.
	// Either way the file is rebuilt from the attach-time base, as import does.
	var leftoverCopy, editedCopy bool
	if !ourLink && exists && attached {
		src, _ := os.ReadFile(f.Source)
		rest, _ := splitImportBlock(content)
		leftoverCopy = isOurExtraCopy(f.Target) || rest == string(src)
		editedCopy = !leftoverCopy && hasExtraWritten(f.Target)
	}
	if leftoverCopy || editedCopy {
		_, others := splitImportBlock(content)
		content = extraRestoreBase(f.Target)
		for _, line := range others {
			content, _ = addImportLine(content, line)
		}
	}
	if editedCopy {
		warning := replacementWarning(f.Target, dryRun)
		result.addFileWarning(warning.Code, warning.Message, warning.Params)
	}
	// This extra's own @ line is left over from import mode; the block takes its place.
	beforeCleanup := content
	content, _ = f.removeImport(content)
	content = f.removeDuplicateOldBlock(content)

	eol := "\n"
	if strings.Contains(content, "\r\n") {
		eol = "\r\n"
	}
	lines := strings.Split(content, "\n")
	found, err := f.findContentBlock(lines)
	if err != nil {
		return nil, err
	}
	// A block left where the other mode put it is moved: taken out here and
	// inserted afresh below. A hand-edited one is refused first, as usual.
	if found != nil && (overwriteEdited || !found.edited()) && !f.blockInPlace(found, lines) {
		content, _ = f.removeContentBlock(content)
		lines = strings.Split(content, "\n")
		found = nil
	}

	var updated string
	switch {
	case found == nil:
		block := renderContentBlock(f.blockSrc(), body, eol)
		switch {
		case content == "":
			updated = block
		case f.Mode == "prepend":
			updated = block + eol + content
		default:
			if endsInOpenFence(content) {
				return nil, fmt.Errorf("%s ends inside an open code fence; close it before appending %s, or the block would read as code", f.Target, f.Source)
			}
			if !strings.HasSuffix(content, "\n") {
				// Keep the final newline convention on the whole file so detach
				// can remove just the separator we add to an unterminated line.
				content += eol
				block = strings.TrimSuffix(block, eol)
			}
			updated = content + eol + block
		}
	case found.edited() && !overwriteEdited:
		return nil, f.editedBlockError()
	case content == beforeCleanup && f.matchesBlockSource(*found) && found.body == body && !found.edited():
		if !dryRun && f.previousBlockMode() == "" {
			return result, f.rememberBlockMode()
		}
		return result, nil
	default:
		rendered := renderContentBlock(f.blockSrc(), body, eol)
		if found.end == len(lines)-1 {
			rendered = strings.TrimSuffix(rendered, eol)
		}
		block := strings.Split(strings.TrimSuffix(rendered, "\n"), "\n")
		next := append(append(append([]string{}, lines[:found.start]...), block...), lines[found.end+1:]...)
		updated = strings.Join(next, "\n")
	}
	// Read the result back: a source line that reads as a marker would end the
	// block early and leave the file damaged for every later sync.
	if back, err := f.findContentBlock(strings.Split(updated, "\n")); err != nil || back == nil || back.body != body {
		return nil, fmt.Errorf("%s has lines that read as skillshare block markers; change them before syncing it as a block", f.Source)
	}
	if dryRun {
		result.planned = &updated
		return result, nil
	}

	if editedCopy {
		if err := backupExtraDrift(f.Target, DriftReasonMode); err != nil {
			return nil, err
		}
	}
	if ourLink {
		if err := os.Remove(f.Target); err != nil {
			return nil, fmt.Errorf("failed to remove leftover symlink: %w", err)
		}
	}
	perm := os.FileMode(0644)
	if info, statErr := os.Stat(f.Target); statErr == nil {
		perm = info.Mode().Perm()
	}
	if err := makeTargetDir(filepath.Dir(f.Target)); err != nil {
		return nil, fmt.Errorf("failed to create parent dir: %w", err)
	}
	if err := os.WriteFile(f.Target, []byte(updated), perm); err != nil {
		return nil, fmt.Errorf("failed to write target: %w", err)
	}
	clearExtraWritten(f.Target)
	if (!exists || ourLink) && !attached {
		if err := markExtraCreated(f.Target); err != nil {
			return nil, fmt.Errorf("failed to record created file: %w", err)
		}
	}
	return result, f.rememberBlockMode()
}

// Sibling blocks alone cannot tell us which side a block used to occupy.
// Keep the last placement per source and target without changing the markers.
func (f ExtraFile) blockModeRecord() string {
	return fmt.Sprintf("placement-%x", sha256.Sum256([]byte(filepath.Clean(f.Source))))
}

func (f ExtraFile) previousBlockMode() string {
	data, _ := os.ReadFile(filepath.Join(extraBackupDir(f.Target), f.blockModeRecord()))
	return string(data)
}

func (f ExtraFile) rememberBlockMode() error {
	dir, err := sourcefs.Create(extraBackupDir(f.Target))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.WriteFileAtomic(f.blockModeRecord(), []byte(f.Mode), 0600)
}

func (f ExtraFile) forgetBlockMode() {
	if dir, err := sourcefs.Open(extraBackupDir(f.Target)); err == nil {
		defer dir.Close()
		_ = dir.Remove(f.blockModeRecord())
	}
}

// blockInPlace reports whether b sits where f.Mode puts a block: nothing but
// blank lines and other managed blocks before it (prepend) or after it
// (append). Sibling blocks on the same side keep their order.
func (f ExtraFile) blockInPlace(b *contentBlock, lines []string) bool {
	previous := f.previousBlockMode()
	if isContentBlockMode(previous) && previous != f.Mode {
		return false
	}
	managed := make([]bool, len(lines))
	if begin, end := findImportBlock(lines); begin >= 0 && f.Mode == "prepend" {
		for i := begin; i <= end; i++ {
			managed[i] = true
		}
	}
	blocks, _ := parseContentBlocks(lines)
	for _, o := range blocks {
		// On upgrade, only a known opposite-side sibling proves a block
		// is misplaced. Unknown siblings keep their relative order.
		if previous == "" && (f.Mode == "prepend" && o.end < b.start || f.Mode == "append" && o.start > b.end) {
			sibling := ExtraFile{Target: f.Target, Source: o.sourcePath(f.Target)}
			if side := sibling.previousBlockMode(); isContentBlockMode(side) && side != f.Mode {
				return false
			}
		}
		for i := o.start; i <= o.end; i++ {
			managed[i] = true
		}
	}
	from, to := 0, b.start
	if f.Mode == "append" {
		from, to = b.end+1, len(lines)
	}
	for i := from; i < to; i++ {
		if !managed[i] && strings.TrimSpace(lines[i]) != "" {
			return false
		}
	}
	return true
}

// extraBlockStatus reports synced, modified (edited by hand) or drift for a
// content block target that exists.
func extraBlockStatus(f ExtraFile) string {
	data, err := os.ReadFile(f.Target)
	if err != nil || f.isOurLink() {
		return "drift"
	}
	found, err := f.findContentBlock(strings.Split(string(data), "\n"))
	if err != nil || found == nil {
		return "drift"
	}
	if found.edited() {
		return "modified"
	}
	if body, err := f.blockBody(); err == nil && body == found.body && f.matchesBlockSource(*found) && f.blockInPlace(found, strings.Split(string(data), "\n")) {
		return "synced"
	}
	return "drift"
}

// collectExtraBlock resolves a "modified" block target by keeping the edit: the
// block's body becomes the source (the old source is backed up), then the
// block is rewritten so its hash matches again. The rest of the target file is
// not touched.
func collectExtraBlock(f ExtraFile) error {
	data, err := os.ReadFile(f.Target)
	if err != nil {
		return fmt.Errorf("failed to read target: %w", err)
	}
	found, err := f.findContentBlock(strings.Split(string(data), "\n"))
	if err != nil {
		return err
	}
	if found == nil {
		return fmt.Errorf("%s has no managed block of %s to collect", f.Target, f.Source)
	}
	body := []byte(found.body + "\n")
	perm := os.FileMode(0644)
	if info, statErr := os.Stat(f.Source); statErr == nil {
		existing, _ := os.ReadFile(f.Source)
		if !bytes.Equal(existing, body) {
			if err := backupExtraFile(f.Source, BackupReasonCollect); err != nil {
				return err
			}
		}
		perm = info.Mode().Perm()
	}
	if err := os.WriteFile(f.Source, body, perm); err != nil {
		return fmt.Errorf("failed to write source: %w", err)
	}
	_, err = applyExtraBlock(f, false, true)
	return err
}

// reapplyExtraBlock resolves a "modified" block target by keeping the source:
// the edited file is kept as a drift backup, then the block is rewritten.
func reapplyExtraBlock(f ExtraFile) error {
	if err := backupExtraDrift(f.Target, DriftReasonOverwrite); err != nil {
		return err
	}
	_, err := applyExtraBlock(f, false, true)
	return err
}

// removeContentBlock returns content without this source's block and the
// blank line that separates it from the rest, and whether anything was removed.
func (f ExtraFile) removeContentBlock(content string) (string, bool) {
	lines := strings.Split(content, "\n")
	found, err := f.findContentBlock(lines)
	if err != nil || found == nil {
		return content, false
	}
	start, end := found.start, found.end+1
	switch {
	case end < len(lines)-1 && strings.TrimSpace(lines[end]) == "":
		end++ // prepend: the blank line after the block
	case start > 0 && strings.TrimSpace(lines[start-1]) == "":
		start-- // append: the blank line before it
		if end == len(lines) && start > 0 {
			return strings.TrimSuffix(strings.Join(lines[:start], "\n"), "\r"), true
		}
	}
	return strings.Join(append(append([]string{}, lines[:start]...), lines[end:]...), "\n"), true
}

// restoreExtraBlock removes this source's block when the target is detached.
// A file skillshare created is deleted once nothing else is left in it.
func restoreExtraBlock(f ExtraFile) (bool, error) {
	data, err := os.ReadFile(f.Target)
	if os.IsNotExist(err) {
		clearExtraAttach(f.Target)
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to read target: %w", err)
	}
	content := f.removeDuplicateOldBlock(string(data))
	found, err := f.findContentBlock(strings.Split(content, "\n"))
	if err != nil {
		return false, err // a damaged block stays configured until it is repaired, so it can still be removed
	}
	if found == nil {
		return false, nil
	}
	// A hand-edited block is kept as a drift backup, as an edited copy or link would be.
	if found.edited() {
		if err := backupExtraDrift(f.Target, DriftReasonRestore); err != nil {
			return false, err
		}
	}
	updated, _ := f.removeContentBlock(content)
	updated, err = f.restoreMoved(updated)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(updated) == "" && extraAttached(f.Target) {
		if err := os.Remove(f.Target); err != nil {
			return false, fmt.Errorf("failed to remove target: %w", err)
		}
		return true, putBackExtraRestorePoint(f.Target)
	}
	info, err := os.Stat(f.Target)
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(f.Target, []byte(updated), info.Mode().Perm()); err != nil {
		return false, fmt.Errorf("failed to write target: %w", err)
	}
	// What is left is the user's own file once no managed part remains; a
	// later attach must take its restore point from that, not from this one.
	blocks, _ := parseContentBlocks(strings.Split(updated, "\n"))
	if _, imports := splitImportBlock(updated); len(blocks) == 0 && len(imports) == 0 {
		clearExtraAttach(f.Target)
	}
	return true, nil
}
