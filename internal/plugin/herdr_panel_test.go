package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const herdrLayoutFixture = `{"id":"root","type":"row","children":[{"id":"sidebar","type":"block","content":{"mod":"spaces"}},{"id":"work","type":"column","children":[{"id":"tabs","type":"block","size":{"px":42},"window_drag":true,"content":{"mod":"tabs"}},{"id":"work-body","type":"row","children":[{"id":"main","type":"block","content":{"tab":"active"}},{"id":"files","type":"block","content":{"mod":"files"}}]},{"id":"status","type":"block","content":{"mod":"custom-meter"}}]}]}`

// Herdr's current main layout: the sheet-tabs bar sits straight in the work
// column, and the active tab shares the rounded sheet with the Files/Changes panel.
const herdrSheetLayoutFixture = `{"id":"root","type":"row","titlebar":"none","children":[{"id":"sidebar","type":"column","size":{"px":268},"children":[{"id":"spaces","type":"block","content":{"mod":"sheet-side","props":{"part":"spaces"}}}]},{"id":"work","type":"column","resizable":false,"children":[{"id":"tabs","type":"block","size":{"px":46},"window_drag":true,"content":{"mod":"sheet-tabs"}},{"id":"work-body","type":"row","resizable":false,"children":[{"id":"sheet","type":"row","children":[{"id":"main","type":"block","content":{"tab":"active"}},{"id":"panel","type":"column","hidden":true,"children":[{"id":"panel-body","type":"stack","active":"files","children":[{"id":"files","type":"block","content":{"mod":"files"}}]}]}]},{"id":"sheet-right-margin","type":"row","size":{"px":8},"children":[]}]},{"id":"status","type":"block","content":{"mod":"custom-meter"}}]}]}`

func TestHerdrPanelClonesShippedLayoutOnce(t *testing.T) {
	for name, fixture := range map[string]string{"tabs": herdrLayoutFixture, "sheet-tabs": herdrSheetLayoutFixture} {
		t.Run(name, func(t *testing.T) { testHerdrPanelClone(t, fixture) })
	}
}

