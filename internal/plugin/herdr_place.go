package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Herdr replaces its own layouts on every start, so a placement there goes
// into a personal clone. Every other layout is the person's, edited in place.
var herdrShippedLayouts = []string{"main", "terminals", "win98"}

func herdrShippedLayout(name string) bool { return slices.Contains(herdrShippedLayouts, name) }

// placed receipts record the nodes one mod added to a layout that stays the
// person's own. From and Base are set only on the clone Skillshare made of a
// shipped layout: Base is that clone before any mod was placed in it.
func (r herdrLayoutReceipt) placedValid() bool {
	return r.Placed && filepath.IsAbs(r.Home) && herdrLayoutName.MatchString(r.Name) && !herdrShippedLayout(r.Name) &&
		(r.From == "" && r.Base == "" || herdrLayoutName.MatchString(r.From) && r.Base != "") &&
		(r.DockMod == "" || namePattern.MatchString(r.DockMod))
}

// herdrPlacementIDs names the nodes a placement adds, and the containers it
// wraps around existing nodes when the layout has no room for them.
func herdrPlacementIDs(dockMod string) (nodes, wraps []string) {
	if dockMod == "" {
		return []string{"skillshare-toggle", "skillshare-panel"}, []string{"skillshare-tab-row"}
	}
	id := herdrDockID(dockMod)
	return []string{id}, []string{id + "-root"}
}

func decodeHerdrLayout(raw []byte) (map[string]any, error) {
	var root map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if !json.Valid(raw) || dec.Decode(&root) != nil || root == nil {
		return nil, errHerdrLayoutShape
	}
	return root, nil
}

// canonicalHerdrLayout ignores formatting and key order, which differ between
// Herdr's writer and ours.
func canonicalHerdrLayout(raw []byte) (string, error) {
	root, err := decodeHerdrLayout(raw)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(root)
	return hash(data), err
}

// stripHerdrPlacement removes a placement's nodes wherever they are now, and
// undoes a wrap that holds only what it wrapped. Other nodes stay as they are.
func stripHerdrPlacement(raw []byte, dockMod string) ([]byte, bool, error) {
	root, err := decodeHerdrLayout(raw)
	if err != nil {
		return nil, false, err
	}
	nodes, wraps := herdrPlacementIDs(dockMod)
	changed := false
	var prune func(map[string]any)
	prune = func(node map[string]any) {
		children, ok := node["children"].([]any)
		if !ok {
			return
		}
		kept := children[:0:0]
		for _, child := range children {
			child, ok := child.(map[string]any)
			if ok && slices.Contains(nodes, fmt.Sprint(child["id"])) {
				changed = true
				continue
			}
			if ok {
				prune(child)
				// A tab row the panel added goes back to being the tab bar itself.
				if inner, ok := onlyChild(child); ok && child["id"] == "skillshare-tab-row" && slices.Contains(wraps, "skillshare-tab-row") {
					for _, key := range []string{"size", "min", "max"} {
						if value, ok := child[key]; ok {
							inner[key] = value
						}
					}
					kept = append(kept, inner)
					changed = true
					continue
				}
			}
			kept = append(kept, child)
		}
		node["children"] = kept
	}
	prune(root)
	// A dock wrap moved the old container's identity and spacing to its only child.
	// Docks share a wrap of the same axis, so the last dock out may not be the one
	// that made it: undo any dock wrap that has nothing left to wrap.
	unwrap := func(node map[string]any) {
		inner, ok := onlyChild(node)
		id, _ := node["id"].(string)
		if !ok || !strings.HasPrefix(id, "skillshare-dock-") || !strings.HasSuffix(id, "-root") {
			return
		}
		for _, key := range []string{"id", "type", "children", "gap", "divider", "resizable"} {
			delete(node, key)
			if value, ok := inner[key]; ok {
				node[key] = value
			}
		}
		changed = true
	}
	walkHerdrNodes(root, unwrap)
	if !changed {
		return raw, false, nil
	}
	data, err := json.MarshalIndent(root, "", "  ")
	return append(data, '\n'), true, err
}

func onlyChild(node map[string]any) (map[string]any, bool) {
	children, _ := node["children"].([]any)
	if len(children) != 1 {
		return nil, false
	}
	child, ok := children[0].(map[string]any)
	return child, ok
}

