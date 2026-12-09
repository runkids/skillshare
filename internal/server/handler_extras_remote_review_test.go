package server

import (
	"net/http"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"strings"
	"testing"
)

func TestDeleteRemoteExtraDropsProjectPin(t *testing.T) {
	s, root := newTestProjectServerWithExtras(t, []config.ExtraConfig{{Name: "rules", Remote: "owner/repo"}})
	lock := &install.ExtrasLock{}
	lock.Set("rules", "owner/repo", strings.Repeat("a", 40))
	if err := lock.Save(projectdir.Resolve(root)); err != nil {
		t.Fatal(err)
	}
	rr := serveExtras(s, http.MethodDelete, "/api/extras/rules", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("delete: %d %s", rr.Code, rr.Body.String())
	}
	lock, err := install.LoadExtrasLock(projectdir.Resolve(root))
	if err != nil {
		t.Fatal(err)
	}
	if lock.PinFor("rules", "owner/repo") != "" {
		t.Fatal("pin remains after deletion")
	}
}