func testHerdrPanelClone(t *testing.T, fixture string) {
	if runtime.GOOS == "windows" {
		t.Skip("file URL fixture uses a POSIX path")
	}
	ctx := context.Background()
	t.Chdir(t.TempDir())
	home := t.TempDir()
	t.Setenv("HERDR_APP_HOME", home)
	writePluginFile(t, home, "layouts/main.json", fixture)
	current := "main"
	s := &Service{Run: func(_ context.Context, _ string, _ []string, bin string, args ...string) ([]byte, error) {
		if bin != "herdr-app" {
			t.Fatalf("unexpected command %s %q", bin, args)
		}
		switch args[0] {
		case "status":
			return json.Marshal(map[string]string{"layout": current})
		case "do":
			if args[1] == "layout.switch" {
				var req map[string]string
				if err := json.Unmarshal([]byte(args[2]), &req); err != nil || req["name"] != "main" && req["name"] != "main-skillshare" {
					t.Fatalf("unexpected layout switch %q", args)
				}
				current = req["name"]
				return nil, nil
			}
			if args[1] != "layout.clone" {
				t.Fatalf("unexpected Herdr command %q", args)
			}
			var req map[string]string
			if err := json.Unmarshal([]byte(args[2]), &req); err != nil || req["name"] != "main" || req["as"] != "main-skillshare" {
				t.Fatalf("wrong clone %v %v", req, err)
			}
			writePluginFile(t, home, "layouts/main-skillshare.json", `{"cloned_from":{"name":"main"},`+fixture[1:])
			writePluginFile(t, home, "layouts/.state/main-skillshare.json", `{"theme":"graphite","file":{"id":"old"}}`)
			current = "main-skillshare"
			return nil, nil
		default:
			t.Fatalf("unexpected Herdr command %q", args)
			return nil, nil
		}
	}}
	repo := t.TempDir()
	writePluginFile(t, repo, "herdr/skillshare-mod/mods/skillshare/main.js", "fixture")
	for _, args := range [][]string{{"init", "-b", "main"}, {"add", "."}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-m", "mod"}} {
		if _, err := runCommand(ctx, repo, nil, "git", args...); err != nil {
			t.Fatal(err)
		}
	}
	writePluginFile(t, home, "gitconfig", "[url \"file://"+repo+"\"]\n  insteadOf = https://github.com/runkids/skillshare.git\n")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "gitconfig"))
	s.ConfigPath, s.StateDir = filepath.Join(home, "config.yaml"), filepath.Join(home, "state")
	request := Request{Action: "add", Source: "https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod", Plugin: "skillshare", Targets: []string{"herdr-app"}, HerdrPanel: true}
	p, err := s.Preview(ctx, request)
	if err != nil || p.HerdrPanel == nil || p.HerdrPanel.Name != "main-skillshare" || !p.HerdrPanel.Clone || current != "main" {
		t.Fatalf("preview mutated layout or picked wrong name: %+v %v", p, err)
	}
	mod := filepath.Join(home, "mods/skillshare/main.js")
	writePluginFile(t, home, "layouts/main.json", fixture+"\n")
	if _, err := s.Apply(ctx, request, p.Revision); err == nil || current != "main" {
		t.Fatalf("applied stale approval: %v", err)
	}
	if _, err := os.Stat(mod); !os.IsNotExist(err) {
		t.Fatalf("installed before layout approval: %v", err)
	}
	writePluginFile(t, home, "layouts/main.json", fixture)
	if result, err := s.Apply(ctx, request, p.Revision); err != nil || len(result.Results) != 2 || result.Results[1].MessageKey != "plugins.outcome.herdrPanelShown" {
		t.Fatalf("installation and placement failed: %+v %v", result, err)
	}
	if got, err := os.ReadFile(mod); err != nil || string(got) != "fixture" {
		t.Fatalf("mod not installed: %q %v", got, err)
	}
	old, _ := os.ReadFile(filepath.Join(home, "layouts/main.json"))
	if string(old) != fixture || current != "main-skillshare" {
		t.Fatalf("original layout changed or copy is not active")
	}
	result, err := os.ReadFile(filepath.Join(home, "layouts/main-skillshare.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"skillshare-toggle", "skillshare-panel", "custom-meter", "spaces", "files", "window_drag"} {
		if !bytes.Contains(result, []byte(`"`+value+`"`)) {
			t.Errorf("layout missing %s: %s", value, result)
		}
	}
	d, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	if next, err := s.previewHerdrPanel(ctx, d); err != nil || next != nil {
		t.Fatalf("reattach would duplicate nodes: %+v %v", next, err)
	}

	copyPath := filepath.Join(home, "layouts/main-skillshare.json")
	// Pausing takes the nodes out of the layout; the window stays where it is.
	applyPluginRequest(t, s, Request{Action: "disable", Name: "skillshare", Targets: []string{"herdr-app"}})
	applyPluginRequest(t, s, Request{Action: "sync", Name: "skillshare"})
	if _, err := os.Stat(mod); !os.IsNotExist(err) {
		t.Fatalf("temporary sync did not uninstall mod: %v", err)
	}
	if data, err := os.ReadFile(copyPath); err != nil || bytes.Contains(data, []byte("skillshare")) || !bytes.Contains(data, []byte("custom-meter")) || current != "main-skillshare" {
		t.Fatalf("pausing left the panel in the layout or moved the window: %s %s %v", current, data, err)
	}
	applyPluginRequest(t, s, Request{Action: "enable", Name: "skillshare", Targets: []string{"herdr-app"}})
	applyPluginRequest(t, s, Request{Action: "sync", Name: "skillshare"})
	if data, err := os.ReadFile(copyPath); err != nil || !bytes.Equal(data, result) || current != "main-skillshare" {
		t.Fatalf("resuming did not put the panel back: %s %v", data, err)
	}
	if _, err := os.Stat(mod); err != nil {
		t.Fatal(err)
	}

	remove := Request{Action: "remove", Name: "skillshare"}
	writePluginFile(t, home, "layouts/.state/main-skillshare.json", `{"theme":"paper"}`)
	applyPluginRequest(t, s, remove)
	if data, err := os.ReadFile(copyPath); err != nil || bytes.Contains(data, []byte("skillshare")) || current != "main-skillshare" {
		t.Fatalf("a clone with the person's clicks was not kept without the panel: %s %v", data, err)
	}

	// A clone that is still as Herdr made it goes away with the last mod in it.
	writePluginFile(t, home, "layouts/main.json", fixture)
	os.Remove(copyPath)
	current = "main"
	p, err = s.Preview(ctx, request)
	if err != nil || p.HerdrPanel == nil {
		t.Fatalf("second placement preview: %+v %v", p, err)
	}
	if _, err := s.Apply(ctx, request, p.Revision); err != nil {
		t.Fatal(err)
	}
	// Herdr saves a new "file" baseline without changing the user's existing clicks.
	writePluginFile(t, home, "layouts/.state/main-skillshare.json", `{"file":{"id":"new"},"theme":"graphite"}`)
	applyPluginRequest(t, s, remove)
	if _, err := os.Stat(copyPath); !os.IsNotExist(err) || current != "main" {
		t.Fatalf("removal did not delete the clone and return to the original: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "layouts/.state/main-skillshare.json")); !os.IsNotExist(err) {
		t.Fatalf("permanent removal left state for the removed copy: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(home, "layouts/main.json")); err != nil || string(data) != fixture {
		t.Fatalf("permanent removal modified original layout: %v", err)
	}
}

func TestHerdrPanelToggleStaysLeftOfWindowControls(t *testing.T) {
	titled := `{"titlebar":"none",` + herdrLayoutFixture[1:]
	// Herdr's own main layout keeps the tabs block in a row already.
	inRow := strings.Replace(titled, `{"id":"tabs",`, `{"id":"tabs-row","type":"row","size":{"px":42},"children":[{"id":"tabs",`, 1)
	inRow = strings.Replace(inRow, `"content":{"mod":"tabs"}}`, `"content":{"mod":"tabs"}}]}`, 1)
	for _, tc := range []struct {
		name, goos, layout string
		left               bool
	}{
		{"column", "linux", titled, true},
		{"row", "windows", inRow, true},
		{"macOS", "darwin", titled, false},
		{"system title bar", "linux", herdrLayoutFixture, false},
		{"sheet-tabs", "linux", herdrSheetLayoutFixture, true},
		{"sheet-tabs on macOS", "darwin", herdrSheetLayoutFixture, false},
	} {
		out, err := patchHerdrPanel([]byte(tc.layout), tc.goos)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		toggle, tabs := bytes.Index(out, []byte(`"skillshare-toggle"`)), bytes.Index(out, []byte(`"id": "tabs"`))
		if left := toggle < tabs; left != tc.left || bytes.Contains(out, []byte(`"side": "left"`)) != tc.left {
			t.Errorf("%s: toggle before tabs = %v, want %v: %s", tc.name, left, tc.left, out)
		}
	}
}

func TestHerdrPanelFitsSheetTabsLayout(t *testing.T) {
	out, err := patchHerdrPanel([]byte(herdrSheetLayoutFixture), "darwin")
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	if err := json.Unmarshal(out, &root); err != nil {
		t.Fatal(err)
	}
	parents := map[string]map[string]any{}
	var walk func(map[string]any)
	walk = func(node map[string]any) {
		children, _ := node["children"].([]any)
		for _, child := range children {
			child := child.(map[string]any)
			parents[child["id"].(string)] = node
			walk(child)
		}
	}
	walk(root)
	row := parents["tabs"]
	if row["id"] != "skillshare-tab-row" || parents["skillshare-toggle"]["id"] != "skillshare-tab-row" {
		t.Fatalf("tab bar and toggle do not share a row: %s", out)
	}
	tabs := row["children"].([]any)[0].(map[string]any)
	if size, _ := row["size"].(map[string]any); size["px"] != float64(46) || tabs["size"] != nil {
		t.Errorf("the row did not take the tab bar's 46 px height: %s", out)
	}
	if parents["skillshare-panel"]["id"] != "sheet" {
		t.Errorf("panel is not beside the active tab inside the sheet: %s", out)
	}
	// Two tab bars leave no single place for the toggle.
	both := strings.Replace(herdrSheetLayoutFixture, `"content":{"mod":"custom-meter"}`, `"content":{"mod":"tabs"}`, 1)
	if _, err := patchHerdrPanel([]byte(both), "darwin"); err == nil || err.Error() != errHerdrLayoutShape.Error() {
		t.Errorf("a layout with both tab bars was not refused: %v", err)
	}
}
