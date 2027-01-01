package mcp

import (
	"bytes"
	"cmp"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"
)

// DSHGroup is what one DeepSeek Harness patch file says about MCP servers. DSH also takes
// servers from bundles and plugins, so a name missing here may still be in DSH.
type DSHGroup struct {
	// Profile is empty for the file every profile shares.
	Profile string `json:"profile,omitempty"`
	Path    string `json:"path"`
	// Problem is "invalid" or "unreadable" when the file could not be used.
	Problem string      `json:"problem,omitempty"`
	Servers []DSHServer `json:"servers"`
}

// DSHServer never carries a command, URL, header or credential.
type DSHServer struct {
	Name string `json:"name"`
	// Transport is "stdio" or "http", and empty when the file does not say.
	Transport string `json:"transport,omitempty"`
	// State is empty when on, or one of the dsh* values below.
	State string `json:"state,omitempty"`
}

const (
	dshOff       = "off"
	dshSharedOff = "shared-off" // on in the profile, turned off by the shared file
	dshUnknown   = "unknown"    // the switch is an expression only DSH can evaluate
)

const dshPatchFile = "cordis.patch.yml"

// dshRow is one entry of a patch file: it inserts rows, or overrides the keys it lists of
// the row with its id. Nodes tell a missing key from a null one.
type dshRow struct {
	ID       string    `yaml:"id"`
	Name     string    `yaml:"name"`
	Insert   []*dshRow `yaml:"insert"`
	Group    yaml.Node `yaml:"group"`
	Disabled yaml.Node `yaml:"disabled"`
	Config   yaml.Node `yaml:"config"`

	// own is set on a profile's rows and on what the shared file adds to its groups.
	own bool
	// bundle is set on a row from a bundle, of which only what the files say is known.
	bundle   bool
	children []*dshRow
}

// ListDSH reads the MCP servers that DeepSeek Harness's own patch files define, in the order
// DSH applies them: each profile's file, then the shared one over every profile. It never
// runs DSH. Files without servers or problems are left out.
func (s *Service) ListDSH() []DSHGroup {
	groups := []DSHGroup{}
	home := s.dshHome()
	if home == "" || s.ProjectRoot != "" {
		return groups
	}
	shared := DSHGroup{Path: filepath.Join(home, dshPatchFile)}
	var overrides []*dshRow
	overrides, shared.Problem = readDSHPatch(shared.Path)

	profiles := []DSHGroup{}
	inserted := map[string]bool{} // ids of rows that profiles add themselves
	entries, _ := os.ReadDir(filepath.Join(home, "profiles"))
	for _, entry := range entries {
		group := DSHGroup{Profile: entry.Name(), Path: filepath.Join(home, "profiles", entry.Name(), dshPatchFile)}
		var patches []*dshRow
		patches, group.Problem = readDSHPatch(group.Path)
		group.Servers = profileDSHServers(patches, overrides, inserted)
		profiles = append(profiles, group)
	}
	tree := dshTree{}
	for _, row := range overrides {
		// What it does to a profile's own row shows in that profile.
		if !inserted[row.ID] || tree.byID[row.ID] != nil {
			tree.apply(row)
		}
	}
	shared.Servers = mergeDSHServers(tree.servers())
	for _, group := range append([]DSHGroup{shared}, profiles...) {
		if group.Problem != "" || len(group.Servers) > 0 {
			groups = append(groups, group)
		}
	}
	return groups
}

func (s *Service) dshHome() string {
	if dir := s.ConfigDirs["dsh"]; dir != "" {
		dir, err := expandHome(dir)
		if err != nil {
			return ""
		}
		// DSH resolves a relative override against the current folder.
		if dir, err = filepath.Abs(dir); err != nil {
			return ""
		}
		return dir
	}
	home := s.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".dsh")
}

// readDSHPatch returns no rows and no problem for a missing file.
func readDSHPatch(path string) ([]*dshRow, string) {
	info, err := os.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		return nil, "invalid"
	}
	var data []byte
	if err == nil {
		data, err = os.ReadFile(path)
	}
	switch {
	case errors.Is(err, fs.ErrPermission):
		return nil, "unreadable"
	case err != nil:
		// Missing, or a stray file where a profile folder would be.
		return nil, ""
	}
	// DSH refuses to start with an empty file, a second document or anything but a list.
	d := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if d.Decode(&doc) != nil || d.Decode(new(yaml.Node)) != io.EOF || doc.Content[0].Kind != yaml.SequenceNode {
		return nil, "invalid"
	}
	// Rows keep their config as nodes, so check what is inside for duplicate keys and cycles here.
	var all any
	var rows []*dshRow
	if doc.Decode(&all) != nil || doc.Decode(&rows) != nil || slices.Contains(rows, nil) {
		return nil, "invalid"
	}
	return rows, ""
}

