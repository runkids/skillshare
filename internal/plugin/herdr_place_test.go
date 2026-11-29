package plugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// herdrPlacementFixture runs Herdr on the given layout and returns a service
// and an add request for each dock mod, with its place.
func herdrPlacementFixture(t *testing.T, layout string, mods map[string]string) (*Service, map[string]Request, *string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("isolated Herdr home uses POSIX fixtures")
	}
	home := t.TempDir()
	t.Setenv("HERDR_APP_HOME", home)
	writePluginFile(t, home, "layouts/main.json", herdrLayoutFixture)
	writePluginFile(t, home, "layouts/mine.json", herdrLayoutFixture)
	active := layout
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state"), Run: func(_ context.Context, _ string, _ []string, bin string, args ...string) ([]byte, error) {
		if bin != "herdr-app" {
			t.Fatalf("unexpected command %s %v", bin, args)
		}
		if args[0] == "status" {
			return json.Marshal(map[string]string{"layout": active})
		}
		var request map[string]string
		if args[0] != "do" || json.Unmarshal([]byte(args[2]), &request) != nil {
			t.Fatalf("unsupported command %v", args)
		}
		switch args[1] {
		case "layout.clone":
			if request["name"] != "main" {
				t.Fatalf("cloned a personal layout: %v", request)
			}
			writePluginFile(t, home, "layouts/"+request["as"]+".json", `{"cloned_from":{"name":"main"},`+herdrLayoutFixture[1:])
			active = request["as"]
		case "layout.switch":
			active = request["name"]
		default:
			t.Fatalf("unsupported command %v", args)
		}
		return nil, nil
	}}
	adds := map[string]Request{}
	for mod, place := range mods {
		source := t.TempDir()
		writePluginFile(t, source, "mods/"+mod+"/main.js", "fixture")
		writePluginFile(t, source, "mods/"+mod+"/mod.json", `{"place":"`+place+`","size":300}`)
		adds[mod] = Request{Action: "add", Source: source, Plugin: mod, Targets: []string{"herdr-app"}, HerdrPanel: true}
	}
	return s, adds, &active, home
}

func readCanonicalLayout(t *testing.T, home, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, "layouts", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	sum, err := canonicalHerdrLayout(data)
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

func TestHerdrPlacementEditsPersonalLayoutInPlace(t *testing.T) {
	s, adds, active, home := herdrPlacementFixture(t, "mine", map[string]string{"right-mod": "right", "top-mod": "top"})
	applyPluginRequest(t, s, adds["right-mod"])
	// A top dock wraps the root row, around the right dock already there.
	applyPluginRequest(t, s, adds["top-mod"])
	data, _ := os.ReadFile(filepath.Join(home, "layouts/mine.json"))
	for _, id := range []string{"skillshare-dock-right-mod", "skillshare-dock-top-mod", "custom-meter"} {
		if !strings.Contains(string(data), `"`+id+`"`) {
			t.Fatalf("layout is missing %s: %s", id, data)
		}
	}
	if *active != "mine" {
		t.Fatalf("the window left the person's layout: %s", *active)
	}
	if _, err := os.Stat(filepath.Join(home, "layouts/mine-skillshare.json")); !os.IsNotExist(err) {
		t.Fatalf("a personal layout was copied: %v", err)
	}
	// The person edits their layout while both mods are placed.
	writePluginFile(t, home, "layouts/mine.json", strings.Replace(string(data), "custom-meter", "my-meter", 1))
	applyPluginRequest(t, s, Request{Action: "remove", Name: "right-mod"})
	applyPluginRequest(t, s, Request{Action: "remove", Name: "top-mod"})
	writePluginFile(t, home, "layouts/edited.json", strings.Replace(herdrLayoutFixture, "custom-meter", "my-meter", 1))
	if got, want := readCanonicalLayout(t, home, "mine"), readCanonicalLayout(t, home, "edited"); got != want || *active != "mine" {
		data, _ := os.ReadFile(filepath.Join(home, "layouts/mine.json"))
		t.Fatalf("removal did not leave the person's layout with only their edit: %s", data)
	}
}

func TestHerdrPlacementSharesOneClone(t *testing.T) {
	s, adds, active, home := herdrPlacementFixture(t, "main", map[string]string{"a": "right", "b": "left"})
	applyPluginRequest(t, s, adds["a"])
	// Back on Herdr's own layout, the next mod still joins a's clone.
	*active = "main"
	if p, err := s.Preview(context.Background(), adds["b"]); err != nil || p.HerdrPanel == nil || !p.HerdrPanel.Switch || p.HerdrPanel.Name != "main-skillshare" {
		t.Fatalf("second mod did not plan to reuse the clone: %+v %v", p, err)
	}
	applyPluginRequest(t, s, adds["b"])
	if _, err := os.Stat(filepath.Join(home, "layouts/main-skillshare-2.json")); !os.IsNotExist(err) || *active != "main-skillshare" {
		t.Fatalf("second mod made another clone: %s %v", *active, err)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "a"})
	data, err := os.ReadFile(filepath.Join(home, "layouts/main-skillshare.json"))
	if err != nil || strings.Contains(string(data), "skillshare-dock-a") || !strings.Contains(string(data), "skillshare-dock-b") || *active != "main-skillshare" {
		t.Fatalf("removing one mod took the clone from the other: %s %v", data, err)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "b"})
	if _, err := os.Stat(filepath.Join(home, "layouts/main-skillshare.json")); !os.IsNotExist(err) || *active != "main" {
		t.Fatalf("the last mod out did not remove the clone: %s %v", *active, err)
	}
}

