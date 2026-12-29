package uninstall

import (
	"skillshare/internal/install"
	"skillshare/internal/sourcelink"
	"skillshare/internal/utils"
)

// UnlinkResult separates a completed link removal from metadata cleanup faults.
// Store is the fresh store, reloaded after a cleanup failure when possible.
// A nil Store means metadata was not loaded; callers retain their current cache.
type UnlinkResult struct {
	Name        string // the link's name as the source stored it
	Store       *install.MetadataStore
	MetadataErr error
	ReloadErr   error
}

// UnlinkExact removes only the selected link, even if the dashboard is stale.
func UnlinkExact(sourceDir, trashDir, name string) (UnlinkResult, error) {
	return unlink(sourceDir, trashDir, name, sourcelink.RemoveExact)
}

// Unlink moves only the source link to trash. Cleanup loads metadata
// after the move, saves its undo copy before pruning, and reloads on failure.
// A returned error means the link did not move. MetadataErr is a warning
// after a successful move.
func Unlink(sourceDir, trashDir, name string) (UnlinkResult, error) {
	return unlink(sourceDir, trashDir, name, sourcelink.Remove)
}

func unlink(sourceDir, trashDir, name string, remove func(string, string, string) (string, string, error)) (UnlinkResult, error) {
	stored, trashPath, err := remove(sourceDir, trashDir, name)
	if err != nil {
		return UnlinkResult{}, err
	}
	result := UnlinkResult{Name: stored}
	if utils.EmptyFolderAt(sourceDir) != "" {
		// Sync takes a source with nothing in it for a drive that is not
		// connected. As after uninstalling every skill, metadata tells them apart.
		if result.MetadataErr = install.NewMetadataStore().Save(sourceDir); result.MetadataErr != nil {
			return result, nil
		}
	}
	store, err := install.LoadMetadataWithMigration(sourceDir, "")
	if err != nil {
		result.MetadataErr = err
		return result, nil
	}
	result.Store = store
	result.MetadataErr = ForgetUnlinkedName(sourceDir, trashPath, stored, result.Store)
	if result.MetadataErr != nil {
		var fresh *install.MetadataStore
		fresh, result.ReloadErr = install.LoadMetadataWithMigration(sourceDir, "")
		if result.ReloadErr == nil {
			result.Store = fresh
		}
	}
	return result, nil
}
