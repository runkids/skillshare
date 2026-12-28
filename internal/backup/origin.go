package backup

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"skillshare/internal/sourcewalk"
)

// Kind distinguishes entries that share a name, e.g. skills for "claude-agents"
// and agents for "claude".
type Kind string

const (
	Skills Kind = "skills"
	Agents Kind = "agents"
)

// Keep the marker outside the copied tree. Hash the path to avoid putting home
// directory names in snapshots, and bound the filename even for long targets.
func originFile(entry string) string {
	name := strings.ToLower(filepath.Base(entry))
	return filepath.Join(filepath.Dir(entry), fmt.Sprintf(".origin-%x", sha256.Sum256([]byte(name))))
}

func originID(kind Kind, path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	// Restore replaces the final link itself, but follows links in its parents.
	abs = filepath.Join(sourcewalk.Canonical(filepath.Dir(abs)), filepath.Base(abs))
	if kind == "" {
		kind = Skills
	}
	return fmt.Sprintf("%s %x", kind, sha256.Sum256([]byte(abs))), nil
}

// Claim the entry before publishing it. Concurrent writers and interrupted
// snapshots must never replace a different entry's marker.
func claimOrigin(entry, id string) error {
	f, err := os.OpenFile(originFile(entry), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(id)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(originFile(entry))
	}
	return err
}

func validateOrigin(entry, dest string, kind Kind) error {
	got, err := os.ReadFile(originFile(entry))
	if os.IsNotExist(err) {
		return nil // Older snapshots have no origin marker.
	}
	if err != nil {
		return fmt.Errorf("cannot read backup origin: %w", err)
	}
	want, err := originID(kind, dest)
	if err != nil {
		return err
	}
	if string(got) != want {
		return fmt.Errorf("backup origin does not match the target kind or directory %s; inspect %s before recovering files manually", dest, entry)
	}
	return nil
}

// A writer can stop after claiming an entry but before publishing its tree.
// Such a timestamp must not displace the last usable snapshot during cleanup.
var originName = regexp.MustCompile(`^\.origin-[a-f0-9]{64}$`)

func onlyOrigins(entries []os.DirEntry) bool {
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !originName.MatchString(entry.Name()) {
			return false
		}
	}
	return len(entries) > 0
}