func (r herdrLayoutReceipt) patch(raw []byte) ([]byte, error) {
	if r.DockMod != "" {
		dock := readHerdrDock(r.Home, filepath.Join("mods", r.DockMod))
		if dock == nil {
			return nil, errHerdrDockShape
		}
		return patchHerdrDock(raw, r.DockMod, *dock)
	}
	return patchHerdrPanel(raw, runtime.GOOS)
}

func writeHerdrLayout(home, name string, data []byte) error {
	root, err := os.OpenRoot(filepath.Join(home, "layouts"))
	if err != nil {
		return err
	}
	defer root.Close()
	mode := os.FileMode(0600)
	if info, err := root.Stat(name + ".json"); err == nil {
		mode = info.Mode().Perm()
	}
	return rootAtomicWrite(root, name+".json", data, mode, false)
}

// placedHerdrLayouts lists the placed receipts every package keeps in this home.
// herdrCloneOf names the clone of a shipped layout that a placed mod owns, if
// it still exists.
func herdrCloneOf(d *document, from string) string {
	home, err := filepath.EvalSymlinks(herdrHome())
	if err != nil || d == nil {
		return ""
	}
	var names []string
	for _, recs := range placedHerdrLayouts(d, home) {
		for _, rec := range recs {
			if rec.From == from {
				if _, err := readHerdrLayout(home, rec.Name); err == nil {
					names = append(names, rec.Name)
				}
			}
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

func placedHerdrLayouts(d *document, home string) map[string][]herdrLayoutReceipt {
	out := map[string][]herdrLayoutReceipt{}
	for name, bindings := range d.state.Bindings {
		for _, rec := range bindings["herdr-app"].HerdrLayouts {
			if rec.Placed && rec.Home == home {
				out[name] = append(out[name], rec)
			}
		}
	}
	return out
}

// herdrPlacementChange is what a change does to its placed receipts.
type herdrPlacementChange struct {
	// Off takes the nodes out before the mod's files go; Remove also forgets the receipts.
	Off, Remove bool
	// On puts suspended nodes back after the mod's files are installed.
	On bool
}

// stripHerdrLayout takes the receipt's nodes out of its layout file and
// returns the layout that is left.
func stripHerdrLayout(home string, rec herdrLayoutReceipt) ([]byte, error) {
	raw, err := readHerdrLayout(home, rec.Name)
	if err != nil {
		return nil, err
	}
	data, changed, err := stripHerdrPlacement(raw, rec.DockMod)
	if err != nil || !changed {
		return data, err
	}
	return data, writeHerdrLayout(home, rec.Name, data)
}

// takeHerdrPlacement removes one placement's nodes. When the package is
// leaving for good and the layout is the clone Skillshare made, the clone goes
// too once nothing else is placed in it and it matches how it was made; a clone
// another package still uses is handed to that package.
func (s *Service) takeHerdrPlacement(ctx context.Context, d *document, pkg string, rec herdrLayoutReceipt, remove bool) error {
	home, err := filepath.EvalSymlinks(herdrHome())
	if err != nil || rec.Home != home || !rec.placedValid() {
		return nil // Another app home, or a receipt this version can't read: leave it.
	}
	data, err := stripHerdrLayout(home, rec)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !remove || rec.From == "" {
		return nil
	}
	for name, recs := range placedHerdrLayouts(d, home) {
		for i, other := range recs {
			if name == pkg || other.Name != rec.Name {
				continue
			}
			// Another mod is still placed in this clone: it now owns the clone.
			bindings := d.state.Bindings[name]["herdr-app"]
			for j := range bindings.HerdrLayouts {
				if bindings.HerdrLayouts[j] == recs[i] {
					bindings.HerdrLayouts[j].From, bindings.HerdrLayouts[j].Base, bindings.HerdrLayouts[j].Clicks = rec.From, rec.Base, rec.Clicks
				}
			}
			d.putLocal(name, "herdr-app", bindings)
			return nil
		}
	}
	if sum, err := canonicalHerdrLayout(data); err != nil || sum != rec.Base {
		return nil // The person changed the clone: it is theirs to keep.
	}
	if clicks, present, err := herdrLayoutClicks(home, rec.Name); err != nil || present && clicks != rec.Clicks || !present && rec.Clicks != "" {
		return nil // So are clicks they made on it (sizes, theme).
	}
	active, err := s.currentHerdrLayout(ctx)
	if err != nil {
		return nil // Without Herdr the window can't be moved off it; keep the clone.
	}
	if active == rec.Name {
		if _, err := readHerdrLayout(home, rec.From); err != nil {
			return nil
		}
		args, _ := json.Marshal(map[string]string{"name": rec.From})
		if _, err := s.run(ctx, "herdr-app", "do", "layout.switch", string(args)); err != nil {
			return nil
		}
		if active, err := s.currentHerdrLayout(ctx); err != nil || active != rec.From {
			return nil
		}
	}
	root, err := os.OpenRoot(filepath.Join(home, "layouts"))
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.Remove(rec.Name + ".json"); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove Herdr layout clone: %w", err)
	}
	if err := root.Remove(filepath.Join(".state", rec.Name+".json")); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove Herdr layout clone state: %w", err)
	}
	return nil
}

// putHerdrPlacement adds a suspended placement's nodes back. A layout that is
// gone, or no longer has room for them, leaves the mod installed without them.
func putHerdrPlacement(rec herdrLayoutReceipt) (bool, error) {
	home, err := filepath.EvalSymlinks(herdrHome())
	if err != nil || rec.Home != home || !rec.placedValid() {
		return false, nil
	}
	raw, err := readHerdrLayout(home, rec.Name)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	data, err := rec.patch(raw)
	if err != nil {
		return false, err
	}
	if data == nil {
		return true, nil // Already there.
	}
	if rec.DockMod == "" {
		data = append(data, '\n')
	}
	return true, writeHerdrLayout(home, rec.Name, data)
}

// planHerdrPlacement decides what a remove or sync change does to the
// package's placed receipts, and says so in the review.
func planHerdrPlacement(c *Change, records []herdrLayoutReceipt, remove bool) {
	var on, off []string
	for _, rec := range records {
		switch {
		case !rec.Placed:
		case remove || !c.Binding.Selected() && !rec.Suspended:
			off = append(off, rec.Name)
		case c.Binding.Selected() && rec.Suspended:
			on = append(on, rec.Name)
		}
	}
	switch {
	case len(off) != 0:
		c.herdrPlacement = &herdrPlacementChange{Off: true, Remove: remove}
		if c.Message == "" {
			c.Message, c.MessageKey = "Also take its panel out of the Herdr layout "+strings.Join(off, ", ")+".", "plugins.note.herdrPlacementOff"
			c.MessageArgs = map[string]string{"layout": strings.Join(off, ", ")}
		}
	case len(on) != 0:
		c.herdrPlacement = &herdrPlacementChange{On: true}
		if c.Message == "" {
			c.Message, c.MessageKey = "Put its panel back in the Herdr layout "+strings.Join(on, ", ")+".", "plugins.note.herdrPlacementOn"
			c.MessageArgs = map[string]string{"layout": strings.Join(on, ", ")}
		}
	}
}

// herdrPlacementOff takes the nodes out before the mod's files go, so Herdr
// never shows a block for a mod that is not installed.
func (s *Service) herdrPlacementOff(ctx context.Context, d *document, c *Change, local *localBinding) error {
	for i, rec := range local.HerdrLayouts {
		if !rec.Placed || rec.Suspended && !c.herdrPlacement.Remove {
			continue
		}
		if err := s.takeHerdrPlacement(ctx, d, c.Name, rec, c.herdrPlacement.Remove); err != nil {
			return err
		}
		local.HerdrLayouts[i].Suspended = true
	}
	return nil
}

// herdrPlacementOn puts suspended nodes back once the mod's files are there. A
// layout that no longer has room keeps the receipt suspended and is reported.
func herdrPlacementOn(local *localBinding) (stuck []string) {
	kept := local.HerdrLayouts[:0:0]
	for _, rec := range local.HerdrLayouts {
		if rec.Placed && rec.Suspended {
			ok, err := putHerdrPlacement(rec)
			if !ok && err == nil {
				continue // The layout is gone: so is the placement.
			}
			if err != nil {
				stuck = append(stuck, rec.Name)
			} else {
				rec.Suspended = false
			}
		}
		kept = append(kept, rec)
	}
	local.HerdrLayouts = kept
	return stuck
}
