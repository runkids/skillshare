package main

import (
	"path/filepath"
	"testing"
	"time"

	"skillshare/internal/install"
	ssync "skillshare/internal/sync"
)

func TestSortSkillEntries_SameDayUsesFullTimestamp(t *testing.T) {
	sourceDir := t.TempDir()
	alphaTime := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	bravoTime := alphaTime.Add(2 * time.Second)

	store := install.NewMetadataStore()
	store.Set("alpha", &install.MetadataEntry{Source: "example/alpha", Type: "github", InstalledAt: alphaTime})
	store.Set("bravo", &install.MetadataEntry{Source: "example/bravo", Type: "github", InstalledAt: bravoTime})
	if err := store.Save(sourceDir); err != nil {
		t.Fatalf("save metadata: %v", err)
	}

	discovered := []ssync.DiscoveredSkill{
		{FlatName: "alpha", RelPath: "alpha", SourcePath: filepath.Join(sourceDir, "alpha")},
		{FlatName: "bravo", RelPath: "bravo", SourcePath: filepath.Join(sourceDir, "bravo")},
		{FlatName: "local-no-date", RelPath: "local-no-date", SourcePath: filepath.Join(sourceDir, "local-no-date")},
	}

	entries := buildSkillEntries(discovered)
	// Display date remains YYYY-MM-DD.
	if entries[0].InstalledAt != "2026-12-23" || entries[1].InstalledAt != "2026-12-23" {
		t.Fatalf("expected YYYY-MM-DD display dates, got %q and %q", entries[0].InstalledAt, entries[1].InstalledAt)
	}

	sortSkillEntries(entries, "newest")
	if entries[0].Name != "bravo" || entries[1].Name != "alpha" || entries[2].Name != "local-no-date" {
		t.Fatalf("newest order = [%s, %s, %s], want [bravo, alpha, local-no-date]",
			entries[0].Name, entries[1].Name, entries[2].Name)
	}

	sortSkillEntries(entries, "oldest")
	if entries[0].Name != "alpha" || entries[1].Name != "bravo" || entries[2].Name != "local-no-date" {
		t.Fatalf("oldest order = [%s, %s, %s], want [alpha, bravo, local-no-date]",
			entries[0].Name, entries[1].Name, entries[2].Name)
	}
}

func TestSortSkillEntries_FallsBackToFormattedDate(t *testing.T) {
	entries := []skillEntry{
		{Name: "older", InstalledAt: "2026-01-01"},
		{Name: "empty"},
		{Name: "newer", InstalledAt: "2026-02-01"},
	}

	sortSkillEntries(entries, "newest")
	if entries[0].Name != "newer" || entries[1].Name != "older" || entries[2].Name != "empty" {
		t.Fatalf("newest order = [%s, %s, %s], want [newer, older, empty]",
			entries[0].Name, entries[1].Name, entries[2].Name)
	}

	sortSkillEntries(entries, "oldest")
	if entries[0].Name != "older" || entries[1].Name != "newer" || entries[2].Name != "empty" {
		t.Fatalf("oldest order = [%s, %s, %s], want [older, newer, empty]",
			entries[0].Name, entries[1].Name, entries[2].Name)
	}
}
