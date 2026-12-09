//go:build !online

package integration

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

func TestSharedCommandInitMoveAndStatus(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("git_root: root\nsource: " + sb.SourcePath + "\ntargets: {}\nextras: [{name: rules}]\n")
	before, err := os.ReadFile(sb.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(filepath.Dir(sb.ConfigPath), "config.shared.yaml")
	preview := sb.RunCLI("shared", "init", "--move", "extras", "--dry-run")
	preview.AssertSuccess(t)
	if strings.Contains(preview.Output(), "skillshare sync extras") {
		t.Fatalf("dry run suggests sync: %s", preview.Output())
	}
	after, err := os.ReadFile(sb.ConfigPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("preview changed config: %v", err)
	}
	if _, err := os.Stat(shared); !os.IsNotExist(err) {
		t.Fatalf("preview created shared file: %v", err)
	}
	sb.RunCLI("shared", "init", "--move", "extras").AssertSuccess(t)
	a := sb.RunCLI("shared", "status", "--json")
	a.AssertSuccess(t)
	a.AssertOutputContains(t, `"name": "rules"`)
	a.AssertOutputContains(t, `"origin": "shared"`)
	b := sb.RunCLI("shared", "status", "--json")
	b.AssertSuccess(t)
	if a.Stdout != b.Stdout {
		t.Fatal("status JSON is not stable")
	}
	sb.RunCLI("shared", "localize", "extras", "rules").AssertSuccess(t)
	sb.RunCLI("shared", "skip", "extras", "RULES").AssertSuccess(t)
	sb.RunCLI("shared", "unskip", "extras", "rules").AssertSuccess(t)
}

func TestSharedCommandCollisionAndUnavailable(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	localDir := filepath.Dir(sb.ConfigPath)
	sharedDir := filepath.Join(sb.Home, "shared")
	if err := os.MkdirAll(filepath.Join(localDir, "rules"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(localDir, "rules", "a"), []byte("first"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(sharedDir, "rules"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sharedDir, "rules", "a"), []byte("second"), 0644); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(sharedDir, "shared.yaml")
	if err := os.WriteFile(shared, []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("targets: {}\nshared: {path: " + shared + "}\nextras: [{name: rules, source: ./rules}]\n")
	before, _ := os.ReadFile(sb.ConfigPath)
	sharedBefore, _ := os.ReadFile(shared)
	res := sb.RunCLIInDir(localDir, "shared", "add", "extras", "rules")
	if res.ExitCode == 0 {
		t.Fatal("collision accepted")
	}
	res.AssertOutputContains(t, "collision")
	after, _ := os.ReadFile(sb.ConfigPath)
	sharedAfter, _ := os.ReadFile(shared)
	if !bytes.Equal(before, after) || !bytes.Equal(sharedBefore, sharedAfter) {
		t.Fatal("collision changed configuration")
	}
	if err := os.WriteFile(shared, []byte("version: 99\n"), 0644); err != nil {
		t.Fatal(err)
	}
	status := sb.RunCLI("shared", "status", "--json")
	status.AssertSuccess(t)
	status.AssertOutputContains(t, `"unavailable"`)
	status.AssertOutputContains(t, `"origin": "local"`)
	sb.RunCLI("shared", "skip", "extras", "rules").AssertSuccess(t)
}

func TestSharedCommandAddLocalizeRoundTrip(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	localDir := filepath.Dir(sb.ConfigPath)
	rules := filepath.Join(localDir, "resource")
	extension := filepath.Join(localDir, "transform")
	target := filepath.Join(sb.Home, "destination")
	for _, dir := range []string{rules, extension} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(rules, "one.md"), []byte("rule\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extension, "extension.yaml"), []byte("run: [cat]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n    source: ./resource\n    targets:\n      - path: " + target + "\n        extension: ./transform\n")
	sync := func(dir string) {
		t.Helper()
		result := sb.RunCLIInDir(dir, "sync", "extras", "-g")
		result.AssertSuccess(t)
		data, err := os.ReadFile(filepath.Join(target, "one.md"))
		if err != nil || string(data) != "rule\n" {
			t.Fatalf("sync content %q: %v; output: %s", data, err, result.Output())
		}
	}
	sync(localDir)
	sb.RunCLI("shared", "init").AssertSuccess(t)
	sb.RunCLIInDir(localDir, "shared", "add", "extras", "rules").AssertSuccess(t)
	sharedDir := sb.SourcePath
	if sharedDir == localDir {
		t.Fatal("shared and local files must be in different folders")
	}
	for path, want := range map[string]string{"resource/one.md": "rule\n", "transform/extension.yaml": "run: [cat]\n"} {
		data, err := os.ReadFile(filepath.Join(sharedDir, path))
		if err != nil || string(data) != want {
			t.Fatalf("copied %s: %q %v", path, data, err)
		}
	}
	sharedCfg, err := config.LoadReadOnlyPath(sb.ConfigPath)
	if err != nil || len(sharedCfg.SharedExtras()) != 1 {
		t.Fatalf("shared config: %v", err)
	}

	sync(sb.Home)
	sb.RunCLI("shared", "localize", "extras", "rules").AssertSuccess(t)
	localized, err := config.LoadReadOnlyPath(sb.ConfigPath)
	if err != nil || len(localized.Extras) != 1 {
		t.Fatalf("localized config: %v", err)
	}
	if localized.Extras[0].Source != rules || localized.Extras[0].Targets[0].Extension != utils.FoldHomePathWith(extension, sb.Home) {
		t.Fatalf("localized references do not point to local copies: %+v", localized.Extras[0])
	}
	sync(sb.Home)
}

func TestSharedCommandOplogAndDryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("git_root: root\nsource: " + sb.SourcePath + "\ntargets: {}\nextras: [{name: rules}]\n")
	log := filepath.Join(sb.Home, ".local", "state", "skillshare", "logs", "operations.log")
	sb.RunCLI("shared", "init", "--move", "extras", "--dry-run").AssertSuccess(t)
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatalf("dry run created oplog: %v", err)
	}
	sb.RunCLI("shared", "init").AssertSuccess(t)
	sb.RunCLI("shared", "add", "extras", "rules").AssertSuccess(t)
	sb.RunCLI("shared", "localize", "extras", "rules").AssertSuccess(t)
	sb.RunCLI("shared", "skip", "extras", "rules").AssertSuccess(t)
	sb.RunCLI("shared", "unskip", "extras", "rules").AssertSuccess(t)
	sb.RunCLI("shared", "add", "extras", "missing").AssertFailure(t)
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var entry struct {
			Args map[string]json.RawMessage `json:"args"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		if string(entry.Args["copies"]) != "[]" {
			t.Errorf("expected empty copies array: %s", line)
		}
	}
	for _, cmd := range []string{"shared-init", "shared-add", "shared-localize", "shared-skip", "shared-unskip"} {
		want := 1
		if cmd == "shared-add" {
			want++
		}
		if strings.Count(string(data), `"cmd":"`+cmd+`"`) != want {
			t.Fatalf("expected %d %s entries: %s", want, cmd, data)
		}
	}
}

func TestSharedCommandModeKindsAndGitRootWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras: [{name: rules}]\n")
	sb.RunCLI("shared", "status", "-p").AssertFailure(t)
	res := sb.RunCLI("shared", "add", "hooks", "item")
	res.AssertFailure(t)
	res.AssertOutputContains(t, "later version")
	res = sb.RunCLI("shared", "init", "--move", "extras", "--dry-run")
	res.AssertSuccess(t)
	res.AssertOutputContains(t, "files do not travel")
	sb.WriteConfig("git_root: root\nsource: " + sb.SourcePath + "\ntargets: {}\n")
	res = sb.RunCLI("shared", "init", "--dry-run")
	res.AssertSuccess(t)
	if strings.Contains(res.Output(), "outside the Git root") {
		t.Fatalf("unexpected root warning: %s", res.Output())
	}
}

func TestSharedCommandDryRunSnapshot(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	localDir := filepath.Dir(sb.ConfigPath)
	sharedDir := filepath.Join(sb.Home, "shared")
	if err := os.MkdirAll(filepath.Join(localDir, "rules"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(localDir, "rules", "item"), []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("git_root: root\nsource: " + sb.SourcePath + "\ntargets: {}\nextras: [{name: rules, source: ./rules}]\n")
	snapshot := func() map[string]string {
		t.Helper()
		result := map[string]string{}
		err := filepath.Walk(sb.Home, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(sb.Home, path)
			if err != nil {
				return err
			}
			if info.IsDir() {
				result[rel] = "dir:" + info.Mode().String()
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			result[rel] = info.Mode().String() + ":" + string(data)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	before := snapshot()
	sb.RunCLIInDir(localDir, "shared", "init", "--path", filepath.Join(sharedDir, "team.yaml"), "--move", "extras", "--dry-run").AssertSuccess(t)
	if after := snapshot(); !reflect.DeepEqual(before, after) {
		t.Fatalf("dry run changed sandbox: before=%v after=%v", before, after)
	}
	sb.RunCLI("shared", "init", "--path", filepath.Join(sharedDir, "team.yaml")).AssertSuccess(t)
	before = snapshot()
	sb.RunCLIInDir(localDir, "shared", "add", "extras", "rules", "--dry-run").AssertSuccess(t)
	if after := snapshot(); !reflect.DeepEqual(before, after) {
		t.Fatalf("add dry run changed sandbox: before=%v after=%v", before, after)
	}
}

func TestSharedCommandStatusJSONOriginsStable(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	shared := filepath.Join(filepath.Dir(sb.ConfigPath), "team.yaml")
	if err := os.WriteFile(shared, []byte("version: 1\nextras: [{name: shared}, {name: overridden}, {name: skipped}]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("targets: {}\nextras: [{name: local}, {name: overridden}]\nshared: {path: ./team.yaml, skip: {extras: [skipped]}}\n")
	check := func(want map[string]string, unavailable bool) {
		t.Helper()
		a := sb.RunCLI("shared", "status", "--json")
		a.AssertSuccess(t)
		b := sb.RunCLI("shared", "status", "--json")
		b.AssertSuccess(t)
		if a.Stdout != b.Stdout {
			t.Fatal("unstable JSON")
		}
		var got struct {
			Entries []struct {
				Name   string `json:"name"`
				Origin string `json:"origin"`
			} `json:"entries"`
			Unavailable json.RawMessage `json:"unavailable"`
		}
		if err := json.Unmarshal([]byte(a.Stdout), &got); err != nil {
			t.Fatal(err)
		}
		actual := map[string]string{}
		for _, e := range got.Entries {
			if _, ok := actual[e.Name]; ok || e.Origin == "" {
				t.Fatalf("duplicate or missing origin: %+v", got.Entries)
			}
			actual[e.Name] = e.Origin
		}
		if !reflect.DeepEqual(actual, want) || (len(got.Unavailable) > 0) != unavailable {
			t.Fatalf("unexpected status: %s", a.Stdout)
		}
	}
	check(map[string]string{"local": "local", "overridden": "overrides-shared", "skipped": "skipped", "shared": "shared"}, false)
	if err := os.WriteFile(shared, []byte("version: 99\n"), 0644); err != nil {
		t.Fatal(err)
	}
	check(map[string]string{"local": "local", "overridden": "local"}, true)
}

func TestSharedCommandSecondMachineAdoptsPulledFile(t *testing.T) {
	first := testutil.NewSandbox(t)
	defer first.Cleanup()
	second := testutil.NewSandbox(t)
	defer second.Cleanup()
	first.WriteConfig("git_root: skills\nsource: " + first.SourcePath + "\ntargets: {}\nextras: [{name: rules}]\n")
	first.RunCLI("shared", "init", "--move", "extras").AssertSuccess(t)
	data, err := os.ReadFile(filepath.Join(first.SourcePath, "config.shared.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(second.SourcePath, "config.shared.yaml"), data, 0644); err != nil {
		t.Fatal(err)
	}
	second.WriteConfig("git_root: skills\nsource: " + second.SourcePath + "\ntargets: {}\n")
	second.RunCLI("shared", "init").AssertSuccess(t)
	status := second.RunCLI("shared", "status", "--json")
	status.AssertSuccess(t)
	status.AssertOutputContains(t, `"origin": "shared"`)
	second.RunCLI("sync", "extras", "-g").AssertSuccess(t)
}

func TestSharedCommandTravelWarnings(t *testing.T) {
	for _, action := range []string{"init", "add"} {
		for _, layout := range []string{"default", "extras_source", "outside_source", "extras_root"} {
			t.Run(action+"/"+layout, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				settings := "git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\n"
				extra := "extras: [{name: rules}]\n"
				switch layout {
				case "extras_source":
					settings += "extras_source: " + filepath.Join(sb.Home, "other-extras") + "\n"
				case "outside_source":
					extra = "extras: [{name: rules, source: " + filepath.Join(sb.Home, "outside") + "}]\n"
				case "extras_root":
					settings = "git_root: extras\nsource: " + sb.SourcePath + "\ntargets: {}\n"
				}
				sb.WriteConfig(settings + extra)
				var result *testutil.Result
				if action == "init" {
					result = sb.RunCLI("shared", "init", "--move", "extras", "--dry-run")
				} else {
					sb.RunCLI("shared", "init").AssertSuccess(t)
					result = sb.RunCLI("shared", "add", "extras", "rules", "--dry-run")
				}
				result.AssertSuccess(t)
				has := strings.Contains(result.Output(), "files do not travel")
				if has != (layout != "extras_root") {
					t.Fatalf("warning=%v: %s", has, result.Output())
				}
			})
		}
	}
}

func TestSharedCommandLocalizeCopiesAndRefusesCollision(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	localDir := filepath.Dir(sb.ConfigPath)
	shared := filepath.Join(sb.SourcePath, "config.shared.yaml")
	source := filepath.Join(sb.SourcePath, "rules")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "one"), []byte("shared"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shared, []byte("version: 1\nextras:\n  - name: rules\n    source: ./rules\n    targets:\n      - path: "+filepath.Join(sb.Home, "target")+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\nshared:\n  path: " + shared + "\ntargets: {}\n")
	dest := filepath.Join(localDir, "rules")
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "one"), []byte("different"), 0644); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(sb.ConfigPath)
	if result := sb.RunCLI("shared", "localize", "extras", "rules"); result.ExitCode == 0 {
		t.Fatal("collision accepted")
	}
	after, _ := os.ReadFile(sb.ConfigPath)
	if !bytes.Equal(before, after) {
		t.Fatal("config changed after collision")
	}
	if err := os.Remove(filepath.Join(dest, "one")); err != nil {
		t.Fatal(err)
	}
	result := sb.RunCLI("shared", "localize", "extras", "rules", "--dry-run")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Copy:")
	if _, err := os.Stat(filepath.Join(dest, "one")); !os.IsNotExist(err) {
		t.Fatal("dry run copied file")
	}
	sb.RunCLI("shared", "localize", "extras", "rules").AssertSuccess(t)
	data, err := os.ReadFile(filepath.Join(dest, "one"))
	if err != nil || string(data) != "shared" {
		t.Fatalf("copy: %q %v", data, err)
	}
	cfg, err := config.LoadReadOnlyPath(sb.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Extras) != 1 || cfg.Extras[0].Source != dest {
		t.Fatalf("local source: %+v", cfg.Extras)
	}
}

func TestSharedCommandSingleFileDelivery(t *testing.T) {
	for _, mode := range []string{"prepend", "append", "import"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			local := filepath.Dir(sb.ConfigPath)
			src := filepath.Join(local, "resource")
			dest := filepath.Join(sb.Home, "target")
			if err := os.MkdirAll(src, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(dest, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "AGENTS.md"), []byte("unique-shared-content\n"), 0644); err != nil {
				t.Fatal(err)
			}
			sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n    source: ./resource\n    file: AGENTS.md\n    targets:\n      - path: " + dest + "\n        mode: " + mode + "\n        as: target.md\n")
			sb.RunCLIInDir(local, "sync", "extras", "-g").AssertSuccess(t)
			if _, e := os.Stat(filepath.Join(src, "AGENTS.md")); e != nil {
				t.Fatalf("source after sync: %v", e)
			}
			sb.RunCLI("shared", "init").AssertSuccess(t)
			if _, e := os.Stat(filepath.Join(src, "AGENTS.md")); e != nil {
				t.Fatalf("source after init: %v", e)
			}
			before, err := os.ReadFile(filepath.Join(dest, "target.md"))
			if err != nil {
				t.Fatal(err)
			}
			sb.RunCLIInDir(local, "shared", "add", "extras", "rules", "--dry-run").AssertSuccess(t)
			after, err := os.ReadFile(filepath.Join(dest, "target.md"))
			if err != nil || string(after) != string(before) {
				t.Fatalf("dry run changed delivery: %q %v", after, err)
			}
			sb.RunCLIInDir(local, "shared", "add", "extras", "rules").AssertSuccess(t)
			data, err := os.ReadFile(filepath.Join(dest, "target.md"))
			if err != nil {
				t.Fatal(err)
			}
			marker := "unique-shared-content"
			if mode == "import" {
				marker = "@"
			}
			if strings.Count(string(data), marker) != 1 {
				t.Fatalf("delivery: %s", data)
			}
			if mode == "import" && !strings.Contains(string(data), "@"+filepath.Join(sb.SourcePath, "resource", "AGENTS.md")) {
				t.Fatalf("import does not point to new source: %s", data)
			}
			sb.RunCLI("shared", "skip", "extras", "rules").AssertSuccess(t)
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			data, err = os.ReadFile(filepath.Join(dest, "target.md"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if strings.Contains(string(data), marker) {
				t.Fatalf("skipped delivery remains: %s", data)
			}
		})
	}
}

func TestSharedCommandSingleFileSkipBeforeSync(t *testing.T) {
	for _, mode := range []string{"prepend", "append", "import"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			local := filepath.Dir(sb.ConfigPath)
			src := filepath.Join(local, "resource")
			dst := filepath.Join(sb.Home, "target")
			os.MkdirAll(src, 0755)
			os.MkdirAll(dst, 0755)
			os.WriteFile(filepath.Join(src, "AGENTS.md"), []byte("unique-content\n"), 0644)
			sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n    source: ./resource\n    file: AGENTS.md\n    targets:\n      - path: " + dst + "\n        mode: " + mode + "\n        as: target.md\n")
			sb.RunCLIInDir(local, "sync", "extras", "-g").AssertSuccess(t)
			sb.RunCLI("shared", "init").AssertSuccess(t)
			sb.RunCLIInDir(local, "shared", "add", "extras", "rules").AssertSuccess(t)
			sb.RunCLI("shared", "skip", "extras", "rules").AssertSuccess(t)
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			b, err := os.ReadFile(filepath.Join(dst, "target.md"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if strings.Contains(string(b), "unique-content") || strings.Contains(string(b), "@") {
				t.Fatalf("delivery remains: %s", b)
			}
		})
	}
}

func TestReviewLocalizeSourceSurvivesSync(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sharedDir := filepath.Join(sb.Home, "team")
	if err := os.MkdirAll(filepath.Join(sharedDir, "rules"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sharedDir, "rules", "r.md"), []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(sharedDir, "shared.yaml")
	target := filepath.Join(sb.Home, "out")
	if err := os.WriteFile(shared, []byte("version: 1\nextras: [{name: rules, source: rules, targets: [{path: "+target+"}]}]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("targets: {}\nshared: {path: " + shared + "}\n")
	sb.RunCLI("shared", "localize", "extras", "rules").AssertSuccess(t)
	result := sb.RunCLI("sync", "extras", "-g")
	result.AssertSuccess(t)
	if data, err := os.ReadFile(filepath.Join(target, "r.md")); err != nil || string(data) != "rule" {
		t.Fatalf("localized extra did not sync: %q %v; %s", data, err, result.Output())
	}
}

func TestReviewSharedWarnings(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras: [{name: local}]\n")
	outside := filepath.Join(sb.Home, "outside", "shared.yaml")
	if err := os.MkdirAll(filepath.Dir(outside), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outside, []byte("version: 1\nextras: [{name: shared-rule}]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	result := sb.RunCLI("shared", "init", "--path", outside)
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "files do not travel: "+outside)
	result = sb.RunCLI("shared", "skip", "extras", "not-yet-*")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "skip pattern \"not-yet-*\" matches no extras")
	result = sb.RunCLI("shared", "skip", "extras", "LOCAL")
	result.AssertSuccess(t)
	if strings.Contains(result.Output(), "matches no extras") {
		t.Fatalf("matched local extra warned: %s", result.Output())
	}
	result = sb.RunCLI("shared", "skip", "extras", "SHARED-*")
	result.AssertSuccess(t)
	if strings.Contains(result.Output(), "matches no extras") {
		t.Fatalf("matched shared extra warned: %s", result.Output())
	}
}

func TestSharedCommandSingleFileMoveAndLocalize(t *testing.T) {
	for _, action := range []string{"init", "localize"} {
		t.Run(action, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			local := filepath.Dir(sb.ConfigPath)
			src := filepath.Join(local, "resource")
			dest := filepath.Join(sb.Home, "target")
			if err := os.MkdirAll(src, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(dest, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "AGENTS.md"), []byte("unique-content\n"), 0644); err != nil {
				t.Fatal(err)
			}
			sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n    source: ./resource\n    file: AGENTS.md\n    targets:\n      - path: " + dest + "\n        mode: import\n        as: target.md\n")
			sb.RunCLIInDir(local, "sync", "extras", "-g").AssertSuccess(t)
			if action == "init" {
				sb.RunCLIInDir(local, "shared", "init", "--move", "extras").AssertSuccess(t)
			} else {
				sb.RunCLI("shared", "init").AssertSuccess(t)
				sb.RunCLIInDir(local, "shared", "add", "extras", "rules").AssertSuccess(t)
				sb.RunCLI("shared", "localize", "extras", "rules").AssertSuccess(t)
			}
			want := filepath.Join(sb.SourcePath, "resource", "AGENTS.md")
			if action == "localize" {
				want = filepath.Join(src, "AGENTS.md")
			}
			data, err := os.ReadFile(filepath.Join(dest, "target.md"))
			if err != nil || strings.Count(string(data), "@") != 1 || !strings.Contains(string(data), "@"+want) {
				t.Fatalf("delivery: %q, want import of %s: %v", data, want, err)
			}
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			data, err = os.ReadFile(filepath.Join(dest, "target.md"))
			if err != nil || strings.Count(string(data), "@") != 1 || !strings.Contains(string(data), "@"+want) {
				t.Fatalf("delivery after sync: %q, want import of %s: %v", data, want, err)
			}
		})
	}
}

func TestSharedCommandSingleFileDeliveryFailureSuggestsSync(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	local := filepath.Dir(sb.ConfigPath)
	src := filepath.Join(local, "resource")
	dest := filepath.Join(sb.Home, "target")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "AGENTS.md"), []byte("content\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n    source: ./resource\n    file: AGENTS.md\n    targets:\n      - path: " + dest + "\n        mode: prepend\n")
	sb.RunCLIInDir(local, "sync", "extras", "-g").AssertSuccess(t)
	sb.RunCLI("shared", "init").AssertSuccess(t)
	state, err := config.SharedFileStatePath(sb.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(state), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state, []byte("version: 999\n"), 0600); err != nil {
		t.Fatal(err)
	}
	result := sb.RunCLIInDir(local, "shared", "add", "extras", "rules")
	if result.ExitCode == 0 || !strings.Contains(result.Output(), "run skillshare sync extras") {
		t.Fatalf("expected recovery hint after restore: %s", result.Output())
	}
	data, err := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "content") {
		t.Fatalf("failure occurred before restoring the target: %s", data)
	}
}

func TestSharedCommandSingleFileSkippedTargetFails(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	local := filepath.Dir(sb.ConfigPath)
	src := filepath.Join(local, "resource")
	dest := filepath.Join(sb.Home, "target")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dest, "AGENTS.md"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "AGENTS.md"), []byte("content\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n    source: ./resource\n    file: AGENTS.md\n    targets:\n      - path: " + dest + "\n        mode: copy\n")
	sb.RunCLI("shared", "init").AssertSuccess(t)
	result := sb.RunCLIInDir(local, "shared", "add", "extras", "rules")
	if result.ExitCode == 0 || !strings.Contains(result.Output(), "target was skipped") || !strings.Contains(result.Output(), "run skillshare sync extras") {
		t.Fatalf("expected skipped target and recovery hint: %s", result.Output())
	}
}

func TestSharedPublishedDirectorySkipDetaches(t *testing.T) {
	for _, action := range []string{"add", "init-move"} {
		t.Run(action, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			src := filepath.Join(sb.Home, "directory-source")
			dst := filepath.Join(sb.Home, "directory-target")
			if err := os.MkdirAll(src, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "rule.md"), []byte("rule"), 0644); err != nil {
				t.Fatal(err)
			}
			sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n    source: " + src + "\n    targets:\n      - path: " + dst + "\n        mode: symlink\n")
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			if action == "add" {
				sb.RunCLI("shared", "init").AssertSuccess(t)
				sb.RunCLI("shared", "add", "extras", "rules").AssertSuccess(t)
			} else {
				sb.RunCLI("shared", "init", "--move", "extras").AssertSuccess(t)
			}
			sb.RunCLI("shared", "skip", "extras", "rules").AssertSuccess(t)
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			if _, err := os.Lstat(dst); !os.IsNotExist(err) {
				t.Fatalf("skipped delivery remains: %v", err)
			}
		})
	}
}

func TestSharedPublishedSameSourceSingleFileSkipDetaches(t *testing.T) {
	for _, action := range []string{"add", "init-move"} {
		t.Run(action, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			src := filepath.Join(sb.Home, "single-source")
			dst := filepath.Join(sb.Home, "single-target")
			if err := os.MkdirAll(src, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(dst, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "RULE.md"), []byte("unique-rule\n"), 0644); err != nil {
				t.Fatal(err)
			}
			sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n    source: " + src + "\n    file: RULE.md\n    targets:\n      - path: " + dst + "\n        mode: import\n        as: target.md\n")
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			target := filepath.Join(dst, "target.md")
			before, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			if action == "add" {
				sb.RunCLI("shared", "init").AssertSuccess(t)
				sb.RunCLI("shared", "add", "extras", "rules", "--dry-run").AssertSuccess(t)
			} else {
				sb.RunCLI("shared", "init", "--move", "extras", "--dry-run").AssertSuccess(t)
			}
			after, err := os.ReadFile(target)
			if err != nil || string(after) != string(before) {
				t.Fatalf("dry run changed target: %q %v", after, err)
			}
			if action == "add" {
				sb.RunCLI("shared", "add", "extras", "rules").AssertSuccess(t)
			} else {
				sb.RunCLI("shared", "init", "--move", "extras").AssertSuccess(t)
			}
			sb.RunCLI("shared", "skip", "extras", "rules").AssertSuccess(t)
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			data, err := os.ReadFile(target)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if strings.Contains(string(data), "@"+filepath.Join(src, "RULE.md")) {
				t.Fatalf("skipped delivery remains: %s", data)
			}
		})
	}
}
