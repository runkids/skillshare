package main

import (
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
)

func TestInstallExtraPreservesParserError(t *testing.T) {
	raw := "https://github.com/owner/repo/../../escape"
	_, parseErr := install.ParseSourceWithOptions(raw, install.ParseOptions{})
	if parseErr == nil {
		t.Fatal("fixture must fail parsing")
	}
	extras := []config.ExtraConfig{}
	_, err := installExtra(raw, install.InstallOptions{Kind: "extra"}, t.TempDir(), "", &extras, extras, func() error { return nil }, install.ParseOptions{})
	if err == nil || !strings.Contains(err.Error(), parseErr.Error()) {
		t.Fatalf("got %v, want parser error %v", err, parseErr)
	}
}
