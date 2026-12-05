package sync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/utils"
)

// ManifestFile is the filename for the sync manifest.
const ManifestFile = ".skillshare-manifest.json"

// manifestSymlink is the Managed value merge mode records for a link it made.
const manifestSymlink = "symlink"

// Manifest tracks which skills are managed by skillshare in a target directory.
// Used by both merge mode (values: "symlink") and copy mode (values: SHA-256 checksum).
type Manifest struct {
	Managed   map[string]string `json:"managed"`           // flatName → "symlink" (merge) or SHA-256 checksum (copy)
	Mtimes    map[string]int64  `json:"mtimes,omitempty"`  // flatName → source dir max mtime (UnixNano), copy mode only
	Sources   map[string]string `json:"sources,omitempty"` // output name → SHA-256 of the source it was converted from, extension outputs only
	Naming    map[string]string `json:"naming,omitempty"`  // entry name → target_naming that produced it, copy mode only
	Outputs   map[string]string `json:"outputs,omitempty"` // entry name → checksum of the written copy
	Origins   map[string]string `json:"origins,omitempty"` // entry name → source RelPath
	UpdatedAt time.Time         `json:"updated_at"`
}

// Records reports whether the manifest owns an entry.
func (m *Manifest) Records(name string) bool {
	if m == nil {
		return false
	}
	_, ok := m.Managed[name]
	return ok
}

// OwnsLink reports whether a link is managed or points into the source.
func (m *Manifest) OwnsLink(name, path, sourcePath string) bool {
	if m != nil && m.Managed[name] == manifestSymlink {
		return true
	}
	abs, err := filepath.Abs(sourcePath)
	return err == nil && linksIntoSource(path, abs)
}

// ReadManifest reads the manifest from a target directory.
// Returns an empty manifest if the file does not exist.
func ReadManifest(targetPath string) (*Manifest, error) {
	p := filepath.Join(targetPath, ManifestFile)
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return &Manifest{Managed: make(map[string]string), Mtimes: make(map[string]int64), Naming: make(map[string]string), Outputs: make(map[string]string), Origins: make(map[string]string)}, nil
		}
		return nil, err
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		// Corrupt manifest — treat as empty so next sync rebuilds it.
		return &Manifest{Managed: make(map[string]string), Mtimes: make(map[string]int64), Naming: make(map[string]string), Outputs: make(map[string]string), Origins: make(map[string]string)}, nil
	}
	if m.Managed == nil {
		m.Managed = make(map[string]string)
	}
	if m.Mtimes == nil {
		m.Mtimes = make(map[string]int64)
	}
	if m.Naming == nil {
		m.Naming = make(map[string]string)
	}
	if m.Outputs == nil {
		m.Outputs = make(map[string]string)
	}
	if m.Origins == nil {
		m.Origins = make(map[string]string)
	}
	return &m, nil
}

// Remove forgets every record of the entry name.
func (m *Manifest) Remove(name string) {
	delete(m.Managed, name)
	delete(m.Mtimes, name)
	delete(m.Naming, name)
	delete(m.Outputs, name)
	delete(m.Origins, name)
}

// CopyUnchanged reports whether a copy's source and mtime remain unchanged.
func (m *Manifest) CopyUnchanged(name, origin string, mtime int64) bool {
	if m == nil {
		return false
	}
	recorded := m.Origins[name]
	return m.Mtimes[name] > 0 && m.Mtimes[name] == mtime && (recorded == "" || recorded == origin)
}

// CopyToLinkReason is the diff reason for a copy-mode copy that merge sync replaces with a link.
const CopyToLinkReason = "copy mode copy (sync replaces with link)"

// CopySource supplies the original inputs needed to verify a legacy rewrite.
type CopySource struct {
	Path, OutputName string
	IgnorePatterns   []string
}

// CopyOutputFingerprint hashes the output using the standard ignored files.
func CopyOutputFingerprint(dir string) (string, error) {
	return DirChecksumWithIgnore(dir, DefaultFileIgnorePatterns())
}

// OwnsCopy reports whether dir still matches the recorded copy, failing closed
// when an older rewritten copy cannot be verified from its original source.
func (m *Manifest) OwnsCopy(name, dir string, args ...any) bool {
	var source []CopySource
	var patterns []string
	for _, arg := range args {
		switch v := arg.(type) {
		case CopySource:
			source = append(source, v)
		case []string:
			patterns = v
		}
	}
	if len(source) == 0 && patterns != nil {
		if m == nil || m.Managed[name] == manifestSymlink {
			return false
		}
		sum, err := DirChecksumWithIgnore(dir, copyHashPatterns(patterns))
		return err == nil && sum == m.Managed[name]
	}
	_, ok := m.verifiedCopyFingerprint(name, dir, source...)
	return ok
}

func (m *Manifest) verifiedCopyFingerprint(name, dir string, source ...CopySource) (string, bool) {
	if m == nil {
		return "", false
	}
	recorded, ok := m.Managed[name]
	if !ok || recorded == manifestSymlink {
		return "", false
	}
	sum, err := CopyOutputFingerprint(dir)
	if err != nil {
		return "", false
	}
	if output, ok := m.Outputs[name]; ok {
		return sum, sum == output
	}
	if (len(source) == 0 || source[0].OutputName == "") && sum == recorded {
		return sum, true
	}
	if len(source) == 0 || source[0].Path == "" || source[0].OutputName == "" {
		return "", false
	}
	input := source[0]
	ignore := input.IgnorePatterns
	if ignore == nil {
		ignore = DefaultFileIgnorePatterns()
	}
	sourceSum, err := DirChecksumWithIgnore(input.Path, ignore)
	if err != nil || sourceSum != recorded {
		return "", false
	}
	scratch, err := os.MkdirTemp("", "skillshare-copy-replay-*")
	if err != nil {
		return "", false
	}
	defer os.RemoveAll(scratch)
	replay := filepath.Join(scratch, "copy")
	if err := copySkillToTarget(input.Path, replay, input.OutputName, ignore); err != nil {
		return "", false
	}
	expected, err := CopyOutputFingerprint(replay)
	return sum, err == nil && sum == expected
}

func copyHashPatterns(ignorePatterns []string) []string {
	out := DefaultFileIgnorePatterns()
	for _, p := range ignorePatterns {
		if strings.HasPrefix(p, "!") {
			out = append(out, p)
		}
	}
	return out
}

// SkipsHidden reports whether a target scan should skip name. Hidden entries
// are skipped unless the manifest records them as managed (e.g. a source skill
// under ".system/" synced as ".system__example").
func (m *Manifest) SkipsHidden(name string) bool {
	if !utils.IsHidden(name) {
		return false
	}
	if m == nil {
		return true
	}
	_, managed := m.Managed[name]
	return !managed
}

// WriteManifest writes the manifest to a target directory.
func WriteManifest(targetPath string, m *Manifest) error {
	m.UpdatedAt = time.Now()
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(targetPath, ManifestFile), data, 0644)
}

// RemoveManifest deletes the manifest file from a target directory.
// It is a no-op if the file does not exist.
func RemoveManifest(targetPath string) error {
	err := os.Remove(filepath.Join(targetPath, ManifestFile))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