// profileDSHServers lists the servers a profile's file defines, with what the shared file
// then does to them.
func profileDSHServers(patches, overrides []*dshRow, inserted map[string]bool) []DSHServer {
	tree := dshTree{own: true}
	for _, row := range patches {
		tree.apply(row)
	}
	for id, row := range tree.byID {
		if row.own {
			inserted[id] = true
		}
	}
	before := tree.servers()
	tree.own = false
	for _, row := range overrides {
		tree.apply(row)
	}
	after := tree.servers()
	out := []dshFound{}
	for _, was := range before {
		i := slices.IndexFunc(after, func(now dshFound) bool { return now.row == was.row && now.Name == was.Name })
		if i < 0 {
			// The shared file replaced the config that named it.
			was.State = dshSharedOff
			out = append(out, was)
			continue
		}
		now := after[i]
		if now.State == dshOff && was.State != dshOff {
			now.State = dshSharedOff
		}
		out = append(out, now)
	}
	for _, now := range after {
		// What the shared file adds anywhere else is listed once, as shared.
		if now.row.own {
			out = append(out, now)
		}
	}
	return mergeDSHServers(out)
}

// dshTree applies patch rows the way DSH does.
type dshTree struct {
	rows []*dshRow
	byID map[string]*dshRow
	// own says whose entries are being applied: the profile's, or the shared file's.
	own bool
}

func (t *dshTree) apply(patch *dshRow) {
	if patch.Insert == nil {
		t.override(patch)
		if patch.ID != "" && t.byID[patch.ID] == nil {
			// The row is in a bundle; what this entry says about it still counts.
			row := *patch
			row.bundle = true
			t.rows = append(t.rows, &row)
			t.mount(&row, false, true)
		}
		return
	}
	parent := t.byID[patch.ID]
	if parent == nil && patch.ID != "" {
		// A bundle's group. Later entries can still turn it off.
		parent = &dshRow{ID: patch.ID, bundle: true}
		t.rows = append(t.rows, parent)
		t.mount(parent, false, true)
	}
	if parent != nil && !parent.bundle && !parent.marked() {
		return // not a group, so DSH skips the entry
	}
	for _, inserted := range patch.Insert {
		if inserted == nil {
			continue
		}
		row := *inserted // the shared file's rows go into more than one tree
		t.mount(&row, t.own || parent != nil && parent.own, true)
		if parent != nil {
			parent.children = append(parent.children, &row)
		} else {
			t.rows = append(t.rows, &row)
		}
	}
}

// mount registers a row, and the rows it holds. Later entries find the reachable ones by id.
func (t *dshTree) mount(row *dshRow, own, reachable bool) {
	row.own = own
	if row.ID != "" && reachable {
		if t.byID == nil {
			t.byID = map[string]*dshRow{}
		}
		t.byID[row.ID] = row
	}
	t.mountChildren(row, reachable)
}

// mountChildren reads the rows a group, or an agent preset's plugins, holds in its config.
// Only a group marked as one leaves them reachable.
func (t *dshTree) mountChildren(row *dshRow, reachable bool) {
	row.children = nil
	if row.marked() || row.Name == "cordis:group" || row.Name == "@deepseek-ai/cordis-plugin-group" {
		_ = row.Config.Decode(&row.children)
	} else {
		var preset struct {
			Plugins []*dshRow `yaml:"plugins"`
		}
		_ = row.Config.Decode(&preset)
		row.children = preset.Plugins
	}
	row.children = slices.DeleteFunc(row.children, func(child *dshRow) bool { return child == nil })
	for _, child := range row.children {
		t.mount(child, row.own, reachable && row.marked())
	}
}

// marked reports whether later entries can reach into the row. A bundle's row with a list
// for its config can only be a group.
func (row *dshRow) marked() bool {
	marked, _ := dshBool(row.Group)
	return marked || row.bundle && row.Config.Kind == yaml.SequenceNode
}

