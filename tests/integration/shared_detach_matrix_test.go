//go:build !online

package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/testutil"
)

// Each transition must clear the old placement without losing a local edit.
func TestSharedDetach_Matrix(t *testing.T) {
	modes := []struct {
		name, mode string
		single     bool
		extension  bool
	}{
		{"prepend", "prepend", true, false}, {"append", "append", true, false}, {"file-copy", "copy", true, false}, {"file-merge", "merge", true, false}, {"dir-merge", "merge", false, false}, {"dir-copy", "copy", false, false}, {"dir-extension", "copy", false, true},
	}
	for _, operation := range []string{"remove", "skip", "move"} {
		for _, tc := range modes {
			for _, edited := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/edited=%t", operation, tc.name, edited), func(t *testing.T) {
					sb := testutil.NewSandbox(t)
					defer sb.Cleanup()
					root := filepath.Dir(sb.ConfigPath)
					source := filepath.Join(root, "shared-source")
					target := filepath.Join(sb.Home, "old-target")
					moved := filepath.Join(sb.Home, "new-target")
					grWrite(t, filepath.Join(source, "rule.md"), "shared rule\n")
					if !tc.single {
						grWrite(t, filepath.Join(source, "clean.md"), "clean\n")
					}
					file := ""
					outputExt, extension := ".md", ""
					if tc.extension {
						outputExt = ".toml"
						extension = "        extension: passthrough\n"
						grWrite(t, filepath.Join(sb.Home, ".config", "skillshare", "extensions", "passthrough", "extension.yaml"), "run: [\"cat\"]\noutput_ext: toml\n")
					}
					if tc.single {
						file = "    file: rule.md\n"
					}
					declaration := func(path string) string {
						return "version: 1\nextras:\n  - name: team\n    source: ./shared-source\n" + file + "    targets:\n      - path: " + path + "\n        mode: " + tc.mode + "\n" + extension
					}
					grWrite(t, filepath.Join(root, "team.yaml"), declaration(target))
					base := "source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n"
					sb.WriteConfig(base)
					grWrite(t, filepath.Join(target, "neighbor.md"), "local neighbor\n")
					sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
					placed := filepath.Join(target, "rule"+outputExt)
					if _, err := os.Stat(placed); err != nil {
						t.Fatalf("placement missing: %v", err)
					}
					if edited {
						if tc.mode == "prepend" || tc.mode == "append" {
							data, err := os.ReadFile(placed)
							if err != nil {
								t.Fatal(err)
							}
							grWrite(t, placed, strings.Replace(string(data), "shared rule", "edited rule", 1))
						} else {
							if err := os.Remove(placed); err != nil {
								t.Fatal(err)
							}
							grWrite(t, placed, "edited rule\n")
						}
					}
					switch operation {
					case "remove":
						grWrite(t, filepath.Join(root, "team.yaml"), "version: 1\nextras: []\n")
						if err := os.Remove(filepath.Join(source, "rule.md")); err != nil {
							t.Fatal(err)
						}
						if !tc.single {
							if err := os.Remove(filepath.Join(source, "clean.md")); err != nil {
								t.Fatal(err)
							}
						}
					case "skip":
						sb.WriteConfig(strings.Replace(base, "path: ./team.yaml", "path: ./team.yaml, skip: {extras: [team]}", 1))
					case "move":
						grWrite(t, filepath.Join(root, "team.yaml"), declaration(moved))
					}
					result := sb.RunCLI("sync", "extras", "--json", "-g")
					result.AssertSuccess(t)
					var out struct {
						Detached struct {
							Removed  []string `json:"removed"`
							Retained []string `json:"retained"`
						} `json:"detached"`
					}
					if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
						t.Fatalf("JSON: %v: %s", err, result.Stdout)
					}
					if data, err := os.ReadFile(filepath.Join(target, "neighbor.md")); err != nil || string(data) != "local neighbor\n" {
						t.Fatalf("neighbor changed: %q %v", data, err)
					}
					if !tc.single {
						if _, err := os.Lstat(filepath.Join(target, "clean"+outputExt)); !os.IsNotExist(err) {
							t.Fatalf("unedited placement remains: %v", err)
						}
					}
					if edited {
						if len(out.Detached.Retained) == 0 {
							t.Fatalf("edit not reported: %s", result.Stdout)
						}
						if !tc.single {
							if !slices.Contains(out.Detached.Retained, placed) {
								t.Fatalf("edited path not reported: %s", result.Stdout)
							}
							if data, err := os.ReadFile(placed); err != nil || string(data) != "edited rule\n" {
								t.Fatalf("edit lost: %q %v", data, err)
							}
						} else {
							found := false
							for _, path := range out.Detached.Retained {
								data, err := os.ReadFile(path)
								if err == nil && strings.Contains(string(data), "edited rule") {
									found = true
								}
							}
							if !found {
								t.Fatalf("edited backup not reported: %s", result.Stdout)
							}
						}
					} else {
						if _, err := os.Lstat(placed); !os.IsNotExist(err) {
							t.Fatalf("old placement remains: %v, %s", err, result.Stdout)
						}
						if len(out.Detached.Removed) == 0 {
							t.Fatalf("removal not reported: %s", result.Stdout)
						}
					}
					if operation == "move" {
						if _, err := os.Stat(filepath.Join(moved, "rule"+outputExt)); err != nil {
							t.Fatalf("new placement: %v", err)
						}
					}
				})
			}
		}
	}
}

