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
	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

func TestSharedCommandAddCollision(t *testing.T) {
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

func TestSharedCommandOplog(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("git_root: root\nsource: " + sb.SourcePath + "\ntargets: {}\nextras: [{name: rules}]\n")
	log := filepath.Join(sb.Home, ".local", "state", "skillshare", "logs", "operations.log")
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
	preview := sb.RunCLIInDir(localDir, "shared", "init", "--path", filepath.Join(sharedDir, "team.yaml"), "--move", "extras", "--dry-run")
	preview.AssertSuccess(t)
	if strings.Contains(preview.Output(), "skillshare sync extras") {
		t.Fatalf("dry run suggests sync: %s", preview.Output())
	}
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

func TestSharedCommandStatusJSONShapeStable(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	shared := filepath.Join(filepath.Dir(sb.ConfigPath), "team.yaml")
	if err := os.WriteFile(shared, []byte("version: 1\nextras: [{name: shared}, {name: overridden}, {name: skipped}]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("targets: {}\nextras: [{name: local}, {name: overridden}]\nshared: {path: ./team.yaml, skip: {extras: [skipped]}}\n")
	check := func() {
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
		if len(actual) != 4 {
			t.Fatalf("unexpected entries: %s", a.Stdout)
		}
	}
	check()
}

func TestSharedCommandSecondMachineAdoptsPulledFile(t *testing.T) {
	first := testutil.NewSandbox(t)
	defer first.Cleanup()
	first.WriteConfig("git_root: skills\nsource: " + first.SourcePath + "\ntargets: {}\nextras: [{name: rules}]\n")
	original, err := config.LoadReadOnlyPath(first.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	first.RunCLI("shared", "init", "--move", "extras").AssertSuccess(t)
	moved, err := config.LoadReadOnlyPath(first.ConfigPath)
	if err != nil || !reflect.DeepEqual(original.EffectiveExtras(), moved.EffectiveExtras()) {
		t.Fatalf("effective extras changed: original=%#v moved=%#v err=%v", original.EffectiveExtras(), moved.EffectiveExtras(), err)
	}
	data, err := os.ReadFile(filepath.Join(first.SourcePath, "config.shared.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	second := testutil.NewSandbox(t)
	defer second.Cleanup()
	if err = os.WriteFile(filepath.Join(second.SourcePath, "config.shared.yaml"), data, 0644); err != nil {
		t.Fatal(err)
	}
	second.WriteConfig("git_root: skills\nsource: " + second.SourcePath + "\ntargets: {}\n")
	adopt := second.RunCLI("shared", "init")
	adopt.AssertSuccess(t)
	adopt.AssertOutputContains(t, "files do not travel")
	status := second.RunCLI("shared", "status", "--json")
	status.AssertSuccess(t)
	status.AssertOutputContains(t, `"origin": "shared"`)
}

func TestSharedDirectoryDeliveryRepoints(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	local := filepath.Dir(sb.ConfigPath)
	src := filepath.Join(local, "rules")
	target := filepath.Join(sb.Home, "delivery")
	os.MkdirAll(src, 0755)
	os.WriteFile(filepath.Join(src, "a.md"), []byte("a"), 0644)
	sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras: [{name: sym, source: rules, targets: [{path: " + target + ", mode: symlink}]}]\n")
	sb.RunCLIInDir(local, "sync", "extras", "-g").AssertSuccess(t)
	sb.RunCLI("shared", "init").AssertSuccess(t)
	sb.RunCLIInDir(local, "shared", "add", "extras", "sym").AssertSuccess(t)
	got, err := filepath.EvalSymlinks(target)
	if err != nil || got != filepath.Join(sb.SourcePath, "rules") {
		t.Fatalf("published target %s: %v", got, err)
	}
	sb.RunCLI("shared", "localize", "extras", "sym").AssertSuccess(t)
	got, err = filepath.EvalSymlinks(target)
	if err != nil || got != src {
		t.Fatalf("localized target %s: %v", got, err)
	}
}

func TestSharedDirectorySkippedTargetsSucceed(t *testing.T) {
	for _, flatten := range []bool{false, true} {
		t.Run(map[bool]string{false: "merge", true: "flatten"}[flatten], func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			local := filepath.Dir(sb.ConfigPath)
			src := filepath.Join(local, "rules")
			dst := filepath.Join(sb.Home, "out")
			os.MkdirAll(filepath.Join(src, "sub"), 0755)
			os.MkdirAll(dst, 0755)
			os.WriteFile(filepath.Join(src, "a.md"), []byte("a"), 0644)
			if flatten {
				os.WriteFile(filepath.Join(src, "sub", "a.md"), []byte("different"), 0644)
			} else {
				os.WriteFile(filepath.Join(src, "b.md"), []byte("source"), 0644)
				os.WriteFile(filepath.Join(dst, "b.md"), []byte("user"), 0644)
			}
			sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras: [{name: rules, source: rules, targets: [{path: " + dst + ", mode: merge, flatten: " + map[bool]string{true: "true", false: "false"}[flatten] + "}]}]\n")
			sb.RunCLI("shared", "init").AssertSuccess(t)
			result := sb.RunCLIInDir(local, "shared", "add", "extras", "rules")
			result.AssertSuccess(t)
			if flatten {
				result.AssertOutputContains(t, "skipped")
			} else if got, _ := os.ReadFile(filepath.Join(dst, "b.md")); string(got) != "user" {
				t.Fatalf("user file changed: %q", got)
			}
			if shared, _ := os.ReadFile(filepath.Join(sb.SourcePath, "config.shared.yaml")); !strings.Contains(string(shared), "rules") {
				t.Fatalf("shared file lacks rules: %s", shared)
			}
		})
	}
}

func TestSharedStatusErrorsAndUnavailableSkip(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for _, args := range [][]string{{"shared", "status", "--json"}, {"shared", "bad", "--json"}} {
		r := sb.RunCLI(args...)
		var payload map[string]any
		if r.ExitCode == 0 || json.Unmarshal([]byte(r.Stdout), &payload) != nil || payload["error"] == nil {
			t.Fatalf("invalid JSON error: %s", r.Output())
		}
	}
	sb.WriteConfig("targets: {}\nshared: {path: ./missing.yaml}\n")
	r := sb.RunCLI("shared", "status", "--json")
	r.AssertSuccess(t)
	var payload map[string]any
	if json.Unmarshal([]byte(r.Stdout), &payload) != nil || payload["unavailable"] == nil {
		t.Fatalf("missing unavailable: %s", r.Output())
	}
	before, _ := os.ReadFile(sb.ConfigPath)
	logPath := filepath.Join(oplog.LogDir(sb.ConfigPath), oplog.OpsFile)
	logBefore, logErr := os.ReadFile(logPath)
	r = sb.RunCLI("shared", "skip", "extras", "rules", "--dry-run")
	r.AssertSuccess(t)
	after, _ := os.ReadFile(sb.ConfigPath)
	if !bytes.Equal(before, after) {
		t.Fatal("dry run changed config")
	}
	logAfter, afterErr := os.ReadFile(logPath)
	if !bytes.Equal(logBefore, logAfter) || (os.IsNotExist(logErr) != os.IsNotExist(afterErr)) {
		t.Fatal("dry run changed log")
	}
	sb.RunCLI("shared", "skip", "extras", "rules").AssertSuccess(t)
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

func TestSharedCommandSingleFileSkippedTargetWarns(t *testing.T) {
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
	if result.ExitCode != 0 || !strings.Contains(result.Output(), "skipped") {
		t.Fatalf("expected skipped target: %s", result.Output())
	}
}

func TestSharedPublishedSkipDetaches(t *testing.T) {
	for _, layout := range []string{"directory", "single-file"} {
		for _, action := range []string{"add", "init-move"} {
			t.Run(layout+"/"+action, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				src := filepath.Join(sb.Home, "source")
				dst := filepath.Join(sb.Home, "target")
				if err := os.MkdirAll(src, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(src, "RULE.md"), []byte("unique-rule\n"), 0644); err != nil {
					t.Fatal(err)
				}
				extra := "    source: " + src + "\n    targets:\n      - path: " + dst + "\n        mode: symlink\n"
				if layout == "single-file" {
					if err := os.MkdirAll(dst, 0755); err != nil {
						t.Fatal(err)
					}
					extra = "    source: " + src + "\n    file: RULE.md\n    targets:\n      - path: " + dst + "\n        mode: import\n        as: target.md\n"
				}
				sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n" + extra)
				sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
				if action == "add" {
					sb.RunCLI("shared", "init").AssertSuccess(t)
					sb.RunCLI("shared", "add", "extras", "rules").AssertSuccess(t)
				} else {
					sb.RunCLI("shared", "init", "--move", "extras").AssertSuccess(t)
				}
				sb.RunCLI("shared", "skip", "extras", "rules").AssertSuccess(t)
				sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
				if layout == "directory" {
					if _, err := os.Lstat(dst); !os.IsNotExist(err) {
						t.Fatalf("skipped delivery remains: %v", err)
					}
					return
				}
				data, err := os.ReadFile(filepath.Join(dst, "target.md"))
				if err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				if strings.Contains(string(data), "@"+filepath.Join(src, "RULE.md")) {
					t.Fatalf("skipped delivery remains: %s", data)
				}
			})
		}
	}
}

func TestSharedReviewAgentTargetsSurviveMove(t *testing.T) {
	for _, action := range []string{"add", "init"} {
		for _, file := range []bool{false, true} {
			t.Run(action+map[bool]string{false: "-directory", true: "-file"}[file], func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				local := filepath.Dir(sb.ConfigPath)
				src := filepath.Join(local, "agents")
				target := filepath.Join(sb.Home, "agent-target")
				if err := os.MkdirAll(src, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(src, "one.md"), []byte("---\nname: one\ndescription: one\n---\nAgent\n"), 0644); err != nil {
					t.Fatal(err)
				}
				fileConfig := ""
				mode := "merge"
				if file {
					fileConfig = "file: one.md, "
					mode = "symlink"
				}
				sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\nagents_source: " + src + "\ntargets:\n  claude:\n    agents: {path: " + target + "}\nextras: [{name: agents, source: ./agents, " + fileConfig + "targets: [{path: " + target + ", mode: " + mode + "}]}]\n")
				sb.RunCLI("sync", "agents").AssertSuccess(t)
				if _, err := os.Lstat(filepath.Join(target, "one.md")); err != nil {
					t.Fatal(err)
				}
				if action == "add" {
					sb.RunCLI("shared", "init").AssertSuccess(t)
					sb.RunCLIInDir(local, "shared", "add", "extras", "agents").AssertSuccess(t)
				} else {
					sb.RunCLIInDir(local, "shared", "init", "--move", "extras").AssertSuccess(t)
				}
				if _, err := os.Stat(filepath.Join(target, "one.md")); err != nil {
					t.Fatalf("native agent disappeared: %v", err)
				}
			})
		}
	}
}

func TestSharedReviewSymlinkSourceDelivery(t *testing.T) {
	for _, mode := range []string{"import", "prepend", "append"} {
		for _, action := range []string{"add", "init"} {
			t.Run(mode+"-"+action, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				src := filepath.Join(sb.SourcePath, "resource")
				alias := filepath.Join(sb.Home, "alias")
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
				if err := os.Symlink(src, alias); err != nil {
					t.Fatal(err)
				}
				sb.WriteConfig("git_root: skills\nsource: " + sb.SourcePath + "\ntargets: {}\nextras: [{name: rules, source: " + alias + ", file: AGENTS.md, targets: [{path: " + dest + ", mode: " + mode + ", as: target.md}]}]\n")
				sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
				if action == "add" {
					sb.RunCLI("shared", "init").AssertSuccess(t)
					sb.RunCLI("shared", "add", "extras", "rules").AssertSuccess(t)
				} else {
					sb.RunCLI("shared", "init", "--move", "extras").AssertSuccess(t)
				}
				data, err := os.ReadFile(filepath.Join(dest, "target.md"))
				if err != nil {
					t.Fatal(err)
				}
				marker := "unique-content"
				if mode == "import" {
					marker = "@"
				}
				if strings.Count(string(data), marker) != 1 {
					t.Fatalf("duplicated delivery: %s", data)
				}
				sb.RunCLI("shared", "skip", "extras", "rules").AssertSuccess(t)
				sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
				data, err = os.ReadFile(filepath.Join(dest, "target.md"))
				if err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				if strings.Contains(string(data), marker) {
					t.Fatalf("stale delivery: %s", data)
				}
			})
		}
	}
}
