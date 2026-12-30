package install

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"skillshare/internal/sourcefs"
	"skillshare/internal/utils"
)

// placement builds a new skill outside the skills source and moves it in once
// its audit passed. A process that ends at any point, such as at the audit
// question, therefore leaves no unaudited skill for sync to deliver.
type placement struct {
	work string // where the skill is copied and audited
	dest string
	temp string // holds work; empty when the caller stages the install itself
	opts InstallOptions
}

// newPlacement starts a placement at dest. Discard it when done.
func newPlacement(dest string, opts InstallOptions) (*placement, error) {
	if opts.AuditAcceptPath != "" { // set by callers that stage
		return &placement{work: dest, dest: dest, opts: opts}, nil
	}
	temp, err := os.MkdirTemp("", "skillshare-install-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}
	return &placement{work: filepath.Join(temp, "skill"), dest: dest, temp: temp, opts: opts}, nil
}

func (p *placement) discard() {
	if p.temp != "" {
		cleanupTempRepo(p.temp)
	}
}

// audit checks the copied skill. A folder without a record that already stands
// at dest is refused first, unless it holds this very skill.
func (p *placement) audit(source *Source, result *InstallResult) error {
	if p.opts.unrecorded != nil && !sameSkillFolder(p.work, p.dest) {
		return p.opts.unrecorded
	}
	opts := p.opts
	opts.AuditAcceptRoot, opts.AuditAcceptPath = p.opts.auditAcceptTarget(p.dest)
	return auditInstalledSkill(p.work, source, result, opts)
}

// publish moves the audited skill to dest. The same skill without a record
// stays as it is: only its record is missing.
func (p *placement) publish() error {
	if p.temp == "" || p.opts.unrecorded != nil {
		return nil
	}
	if parent, err := filepath.Rel(p.opts.SourceDir, filepath.Dir(p.dest)); err != nil {
		return err
	} else if err := sourcefs.MkdirAllIn(p.opts.SourceDir, parent, p.opts.SourceFollow); err != nil {
		return fmt.Errorf("failed to create destination: %w", err)
	}
	return SwapStagedIntoSource(p.opts.SourceDir, p.work, p.dest, p.opts.SourceFollow)
}

func samePath(a, b string) bool {
	aInfo, aErr := os.Stat(a)
	bInfo, bErr := os.Stat(b)
	return aErr == nil && bErr == nil && os.SameFile(aInfo, bInfo)
}

// unrecordedError refuses a folder that no install record accounts for.
type unrecordedError struct{ error }

// unrecordedConflict returns the refusal of a folder without a record when an
// install of the same skill may still give it one, and nil when conflict stands.
// A folder installed from itself has no source to record.
func (o InstallOptions) unrecordedConflict(destPath, from string, conflict error) error {
	var unrecorded unrecordedError
	if o.NoMetadata || samePath(from, destPath) || o.AuditAcceptPath != "" || !errors.As(conflict, &unrecorded) || o.checkReplacement(destPath) != nil {
		return nil
	}
	return conflict
}

// sameSkillFolder reports whether an install left dir as it left staged. A
// checkout is the user's own: an install keeps no .git.
func sameSkillFolder(staged, dir string) bool {
	if IsGitRepo(dir) {
		return false
	}
	want, err := ComputeFileHashes(staged)
	if err != nil {
		return false
	}
	have, err := ComputeFileHashes(dir)
	if err != nil || !maps.Equal(want, have) {
		return false
	}
	wantLinks, err := folderLinks(staged)
	if err != nil {
		return false
	}
	haveLinks, err := folderLinks(dir)
	return err == nil && slices.Equal(wantLinks, haveLinks)
}

// folderLinks lists the links to folders below dir, which file hashes leave out.
func folderLinks(dir string) ([]string, error) {
	var links []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		info, err := d.Info()
		if err != nil || !utils.IsLinkMode(path, info.Mode()) {
			return err
		}
		if target, err := os.Stat(path); err == nil && target.IsDir() {
			rel, _ := filepath.Rel(dir, path)
			links = append(links, rel)
		}
		return nil
	})
	return links, err
}