func TestSharedDetach_SyncAllTextAndJSON(t *testing.T) {
	for _, jsonOutput := range []bool{false, true} {
		t.Run(fmt.Sprintf("json=%t", jsonOutput), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := filepath.Dir(sb.ConfigPath)
			target := filepath.Join(sb.Home, "target")
			grWrite(t, filepath.Join(root, "source-extra", "rule.md"), "shared\n")
			grWrite(t, filepath.Join(root, "team.yaml"), "version: 1\nextras:\n  - name: team\n    source: ./source-extra\n    targets:\n      - path: "+target+"\n        mode: copy\n")
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n")
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			grWrite(t, filepath.Join(root, "team.yaml"), "version: 1\nextras: []\n")
			args := []string{"sync", "--all", "-g"}
			if jsonOutput {
				args = append(args, "--json")
			}
			r := sb.RunCLI(args...)
			r.AssertSuccess(t)
			if _, err := os.Lstat(filepath.Join(target, "rule.md")); !os.IsNotExist(err) {
				t.Fatalf("placement remains: %v", err)
			}
			if !jsonOutput && !strings.Contains(r.Stdout, "Detached") {
				t.Fatalf("missing report: %s", r.Stdout)
			}
		})
	}
}

func TestSharedDetach_StateTransitions(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SourcePath
	target := filepath.Join(sb.Home, "target")
	grWrite(t, filepath.Join(root, "extra", "rule.md"), "shared\n")
	decl := "version: 1\nextras:\n  - name: team\n    source: ./extra\n    targets:\n      - path: " + target + "\n        mode: copy\n"
	first := filepath.Join(root, "first.yaml")
	second := filepath.Join(root, "second.yaml")
	grWrite(t, first, decl)
	grWrite(t, second, "version: 1\nextras: []\n")
	base := "source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + first + "}\n"
	sb.WriteConfig(base)
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	path, err := config.SharedFileStatePath(sb.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	grWrite(t, first, "version: 2\n")
	bad := sb.RunCLI("sync", "extras", "-g")
	if bad.ExitCode == 0 {
		t.Fatalf("invalid file accepted: %s", bad.Stdout)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("invalid file changed state: %v", err)
	}
	grWrite(t, first, "version: 1\nextras: []\n")
	sb.RunCLI("sync", "extras", "--dry-run", "-g").AssertSuccess(t)
	after, err = os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("dry run changed state: %v", err)
	}
	placed := filepath.Join(target, "rule.md")
	if _, err := os.Stat(placed); err != nil {
		t.Fatalf("dry run changed placement: %v", err)
	}
	sb.WriteConfig(strings.Replace(base, first, second, 1))
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	if _, err := os.Lstat(placed); !os.IsNotExist(err) {
		t.Fatalf("changed pointer left placement: %v", err)
	}
	after, err = os.ReadFile(path)
	if err != nil || !strings.Contains(string(after), "first.yaml") || !strings.Contains(string(after), "second.yaml") || strings.Contains(string(after), "name: team") {
		t.Fatalf("state after pointer change: %s %v", after, err)
	}
}

