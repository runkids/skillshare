package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
)

// ApplyRoam uses only a reviewed, scoped command. A native install still owns
// its own terminal prompt. Never convert a refused prompt into a flag.
func (s *Service) ApplyRoam(ctx context.Context, before RoamInventory, plan RoamPlan) (RoamInventory, error) {
	if s.ProjectRoot != "" {
		return RoamInventory{}, fmt.Errorf("Roam plugins require global mode")
	}
	unlock, err := s.Lock()
	if err != nil {
		return RoamInventory{}, err
	}
	defer unlock()
	now, err := s.RoamList(ctx, false)
	if err != nil {
		return RoamInventory{}, err
	}
	expected, err := now.Plan(plan.Action, plan.Argument)
	if err != nil || !reflect.DeepEqual(now, before) || !reflect.DeepEqual(expected, plan) {
		return now, fmt.Errorf("Roam instance or inventory changed; review again")
	}
	op := plan.Action
	switch op {
	case "import", "unimport":
	case "enable", "disable", "add", "update", "remove", "retry":
		switch op {
		case "enable":
			op = "on"
		case "disable":
			op = "off"
		case "add":
			op = "install"
		}
		cmd, err := roamCommand(ctx, "--pi", "default", "plugin", op, plan.Argument)
		if err != nil {
			return now, err
		}
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		failed := cmd.Run() != nil
		now, err = s.RoamList(ctx, false)
		if err != nil {
			return RoamInventory{}, fmt.Errorf("Roam operation attempted; refresh failed: %w", err)
		}
		if failed {
			return now, fmt.Errorf("Roam did not finish the operation; inspect refreshed inventory before retrying")
		}
	default:
		return now, fmt.Errorf("unsupported Roam mutation")
	}
	if now.identity != before.identity {
		return now, fmt.Errorf("instance changed; review bindings")
	}
	if op == "install" {
		// Never adopt an unrelated concurrent installation. A new source is
		// explicitly imported after inspecting the native key and plugin list.
		return now, nil
	}
	return s.saveRoamBinding(now, plan, op)
}

// The caller holds the service lock and has verified the native result.
func (s *Service) saveRoamBinding(now RoamInventory, plan RoamPlan, op string) (RoamInventory, error) {
	registry, path, err := s.roamRegistry()
	if err != nil {
		return now, err
	}
	key := now.key(plan.Source)
	idx := slices.IndexFunc(now.Sources, func(row RoamSource) bool { return row.Source == plan.Source })
	if op == "remove" && idx >= 0 {
		return now, fmt.Errorf("source still listed; inspect its rollout in Roam")
	}
	if op == "remove" || op == "unimport" {
		delete(registry.Sources, key)
		if idx >= 0 {
			now.Sources[idx].Managed = false
			now.Sources[idx].Desired = nil
			now.Sources[idx].Changes = nil
		}
	} else {
		if idx < 0 {
			return now, fmt.Errorf("source missing after operation")
		}
		row := &now.Sources[idx]
		selected := registry.Sources[key]
		switch op {
		case "import":
			selected = now.selection(*row)
		case "on", "off":
			if selected == nil {
				return now, fmt.Errorf("binding disappeared; review the source")
			}
			selected[plan.Argument] = op == "on"
		}
		registry.Sources[key] = selected
		row.Managed = true
		row.Desired = selected
		row.Changes = selectionChanges(selected, now.selection(*row))

	}
	data, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return now, err
	}
	if err = atomicNativeWrite(s.StateDir, path, append(data, 10), 0600); err != nil {
		return now, fmt.Errorf("cannot save Roam binding after operation: %w", err)
	}
	return now, nil
}