func (t *dshTree) override(patch *dshRow) {
	row := t.byID[patch.ID]
	if row == nil || (patch.Name != "" && row.Name != "" && patch.Name != row.Name) {
		return
	}
	row.Name = cmp.Or(row.Name, patch.Name)
	if patch.Group.Kind != 0 {
		row.Group = patch.Group
	}
	if patch.Disabled.Kind != 0 {
		row.Disabled = patch.Disabled
	}
	if patch.Config.Kind != 0 {
		row.Config = patch.Config
		t.mountChildren(row, true)
	}
}

type dshFound struct {
	DSHServer
	row *dshRow
}

func (t *dshTree) servers() []dshFound {
	out := []dshFound{}
	var visit func(rows []*dshRow, outer string)
	visit = func(rows []*dshRow, outer string) {
		for _, row := range rows {
			state := worstDSH(outer, dshOffState(row.Disabled))
			for _, server := range row.servers() {
				server.State = worstDSH(state, server.State)
				out = append(out, dshFound{server, row})
			}
			visit(row.children, state)
		}
	}
	visit(t.rows, "")
	return out
}

// servers reads a row's own servers. An override of a bundle's row may leave out its name,
// so the config's shape decides there.
func (row *dshRow) servers() []DSHServer {
	one, many := row.Name == "", row.Name == ""
	switch row.Name {
	case "@deepseek-ai/dsh-mcp-client", "@deepseek-ai/dsh-mcp-manager/server":
		one = true
	case "@deepseek-ai/dsh-mcp-manager":
		many = true
	}
	var config struct {
		ServerName yaml.Node `yaml:"serverName"`
		Transport  yaml.Node `yaml:"transport"`
		Servers    yaml.Node `yaml:"servers"`
	}
	_ = row.Config.Decode(&config)
	out := []DSHServer{}
	if name := dshText(config.ServerName); one && name != "" {
		out = append(out, DSHServer{Name: name, Transport: dshTransport(config.Transport)})
	}
	if !many {
		return out
	}
	var servers map[string]struct {
		Transport yaml.Node `yaml:"transport"`
		Enabled   yaml.Node `yaml:"enabled"`
	}
	_ = config.Servers.Decode(&servers)
	for _, name := range sortedKeys(servers) {
		entry := servers[name]
		transport := dshTransport(entry.Transport)
		if row.Name == "" && transport == "" {
			continue // some other plugin's "servers"
		}
		state := ""
		if enabled, known := dshBool(entry.Enabled); !known {
			state = dshUnknown
		} else if !enabled && entry.Enabled.Kind != 0 {
			state = dshOff
		}
		out = append(out, DSHServer{Name: name, Transport: transport, State: state})
	}
	return out
}

func dshOffState(disabled yaml.Node) string {
	switch off, known := dshBool(disabled); {
	case !known:
		return dshUnknown
	case off:
		return dshOff
	}
	return ""
}

// dshBool is false for a missing or null value, and not known for an expression.
func dshBool(node yaml.Node) (value, known bool) {
	if node.Kind == 0 || node.ShortTag() == "!!null" {
		return false, true
	}
	known = node.ShortTag() == "!!bool" && node.Decode(&value) == nil
	return value, known
}

func dshText(node yaml.Node) string {
	if node.Kind == yaml.AliasNode {
		node = *node.Alias
	}
	// "!!js" marks an expression, whose text is code rather than a name.
	if node.Kind != yaml.ScalarNode || node.ShortTag() == "!!js" || node.ShortTag() == "!!null" {
		return ""
	}
	return node.Value
}

func dshTransport(node yaml.Node) string {
	switch dshText(node) {
	case "stdio":
		return "stdio"
	case "streamable-http":
		return "http"
	}
	return ""
}

// worstDSH: off beats unknown beats on.
func worstDSH(a, b string) string {
	if a == dshOff || b == dshOff {
		return dshOff
	}
	return cmp.Or(a, b)
}

// mergeDSHServers sorts by name and keeps one entry per name: the one in use, if any.
func mergeDSHServers(found []dshFound) []DSHServer {
	rank := map[string]int{"": 0, dshUnknown: 1, dshSharedOff: 2, dshOff: 3}
	slices.SortStableFunc(found, func(a, b dshFound) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(rank[a.State], rank[b.State]))
	})
	out := []DSHServer{}
	for _, server := range found {
		if len(out) == 0 || out[len(out)-1].Name != server.Name {
			out = append(out, server.DSHServer)
		}
	}
	return out
}
