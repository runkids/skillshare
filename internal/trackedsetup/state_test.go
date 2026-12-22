//go:build !windows

package trackedsetup

import (
	"strings"
	"testing"
)

func TestReviewXDGHostWithoutVar(t *testing.T) {
	cfg, root := fixture(t)
	p, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if got := snapshotCommand(p.Snapshot, "check.js"); !strings.Contains(got, "$HOME/state/skillshare/") {
		t.Fatal(got)
	}
}
