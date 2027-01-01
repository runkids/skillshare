package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPiRoamDiscovery(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	xdg := filepath.Join(home, "xdg")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(home, "cli"))
	fallback := filepath.Join(home, ".config", "pi", "server")
	for _, dir := range []string{filepath.Join(home, ".pi", "agent"), filepath.Dir(fallback)} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(roamDetectDir("linux", fallback)); !os.IsNotExist(err) {
		t.Fatal("Pi CLI or an empty Pi config directory triggered Roam discovery")
	}
	if got := roamDetectDir("linux", fallback); got != filepath.Join(xdg, "pi", "server") {
		t.Fatalf("unexpected server directory %s", got)
	}
	target := DefaultTargets()["pi-roam"]
	if got := target.SkillsConfig().Path; got != filepath.Join(home, ".config", "pi", "skills") {
		t.Fatalf("unexpected skills path %s", got)
	}
	if _, ok := ProjectAgentTargets()["pi-roam"]; ok {
		t.Fatal("Roam inherited Pi CLI agents")
	}
	app := filepath.Join(home, "Applications", "Pi Roam.app")
	bin := filepath.Join(app, "Contents", "MacOS", "Pi Roam")
	if err := os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, nil, 0755); err != nil {
		t.Fatal(err)
	}
	if got := roamDetectDir("darwin", fallback); got != app {
		t.Fatalf("desktop install missed: %s", got)
	}
}
