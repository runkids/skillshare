package ui

import (
	"os"
	"testing"
)

// Regression for #1849: /dev/null passed for a terminal, so a command with its
// output discarded opened a full-screen view and waited for a key.
func TestFileTTY_NullDeviceIsNoTerminal(t *testing.T) {
	f, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if fileTTY(f) {
		t.Errorf("%s is taken for a terminal", os.DevNull)
	}
}
