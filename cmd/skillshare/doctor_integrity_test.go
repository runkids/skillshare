package main

import (
	"path/filepath"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/sync"
)

// A skill kept from a removed plugin has a record but no source to verify against.
func TestCheckSkillIntegrity_SkipsRecordWithoutSource(t *testing.T) {
	source := t.TempDir()
	writeSkill(t, source, "kept")
	store := install.NewMetadataStore()
	store.Set("kept", &install.MetadataEntry{})
	if err := store.Save(source); err != nil {
		t.Fatal(err)
	}
	result := &doctorResult{}
	captureStdoutStderr(t, func() {
		checkSkillIntegrity(result, []sync.DiscoveredSkill{{SourcePath: filepath.Join(source, "kept"), RelPath: "kept"}})
	})
	if result.warnings != 0 {
		t.Errorf("warnings = %d, checks = %+v; want none", result.warnings, result.checks)
	}
}
