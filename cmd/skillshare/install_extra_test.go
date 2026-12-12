package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
)

func TestRestoreExtraDuplicateNames(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "rules"), 0755); err != nil {
		t.Fatal(err)
	}
	extras := []config.ExtraConfig{{Name: "rules", Remote: "owner/repo"}, {Name: "rules", Remote: "owner/repo"}}
	_, err := restoreMissingExtras(extras, root, "", install.InstallOptions{}, install.ParseOptions{})
	if err == nil {
		t.Fatal("duplicate extra accepted")
	}
}

func TestInstallExtraPreservesParserError(t *testing.T) {
	raw := "https://github.com/owner/repo/../../escape"
	_, parseErr := install.ParseSourceWithOptions(raw, install.ParseOptions{})
	if parseErr == nil {
		t.Fatal("fixture must fail parsing")
	}
	extras := []config.ExtraConfig{}
	_, err := installExtra(raw, install.InstallOptions{Kind: "extra"}, t.TempDir(), "", &extras, func() error { return nil }, install.ParseOptions{})
	if err == nil || !strings.Contains(err.Error(), parseErr.Error()) {
		t.Fatalf("got %v, want parser error %v", err, parseErr)
	}
}
