package main

import "testing"

func TestTargetStatusResult_CountInPlace(t *testing.T) {
	for name, tc := range map[string]struct{ onDisk, synced, expected, missing, shown int }{
		"replaced":          {onDisk: 1, synced: 0, expected: 1, missing: 1, shown: 0},
		"leftover on disk":  {onDisk: 2, synced: 1, expected: 1, missing: 0, shown: 2},
		"nothing expected":  {onDisk: 1, synced: 0, expected: 0, missing: 0, shown: 1},
		"link outside root": {onDisk: 1, synced: 2, expected: 2, missing: 0, shown: 2},
	} {
		res := targetStatusResult{syncedCount: tc.onDisk}
		if missing := res.countInPlace(tc.synced, tc.expected); missing != tc.missing || res.syncedCount != tc.shown {
			t.Errorf("%s: missing %d, shown %d; want %d, %d", name, missing, res.syncedCount, tc.missing, tc.shown)
		}
	}
}
