package plugin

import (
	"encoding/json"
	"testing"
)

func TestRoamUpdateReview(t *testing.T) {
	inv := RoamInventory{identity: "default", Sources: []RoamSource{{Source: "npm:demo"}}}
	rev := inv.Revision()
	if _, err := inv.DashboardPlan("update", "npm:demo", rev); err == nil {
		t.Fatal("accepted unverified source")
	}
	inv.identity = "different"
	if rev == inv.Revision() {
		t.Fatal("review not bound to instance")
	}
	if _, err := inv.DashboardPlan("remove", "npm:demo", inv.Revision()); err == nil {
		t.Fatal("unexpected dashboard action")
	}
}

func TestRoamReviewedSourceUpdate(t *testing.T) {
	var inv RoamInventory
	if err := json.Unmarshal([]byte(`{"sources":[{"source":"npm:demo","plugins":["demo.one"],"managed":true,"listing":{"layer":"app"},"state":{"kind":"ready"},"update":{"result":{"kind":"available","to":{"version":"2"}}}}],"plugins":[{"name":"demo.one","origin":"yours","state":"off","switch":{"kind":"free","on":false}}]}`), &inv); err != nil {
		t.Fatal(err)
	}
	rev := inv.Revision()
	if plan, err := inv.DashboardPlan("update", "npm:demo", rev); err != nil || len(plan.Affected) != 1 {
		t.Fatal(plan, err)
	}
	inv.Sources[0].Update.Result.To.Version = "3"
	if _, err := inv.DashboardPlan("update", "npm:demo", rev); err == nil {
		t.Fatal("accepted a different upgrade")
	}
	inv.Sources[0].Update.Result.Kind = "blocked"
	if _, err := inv.DashboardPlan("update", "npm:demo", inv.Revision()); err == nil {
		t.Fatal("accepted blocked update")
	}
}

func TestRoamSelection(t *testing.T) {
	var p RoamPreview
	if err := json.Unmarshal([]byte(`{"source":"npm:example","plugins":[{"name":"one","requires":[{"name":"two","state":"off"}]},{"name":"two","requires":[]}]}`), &p); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][]string{nil, {"other"}, {"one"}, {"two", "two"}} {
		if p.validateSelection(invalid) == nil {
			t.Fatalf("accepted %v", invalid)
		}
	}
	if err := p.validateSelection([]string{"two"}); err != nil {
		t.Fatal(err)
	}
	if err := p.validateSelection([]string{"one", "two"}); err != nil {
		t.Fatal(err)
	}
}

func TestRoamSwitchesStayWithinReviewedSource(t *testing.T) {
	var p RoamPreview
	var inv RoamInventory
	if err := json.Unmarshal([]byte(`{"source":"npm:demo","plugins":[{"name":"one"},{"name":"two"}]}`), &p); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"sources":[{"source":"npm:demo","listing":{"layer":"app"},"state":{"kind":"ready"},"plugins":["one","two"]}],"plugins":[
		{"name":"one","state":"off","origin":"installed","switch":{"kind":"free"}},
		{"name":"two","state":"loaded","origin":"installed","switch":{"kind":"free","on":true}},
		{"name":"other","state":"loaded","origin":"installed","switch":{"kind":"free","on":true}}]}`), &inv); err != nil {
		t.Fatal(err)
	}
	for on, want := range map[bool]string{true: "one", false: "two"} {
		got, err := p.switches(inv, []string{"one"}, on, false)
		if err != nil || len(got) != 1 || got[0] != want {
			t.Fatalf("switch %v: %v, %v", on, got, err)
		}
	}
	s := Service{StateDir: t.TempDir()}
	if err := s.manageRoamInstall(inv, &p, []string{"one"}); err == nil {
		t.Fatal("managed an installation with mismatched switches")
	}
	registry, _, err := s.roamRegistry()
	if err != nil || len(registry.Sources) != 0 {
		t.Fatal("unexpected binding after failed verification", err)
	}
	if err := s.manageRoamInstall(inv, &p, []string{"two"}); err != nil {
		t.Fatal(err)
	}
	registry, _, err = s.roamRegistry()
	got := registry.Sources[inv.key(p.Source)]
	if err != nil || len(got) != 2 || got["one"] || !got["two"] {
		t.Fatal("reviewed selection was not saved", got, err)
	}
	inv.Plugins[1].State = "on_pending"
	if got, err := p.switches(inv, []string{"one"}, false, false); err != nil || len(got) != 1 || got[0] != "two" {
		t.Fatal("pending activation prevented deactivation")
	}
	if _, err := p.switches(inv, []string{"two"}, true, true); err == nil {
		t.Fatal("accepted a pending activation")
	}
}
