package install

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// AgentLockFileName is the lockfile of a project's agents, next to its config.
// Agents have a file of their own because releases that do not know them drop
// what they do not know from skills.lock.json, or the whole file when the
// project has no remote skill.
const AgentLockFileName = "agents.lock.json"

// AgentLock pins the agents and tracked agent repos a project declares.
type AgentLock struct {
	Version int                 `json:"version"`
	Agents  map[string]AgentPin `json:"agents"`
}

// AgentPin is the version of one agent. Teammates get an agent file from Git,
// without the install record; FileHash and TreeHash tell them what upstream
// had, and so whether the team edited the file since. The other fields repeat
// the config: they show a stale pin, as in LockEntry, and rebuild the agents:
// list when a release that does not know it dropped it.
type AgentPin struct {
	Source   string `json:"source"`
	Tracked  bool   `json:"tracked,omitempty"`
	Branch   string `json:"branch,omitempty"`
	Commit   string `json:"commit,omitempty"`
	TreeHash string `json:"tree_hash,omitempty"` // git blob hash of the file
	FileHash string `json:"file_hash,omitempty"` // as in MetadataEntry.FileHashes
}

// LoadAgentLock reads the agent lockfile in dir. A missing file is an empty lock.
func LoadAgentLock(dir string) (*AgentLock, error) {
	lock := &AgentLock{}
	data, err := os.ReadFile(filepath.Join(dir, AgentLockFileName))
	if err == nil {
		if err = json.Unmarshal(data, lock); err != nil {
			return nil, fmt.Errorf("invalid %s: %w", AgentLockFileName, err)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if lock.Agents == nil {
		lock.Agents = map[string]AgentPin{}
	}
	return lock, nil
}

// Pin returns the pin of name when it was made for this source and branch.
func (l *AgentLock) Pin(name, source, branch string) (AgentPin, bool) {
	pin, ok := l.Agents[name]
	if !ok || pin.Source != source || pin.Branch != branch {
		return AgentPin{}, false
	}
	return pin, true
}

// CommitFor is Lock.CommitFor for an agent.
func (l *AgentLock) CommitFor(name, source, branch string) string {
	if pin, ok := l.Pin(name, source, branch); ok && isFullCommit(pin.Commit) {
		return pin.Commit
	}
	return ""
}

// Frozen is Lock.Frozen for an agent.
func (l *AgentLock) Frozen(name, source, branch string) (AgentPin, FrozenStatus) {
	pin, found := l.Agents[name]
	switch {
	case !found:
		return pin, FrozenNotLocked
	case pin.Source != source || pin.Branch != branch:
		return pin, FrozenSourceDiffers
	case !isFullCommit(pin.Commit):
		return pin, FrozenNoCommit
	}
	return pin, FrozenMatch
}

// Save writes the lockfile, leaving it untouched when nothing changed and
// removing it when there is nothing to pin.
func (l *AgentLock) Save(dir string) error {
	path := filepath.Join(dir, AgentLockFileName)
	if len(l.Agents) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	l.Version = 1
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return nil
	}
	return os.WriteFile(path, data, 0o644)
}
