package listing

import (
	"fmt"
	"os"
	"testing"
)

// TestMain gives the package its own state directory, since Check plans as
// sync does and so reads the record of the keys skillshare wrote.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "listing-state-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv("XDG_STATE_HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
