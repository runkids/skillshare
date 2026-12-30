package server

import (
	"net/http"

	"skillshare/internal/plugin"
)

// The dashboard only offers operations the CLI can preview. The owner
// reviews the plan again in a terminal before the native prompt.
func (s *Server) handleRoamInventory(w http.ResponseWriter, r *http.Request) {
	service := s.pluginServiceSnapshot()
	if service.ProjectRoot != "" {
		writeError(w, http.StatusBadRequest, "Roam plugins require global mode")
		return
	}
	inv, err := service.RoamList(r.Context(), false)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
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
		Plans []plugin.RoamPlan `json:"plans"`
	}{inv, plans})
}
