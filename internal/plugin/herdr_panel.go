package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

// HerdrPanelPlan describes where a mod's nodes go: into the active layout
// itself, or, when that is one of Herdr's own, into a personal clone of it.
// Clone makes that clone; Switch reuses the one Skillshare already made.
type HerdrPanelPlan struct {
	From   string `json:"from"`
	Name   string `json:"name"`
	Clone  bool   `json:"clone,omitempty"`
	Switch bool   `json:"switch,omitempty"`
	Mod    string `json:"mod,omitempty"`
	digest string
	dock   herdrDock
}

var herdrLayoutName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var (
	errHerdrLayoutOpen  = agentError{key: "plugins.error.herdrLayoutOpen", message: "Open Herdr on this computer to add the Skillshare panel to its layout."}
	errHerdrLayoutShape = agentError{key: "plugins.error.herdrLayoutShape", message: "Skillshare could not find a unique tab bar and work area in this Herdr layout. No layout was changed."}
	errHerdrLayoutStale = agentError{key: "plugins.error.herdrLayoutStale", message: "The Herdr layout changed since preview. Preview the installation again."}
)

// Layout placement is a first-party integration, not a way to run instructions
// or apply arbitrary layout files from a plugin source.
func supportsHerdrPanel(source, name string) bool {
	link, kind := githubPluginLink(source)
	if name != "skillshare" || link == nil || !strings.HasPrefix(link.Path, "/runkids/skillshare/") {
		return false
	}
	dir := link.Path
	if kind == "blob" {
		if herdrModName(link) != name {
			return false
		}
		dir = path.Dir(path.Dir(path.Dir(dir))) // the package holding mods/skillshare/main.js
	}
	// The gallery's Mod package and its Layout package ship the same panel.
	return strings.HasSuffix(dir, "/herdr/skillshare-mod") || strings.HasSuffix(dir, "/herdr/skillshare")
}

func (s *Service) currentHerdrLayout(ctx context.Context) (string, error) {
	out, err := s.run(ctx, "herdr-app", "status")
	var status struct{ Layout string }
	if err != nil || json.Unmarshal(out, &status) != nil || !herdrLayoutName.MatchString(status.Layout) {
		return "", errHerdrLayoutOpen
	}
	return status.Layout, nil
}

func readHerdrLayout(home, name string) ([]byte, error) {
	return readHerdrLayoutFile(home, filepath.Join("layouts", name+".json"))
}

func readHerdrLayoutFile(home, rel string) ([]byte, error) {
	path := filepath.Join(home, rel)
	if err := noSymlink(home, path); err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil, errHerdrLayoutShape
	}
	return os.ReadFile(path)
}

func (s *Service) previewHerdrPanel(ctx context.Context, d *document) (*HerdrPanelPlan, error) {
	return s.previewHerdrPlacement(ctx, d, "", herdrDock{})
}

func (p *HerdrPanelPlan) patch(raw []byte) ([]byte, error) {
	if p.Mod != "" {
		return patchHerdrDock(raw, p.Mod, p.dock)
	}
	// Herdr runs on this computer: skillshare drives it through herdr-app.
	return patchHerdrPanel(raw, runtime.GOOS)
}

func (s *Service) previewHerdrPlacement(ctx context.Context, d *document, mod string, dock herdrDock) (*HerdrPanelPlan, error) {
	home := herdrHome()
	current, err := s.currentHerdrLayout(ctx)
	if err != nil {
		if mod != "" {
			return nil, errHerdrDockOpen
		}
		return nil, err
	}
	raw, err := readHerdrLayout(home, current)
	if err != nil {
		if mod != "" {
			return nil, errHerdrDockShape
		}
		return nil, errHerdrLayoutShape
	}
	p := &HerdrPanelPlan{From: current, Name: current, Mod: mod, dock: dock}
	if herdrShippedLayout(current) {
		// Later mods join the clone an earlier one made, so they share a window.
		if name := herdrCloneOf(d, current); name != "" {
			if raw, err = readHerdrLayout(home, name); err != nil {
				return nil, errHerdrLayoutShape
			}
			p.Name, p.Switch = name, true
		}
	}
	p.digest = hash(raw)
	patch, err := p.patch(raw)
	if err != nil || patch == nil {
		return nil, err
	}
	if !herdrShippedLayout(current) || p.Switch {
		return p, nil
	}
	p.Clone = true
	for i := 1; i <= 100; i++ {
		name := current + "-skillshare"
		if i > 1 {
			name = fmt.Sprintf("%s-%d", name, i)
		}
		if _, err := os.Lstat(filepath.Join(home, "layouts", name+".json")); os.IsNotExist(err) {
			p.Name = name
			return p, nil
		} else if err != nil {
			return nil, err
		}
	}
	return nil, errHerdrLayoutShape
}