func TestSharedDetach_OverrideAndPointerRemoval(t *testing.T) {
	for _, transition := range []string{"override", "remove-pointer"} {
		t.Run(transition, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := filepath.Dir(sb.ConfigPath)
			target := filepath.Join(sb.Home, "shared-target")
			local := filepath.Join(sb.Home, "local-target")
			grWrite(t, filepath.Join(root, "shared-extra", "rule.md"), "shared\n")
			grWrite(t, filepath.Join(root, "local-extra", "rule.md"), "local\n")
			grWrite(t, filepath.Join(root, "team.yaml"), "version: 1\nextras:\n  - name: team\n    source: ./shared-extra\n    targets:\n      - path: "+target+"\n        mode: copy\n")
			base := "source: " + sb.SourcePath + "\ntargets: {}\n"
			sb.WriteConfig(base + "shared: {path: ./team.yaml}\n")
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			if transition == "override" {
				base += "shared: {path: ./team.yaml}\nextras:\n  - name: team\n    source: " + filepath.Join(root, "local-extra") + "\n    targets:\n      - path: " + local + "\n        mode: copy\n"
			}
			sb.WriteConfig(base)
			r := sb.RunCLI("sync", "extras", "--json", "-g")
			r.AssertSuccess(t)
			if _, err := os.Lstat(filepath.Join(target, "rule.md")); !os.IsNotExist(err) {
				t.Fatalf("old placement remains: %v", err)
			}
			if transition == "override" {
				if data, err := os.ReadFile(filepath.Join(local, "rule.md")); err != nil || string(data) != "local\n" {
					t.Fatalf("override missing: %q %v", data, err)
				}
			}
			if !strings.Contains(r.Stdout, "detached") {
				t.Fatalf("missing detach report: %s", r.Stdout)
			}
		})
	}
}

