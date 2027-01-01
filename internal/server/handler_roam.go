package server

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"time"

	"skillshare/internal/plugin"
)

func (s *Server) handleRoamInventory(w http.ResponseWriter, r *http.Request) {
	service := s.pluginServiceSnapshot()
	if service.ProjectRoot != "" {
		writeError(w, http.StatusBadRequest, "Roam plugins require global mode")
		return
	}
	inv, err := service.RoamList(r.Context(), r.Method == http.MethodPost)
	if err != nil {
		writeRoamError(w, http.StatusBadGateway, err)
		return
	}
	plans := []plugin.RoamPlan{}
	for _, src := range inv.Sources {
		actions := []string{"import"}
		if src.Managed {
			actions = []string{"update", "retry", "remove", "unimport"}
		}
		for _, action := range actions {
			if p, err := inv.Plan(action, src.Source); err == nil {
				plans = append(plans, p)
			}
		}
	}
	for _, pl := range inv.Plugins {
		if pl.Switch == nil {
			continue
		}
		action := "enable"
		if pl.Switch.On {
			action = "disable"
		}
		if p, err := inv.Plan(action, pl.Name); err == nil {
			plans = append(plans, p)
		}
	}
	writeJSON(w, struct {
		plugin.RoamInventory
		Revision string            `json:"revision"`
		Plans    []plugin.RoamPlan `json:"plans"`
	}{inv, inv.Revision(), plans})
}

func (s *Server) handleRoamAction(w http.ResponseWriter, r *http.Request) {
	service := s.pluginServiceSnapshot()
	if service.ProjectRoot != "" {
		writeError(w, 400, "Pi Roam plugins require global mode")
		return
	}
	var req struct {
		Action, Source, Revision, PreviewID string
		Selected                            []string
	}
	if !decodePluginRequest(w, r, &req) {
		return
	}
	ctx := r.Context()
	status := "error"
	if req.Action == "install" || req.Action == "update" || req.Action == "import" {
		start := time.Now()
		defer func() {
			s.writeOpsLog("plugin "+req.Action, status, start, map[string]any{"scope": "ui", "target": "pi-roam"}, "")
		}()

	}
	switch req.Action {
	case "check":
		s.handleRoamInventory(w, r)
		return
	case "install", "cancel":
		value, ok := s.roamTickets.LoadAndDelete(req.PreviewID)
		if !ok {
			writeError(w, 409, "preview expired. Review Pi Roam again")
			return
		}
		preview := value.(*plugin.RoamPreview)
		if req.Action == "cancel" {
			cancelRoamPreview(preview)
		} else if err := service.InstallRoam(ctx, preview, req.Selected); err != nil {
			cancelRoamPreview(preview)
			if errors.Is(err, plugin.ErrRoamSwitch) {
				writeCodedError(w, 409, "plugins.roamSwitchError", err.Error(), nil)
				return
			}
			writeRoamError(w, 409, err)
			return
		}
	case "preview", "import", "update":
		inv, err := service.RoamList(ctx, false)
		if err != nil {
			writeRoamError(w, 502, err)
			return
		}
		if req.Action == "preview" {
			p, err := inv.Lookup(ctx, req.Source)
			if err == plugin.ErrRoamOwnerUnavailable {
				writeError(w, 501, err.Error())
				return
			}
			if err != nil {
				writeError(w, 400, err.Error())
				return
			}
			id := rand.Text()
			s.roamTickets.Store(id, p)
			time.AfterFunc(10*time.Minute, func() {
				if _, ok := s.roamTickets.LoadAndDelete(id); ok {
					cancelRoamPreview(p)
				}
			})
			writeJSON(w, map[string]any{"preview": p, "previewID": id, "version": inv.Version})
			return
		}
		plan, err := inv.DashboardPlan(req.Action, req.Source, req.Revision)
		if err != nil {
			writeError(w, 409, err.Error())
			return
		}
		if _, err = service.ApplyRoam(ctx, inv, plan); err != nil {
			writeRoamError(w, 409, err)
			return
		}
	default:
		writeError(w, 400, "unsupported Pi Roam action")
		return
	}
	status = "ok"
	writeJSON(w, map[string]bool{"ok": true})
}

// writeRoamError names a stopped instance, so the dashboard can say how to go on.
// A wrapped one follows an attempted change, whose message matters more.
func writeRoamError(w http.ResponseWriter, status int, err error) {
	if err == plugin.ErrRoamNotRunning {
		writeCodedError(w, status, "plugins.roamNotRunning", err.Error(), nil)
		return
	}
	writeError(w, status, err.Error())
}

func cancelRoamPreview(p *plugin.RoamPreview) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = p.Cancel(ctx)
}
