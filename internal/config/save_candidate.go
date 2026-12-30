package config

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"gopkg.in/yaml.v3"
	"skillshare/internal/utils"
)

// SaveCandidate holds the exact serialized bytes and the fresh, expanded view
// decoded from them. Err mirrors the error returned by PrepareSave. Preparation
// validates decoding and expansion; callers apply their own semantic validation.
type SaveCandidate struct {
	Bytes    []byte
	Expanded *Config
	Err      error
	path     string
	private  bool
	check    func() error
	// then is written after this candidate; noop marks a candidate whose
	// files already hold Bytes, so Write does nothing.
	then *SaveCandidate
	noop bool
}

// Changed reports whether Write would change any file.
func (c *SaveCandidate) Changed() bool { return !c.noop }

// PrepareSave runs Save's serializer without changing the caller or filesystem.
// Existing comments, anchors and aliases participate in the effective result, so
// Expanded is decoded from Bytes rather than copied from next.
func PrepareSave(path string, next *Config) (*SaveCandidate, error) {
	c := &SaveCandidate{path: path}
	if next == nil {
		c.Err = fmt.Errorf("cannot prepare a nil config")
		return c, c.Err
	}
	data, err := serializeConfig(path, next)
	if err != nil {
		c.Err = err
		return c, c.Err
	}
	c.Bytes = data
	c.Expanded, c.Err = decodeConfig(path, data, false)
	return c, c.Err
}

func serializeConfig(path string, next *Config) ([]byte, error) {
	payload := next.withoutProjectTargets()
	if next.PreserveTildeOnSave {
		payload = payload.cloneForSave()
	}
	var value any = payload
	if payload.legacySkills.Kind != 0 {
		type plain Config
		value = struct {
			*plain `yaml:",inline"`
			Skills yaml.Node `yaml:"skills,omitempty"`
		}{(*plain)(payload), payload.legacySkills}
	}
	data, err := marshalConfigFile(path, value, schemaComment)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal config: %w", err)
	}
	return data, nil
}

// Check refuses a stale local-project snapshot before any detach or write.
func (c *SaveCandidate) Check() error {
	if c.Err != nil {
		return c.Err
	}
	if c.check != nil {
		return c.check()
	}
	return nil
}

// Write atomically persists the already prepared Bytes without serializing again.
// Resolving the destination keeps a symlinked config linked to its shared file.
func (c *SaveCandidate) Write() error {
	if c.noop {
		return c.Check()
	}
	if err := c.write(); err != nil {
		return err
	}
	if c.then != nil {
		if err := c.then.write(); err != nil {
			return fmt.Errorf("saved %s, but not %s: %w", c.path, c.then.path, err)
		}
	}
	return nil
}

func (c *SaveCandidate) write() error {
	if err := c.Check(); err != nil {
		return err
	}
	dest, err := utils.ConfigWritePath(c.path, false)
	if err != nil {
		return fmt.Errorf("failed to resolve config path: %w", err)
	}
	if c.private && len(c.Bytes) == 0 {
		// An empty machine-local registry is deleted; a missing file reads as empty.
		if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove %s: %w", dest, err)
		}
		return nil
	}
	dirMode, fileMode := os.FileMode(0755), os.FileMode(0644)
	if c.private {
		dirMode, fileMode = 0700, 0600
	}
	if err := os.MkdirAll(filepath.Dir(dest), dirMode); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	return replaceFile(dest, c.Bytes, fileMode, !c.private, c.Check)
}

// replaceFile writes data to a temporary file beside dest and renames it into
// place, so a write that fails, on a full disk for example, leaves dest as it
// was. mode applies to a new file; keepMode keeps an existing file's
// permissions. check, when set, runs once more right before the rename.
func replaceFile(dest string, data []byte, mode os.FileMode, keepMode bool, check func() error) error {
	// Exclusive creation applies the process umask without changing global state.
	tmpPath := filepath.Join(filepath.Dir(dest), ".skillshare-config-"+rand.Text())
	tmp, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return fmt.Errorf("failed to create config temporary file: %w", err)
	}
	defer os.Remove(tmpPath)
	if info, err := os.Stat(dest); err == nil && keepMode {
		if err := tmp.Chmod(info.Mode().Perm()); err != nil {
			_ = tmp.Close()
			return fmt.Errorf("failed to set config permissions: %w", err)
		}
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to write config: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to sync config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close config: %w", err)
	}
	if check != nil {
		if err := check(); err != nil {
			return err
		}
	}
	if err := os.Rename(tmpPath, dest); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}
	return nil
}

// WriteFile saves a config file so that a failed write leaves the old one as it
// was. path is the file itself, with any link already resolved. A file that can
// be written but not replaced, such as one mounted into a container or one in a
// read-only folder, is written in place, as nothing else can save it. A file
// that the user made read-only refuses the save, which a rename would get past.
func WriteFile(path string, data []byte) error {
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		_ = f.Close()
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to write config: %w", err)
	}
	err := replaceFile(path, data, 0644, true, nil)
	if errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EBUSY) {
		return os.WriteFile(path, data, 0644)
	}
	return err
}