func TestSharedDetach_AllJSONWarnsForDamagedMarker(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	source := filepath.Join(root, "extra")
	target := filepath.Join(sb.Home, "target")
	shared := filepath.Join(root, "team.yaml")
	grWrite(t, filepath.Join(source, "rule.md"), "shared\n")
	grWrite(t, shared, "version: 1\nextras:\n  - name: team\n    source: ./extra\n    file: rule.md\n    targets:\n      - path: "+target+"\n        mode: prepend\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n")
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	placed := filepath.Join(target, "rule.md")
	grWrite(t, placed, "<!-- skillshare:extra broken -->\n")
	grWrite(t, shared, "version: 1\nextras: []\n")
	goodSource := filepath.Join(root, "good")
	goodTarget := filepath.Join(sb.Home, "good-target")
	grWrite(t, filepath.Join(goodSource, "good.md"), "good\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\nextras:\n  - name: good\n    source: " + goodSource + "\n    targets:\n      - path: " + goodTarget + "\n        mode: copy\n")
	result := sb.RunCLI("sync", "--all", "--json", "-g")
	var out struct {
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("JSON: %v: %s", err, result.Stdout)
	}
	if !strings.Contains(strings.Join(out.Warnings, "\n"), placed) {
		t.Fatalf("missing target warning: %s", result.Stdout)
	}
	if _, err := os.Stat(filepath.Join(goodTarget, "good.md")); err != nil {
		t.Fatalf("other extra did not sync: %v", err)
	}
}
func TestSharedDetach_BadStateStopsExtras(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	target := filepath.Join(sb.Home, "target")
	grWrite(t, filepath.Join(root, "extra", "rule.md"), "rule\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: local\n    source: " + filepath.Join(root, "extra") + "\n    targets:\n      - path: " + target + "\n        mode: copy\n")
	state, err := config.SharedFileStatePath(sb.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	grWrite(t, state, "invalid: [\n")
	result := sb.RunCLI("sync", "extras", "--json", "-g")
	if result.ExitCode == 0 || !strings.Contains(result.Stdout, "error") {
		t.Fatalf("state error not reported: %s %s", result.Stdout, result.Stderr)
	}
	if _, err := os.Stat(filepath.Join(target, "rule.md")); !os.IsNotExist(err) {
		t.Fatalf("sync ran with bad state: %v", err)
	}
}

func TestSharedDetach_AllJSONStopsOnBadState(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	target := filepath.Join(sb.Home, "target")
	grWrite(t, filepath.Join(root, "extra", "rule.md"), "rule\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: local\n    source: " + filepath.Join(root, "extra") + "\n    targets:\n      - path: " + target + "\n        mode: copy\n")
	state, err := config.SharedFileStatePath(sb.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	grWrite(t, state, "invalid: [\n")
	result := sb.RunCLI("sync", "--all", "--json", "-g")
	if result.ExitCode == 0 || !strings.Contains(result.Stdout, "cannot read shared file state") {
		t.Fatalf("state error not reported: %s %s", result.Stdout, result.Stderr)
	}
	if _, err := os.Stat(filepath.Join(target, "rule.md")); !os.IsNotExist(err) {
		t.Fatalf("sync ran with bad state: %v", err)
	}
}

func TestSharedDetach_PreservesIdenticalCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	target := filepath.Join(sb.Home, "target")
	grWrite(t, filepath.Join(root, "extra", "rule.md"), "rule\n")
	grWrite(t, filepath.Join(target, "rule.md"), "rule\n")
	shared := filepath.Join(root, "team.yaml")
	grWrite(t, shared, "version: 1\nextras:\n  - name: team\n    source: ./extra\n    targets:\n      - path: "+target+"\n        mode: copy\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n")
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml, skip: {extras: [team]}}\n")
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	if data, err := os.ReadFile(filepath.Join(target, "rule.md")); err != nil || string(data) != "rule\n" {
		t.Fatalf("pre-existing copy lost: %q %v", data, err)
	}
}

func TestSharedDetach_LocalCopyDoesNotWriteManifest(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	target := filepath.Join(sb.Home, "target")
	grWrite(t, filepath.Join(root, "extra", "rule.md"), "rule\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: local\n    source: " + filepath.Join(root, "extra") + "\n    targets:\n      - path: " + target + "\n        mode: copy\n")
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	if _, err := os.Lstat(filepath.Join(target, ".skillshare-manifest.json")); !os.IsNotExist(err) {
		t.Fatalf("manifest created: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(target, "rule.md")); err != nil || string(data) != "rule\n" {
		t.Fatalf("copy: %q %v", data, err)
	}
}

func TestSharedDetach_BadExtraDoesNotStopOthers(t *testing.T) {
	for _, failure := range []string{"missing-source", "unknown-extension"} {
		t.Run(failure, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := filepath.Dir(sb.ConfigPath)
			good, bad := filepath.Join(root, "fixtures", "good"), filepath.Join(root, "fixtures", "bad")
			target := filepath.Join(sb.Home, "target")
			grWrite(t, filepath.Join(good, "good.md"), "good\n")
			extension := ""
			if failure == "unknown-extension" {
				grWrite(t, filepath.Join(bad, "bad.md"), "bad\n")
				extension = "        extension: missing-extension\n"
			}
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: bad\n    source: " + bad + "\n    targets:\n      - path: " + filepath.Join(sb.Home, "bad-target") + "\n        mode: copy\n" + extension + "  - name: good\n    source: " + good + "\n    targets:\n      - path: " + target + "\n        mode: copy\n")
			result := sb.RunCLI("sync", "extras", "--json", "-g")
			if data, err := os.ReadFile(filepath.Join(target, "good.md")); err != nil || string(data) != "good\n" {
				t.Fatalf("good extra not synced: %q %v: %s %s", data, err, result.Stdout, result.Stderr)
			}
		})
	}
}

