package install

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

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
	inheritGroup(temp, filepath.Dir(dest))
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

// unrecordedError refuses a folder that no install record accounts for.
type unrecordedError struct{ error }

// unrecordedConflict returns the refusal of a folder without a record when an
// install of the same skill may still give it one, and nil when conflict stands.
// A folder installed from itself has no source to record.
func (o InstallOptions) unrecordedConflict(destPath, from string, conflict error) error {
	var unrecorded unrecordedError
	if o.NoMetadata || sameDir(from, destPath) || !spelledOnDisk(o.SourceDir, destPath) || o.AuditAcceptPath != "" || !errors.As(conflict, &unrecorded) || o.checkReplacement(destPath) != nil {
		return nil
	}
	return conflict
}

// sameSkillFolder reports whether an install left dir as it left staged, down to
// what file hashes leave out: an update replaces the whole folder once it has a
// record, so anything of the user's in it, such as a checkout, rules it out.
// Files the system adds, such as .DS_Store, do not count.
func sameSkillFolder(staged, dir string) bool {
	want, err := folderShape(staged)
	if err != nil {
		return false
	}
	have, err := folderShape(dir)
	if err != nil || !maps.Equal(want, have) {
		return false
	}
	wantHashes, err := ComputeFileHashes(staged)
	if err != nil {
		return false
	}
	haveHashes, err := ComputeFileHashes(dir)
	return err == nil && maps.Equal(wantHashes, haveHashes)
}

// folderShape lists dir and everything below it with its kind, permissions and
// link target. It reads no file that hashing would, since a pipe can block.
func folderShape(dir string) (map[string]string, error) {
	shape := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		mode := info.Mode()
		switch {
		case utils.IsLinkMode(path, mode):
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			shape[rel] = "link " + target
		case mode.IsRegular() && utils.IsOSMetadataFile(d.Name()):
		default:
			shape[rel] = (mode.Type() | mode.Perm()).String()
			if mode.IsRegular() && d.Name() == MetadataFileName { // hashing skips it
				hash, err := utils.FileHashFormatted(path)
				if err != nil {
					return err
				}
				shape[rel] += hash
			}
		}
		return nil
	})
	return shape, err
}

// spelledOnDisk reports whether path, below root, exists in that very spelling.
// Many disks also open it in another letter case, but a record under a name the
// folder does not have is lost.
func spelledOnDisk(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	for _, name := range strings.Split(rel, string(filepath.Separator)) {
		entries, err := os.ReadDir(root)
		if err != nil || !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == name }) {
			return false
		}
		root = filepath.Join(root, name)
	}
	return true
}
