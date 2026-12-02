package install

import (
	"maps"

	"skillshare/internal/sourcewalk"
)

// FrozenStatus is how one skill stands against the lockfile under
// `install --frozen`.
type FrozenStatus string

const (
	FrozenMatch         FrozenStatus = "match"
	FrozenLocal         FrozenStatus = "local" // not locked, so not checked
	FrozenNotLocked     FrozenStatus = "not_locked"
	FrozenSourceDiffers FrozenStatus = "source_differs"
	FrozenNoCommit      FrozenStatus = "no_commit" // the pin cannot be verified
	FrozenCommitDiffers FrozenStatus = "commit_differs"
	FrozenTreeDiffers   FrozenStatus = "tree_differs"
	FrozenInstallFailed FrozenStatus = "install_failed" // the locked commit could not be installed
)

// FrozenCheck is the --json record of one skill.
type FrozenCheck struct {
	Name   string       `json:"name"`
	Status FrozenStatus `json:"status"`
	Commit string       `json:"commit,omitempty"` // the locked commit, when there is one
}

// Frozen returns the pin of name and FrozenMatch when it can be relied on.
// Otherwise the status says why not: there is no pin, it was made for another
// source, or its commit is not a full SHA that could be installed.
func (l *Lock) Frozen(name, source string) (LockEntry, FrozenStatus) {
	pin, found := l.entry(name)
	switch {
	case !found:
		return pin, FrozenNotLocked
	case pin.Source != source:
		return pin, FrozenSourceDiffers
	case l.CommitFor(name, source) == "":
		return pin, FrozenNoCommit
	}
	return pin, FrozenMatch
}

func (l *Lock) entry(name string) (LockEntry, bool) {
	if l == nil {
		return LockEntry{}, false
	}
	e, ok := l.Skills[name]
	return e, ok
}

// VerifyFrozen compares the installed skill at skillPath with its pin: it must
// be at the pinned commit and, when the pin records a tree hash, hold that
// tree with none of its files edited since install.
func VerifyFrozen(pin LockEntry, skillPath string, meta *MetadataEntry, follow ...*sourcewalk.Follow) FrozenStatus {
	if InstalledCommit(skillPath, meta) != pin.Commit {
		return FrozenCommitDiffers
	}
	if pin.TreeHash == "" {
		return FrozenMatch
	}
	if meta == nil || meta.TreeHash != pin.TreeHash {
		return FrozenTreeDiffers
	}
	if len(meta.FileHashes) > 0 {
		local, err := ComputeFileHashes(skillPath, follow...)
		if err != nil || !maps.Equal(local, meta.FileHashes) {
			return FrozenTreeDiffers
		}
	}
	return FrozenMatch
}
