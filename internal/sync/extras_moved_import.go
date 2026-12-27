package sync

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"skillshare/internal/sourcefs"
)

// A conversion moves prose out of the tool file. A normal import only adds
// a line. Remember which source owns the moved prose across process restarts.
type movedImport struct {
	Original string
	Kept     string
	Body     string
}

func (f ExtraFile) movedRecord() string {
	return fmt.Sprintf("moved-%x", sha256.Sum256([]byte(filepath.Clean(f.Source))))
}

func RememberMovedImport(f ExtraFile, original, after, body string) error {
	if !utf8.ValidString(original) {
		return fmt.Errorf("invalid UTF-8 in %s", f.Target)
	}
	kept, ok := f.removeImport(after)
	if !ok {
		return fmt.Errorf("missing managed import in %s", f.Target)
	}
	data, err := json.Marshal(movedImport{original, kept, body})
	if err != nil {
		return err
	}
	dir, err := sourcefs.Create(extraBackupDir(f.Target))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.WriteFileAtomic(f.movedRecord(), data, 0600)
}

func ForgetMovedImport(f ExtraFile) {
	if dir, err := sourcefs.Open(extraBackupDir(f.Target)); err == nil {
		defer dir.Close()
		_ = dir.Remove(f.movedRecord())
	}
}

// Preserve edits and other imports made since conversion. With no edits,
// restore even the original ordering and line endings byte for byte.
func (f ExtraFile) restoreMoved(content string) (string, error) {
	data, err := os.ReadFile(filepath.Join(extraBackupDir(f.Target), f.movedRecord()))
	var saved movedImport
	if os.IsNotExist(err) {
		return content, nil
	}
	if err != nil {
		return "", err
	}
	if err = json.Unmarshal(data, &saved); err != nil || saved.Original == "" {
		return "", fmt.Errorf("invalid conversion backup for %s", f.Target)
	}
	if content == saved.Kept {
		return saved.Original, nil
	}
	if strings.TrimSpace(content) == "" {
		return saved.Body, nil
	}
	return strings.TrimRight(content, "\r\n") + "\n\n" + saved.Body, nil
}