// applyHerdrPanel adds the reviewed nodes. The person's own layout is edited
// in place and stays selected; a shipped layout is cloned first, once.
func (s *Service) applyHerdrPanel(ctx context.Context, d *document, p *HerdrPanelPlan) (herdrLayoutReceipt, error) {
	var receipt herdrLayoutReceipt
	current, err := s.previewHerdrPlacement(ctx, d, p.Mod, p.dock)
	if err != nil || current == nil || *current != *p {
		return receipt, errHerdrLayoutStale
	}
	home, err := filepath.EvalSymlinks(herdrHome())
	if err != nil {
		return receipt, err
	}
	receipt = herdrLayoutReceipt{Home: home, Name: p.Name, Placed: true, DockMod: p.Mod}
	source := p.From
	if p.Switch {
		source = p.Name
	}
	target, err := readHerdrLayout(home, source)
	if err != nil || hash(target) != p.digest {
		return herdrLayoutReceipt{}, errHerdrLayoutStale
	}
	if p.Clone {
		args, _ := json.Marshal(map[string]string{"name": p.From, "as": p.Name})
		// Herdr copies window click state, too. Do not use layout.set: it would
		// replace whichever layout happened to be selected at the time of the write.
		if _, err := s.run(ctx, "herdr-app", "do", "layout.clone", string(args)); err != nil {
			return herdrLayoutReceipt{}, err
		}
		if active, err := s.currentHerdrLayout(ctx); err != nil || active != p.Name {
			return herdrLayoutReceipt{}, errHerdrLayoutStale
		}
		if target, err = readHerdrLayout(home, p.Name); err != nil {
			return herdrLayoutReceipt{}, errHerdrLayoutShape
		}
		var clone struct {
			ClonedFrom struct{ Name string } `json:"cloned_from"`
		}
		if json.Unmarshal(target, &clone) != nil || clone.ClonedFrom.Name != p.From {
			return herdrLayoutReceipt{}, errHerdrLayoutStale
		}
		if receipt.Base, err = canonicalHerdrLayout(target); err != nil {
			return herdrLayoutReceipt{}, err
		}
		if receipt.Clicks, _, err = herdrLayoutClicks(home, p.Name); err != nil {
			return herdrLayoutReceipt{}, err
		}
		receipt.From = p.From
	}
	patch, err := p.patch(target)
	if err != nil {
		return receipt, err
	}
	if patch == nil {
		return receipt, errHerdrLayoutStale
	}
	if p.Mod == "" {
		patch = append(patch, '\n')
	}
	if err := writeHerdrLayout(home, p.Name, patch); err != nil {
		return receipt, err
	}
	if p.Mod != "" || p.Switch {
		// Load the dock before publishing the mod folder. Otherwise Herdr can
		// discover it and write its own first-seen placement into this layout.
		// A reused clone is not shown yet: move the window onto it.
		want := p.Name
		if p.Switch {
			want = p.From
		}
		if active, err := s.currentHerdrLayout(ctx); err != nil || active != want {
			return receipt, errHerdrLayoutStale
		}
		args, _ := json.Marshal(map[string]string{"name": p.Name})
		if _, err := s.run(ctx, "herdr-app", "do", "layout.switch", string(args)); err != nil {
			return receipt, err
		}
	}
	return receipt, nil
}

