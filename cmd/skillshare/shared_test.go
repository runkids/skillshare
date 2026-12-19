package main

import (
	"os"
	"path/filepath"
	"skillshare/internal/config"
	"strings"
	"testing"
)

func TestSharedParse(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		wantErr bool
		action  string
	}{
		{[]string{"init", "--move", "extras", "--dry-run"}, false, "init"},
		{[]string{"add", "extras", "rules"}, false, "add"},
		{[]string{"status", "--json"}, false, "status"},
		{[]string{"init", "--path="}, true, ""},
		{[]string{"-p", "status"}, true, ""},
		{[]string{"init", "--move", "extras", "--all"}, true, ""},
		{[]string{"add", "hooks", "x"}, true, ""},
		{[]string{"init", "--move", "extras,extras"}, false, "init"},
		{[]string{"init", "--move", "extras,hooks"}, true, ""},
		{[]string{"init", "--move", "extras,"}, true, ""},
	} {
		got, err := parseSharedArgs(tc.args)
		if (err != nil) != tc.wantErr || err == nil && got.action != tc.action {
			t.Fatalf("%v: %+v %v", tc.args, got, err)
		}
	}
}

func TestSharedKindErrorsMatch(t *testing.T) {
	for _, kind := range []string{"foo", "hooks", "mcp", "plugins", ""} {
		_, moveErr := parseSharedArgs([]string{"init", "--move", kind})
		_, argErr := parseSharedArgs([]string{"add", kind, "item"})
		if moveErr == nil || argErr == nil || moveErr.Error() != argErr.Error() {
			t.Errorf("%q: move=%v argument=%v", kind, moveErr, argErr)
		}
	}
}

func TestSharedStatusUsesLoadedDeclarations(t *testing.T) {
	dir := t.TempDir()
	local := filepath.Join(dir, "config.yaml")
	shared := filepath.Join(dir, "shared.yaml")
	t.Setenv("SKILLSHARE_CONFIG", local)
	text := "targets: {}\nshared: {path: ./shared.yaml}\nextras: [{name: rules, targets: [{path: ~/target, extension: missing-review-extension}]}]\n"
	if err := os.WriteFile(local, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shared, []byte("version: 1\nextras: [{name: rules, targets: [{path: ~/target, extension: missing-review-extension}]}, {name: other, targets: [{path: ~/other, extension: missing-other-extension}]}]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadReadOnlyPath(local)
	if err != nil {
		t.Fatal(err)
	}
	first := captureStdout(t, func() {
		if err := renderSharedStatus(cfg, true); err != nil {
			t.Fatal(err)
		}
	})
	if strings.Count(first, "extension ") != 2 || !strings.Contains(first, "missing-review-extension") || !strings.Contains(first, "missing-other-extension") {
		t.Fatalf("expected two warnings: %s", first)
	}
	if err := os.Remove(shared); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() {
		if err := renderSharedStatus(cfg, true); err != nil {
			t.Fatal(err)
		}
	})
	if strings.Count(out, "extension ") != 2 || !strings.Contains(out, "missing-review-extension") || !strings.Contains(out, "missing-other-extension") {
		t.Fatalf("expected two warnings: %s", out)
	}
}

func TestSharedStatusSkipsMissingExtensionWarning(t *testing.T) {
	dir := t.TempDir()
	local := filepath.Join(dir, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", local)
	if err := os.WriteFile(local, []byte("targets: {}\nshared: {path: ./shared.yaml, skip: {extras: [ignored]}}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shared.yaml"), []byte("version: 1\nextras: [{name: ignored, targets: [{path: ~/target, extension: absent-extension}]}, {name: active, targets: [{path: ~/other, extension: missing-active-extension}]}]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadReadOnlyPath(local)
	if err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() {
		if err := renderSharedStatus(cfg, true); err != nil {
			t.Fatal(err)
		}
	})
	if strings.Contains(out, "absent-extension") || !strings.Contains(out, "missing-active-extension") {
		t.Fatalf("unexpected extension warnings: %s", out)
	}
}
