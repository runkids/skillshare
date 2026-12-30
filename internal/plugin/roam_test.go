package plugin

import (
	"slices"
	"testing"
)

func TestRoamPlan(t *testing.T) {
	inv := RoamInventory{Sources: []RoamSource{{Source: "dir:/tmp/demo", Plugins: []string{"demo.one", "demo.two"}, Managed: true}}, Plugins: []RoamPlugin{
		{Name: "demo.one", State: "loaded", Origin: "yours", Switch: &RoamSwitch{Kind: "free", On: true}},
		{Name: "demo.two", State: "off", Origin: "yours", Switch: &RoamSwitch{Kind: "free"}},
	}}
	s := &inv.Sources[0]
	s.Listing.Layer = "app"
	s.State.Kind = "ready"
	plan, err := inv.Plan("remove", s.Source)
	if err != nil || !slices.Equal(plan.Affected, s.Plugins) {
		t.Fatal(plan, err)
	}
	for _, arg := range []string{"", "--all", "demo.one", "dir:/tmp/other"} {
		if _, err := inv.Plan("remove", arg); err == nil {
			t.Fatal(arg)
		}
	}
	if p, err := inv.Plan("disable", "demo.one"); err != nil || len(p.Affected) != 1 {
		t.Fatal(p, err)
	}
	sw := inv.Plugins[0].Switch
	inv.Plugins[0].Switch = nil
	if _, err := inv.Plan("remove", s.Source); err == nil {
		t.Fatal("missing switch accepted")
	}
	if _, err := inv.Plan("disable", "demo.one"); err == nil {
		t.Fatal("null switch")
	}
	inv.Plugins[0].Switch = sw
	inv.Plugins = append(inv.Plugins, RoamPlugin{Name: "other", Requires: []string{"demo.one"}})
	if _, err := inv.Plan("remove", s.Source); err == nil {
		t.Fatal("ignored external dependent")
	}
	inv.Plugins = inv.Plugins[:2]
	s.Source = "dir:/tmp/測試 plugins"
	if got := selectionChanges(map[string]bool{"a": false, "b": true}, map[string]bool{"b": false, "c": true}); !slices.Equal(got, []string{"+ c", "- a", "b on=false"}) {
		t.Fatal(got)
	}
	s.Managed = false
	if _, err := inv.Plan("remove", s.Source); err == nil {
		t.Fatal("unmanaged")
	}
	if _, err := inv.Plan("import", s.Source); err != nil {
		t.Fatal(err)
	}
}
