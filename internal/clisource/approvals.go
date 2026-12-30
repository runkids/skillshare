package clisource

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

const approvalsFile = "approved-commands.json"

type approvals struct {
	Commands []string `json:"commands"`
}

var approvalsMu sync.Mutex

// Approved reports whether the user allowed exactly this command on this
// machine. The list stays in the state folder and never travels with a config.
func Approved(stateDir, command string) (bool, error) {
	approvalsMu.Lock()
	defer approvalsMu.Unlock()
	list, err := readApprovals(stateDir)
	return slices.Contains(list.Commands, command), err
}

// Approve allows exactly this command on this machine.
func Approve(stateDir, command string) error {
	if _, err := Split(command); err != nil {
		return err
	}
	approvalsMu.Lock()
	defer approvalsMu.Unlock()
	list, err := readApprovals(stateDir)
	if err != nil || slices.Contains(list.Commands, command) {
		return err
	}
	list.Commands = append(list.Commands, command)
	return writeApprovals(stateDir, list)
}

// Forget withdraws the approval of commands, so each is asked about again.
func Forget(stateDir string, commands ...string) error {
	if len(commands) == 0 {
		return nil
	}
	approvalsMu.Lock()
	defer approvalsMu.Unlock()
	list, err := readApprovals(stateDir)
	if err != nil {
		return err
	}
	before := len(list.Commands)
	list.Commands = slices.DeleteFunc(list.Commands, func(c string) bool { return slices.Contains(commands, c) })
	if len(list.Commands) == before {
		return nil
	}
	return writeApprovals(stateDir, list)
}

func writeApprovals(stateDir string, list approvals) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(stateDir, approvalsFile+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(data, '\n'))
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(stateDir, approvalsFile))
}

func readApprovals(stateDir string) (approvals, error) {
	var list approvals
	path := filepath.Join(stateDir, approvalsFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return list, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &list)
	}
	if err != nil {
		return approvals{}, fmt.Errorf("cannot read the approved commands in %s: %w", path, err)
	}
	return list, nil
}
