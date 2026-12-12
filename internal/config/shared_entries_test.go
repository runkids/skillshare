package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSharedEntriesOriginsAndUnavailable(t *testing.T) {
	dir := t.TempDir()
	shared := filepath.Join(dir, "shared.yaml")
	if err := os.WriteFile(shared, []byte("version: 1\nextras: [{name: Zebra}, {name: alpha}, {name: skipped}]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(dir, "config.yaml")
	configBytes := []byte("targets: {}\nshared: {path: shared.yaml, skip: {extras: ['SKIP*', 'ALPHA']}}\nextras: [{name: Alpha}, {name: local}]\n")
	cfg, err := decodeConfig(local, configBytes, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []SharedEntry{{"Alpha", "overrides-shared"}, {"local", "local"}, {"skipped", "skipped"}, {"Zebra", "shared"}}
	if got := cfg.SharedEntries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if err := os.WriteFile(shared, []byte("bad"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err = decodeConfig(local, configBytes, false)
	if err != nil {
		t.Fatal(err)
	}
	want = []SharedEntry{{"Alpha", "local"}, {"local", "local"}}
	if got := cfg.SharedEntries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("unavailable got %#v, want %#v", got, want)
	}
}