func TestSharedDetach_PlacedEntries(t *testing.T) {
	for _, tc := range []struct{ name, mode, file, replacement, operation string }{
		{"hidden link removed", "merge", ".hidden.md", "", "remove"},
		{"hidden link skipped", "merge", ".hidden.md", "", "skip"},
		{"hidden link moved", "merge", ".hidden.md", "", "move"},
		{"copy replaced by link", "copy", "rule.md", "link", "remove"},
		{"copy replaced by directory", "copy", "rule.md", "directory", "remove"},
		{"copy under replaced parent", "copy", "nested/rule.md", "parent", "remove"},
		{"copy under replaced ancestor", "copy", "nested/deep/rule.md", "ancestor", "remove"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := filepath.Dir(sb.ConfigPath)
			source, target := filepath.Join(root, "shared-source"), filepath.Join(sb.Home, "target")
			placed := filepath.Join(target, tc.file)
			grWrite(t, filepath.Join(source, tc.file), "shared\n")
			shared := filepath.Join(root, "team.yaml")
			grWrite(t, shared, "version: 1\nextras:\n  - name: team\n    source: ./shared-source\n    targets:\n      - path: "+target+"\n        mode: "+tc.mode+"\n")
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n")
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			if tc.replacement != "" {
				if err := os.Remove(placed); err != nil {
					t.Fatal(err)
				}
				switch tc.replacement {
				case "file":
					grWrite(t, placed, "local\n")
				case "link":
					outside := filepath.Join(sb.Home, "outside.md")
					grWrite(t, outside, "outside\n")
					if err := os.Symlink(outside, placed); err != nil {
						t.Fatal(err)
					}
				case "directory":
					if err := os.Mkdir(placed, 0755); err != nil {
						t.Fatal(err)
					}
				case "parent", "ancestor":
					parent := filepath.Dir(placed)
					if tc.replacement == "ancestor" {
						if err := os.Remove(parent); err != nil {
							t.Fatal(err)
						}
						parent = filepath.Dir(parent)
					}
					if err := os.Remove(parent); err != nil {
						t.Fatal(err)
					}
					outside := filepath.Join(sb.Home, "outside")
					grWrite(t, filepath.Join(outside, "rule.md"), "outside\n")
					if err := os.Symlink(outside, parent); err != nil {
						t.Fatal(err)
					}
				}
			}
			switch tc.operation {
			case "skip":
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml, skip: {extras: [team]}}\n")
			case "move":
				grWrite(t, shared, "version: 1\nextras:\n  - name: team\n    source: ./shared-source\n    targets:\n      - path: "+filepath.Join(sb.Home, "moved")+"\n        mode: "+tc.mode+"\n")
			default:
				grWrite(t, shared, "version: 1\nextras: []\n")
			}
			result := sb.RunCLI("sync", "extras", "--json", "-g")
			result.AssertSuccess(t)
			var out struct {
				Detached struct{ Removed, Retained []string } `json:"detached"`
			}
			if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
				t.Fatal(err)
			}
			if tc.replacement == "" {
				if _, err := os.Lstat(placed); !os.IsNotExist(err) || !slices.Contains(out.Detached.Removed, placed) {
					t.Fatalf("hidden placement remains or unreported: %v %s", err, result.Stdout)
				}
			} else if !slices.Contains(out.Detached.Retained, placed) {
				t.Fatalf("replacement not retained: %s", result.Stdout)
			}
		})
	}
}

func TestSharedDetach_PreservesIdenticalSingleFileCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	target := filepath.Join(sb.Home, "target")
	grWrite(t, filepath.Join(root, "shared-source", "rule.md"), "shared\n")
	grWrite(t, filepath.Join(target, "rule.md"), "shared\n")
	shared := filepath.Join(root, "team.yaml")
	grWrite(t, shared, "version: 1\nextras:\n  - name: team\n    source: ./shared-source\n    file: rule.md\n    targets:\n      - path: "+target+"\n        mode: copy\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n")
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	grWrite(t, shared, "version: 1\nextras: []\n")
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(target, "rule.md")); got != "shared\n" {
		t.Fatalf("target content = %q", got)
	}
}
