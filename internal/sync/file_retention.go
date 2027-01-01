package sync

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"skillshare/internal/config"
	"skillshare/internal/sourcefs"
)

// A local preference, never read from a repository or the shared configuration.
const fileRetentionName = "file-retention.json"

var ErrInvalidFileRetention = errors.New("keep, days and max_mb must be integers from 0 to 1000000")

type FileRetention struct {
	Keep  int `json:"keep"`
	Days  int `json:"days"`
	MaxMB int `json:"max_mb"`
}

func (p FileRetention) valid() bool {
	return min(p.Keep, p.Days, p.MaxMB) >= 0 && max(p.Keep, p.Days, p.MaxMB) <= 1000000
}

func ReadFileRetention() (FileRetention, error) {
	data, err := os.ReadFile(filepath.Join(config.ProjectStateDir(), fileRetentionName))
	if os.IsNotExist(err) {
		return FileRetention{Keep: keepExtraBackups}, nil
	}
	if err != nil {
		return FileRetention{}, err
	}
	return ParseFileRetention(data)
}

func ParseFileRetention(data []byte) (FileRetention, error) {
	var p struct {
		Keep  *int `json:"keep"`
		Days  *int `json:"days"`
		MaxMB *int `json:"max_mb"`
	}
	if err := json.Unmarshal(data, &p); err != nil || p.Keep == nil || p.Days == nil || p.MaxMB == nil {
		return FileRetention{}, ErrInvalidFileRetention
	}
	limits := FileRetention{*p.Keep, *p.Days, *p.MaxMB}
	if !limits.valid() {
		return FileRetention{}, ErrInvalidFileRetention
	}
	return limits, nil
}

func SaveFileRetention(p FileRetention) error {
	if !p.valid() {
		return ErrInvalidFileRetention
	}
	dir, err := sourcefs.Create(config.ProjectStateDir())
	if err != nil {
		return err
	}
	defer dir.Close()
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return dir.WriteFileAtomic(fileRetentionName, append(data, '\n'), 0600)
}
