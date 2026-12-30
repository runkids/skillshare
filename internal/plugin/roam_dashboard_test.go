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
