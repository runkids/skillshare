package oplog

import (
	"testing"
	"time"
)

func TestFilterEntries_Empty(t *testing.T) {
	entries := []Entry{
		{Timestamp: "2026-01-10T10:00:00Z", Command: "sync", Status: "ok"},
		{Timestamp: "2026-01-11T10:00:00Z", Command: "install", Status: "error"},
	}
	got := FilterEntries(entries, Filter{})
	if len(got) != 2 {
		t.Fatalf("empty filter should return all entries, got %d", len(got))
	}
}

func TestFilterEntries_CmdOnly(t *testing.T) {
	entries := []Entry{
		{Timestamp: "2026-01-10T10:00:00Z", Command: "sync", Status: "ok"},
		{Timestamp: "2026-01-11T10:00:00Z", Command: "install", Status: "ok"},
		{Timestamp: "2026-01-12T10:00:00Z", Command: "sync", Status: "error"},
	}
	got := FilterEntries(entries, Filter{Cmd: "sync"})
	if len(got) != 2 {
		t.Fatalf("expected 2 sync entries, got %d", len(got))
	}
	for _, e := range got {
		if e.Command != "sync" {
			t.Errorf("expected command sync, got %s", e.Command)
		}
	}
}

func TestFilterEntries_CmdCaseInsensitive(t *testing.T) {
	entries := []Entry{
		{Timestamp: "2026-01-10T10:00:00Z", Command: "SYNC", Status: "ok"},
	}
	got := FilterEntries(entries, Filter{Cmd: "sync"})
	if len(got) != 1 {
		t.Fatalf("case-insensitive cmd filter should match, got %d", len(got))
	}
}

func TestFilterEntries_StatusOnly(t *testing.T) {
	entries := []Entry{
		{Timestamp: "2026-01-10T10:00:00Z", Command: "sync", Status: "ok"},
		{Timestamp: "2026-01-11T10:00:00Z", Command: "install", Status: "error"},
		{Timestamp: "2026-01-12T10:00:00Z", Command: "audit", Status: "ok"},
	}
	got := FilterEntries(entries, Filter{Status: "error"})
	if len(got) != 1 {
		t.Fatalf("expected 1 error entry, got %d", len(got))
	}
	if got[0].Command != "install" {
		t.Errorf("expected install, got %s", got[0].Command)
	}
}

func TestFilterEntries_SinceOnly(t *testing.T) {
	entries := []Entry{
		{Timestamp: "2026-01-10T10:00:00Z", Command: "sync", Status: "ok"},
		{Timestamp: "2026-01-15T10:00:00Z", Command: "install", Status: "ok"},
		{Timestamp: "2026-01-20T10:00:00Z", Command: "audit", Status: "ok"},
	}
	since, _ := time.Parse(time.RFC3339, "2026-01-14T00:00:00Z")
	got := FilterEntries(entries, Filter{Since: since})
	if len(got) != 2 {
		t.Fatalf("expected 2 entries after since, got %d", len(got))
	}
}

func TestFilterEntries_Combined(t *testing.T) {
	entries := []Entry{
		{Timestamp: "2026-01-10T10:00:00Z", Command: "sync", Status: "ok"},
		{Timestamp: "2026-01-15T10:00:00Z", Command: "sync", Status: "error"},
		{Timestamp: "2026-01-20T10:00:00Z", Command: "install", Status: "ok"},
		{Timestamp: "2026-01-25T10:00:00Z", Command: "sync", Status: "ok"},
	}
	since, _ := time.Parse(time.RFC3339, "2026-01-14T00:00:00Z")
	got := FilterEntries(entries, Filter{Cmd: "sync", Status: "ok", Since: since})
	if len(got) != 1 {
		t.Fatalf("expected 1 entry matching all filters, got %d", len(got))
	}
	if got[0].Timestamp != "2026-01-25T10:00:00Z" {
		t.Errorf("expected jan 25 entry, got %s", got[0].Timestamp)
	}
}

func TestFilterEntries_NoMatch(t *testing.T) {
	entries := []Entry{
		{Timestamp: "2026-01-10T10:00:00Z", Command: "sync", Status: "ok"},
	}
	got := FilterEntries(entries, Filter{Cmd: "install"})
	if len(got) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(got))
	}
}

func TestParseSince_Relative(t *testing.T) {
	tests := []struct {
		input  string
		suffix string
	}{
		{"30m", "m"},
		{"2h", "h"},
		{"3d", "d"},
		{"1w", "w"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseSince(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.IsZero() {
				t.Fatal("expected non-zero time")
			}
			if got.After(time.Now()) {
				t.Error("relative time should be in the past")
			}
		})
	}
}

func TestParseSince_AbsoluteDate(t *testing.T) {
	got, err := ParseSince("2026-01-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected, _ := time.ParseInLocation("2006-01-02", "2026-01-15", time.Local)
	if !got.Equal(expected) {
		t.Errorf("expected %v, got %v", expected, got)
	}
}

// Regression for #1871: an absolute date was read as UTC midnight, so east of
// UTC the entries from the first hours of that local day were filtered out.
func TestParseSince_AbsoluteDateIsLocalMidnight(t *testing.T) {
	old := time.Local
	t.Cleanup(func() { time.Local = old })

	for _, zone := range []*time.Location{time.FixedZone("east", 9*3600), time.UTC, time.FixedZone("west", -8*3600)} {
		t.Run(zone.String(), func(t *testing.T) {
			time.Local = zone

			got, err := ParseSince("2026-12-23")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := time.Date(2026, 12, 23, 0, 0, 0, 0, zone)
			if !got.Equal(want) || got.Location() != time.Local {
				t.Fatalf("expected local midnight %v, got %v", want, got)
			}

			// An entry written early on that local day, at the same offset the
			// CLI writes with time.Now().Format(time.RFC3339), is kept.
			entry := Entry{Timestamp: time.Date(2026, 12, 23, 1, 27, 0, 0, zone).Format(time.RFC3339), Command: "disable", Status: "ok"}
			if kept := FilterEntries([]Entry{entry}, Filter{Since: got}); len(kept) != 1 {
				t.Fatalf("entry from 01:27 local on the since date was excluded: %+v", kept)
			}

			// An entry from the last minute of the previous local day is still excluded.
			prev := Entry{Timestamp: time.Date(2026, 12, 22, 23, 59, 0, 0, zone).Format(time.RFC3339), Command: "disable", Status: "ok"}
			if kept := FilterEntries([]Entry{prev}, Filter{Since: got}); len(kept) != 0 {
				t.Fatalf("entry from the previous local day was kept: %+v", kept)
			}
		})
	}
}

func TestParseSince_RFC3339(t *testing.T) {
	got, err := ParseSince("2026-01-15T10:30:00Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected, _ := time.Parse(time.RFC3339, "2026-01-15T10:30:00Z")
	if !got.Equal(expected) {
		t.Errorf("expected %v, got %v", expected, got)
	}
}

func TestParseSince_Invalid(t *testing.T) {
	_, err := ParseSince("xyz")
	if err == nil {
		t.Fatal("expected error for invalid input")
	}
}

func TestParseSince_Empty(t *testing.T) {
	got, err := ParseSince("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.IsZero() {
		t.Error("empty input should return zero time")
	}
}