func TestHerdrPlacementPauseResumeAndPlaceAgain(t *testing.T) {
	s, adds, active, home := herdrPlacementFixture(t, "mine", map[string]string{"a": "right"})
	applyPluginRequest(t, s, adds["a"])
	pause := func(verb string) {
		applyPluginRequest(t, s, Request{Action: verb, Name: "a"})
		applyPluginRequest(t, s, Request{Action: "sync", Name: "a"})
	}
	placed := func() bool {
		data, _ := os.ReadFile(filepath.Join(home, "layouts/mine.json"))
		return strings.Contains(string(data), `"skillshare-dock-a"`)
	}
	pause("disable")
	if placed() || *active != "mine" {
		t.Fatal("pausing left the dock or moved the window")
	}
	pause("enable")
	if !placed() {
		t.Fatal("resuming did not put the dock back")
	}
	// While paused, the layout changes so that the dock no longer fits.
	pause("disable")
	writePluginFile(t, home, "layouts/mine.json", `{"id":"root","type":"block","content":{"tab":"active"}}`)
	applyPluginRequest(t, s, Request{Action: "enable", Name: "a"})
	p, err := s.Preview(context.Background(), Request{Action: "sync", Name: "a"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.Apply(context.Background(), Request{Action: "sync", Name: "a"}, p.Revision)
	if err != nil || len(result.Results) != 1 || result.Results[0].MessageKey != "plugins.note.herdrPlacementStuck" {
		t.Fatalf("a placement that no longer fits was not reported: %+v %v", result, err)
	}
	// Placing it again replaces the stuck placement instead of adding another.
	writePluginFile(t, home, "layouts/mine.json", herdrLayoutFixture)
	applyPluginRequest(t, s, adds["a"])
	d, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	if recs := d.state.Bindings["a"]["herdr-app"].HerdrLayouts; !placed() || len(recs) != 1 || recs[0].Suspended {
		t.Fatalf("placing again kept the stuck placement: %+v", recs)
	}
}

func TestHerdrPlacementInLegacyCopyOutlivesItsOwner(t *testing.T) {
	s, adds, _, home := herdrPlacementFixture(t, "main-skillshare", map[string]string{"a": "right", "b": "left"})
	files := adds["a"]
	files.HerdrPanel = false
	applyPluginRequest(t, s, files)
	// An earlier version gave a its own copy of main and recorded it.
	withA, err := patchHerdrDock([]byte(herdrLayoutFixture), "a", herdrDock{Place: "right", Size: 300})
	if err != nil {
		t.Fatal(err)
	}
	copyData := `{"cloned_from":{"name":"main"},` + string(withA[1:])
	writePluginFile(t, home, "layouts/main-skillshare.json", copyData)
	resolved, _ := filepath.EvalSymlinks(home)
	d, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	b := d.state.Bindings["a"]["herdr-app"]
	b.HerdrLayouts = []herdrLayoutReceipt{{Home: resolved, From: "main", Name: "main-skillshare", Digest: hash([]byte(copyData)), DockMod: "a"}}
	d.state.Bindings["a"]["herdr-app"] = b
	if err := s.saveState(d); err != nil {
		t.Fatal(err)
	}
	// b is placed in that copy, so removing a keeps the copy, without a's dock.
	applyPluginRequest(t, s, adds["b"])
	applyPluginRequest(t, s, Request{Action: "remove", Name: "a"})
	data, err := os.ReadFile(filepath.Join(home, "layouts/main-skillshare.json"))
	if err != nil || strings.Contains(string(data), "skillshare-dock-a") || !strings.Contains(string(data), "skillshare-dock-b") {
		t.Fatalf("removing a left its dock or took b's: %s %v", data, err)
	}
}

func TestStripHerdrPlacementTakesOnlyItsOwnNodes(t *testing.T) {
	top := herdrDock{Place: "top", Size: 30}
	withPanel, err := patchHerdrPanel([]byte(herdrLayoutFixture), "darwin")
	if err != nil {
		t.Fatal(err)
	}
	both, err := patchHerdrDock(withPanel, "demo", top)
	if err != nil {
		t.Fatal(err)
	}
	onlyDock, err := patchHerdrDock([]byte(herdrLayoutFixture), "demo", top)
	if err != nil {
		t.Fatal(err)
	}
	canonical := func(data []byte) string {
		sum, err := canonicalHerdrLayout(data)
		if err != nil {
			t.Fatal(err)
		}
		return sum
	}
	// The panel unwraps its tab row; the dock unwraps the root it wrapped.
	left, _, err := stripHerdrPlacement(both, "")
	if err != nil || canonical(left) != canonical(onlyDock) {
		t.Fatalf("taking the panel out changed the dock: %s %v", left, err)
	}
	left, _, err = stripHerdrPlacement(left, "demo")
	if err != nil || canonical(left) != canonical([]byte(herdrLayoutFixture)) {
		t.Fatalf("taking both out did not restore the layout: %s %v", left, err)
	}
}

func TestStripHerdrPlacementUnwrapsADockWrapItsOwnerLeft(t *testing.T) {
	// a's top dock wraps the root row in a column; b's bottom dock shares it.
	withA, err := patchHerdrDock([]byte(herdrLayoutFixture), "a", herdrDock{Place: "top", Size: 30})
	if err != nil {
		t.Fatal(err)
	}
	both, err := patchHerdrDock(withA, "b", herdrDock{Place: "bottom", Size: 30})
	if err != nil {
		t.Fatal(err)
	}
	left, _, err := stripHerdrPlacement(both, "a")
	if err != nil {
		t.Fatal(err)
	}
	left, _, err = stripHerdrPlacement(left, "b")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := canonicalHerdrLayout(left)
	want, _ := canonicalHerdrLayout([]byte(herdrLayoutFixture))
	if got != want {
		t.Fatalf("the wrap a left for b was not undone: %s", left)
	}
}

func TestSupportsHerdrPanelFromEitherGalleryPackage(t *testing.T) {
	for source, want := range map[string]bool{
		"https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod":                         true,
		"https://github.com/runkids/skillshare/tree/v1.0.0/herdr/skillshare":                           true,
		"https://github.com/runkids/skillshare/blob/main/herdr/skillshare/mods/skillshare/main.js":     true,
		"https://github.com/runkids/skillshare/blob/main/herdr/skillshare-mod/mods/skillshare/main.js": true,
		"https://github.com/someone/skillshare/tree/main/herdr/skillshare":                             false,
		"https://github.com/runkids/skillshare/tree/main/herdr/other":                                  false,
	} {
		if got := supportsHerdrPanel(source, "skillshare"); got != want {
			t.Errorf("supportsHerdrPanel(%s) = %v, want %v", source, got, want)
		}
	}
}

func TestHerdrAutoPlacementWaitsForHerdr(t *testing.T) {
	s, adds, active, home := herdrPlacementFixture(t, "mine", map[string]string{"right-mod": "right", "plain": "none"})
	auto := func(mod string) Request {
		r := adds[mod]
		r.HerdrPanel, r.HerdrAuto = false, true
		return r
	}
	// Herdr is closed: the files go in, the layout is left alone, and the plan says why.
	*active = ""
	p, err := s.Preview(context.Background(), auto("right-mod"))
	if err != nil || p.HerdrPanel != nil || p.HerdrNoteKey != "plugins.note.herdrNotOpen" {
		t.Fatalf("closed Herdr: plan %+v, err %v", p, err)
	}
	result, err := s.Apply(context.Background(), auto("right-mod"), p.Revision)
	if err != nil || len(result.Results) != 2 || result.Results[0].MessageKey != "plugins.outcome.herdrModInstalled" || result.Results[1].MessageKey != "plugins.note.herdrNotOpen" {
		t.Fatalf("the install did not say where it went and why the panel is missing: %+v %v", result, err)
	}
	if _, err := os.Stat(filepath.Join(home, "mods/right-mod/main.js")); err != nil {
		t.Fatalf("files were not installed: %v", err)
	}
	if got, want := readCanonicalLayout(t, home, "mine"), readCanonicalLayout(t, home, "main"); got != want {
		t.Fatal("the layout changed while Herdr was closed")
	}
	// Adding it again while Herdr is still closed says why too.
	p, err = s.Preview(context.Background(), auto("right-mod"))
	if err != nil {
		t.Fatal(err)
	}
	if result, err := s.Apply(context.Background(), auto("right-mod"), p.Revision); err != nil || len(result.Results) != 2 || result.Results[1].MessageKey != "plugins.note.herdrNotOpen" {
		t.Fatalf("adding again did not say why the panel is missing: %+v %v", result, err)
	}
	// Adding it again with Herdr open places the panel.
	*active = "mine"
	applyPluginRequest(t, s, auto("right-mod"))
	if data, _ := os.ReadFile(filepath.Join(home, "layouts/mine.json")); !strings.Contains(string(data), `"skillshare-dock-right-mod"`) {
		t.Fatalf("adding again did not place the mod: %s", data)
	}
	// A mod with no dock and no panel installs as files only, without a note.
	p, err = s.Preview(context.Background(), auto("plain"))
	if err != nil || p.HerdrPanel != nil || p.HerdrNote != "" {
		t.Fatalf("plain mod: plan %+v, err %v", p, err)
	}
}

func TestHerdrAutoPlacementKeepsItsOwnReason(t *testing.T) {
	s, adds, _, home := herdrPlacementFixture(t, "mine", map[string]string{"right-mod": "right"})
	// A layout with no container has no room for a dock.
	writePluginFile(t, home, "layouts/mine.json", `{"id":"root","type":"block","content":{"tab":"active"}}`)
	r := adds["right-mod"]
	r.HerdrPanel, r.HerdrAuto = false, true
	p, err := s.Preview(context.Background(), r)
	if err != nil || p.HerdrPanel != nil || p.HerdrNoteKey != errHerdrDockShape.key {
		t.Fatalf("the note does not carry the translatable reason: %+v %v", p, err)
	}
}

func TestPackagesFlagAHerdrPanelNotYetAdded(t *testing.T) {
	s, adds, active, _ := herdrPlacementFixture(t, "mine", map[string]string{"a": "right", "plain": "none"})
	herdr := s.Run
	s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		if bin != "herdr-app" {
			return nil, os.ErrNotExist // The full inventory asks every other Agent too.
		}
		return herdr(ctx, dir, env, bin, args...)
	}
	// The Dashboard reads the quick list first, then the full inventory.
	missing := func(name string) bool {
		quick, err := s.Packages()
		if err != nil {
			t.Fatal(err)
		}
		full, err := s.Inventory(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		a, b := quick.Packages[name].Bindings["herdr-app"].HerdrPanelMissing, full.Packages[name].Bindings["herdr-app"].HerdrPanelMissing
		if a != b {
			t.Fatalf("%s: the quick list says %v and the full inventory %v", name, a, b)
		}
		return a
	}
	*active = ""
	for _, mod := range []string{"a", "plain"} {
		r := adds[mod]
		r.HerdrPanel, r.HerdrAuto = false, true
		applyPluginRequest(t, s, r)
	}
	if !missing("a") || missing("plain") {
		t.Fatalf("installed while Herdr was closed: a=%v plain=%v", missing("a"), missing("plain"))
	}
	applyPluginRequest(t, s, Request{Action: "disable", Name: "a"})
	if missing("a") {
		t.Fatal("a paused mod offers its panel")
	}
	applyPluginRequest(t, s, Request{Action: "enable", Name: "a"})
	*active = "mine"
	applyPluginRequest(t, s, adds["a"])
	if missing("a") {
		t.Fatal("a placed panel is still reported missing")
	}
}
