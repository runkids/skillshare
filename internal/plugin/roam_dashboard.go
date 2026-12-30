package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"path/filepath"
	"slices"
	"time"
)

type RoamArtifact struct {
	Version string `json:"version,omitempty"`
	Commit  string `json:"commit,omitempty"`
}

func (inv RoamInventory) Revision() string {
	b, _ := json.Marshal(inv)
	return inv.key(string(b))
}

func (inv RoamInventory) DashboardPlan(action, source, revision string) (RoamPlan, error) {
	if revision != inv.Revision() || (action != "import" && action != "update") {
		return RoamPlan{}, errors.New("refresh Pi Roam and review the change again")
	}
	plan, err := inv.Plan(action, source)
	if err != nil {
		return plan, err
	}
	for _, s := range inv.Sources {
		if s.Source != source {
			continue
		}
		if action == "import" && !s.Managed {
			return plan, nil
		}
		if action == "update" && s.Update != nil && s.Update.Result.Kind == "available" && s.Update.Result.To != nil && (s.Update.Result.To.Commit != "" || s.Update.Result.To.Version != "") {
			return plan, nil
		}
	}
	return RoamPlan{}, errors.New("no applicable Pi Roam change")
}

// Roam's owner CLI uses this same two-step protocol. Only the staged ticket
// may be confirmed. Never send an install-by-source request or enable dependencies.
type RoamPreview struct {
	Source   string       `json:"source"`
	Artifact RoamArtifact `json:"artifact"`
	Plugins  []struct {
		Name        string `json:"name"`
		Title       string `json:"title"`
		Version     string `json:"version"`
		Description string `json:"description"`
		Requires    []struct {
			Name  string `json:"name"`
			State string `json:"state"`
		} `json:"requires"`
	} `json:"plugins"`
	Warnings              []string `json:"warnings"`
	ticket, revision, dir string
}

var ErrRoamOwnerUnavailable = errors.New("Pi Roam owner connection unavailable")

func roamOwner(ctx context.Context, dir, op string, args, result any) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", filepath.Join(dir, "server.sock"))
	if err != nil {
		return ErrRoamOwnerUnavailable
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	var reply struct {
		Kind  string
		Value json.RawMessage
	}
	if json.NewEncoder(conn).Encode(map[string]any{"kind": "command", "name": op, "args": args}) != nil ||
		json.NewDecoder(io.LimitReader(conn, 4<<20)).Decode(&reply) != nil || reply.Kind != "answer" || json.Unmarshal(reply.Value, result) != nil {
		return errors.New("Pi Roam did not confirm the operation. Refresh before retrying")
	}
	return nil
}

func (inv RoamInventory) Lookup(ctx context.Context, source string) (*RoamPreview, error) {
	if _, err := inv.Plan("add", source); err != nil {
		return nil, err
	}
	var answer struct {
		RoamPreview
		Kind, Ticket string
	}
	if err := roamOwner(ctx, inv.dataDir, "plugin-look-up", map[string]string{"source": source}, &answer); err != nil {
		return nil, err
	}
	if answer.Kind == "listed" {
		return nil, errors.New("source already installed in Pi Roam")
	}
	if answer.Kind != "ready" || answer.Ticket == "" || !validRoamRef(answer.Source) || len(answer.Plugins) == 0 {
		return nil, errors.New("Pi Roam could not stage this source")
	}
	p := answer.RoamPreview
	p.ticket, p.dir, p.revision = answer.Ticket, inv.dataDir, inv.Revision()
	return &p, nil
}

func (p *RoamPreview) Cancel(ctx context.Context) error {
	return roamOwner(ctx, p.dir, "plugin-cancel", map[string]string{"ticket": p.ticket}, new(json.RawMessage))
}

func (s *Service) InstallRoam(ctx context.Context, p *RoamPreview) error {
	unlock, err := s.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	inv, err := s.RoamList(ctx, false)
	if err != nil || inv.Revision() != p.revision || inv.dataDir != p.dir {
		return errors.New("Pi Roam changed. Preview again")
	}
	var answer struct{ Failed *bool }
	err = roamOwner(ctx, p.dir, "plugin-install", map[string]any{"kind": "ticket", "ticket": p.ticket, "turnOn": []string{}}, &answer)
	if err != nil {
		return err
	}
	if answer.Failed == nil || *answer.Failed {
		return errors.New("check the installation result in Pi Roam")
	}
	now, err := s.RoamList(ctx, false)
	if err != nil || now.identity != inv.identity || !slices.ContainsFunc(now.Sources, func(row RoamSource) bool { return row.Source == p.Source && row.State.Kind == "ready" }) {
		return errors.New("installation not yet ready. Refresh Pi Roam before retrying")
	}
	return nil
}