// patchHerdrPanel preserves fields we don't understand. Only the tab bar and
// the row around the active workspace are touched; user collisions are refused.
func patchHerdrPanel(raw []byte, goos string) ([]byte, error) {
	var root map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if !json.Valid(raw) || dec.Decode(&root) != nil || root == nil {
		return nil, errHerdrLayoutShape
	}
	type position struct {
		parent, node map[string]any
		index        int
	}
	var tabs, work []position
	ids := map[string]map[string]any{}
	duplicate := false
	var walk func(map[string]any, position)
	walk = func(node map[string]any, pos position) {
		if id, ok := node["id"].(string); ok {
			if ids[id] != nil {
				duplicate = true
			}
			ids[id] = node
		}
		content, _ := node["content"].(map[string]any)
		// "sheet-tabs" draws the tab bar of Herdr's current main layout; "tabs" the older one.
		if node["type"] == "block" && (content["mod"] == "tabs" || content["mod"] == "sheet-tabs") {
			tabs = append(tabs, pos)
		}
		if node["type"] == "block" && (content["tab"] == "active" || content["context"] == "active") {
			work = append(work, pos)
		}
		children, _ := node["children"].([]any)
		for i, child := range children {
			if child, ok := child.(map[string]any); ok {
				walk(child, position{node, child, i})
			}
		}
	}
	walk(root, position{})
	if duplicate {
		return nil, errHerdrLayoutShape
	}
	if ids["skillshare-toggle"] != nil || ids["skillshare-panel"] != nil || ids["skillshare"] != nil {
		toggle, _ := ids["skillshare-toggle"]["content"].(map[string]any)
		props, _ := toggle["props"].(map[string]any)
		panel, _ := ids["skillshare-panel"]["children"].([]any)
		if toggle["mod"] == "skillshare" && props["role"] == "toggle" && len(panel) == 1 {
			block, _ := panel[0].(map[string]any)
			content, _ := block["content"].(map[string]any)
			if block["id"] == "skillshare" && content["mod"] == "skillshare" {
				return nil, nil
			}
		}
		return nil, errHerdrLayoutShape
	}
	if len(tabs) != 1 || len(work) != 1 || tabs[0].parent == nil || work[0].parent["type"] != "row" || tabs[0].node["hidden"] == true {
		return nil, errHerdrLayoutShape
	}
	tab := tabs[0]
	switch tab.parent["type"] {
	case "row":
	case "column":
		if ids["skillshare-tab-row"] != nil {
			return nil, errHerdrLayoutShape
		}
		row := map[string]any{"id": "skillshare-tab-row", "type": "row", "children": []any{tab.node}, "resizable": false}
		for _, key := range []string{"size", "min", "max"} {
			if value, ok := tab.node[key]; ok {
				row[key] = value
				delete(tab.node, key)
			}
		}
		tab.parent["children"].([]any)[tab.index] = row
		tab = position{row, tab.node, 0}
	default:
		return nil, errHerdrLayoutShape
	}
	props := map[string]any{"role": "toggle"}
	at := tab.index + 1
	// Without a system title bar, Linux and Windows have either tab bar mod draw
	// the window controls at the end of its own block, so a toggle after it
	// would land right of the close button.
	if goos != "darwin" && root["titlebar"] == "none" {
		props["side"] = "left"
		at = tab.index
	}
	toggle := map[string]any{"id": "skillshare-toggle", "type": "block", "content": map[string]any{"mod": "skillshare", "props": props}, "size": map[string]int{"px": 118}}
	tab.parent["children"] = slices.Insert(tab.parent["children"].([]any), at, any(toggle))
	body := work[0].parent
	body["children"] = append(body["children"].([]any), map[string]any{
		"id": "skillshare-panel", "type": "column", "size": map[string]int{"px": 400}, "min": 380, "max": 720,
		"children": []any{map[string]any{"id": "skillshare", "type": "block", "content": map[string]any{"mod": "skillshare"}}},
	})
	return json.MarshalIndent(root, "", "  ")
}

// markMissingHerdrPanels flags each installed Herdr mod that has a panel Skillshare
// can add (the Skillshare panel or a mod.json dock) but no placement it still keeps.
func (s *Service) markMissingHerdrPanels(d *document) {
	mods, _ := s.herdrLayouts()
	for name, pack := range d.packages {
		b, ok := pack.Bindings["herdr-app"]
		local := d.state.Bindings[name]["herdr-app"]
		if !ok || local.Applied == nil || !b.Selected() || b.Imported || b.Cleanup || b.Entry != "" || b.Source == "" || isNpmSource(b.Source) ||
			slices.ContainsFunc(local.HerdrLayouts, func(r herdrLayoutReceipt) bool { return !r.Suspended }) ||
			!supportsHerdrPanel(b.Source, b.Plugin) && readHerdrDock(mods.root, b.ID) == nil {
			continue
		}
		b.HerdrPanelMissing = true
		pack.Bindings = maps.Clone(pack.Bindings)
		pack.Bindings["herdr-app"] = b
		d.packages[name] = pack
	}
}
