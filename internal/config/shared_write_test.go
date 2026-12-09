package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSharedLocalizeCopiesRelativeSource(t *testing.T) {
	d := t.TempDir()
	setHome(t, t.TempDir())
	local := filepath.Join(d, "local", "config.yaml")
	shared := filepath.Join(d, "shared", "team.yaml")
	for _, dir := range []string{filepath.Dir(local), filepath.Join(filepath.Dir(shared), "rules")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(local, []byte("shared:\n  path: "+shared+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shared, []byte("version: 1\nextras:\n  - name: rules\n    source: ./rules\n    targets:\n      - path: /tmp/target\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(shared), "rules", "one"), []byte("one"), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := PrepareSharedLocalize(local, "rules")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Copies) != 1 || c.Copies[0].To != filepath.Join(filepath.Dir(local), "rules") {
		t.Fatalf("copies: %+v", c.Copies)
	}
	if err = c.Apply(func() error { return nil }, nil); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), filepath.Join(filepath.Dir(local), "rules")) {
		t.Fatalf("local source missing: %s", b)
	}
}
func TestSharedAddInterruptedAndRetry(t *testing.T) {
	for _, stop := range []string{"copy", "restore"} {
		t.Run(stop, func(t *testing.T) {
			d := t.TempDir()
			local := filepath.Join(d, "config.yaml")
			shared := filepath.Join(d, "shared.yaml")
			if err := os.WriteFile(local, []byte("shared:\n  path: ./shared.yaml\nextras:\n  - name: rules\n    source: /outside/rules\n"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(shared, []byte("version: 1\n"), 0644); err != nil {
				t.Fatal(err)
			}
			localBefore, err := os.ReadFile(local)
			if err != nil {
				t.Fatal(err)
			}
			sharedBefore, err := os.ReadFile(shared)
			if err != nil {
				t.Fatal(err)
			}
			edit, err := PrepareSharedAdd(local, "rules")
			if err != nil {
				t.Fatal(err)
			}
			injected := errors.New("stop")
			err = edit.Apply(func() error {
				if stop == "copy" {
					return injected
				}
				return nil
			}, func() error {
				if stop == "restore" {
					return injected
				}
				return nil
			})
			if !errors.Is(err, injected) {
				t.Fatalf("interruption: %v", err)
			}
			if stop == "copy" {
				localAfter, localErr := os.ReadFile(local)
				sharedAfter, sharedErr := os.ReadFile(shared)
				if localErr != nil || sharedErr != nil || !bytes.Equal(localBefore, localAfter) || !bytes.Equal(sharedBefore, sharedAfter) {
					t.Fatalf("copy interruption changed files: local=%v shared=%v", localErr, sharedErr)
				}
			}
			cfg, err := LoadReadOnlyPath(local)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.TopLevelExtras()) != 1 || cfg.TopLevelExtras()[0].Name != "rules" {
				t.Fatalf("effective entries: %+v", cfg.TopLevelExtras())
			}
			edit, err = PrepareSharedAdd(local, "rules")
			if err != nil {
				t.Fatal(err)
			}
			if err = edit.Apply(nil, nil); err != nil {
				t.Fatal(err)
			}
			cfg, err = LoadReadOnlyPath(local)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Extras) != 0 || len(cfg.SharedExtras()) != 1 || cfg.SharedExtras()[0].Name != "rules" {
				t.Fatalf("retry: local=%+v shared=%+v", cfg.Extras, cfg.SharedExtras())
			}
		})
	}
	t.Run("init move copied source", testSharedInitMoveInterruptedAndRetry)
}

func testSharedInitMoveInterruptedAndRetry(t *testing.T) {
	for _, stage := range []string{"copy", "shared", "restore", "local"} {
		t.Run(stage, func(t *testing.T) {
			d := t.TempDir()
			local := filepath.Join(d, "local", "config.yaml")
			shared := filepath.Join(d, "shared", "team.yaml")
			os.MkdirAll(filepath.Join(d, "local", "rules"), 0755)
			os.MkdirAll(filepath.Dir(shared), 0755)
			os.WriteFile(filepath.Join(d, "local", "rules", "one"), []byte("rule"), 0644)
			os.WriteFile(local, []byte("targets: {}\nextras: [{name: rules, source: rules}]\n"), 0644)
			t.Chdir(filepath.Dir(local))
			change, err := PrepareSharedInit(local, shared, true)
			if err != nil {
				t.Fatal(err)
			}
			copyFiles := func() error {
				for _, c := range change.Copies {
					if err := os.MkdirAll(c.To, 0755); err != nil {
						return err
					}
					b, err := os.ReadFile(filepath.Join(c.From, "one"))
					if err != nil {
						return err
					}
					if err := os.WriteFile(filepath.Join(c.To, "one"), b, 0644); err != nil {
						return err
					}
				}
				return nil
			}
			injected := errors.New("stop")
			restored := false
			if stage == "restore" {
				check := change.local.check
				change.local.check = func() error {
					if restored {
						return injected
					}
					return check()
				}
			}
			err = change.Apply(func() error {
				if err := copyFiles(); err != nil {
					return err
				}
				if stage == "copy" {
					return injected
				}
				return nil
			}, func() error {
				if stage == "shared" {
					return injected
				}
				restored = true
				return nil
			})
			if stage == "local" && err != nil {
				t.Fatal(err)
			}
			if stage != "local" && !errors.Is(err, injected) {
				t.Fatalf("interruption: %v", err)
			}

			check := func() {
				cfg, err := LoadReadOnlyPath(local)
				if err != nil {
					t.Fatal(err)
				}
				extras := cfg.TopLevelExtras()
				if len(extras) != 1 || extras[0].Name != "rules" {
					t.Fatalf("extras: %+v", extras)
				}
				src := ResolveExtrasSourceDir(extras[0], cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
				b, err := os.ReadFile(filepath.Join(src, "one"))
				if err != nil || string(b) != "rule" {
					t.Fatalf("source: %s %q %v", src, b, err)
				}
			}
			check()
			if stage != "local" {
				change, err = PrepareSharedInit(local, shared, true)
				if err != nil {
					t.Fatal(err)
				}
				if err := change.Apply(copyFiles, nil); err != nil {
					t.Fatal(err)
				}
			} else if _, err := PrepareSharedInit(local, shared, true); err == nil {
				t.Fatal("completed init should report the existing shared path")
			}
			check()
		})
	}
}

func TestSharedAddStaleSnapshots(t *testing.T) {
	for _, changed := range []string{"local", "shared"} {
		t.Run(changed, func(t *testing.T) {
			d := t.TempDir()
			local := filepath.Join(d, "config.yaml")
			shared := filepath.Join(d, "shared.yaml")
			os.WriteFile(local, []byte("shared:\n  path: ./shared.yaml\nextras:\n  - name: rules\n    source: /outside/rules\n"), 0644)
			os.WriteFile(shared, []byte("version: 1\n"), 0644)
			edit, err := PrepareSharedAdd(local, "rules")
			if err != nil {
				t.Fatal(err)
			}
			target := local
			if changed == "shared" {
				target = shared
			}
			os.WriteFile(target, []byte("changed\n"), 0644)
			called := false
			err = edit.Apply(func() error { called = true; return nil }, nil)
			if err == nil || called {
				t.Fatalf("stale accepted or copied: %v %v", err, called)
			}
		})
	}
}

func TestSharedLocalizeCopiesRelativeExtension(t *testing.T) {
	d := t.TempDir()
	local := filepath.Join(d, "local", "config.yaml")
	shared := filepath.Join(d, "shared", "shared.yaml")
	os.MkdirAll(filepath.Dir(local), 0755)
	os.MkdirAll(filepath.Join(filepath.Dir(shared), "transform"), 0755)
	os.WriteFile(filepath.Join(filepath.Dir(shared), "transform", "extension.yaml"), []byte("run: [cat]\n"), 0644)
	os.WriteFile(shared, []byte("version: 1\nextras:\n  - name: rules\n    targets:\n      - path: /tmp/target\n        extension: ./transform\n"), 0644)
	os.WriteFile(local, []byte("shared:\n  path: "+shared+"\n"), 0644)
	change, err := PrepareSharedLocalize(local, "rules")
	if err != nil {
		t.Fatal(err)
	}
	if len(change.Copies) != 1 || change.Copies[0].To != filepath.Join(filepath.Dir(local), "transform") {
		t.Fatalf("relative extension copies: %+v", change.Copies)
	}
}

func TestSharedInitNewFileAppearsAfterRead(t *testing.T) {
	d := t.TempDir()
	local := filepath.Join(d, "config.yaml")
	shared := filepath.Join(d, "shared.yaml")
	os.WriteFile(local, []byte("targets: {}\n"), 0644)
	edit, err := PrepareSharedInit(local, shared, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(shared, []byte("version: 1\n# new\n"), 0644); err != nil {
		t.Fatal(err)
	}
	copied := false
	if err = edit.Apply(func() error { copied = true; return nil }, nil); err == nil || copied {
		t.Fatalf("new file accepted: %v", err)
	}
}

func TestSharedInitRepairsMissingFile(t *testing.T) {
	d := t.TempDir()
	local := filepath.Join(d, "config.yaml")
	shared := filepath.Join(d, "replacement.yaml")
	os.WriteFile(local, []byte("shared: {path: ./missing.yaml}\ntargets: {}\n"), 0644)
	change, err := PrepareSharedInit(local, shared, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(change.Warnings) == 0 || !strings.Contains(change.Warnings[0], "missing") {
		t.Fatalf("missing reason: %v", change.Warnings)
	}
	if err := change.Apply(nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(shared); err != nil {
		t.Fatal(err)
	}
}
func TestSharedSkipCaseAndGlob(t *testing.T) {
	d := t.TempDir()
	local := filepath.Join(d, "config.yaml")
	os.WriteFile(local, []byte("shared:\n  path: ./missing.yaml\n"), 0644)
	edit, err := PrepareSharedSkip(local, "Rules*", false)
	if err != nil {
		t.Fatal(err)
	}
	if err = edit.Apply(nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = PrepareSharedSkip(local, "rules*", false); err == nil {
		t.Fatal("case-insensitive duplicate accepted")
	}
	edit, err = PrepareSharedSkip(local, "RULES*", true)
	if err != nil {
		t.Fatal(err)
	}
	if err = edit.Apply(nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = PrepareSharedSkip(local, "[", false); err == nil {
		t.Fatal("invalid glob accepted")
	}
}

func TestSharedAddPrivacyRefersToLocalConfig(t *testing.T) {
	// Secrets are built at run time, as shared_file_publish_test.go does.
	password := strings.Repeat("pw", 4)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	for secret, source := range map[string]string{password: "https://user:" + password + "@example.test/repo", token: "/tmp/" + token} {
		d := t.TempDir()
		local, shared := filepath.Join(d, "config.yaml"), filepath.Join(d, "shared.yaml")
		if err := os.WriteFile(shared, []byte("version: 1\n"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(local, []byte("shared: {path: ./shared.yaml}\nextras:\n  - name: rules\n    source: "+source+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
		_, err := PrepareSharedAdd(local, "rules")
		if err == nil || !strings.Contains(err.Error(), "repair the entry in config.yaml") || strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "at line") {
			t.Fatalf("privacy advice: %v", err)
		}
	}
}

func TestSharedAddDifferentDeclarationAdvice(t *testing.T) {
	d := t.TempDir()
	local := filepath.Join(d, "config.yaml")
	shared := filepath.Join(d, "shared.yaml")
	if err := os.WriteFile(local, []byte("shared: {path: ./shared.yaml}\nextras:\n  - name: rules\n    source: /tmp/local-rules\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shared, []byte("version: 1\nextras:\n  - name: rules\n    source: /tmp/shared-rules\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := PrepareSharedAdd(local, "rules")
	if err == nil || !strings.Contains(err.Error(), "remove the local override") || !strings.Contains(err.Error(), "edit the shared file") {
		t.Fatalf("missing recovery advice: %v", err)
	}
}

func TestSharedAddAbsoluteSourceInsideSharedFolderIsRelative(t *testing.T) {
	d := t.TempDir()
	got, _, err := toShared(ExtraConfig{Name: "rules", Source: filepath.Join(d, "rules")}, d)
	if err != nil || got.Source != "rules" {
		t.Fatalf("source = %q, error %v", got.Source, err)
	}
}

func TestSharedLocalizeFoldsUncopiedPaths(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	e := ExtraConfig{Name: "rules", Source: "~/rules", Targets: []ExtraTargetConfig{{Path: "~/target", Extension: "~/extension"}}}
	got, copies, err := toLocal(e, filepath.Join(home, "shared", "team.yaml"), filepath.Join(home, "local", "config.yaml"))
	if err != nil || len(copies) != 0 {
		t.Fatalf("localize: %+v %v", copies, err)
	}
	if got.Source != filepath.Join("~", "rules") || got.Targets[0].Path != filepath.Join("~", "target") || got.Targets[0].Extension != filepath.Join("~", "extension") {
		t.Fatalf("paths: %+v", got)
	}
}

func TestSharedAddCopiesRelativeExtensionFile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("transform.sh", []byte("fixture"), 0755); err != nil {
		t.Fatal(err)
	}
	sharedDir := filepath.Join(dir, "shared")
	extra := ExtraConfig{Name: "rules", Targets: []ExtraTargetConfig{{Extension: "./transform.sh"}}}
	moved, copies, err := toShared(extra, sharedDir)
	if err != nil {
		t.Fatal(err)
	}
	if moved.Targets[0].Extension != "./transform.sh" || len(copies) != 1 || copies[0].File != "transform.sh" || copies[0].To != sharedDir {
		t.Fatalf("moved: %+v copies: %+v", moved, copies)
	}
}
