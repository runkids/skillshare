package bundle

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"skillshare/internal/gitenv"
	"skillshare/internal/install"
	"skillshare/internal/mcp"
	"skillshare/internal/utils"
)

const agentPluginsSchemaPrefix = "https://agent-plugins.org/schemas/"

var (
	namePattern   = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)
	githubPattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+$`)
	pluginVarRef  = regexp.MustCompile(`\$\{(?:PLUGIN_ROOT|PLUGIN_DATA)\}`)
	envVarRef     = regexp.MustCompile(`^\$\{(?:env:)?([A-Za-z_][A-Za-z0-9_]*)\}$`)
	reverseDomain = regexp.MustCompile(`^[a-z0-9]+(\.[a-z0-9-]+){2,}$`)
)

// isAgentPluginsSchema reports whether schema names a supported Agent Plugins
// plugin.json schema (1.x).
func isAgentPluginsSchema(schema string) bool {
	return strings.HasPrefix(schema, agentPluginsSchemaPrefix+"1.") &&
		strings.HasSuffix(schema, "/plugin.schema.json")
}

// canonicalSource expands a leading ~/ for local paths and cleans absolute paths.
func canonicalSource(source string) string {
	if source == "~" || strings.HasPrefix(source, "~/") || strings.HasPrefix(source, "~"+string(filepath.Separator)) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, source[1:])
		}
	}
	if filepath.IsAbs(source) {
		return filepath.Clean(source)
	}
	return source
}

// remoteURL converts owner/repo shorthand or an HTTPS Git URL into a cloneable URL.
func remoteURL(source string) (string, error) {
	if githubPattern.MatchString(source) {
		return "https://github.com/" + source + ".git", nil
	}
	u, err := url.Parse(source)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("use an existing directory, owner/repo, or HTTPS Git URL without credentials")
	}
	return source, nil
}

// parseGitHubTreeURL splits https://github.com/owner/repo/tree/<ref>/<subdir> into
// clone URL, ref, and subdir. Returns ok=false for other URLs.
func parseGitHubTreeURL(source string) (cloneURL, ref, subdir string, ok bool) {
	u, err := url.Parse(source)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", "", "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 5 || parts[2] != "tree" {
		return "", "", "", false
	}
	owner, repo := parts[0], strings.TrimSuffix(parts[1], ".git")
	ref = parts[3]
	subdir = path.Clean(strings.Join(parts[4:], "/"))
	if owner == "" || repo == "" || ref == "" || subdir == "" || subdir == "." || strings.HasPrefix(subdir, "..") {
		return "", "", "", false
	}
	return fmt.Sprintf("https://github.com/%s/%s.git", owner, repo), ref, subdir, true
}

func runGit(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := gitenv.CommandContext(ctx, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(cmd.Env, "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return out, fmt.Errorf("%w: %s", err, msg)
		}
		return out, err
	}
	return out, nil
}

// remoteHead returns the commit SHA that HEAD of source points to without cloning.
func remoteHead(ctx context.Context, source string) (string, error) {
	cloneURL, err := remoteURL(source)
	if err != nil {
		return "", err
	}
	out, err := runGit(ctx, "", "ls-remote", "--", cloneURL, "HEAD")
	if err != nil {
		return "", err
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		if commit, name, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok && name == "HEAD" {
			return commit, nil
		}
	}
	return "", fmt.Errorf("%s names no default branch", cloneURL)
}

type acquiredSource struct {
	Root       string // directory to inspect (may be a subdir of RepoRoot)
	RepoRoot   string // root of the cloned repo or local dir
	Normalized string // normalized source string to store in config
	CloneURL   string // git clone URL (empty for local dirs)
	Subdir     string // subdir if acquired from a GitHub tree URL
	Commit     string // full commit SHA (empty for non-git local dirs)
	IsLocal    bool
	Cleanup    func()
}

func acquireSource(ctx context.Context, source, ref string) (*acquiredSource, error) {
	noop := func() {}
	if strings.HasPrefix(ref, "-") || strings.ContainsAny(ref, "\x00\r\n ") {
		return nil, fmt.Errorf("invalid source ref %q", ref)
	}
	expanded := canonicalSource(source)
	if info, err := os.Stat(expanded); err == nil && info.IsDir() {
		if ref != "" {
			return nil, fmt.Errorf("source ref requires a remote Git source")
		}
		abs, err := filepath.Abs(expanded)
		if err != nil {
			return nil, err
		}
		realRoot, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return nil, err
		}
		acq := &acquiredSource{
			Root:       realRoot,
			RepoRoot:   realRoot,
			Normalized: abs,
			IsLocal:    true,
			Cleanup:    noop,
		}
		if out, err := runGit(ctx, realRoot, "rev-parse", "HEAD"); err == nil {
			acq.Commit = strings.TrimSpace(string(out))
		}
		return acq, nil
	}

	var cloneURL, normalized, subdir, branch string
	if cURL, webRef, webSubdir, ok := parseGitHubTreeURL(source); ok {
		cloneURL = cURL
		normalized = source
		subdir = webSubdir
		if ref == "" {
			if install.IsCommitSHA(webRef) {
				ref = webRef
			} else {
				branch = webRef
			}
		}
	} else {
		var err error
		cloneURL, err = remoteURL(source)
		if err != nil {
			return nil, err
		}
		normalized = cloneURL
	}

	tmpDir, err := os.MkdirTemp("", "skillshare-bundle-")
	if err != nil {
		return nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmpDir) }
	realTmp, err := filepath.EvalSymlinks(tmpDir)
	if err != nil {
		cleanup()
		return nil, err
	}

	args := []string{"-c", "core.hooksPath=/dev/null", "clone", "--depth", "1"}
	if branch != "" {
		args = append(args, "--branch", branch)
	}
	if _, err := runGit(ctx, "", append(args, "--", cloneURL, realTmp)...); err != nil {
		cleanup()
		return nil, fmt.Errorf("download plugin source: %w", err)
	}
	if ref != "" {
		if _, err := runGit(ctx, realTmp, "fetch", "--depth", "1", "--", "origin", ref); err != nil {
			cleanup()
			return nil, fmt.Errorf("resolve source ref %q: %w", ref, err)
		}
		if _, err := runGit(ctx, realTmp, "-c", "core.hooksPath=/dev/null", "checkout", "--detach", "FETCH_HEAD"); err != nil {
			cleanup()
			return nil, fmt.Errorf("check out source ref %q: %w", ref, err)
		}
	}
	commitOut, err := runGit(ctx, realTmp, "rev-parse", "HEAD")
	if err != nil {
		cleanup()
		return nil, err
	}
	inspectRoot := realTmp
	if subdir != "" {
		inspectRoot = filepath.Join(realTmp, filepath.FromSlash(subdir))
		if err := ensureInsideRoot(realTmp, inspectRoot); err != nil {
			cleanup()
			return nil, fmt.Errorf("invalid plugin path %q: %w", subdir, err)
		}
		info, err := os.Stat(inspectRoot)
		if err != nil || !info.IsDir() {
			cleanup()
			return nil, fmt.Errorf("plugin directory %q not found in source", subdir)
		}
	}
	return &acquiredSource{
		Root:       inspectRoot,
		RepoRoot:   realTmp,
		Normalized: normalized,
		CloneURL:   cloneURL,
		Subdir:     subdir,
		Commit:     strings.TrimSpace(string(commitOut)),
		Cleanup:    cleanup,
	}, nil
}

// discoverPlugins finds Agent Plugins inside root.
// Order:
//  1. Root plugin.json with Agent Plugins $schema -> single plugin at "."
//  2. Marketplace catalogs (`.agents/plugins/marketplace.json`, `.claude-plugin/marketplace.json`, etc.)
//  3. Fallback scan of `plugins/*/plugin.json`
func discoverPlugins(root string) ([]PluginInfo, []string, error) {
	var warnings []string
	if _, err := os.Stat(filepath.Join(root, "plugin.json")); err == nil {
		info, err := inspectPluginDir(root, ".")
		if err == nil {
			return []PluginInfo{info}, warnings, nil
		}
		// If root has a plugin.json with a non-Agent-Plugins schema, still check marketplaces
		// in case this repo hosts a marketplace alongside a non-spec root file.
		warnings = append(warnings, err.Error())
	}

	catalogPaths := []string{
		".agents/plugins/marketplace.json",
		".claude-plugin/marketplace.json",
		".cursor-plugin/marketplace.json",
		".omp-plugin/marketplace.json",
		".antigravity-plugin/marketplace.json",
		".github/plugin/marketplace.json",
		".plugin/marketplace.json",
		"marketplace.json",
	}

	seen := map[string]int{}
	var plugins []PluginInfo

	for _, relCatalog := range catalogPaths {
		data, err := os.ReadFile(filepath.Join(root, relCatalog))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, warnings, err
		}
		var catalog struct {
			Plugins []map[string]json.RawMessage `json:"plugins"`
		}
		if err := json.Unmarshal(data, &catalog); err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: invalid marketplace JSON: %v", relCatalog, err))
			continue
		}
		for _, entry := range catalog.Plugins {
			var name string
			_ = json.Unmarshal(entry["name"], &name)
			if !namePattern.MatchString(name) {
				continue
			}
			rel := parseCatalogSourcePath(entry["source"])
			if rel == "" {
				if _, exists := seen[name]; !exists {
					seen[name] = len(plugins)
					plugins = append(plugins, PluginInfo{
						Name:       name,
						Skills:     []SkillItem{},
						MCPServers: []MCPItem{},
						Problem:    "uses an external source; pass its Git repository directly",
					})
				}
				continue
			}
			clean := filepath.Clean(rel)
			if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
				continue
			}
			dir := filepath.Join(root, clean)
			if err := ensureInsideRoot(root, dir); err != nil {
				continue
			}
			info, inspectErr := inspectPluginDir(dir, filepath.ToSlash(clean))
			if inspectErr != nil {
				if _, exists := seen[name]; !exists {
					seen[name] = len(plugins)
					plugins = append(plugins, PluginInfo{
						Name:       name,
						Path:       filepath.ToSlash(clean),
						Skills:     []SkillItem{},
						MCPServers: []MCPItem{},
						Problem:    inspectErr.Error(),
						ProblemKey: problemKey(inspectErr),
					})
				}
				continue
			}
			if idx, exists := seen[info.Name]; exists {
				if plugins[idx].Problem != "" {
					plugins[idx] = info
				}
				continue
			}
			seen[info.Name] = len(plugins)
			plugins = append(plugins, info)
		}
	}

	// Fallback: scan plugins/*/plugin.json for repos without a marketplace catalog.
	if entries, err := os.ReadDir(filepath.Join(root, "plugins")); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			rel := path.Join("plugins", e.Name())
			dir := filepath.Join(root, filepath.FromSlash(rel))
			if _, err := os.Stat(filepath.Join(dir, "plugin.json")); err != nil {
				continue
			}
			info, err := inspectPluginDir(dir, rel)
			if err != nil {
				continue
			}
			if _, exists := seen[info.Name]; !exists {
				seen[info.Name] = len(plugins)
				plugins = append(plugins, info)
			}
		}
	}

	if len(plugins) == 0 {
		return nil, warnings, fmt.Errorf("no Agent Plugins manifest (plugin.json with https://agent-plugins.org/schemas/1.0.0/plugin.schema.json) found in source")
	}
	return plugins, warnings, nil
}

func parseCatalogSourcePath(raw json.RawMessage) string {
	var rel string
	if json.Unmarshal(raw, &rel) == nil && rel != "" {
		return rel
	}
	var src struct {
		Source string `json:"source"`
		Path   string `json:"path"`
		URL    string `json:"url"`
	}
	if json.Unmarshal(raw, &src) == nil {
		if src.Source == "local" {
			return src.Path
		}
		if src.Source == "url" && (src.URL == "." || strings.HasPrefix(src.URL, "./")) {
			return src.URL
		}
	}
	return ""
}

func problemKey(err error) string {
	if errors.Is(err, errNoManifest) {
		return "bundle.add.problem.noManifest"
	}
	return ""
}

// errNoManifest marks a folder that is not an Agent Plugin, such as a plugin in
// one tool's own format (.claude-plugin/plugin.json), which can be added whole.
var errNoManifest = errors.New("no Agent Plugins root plugin.json manifest")

// inspectPluginDir parses a single Agent Plugin directory strictly following the
// Agent Plugins specification: root plugin.json, skills/<name>/SKILL.md, and root mcp.json.
func inspectPluginDir(dir, relPath string) (PluginInfo, error) {
	info := PluginInfo{
		Path:       relPath,
		Skills:     []SkillItem{},
		MCPServers: []MCPItem{},
	}

	manifestPath := filepath.Join(dir, "plugin.json")
	fi, err := os.Lstat(manifestPath)
	if err != nil {
		return info, errNoManifest
	}
	if !fi.Mode().IsRegular() {
		return info, fmt.Errorf("plugin.json must be a regular file")
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return info, fmt.Errorf("read plugin.json: %w", err)
	}
	var manifest struct {
		Schema      string                     `json:"$schema"`
		Name        string                     `json:"name"`
		Version     string                     `json:"version"`
		Description string                     `json:"description"`
		Extensions  map[string]json.RawMessage `json:"extensions"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return info, fmt.Errorf("invalid plugin.json: %w", err)
	}
	if !isAgentPluginsSchema(manifest.Schema) {
		return info, fmt.Errorf("plugin.json is not an Agent Plugins manifest ($schema=%q)", manifest.Schema)
	}
	if !namePattern.MatchString(manifest.Name) {
		return info, fmt.Errorf("plugin.json has invalid plugin name %q", manifest.Name)
	}

	info.Name = manifest.Name
	info.Version = manifest.Version
	info.Description = manifest.Description

	// Discover skills under fixed skills/ folder (immediate subdirectories containing SKILL.md).
	skillsDir := filepath.Join(dir, "skills")
	if entries, err := os.ReadDir(skillsDir); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			skillDir := filepath.Join(skillsDir, e.Name())
			if err := ensureInsideRoot(dir, skillDir); err != nil {
				info.Skipped = append(info.Skipped, SkippedItem{
					Kind:   "skill",
					Name:   e.Name(),
					Reason: "skill path escapes plugin root",
				})
				continue
			}
			st, err := os.Stat(skillDir)
			if err != nil || !st.IsDir() {
				continue
			}
			skillMD := filepath.Join(skillDir, "SKILL.md")
			if mdInfo, err := os.Stat(skillMD); err != nil || mdInfo.IsDir() {
				continue
			}
			desc := extractSkillDescription(skillMD)
			info.Skills = append(info.Skills, SkillItem{
				Name:        e.Name(),
				Description: desc,
				RelPath:     path.Join("skills", e.Name()),
				Dir:         skillDir,
			})
		}
	}
	slices.SortFunc(info.Skills, func(a, b SkillItem) int { return strings.Compare(a.Name, b.Name) })

	// Parse root mcp.json only (never vendor .mcp.json).
	mcpPath := filepath.Join(dir, "mcp.json")
	if mfi, err := os.Lstat(mcpPath); err == nil {
		if !mfi.Mode().IsRegular() {
			info.Skipped = append(info.Skipped, SkippedItem{
				Kind:   "mcp",
				Name:   "mcp.json",
				Reason: "mcp.json must be a regular file",
			})
		} else {
			mcpData, err := os.ReadFile(mcpPath)
			if err != nil {
				return info, fmt.Errorf("read mcp.json: %w", err)
			}
			servers, skippedMCP, err := parseAgentPluginsMCP(mcpData)
			if err != nil {
				return info, fmt.Errorf("invalid mcp.json: %w", err)
			}
			info.MCPServers = servers
			info.Skipped = append(info.Skipped, skippedMCP...)
		}
	}

	// Record non-portable / code-bearing components as skipped.
	extSeen := map[string]bool{}
	for _, extKey := range slices.Sorted(maps.Keys(manifest.Extensions)) {
		extSeen[extKey] = true
		reason := "vendor extension (not unpacked)"
		var sub map[string]json.RawMessage
		if json.Unmarshal(manifest.Extensions[extKey], &sub) == nil && len(sub) > 0 {
			keys := slices.Sorted(maps.Keys(sub))
			reason = fmt.Sprintf("vendor extension (%s; code-bearing parts are not unpacked)", strings.Join(keys, ", "))
		}
		info.Skipped = append(info.Skipped, SkippedItem{
			Kind:   "extension",
			Name:   extKey,
			Reason: reason,
		})
	}
	if rootEntries, err := os.ReadDir(dir); err == nil {
		for _, e := range rootEntries {
			name := e.Name()
			if name == ".mcp.json" && !e.IsDir() {
				info.Skipped = append(info.Skipped, SkippedItem{
					Kind:   "file",
					Name:   name,
					Reason: "vendor MCP configuration (only root mcp.json is unpacked)",
				})
			}
			if !e.IsDir() {
				continue
			}
			switch name {
			case "hooks", "commands", "agents", "rules":
				info.Skipped = append(info.Skipped, SkippedItem{
					Kind:   name,
					Name:   name + "/",
					Reason: "non-portable plugin component (not unpacked)",
				})
			default:
				if reverseDomain.MatchString(name) && !extSeen[name] {
					info.Skipped = append(info.Skipped, SkippedItem{
						Kind:   "extension",
						Name:   name,
						Reason: "vendor extension directory (not unpacked)",
					})
				}
			}
		}
	}

	markServerMentions(&info)
	return info, nil
}

// parseAgentPluginsMCP parses the Agent Plugins root mcp.json file into portable
// mcp.Server entries and skipped items (for example servers using ${PLUGIN_ROOT},
// ${PLUGIN_DATA}, or unsupported transports).
func parseAgentPluginsMCP(data []byte) ([]MCPItem, []SkippedItem, error) {
	var doc struct {
		Schema     string                     `json:"$schema"`
		MCPServers map[string]json.RawMessage `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, nil, err
	}
	if len(doc.MCPServers) == 0 {
		return []MCPItem{}, nil, nil
	}

	// Never nil: discovery sends it as mcpServers, which the dashboard reads as a list.
	items := []MCPItem{}
	var skipped []SkippedItem

	for _, name := range slices.Sorted(maps.Keys(doc.MCPServers)) {
		raw := doc.MCPServers[name]
		if pluginVarRef.Match(raw) {
			skipped = append(skipped, SkippedItem{
				Kind:   "mcp",
				Name:   name,
				Reason: "uses ${PLUGIN_ROOT} or ${PLUGIN_DATA}, which requires plugin files on disk",
			})
			continue
		}

		var entry map[string]any
		if err := json.Unmarshal(raw, &entry); err != nil {
			skipped = append(skipped, SkippedItem{
				Kind:   "mcp",
				Name:   name,
				Reason: fmt.Sprintf("invalid server definition: %v", err),
			})
			continue
		}

		server, warnings, reason := convertSpecMCPServer(name, entry)
		if reason != "" {
			skipped = append(skipped, SkippedItem{
				Kind:   "mcp",
				Name:   name,
				Reason: reason,
			})
			continue
		}
		items = append(items, MCPItem{
			Name:     name,
			Server:   server,
			Warnings: warnings,
		})
	}
	return items, skipped, nil
}

func convertSpecMCPServer(name string, entry map[string]any) (mcp.Server, []string, string) {
	var s mcp.Server
	var warnings []string

	if t, ok := entry["type"]; ok {
		ts, ok := t.(string)
		if !ok {
			return s, nil, "type must be a string"
		}
		switch ts {
		case "stdio":
			s.Transport = "stdio"
		case "streamable-http", "http":
			s.Transport = "streamable-http"
		case "sse":
			return s, nil, "legacy sse transport is not supported by portable MCP config"
		default:
			return s, nil, fmt.Sprintf("unsupported MCP transport %q", ts)
		}
	}

	if cmd, ok := entry["command"]; ok {
		cs, ok := cmd.(string)
		if !ok {
			return s, nil, "command must be a string"
		}
		if strings.HasPrefix(cs, "./") || strings.HasPrefix(cs, "../") {
			return s, nil, fmt.Sprintf("relative command %q requires plugin files on disk", cs)
		}
		s.Command = cs
	}

	if rawArgs, ok := entry["args"]; ok {
		b, _ := json.Marshal(rawArgs)
		if err := json.Unmarshal(b, &s.Args); err != nil {
			return s, nil, "args must be an array of strings"
		}
	}

	if rawURL, ok := entry["url"]; ok {
		us, ok := rawURL.(string)
		if !ok {
			return s, nil, "url must be a string"
		}
		s.URL = us
	}

	if rawEnv, ok := entry["env"]; ok {
		m, ok := rawEnv.(map[string]any)
		if !ok {
			return s, nil, "env must be a string map"
		}
		s.Env = make(map[string]mcp.Value, len(m))
		for _, k := range slices.Sorted(maps.Keys(m)) {
			v, ok := m[k].(string)
			if !ok {
				return s, nil, fmt.Sprintf("env.%s must be a string", k)
			}
			s.Env[k] = parseSpecValue(v)
		}
	}

	if rawHeaders, ok := entry["headers"]; ok {
		m, ok := rawHeaders.(map[string]any)
		if !ok {
			return s, nil, "headers must be a string map"
		}
		s.Headers = make(map[string]mcp.Value, len(m))
		for _, k := range slices.Sorted(maps.Keys(m)) {
			v, ok := m[k].(string)
			if !ok {
				return s, nil, fmt.Sprintf("headers.%s must be a string", k)
			}
			if strings.EqualFold(k, "Authorization") {
				if trimmed, ok := strings.CutPrefix(v, "Bearer "); ok {
					val := parseSpecValue(strings.TrimSpace(trimmed))
					if val.FromEnv != "" {
						s.BearerToken = &val
						continue
					}
				}
			}
			s.Headers[k] = parseSpecValue(v)
		}
	}

	if cwd, ok := entry["cwd"]; ok && cwd != nil {
		warnings = append(warnings, "ignored non-portable mcp.json field cwd")
	}

	if err := s.Validate(name); err != nil {
		return s, nil, err.Error()
	}
	return s, warnings, ""
}

func parseSpecValue(v string) mcp.Value {
	if m := envVarRef.FindStringSubmatch(v); m != nil {
		return mcp.Value{FromEnv: m[1]}
	}
	return mcp.Value{Literal: v}
}

func extractSkillDescription(skillMDPath string) string {
	data, err := os.ReadFile(skillMDPath)
	if err != nil {
		return ""
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return ""
	}
	end := strings.Index(text[4:], "\n---")
	if end < 0 {
		return ""
	}
	front := text[4 : 4+end]
	for line := range strings.SplitSeq(front, "\n") {
		trimmed := strings.TrimSpace(line)
		if desc, ok := strings.CutPrefix(trimmed, "description:"); ok {
			desc = strings.TrimSpace(desc)
			desc = strings.Trim(desc, `"'`)
			return desc
		}
	}
	return ""
}

// ensureInsideRoot verifies target resolves inside root without escaping via symlinks.
func ensureInsideRoot(root, target string) error {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	realTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		if os.IsNotExist(err) {
			clean := filepath.Clean(target)
			rel, relErr := filepath.Rel(root, clean)
			if relErr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return fmt.Errorf("path escapes root")
			}
			return nil
		}
		return err
	}
	rel, err := filepath.Rel(realRoot, realTarget)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("path escapes root")
	}
	return nil
}

// copySkillDir copies a skill directory safely into dest, rejecting escaping symlinks and special files.
func copySkillDir(src, dest string) error {
	if err := os.MkdirAll(dest, 0755); err != nil {
		return err
	}
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if rel == "." {
			return nil
		}
		to := filepath.Join(dest, rel)
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return os.MkdirAll(to, 0755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if utils.IsLinkMode(p, info.Mode()) {
			if err := ensureInsideRoot(src, p); err != nil {
				return fmt.Errorf("symlink %s escapes skill directory", rel)
			}
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, to)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported special file: %s", rel)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(to, data, info.Mode().Perm())
	})
}

// hashMCPServer computes a deterministic hash of an mcp.Server's definition
// (including its targets) so update/remove can detect hand edits in config.yaml.
// selectionFingerprint hashes the declaration fields that decide what a bundle
// installs: source, plugin, into, and the skill and MCP selections with their
// targets. Lists keep their order and nil stays distinct from an empty list
// (an empty exclude selects everything), so any edit counts as a change.
// SourceRef is left out because the fast path only runs without one.
func selectionFingerprint(b Bundle) string {
	type selection struct {
		Include []string
		Exclude []string
		Targets []string
	}
	fp := struct {
		Source, Plugin, Into string
		Skills, MCP          *selection
	}{Source: b.Source, Plugin: b.Plugin, Into: b.Into}
	if b.Skills != nil {
		fp.Skills = &selection{Include: b.Skills.Include, Exclude: b.Skills.Exclude}
	}
	if b.MCP != nil {
		fp.MCP = &selection{Include: b.MCP.Include, Exclude: b.MCP.Exclude, Targets: b.MCP.Targets}
	}
	data, _ := json.Marshal(fp)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func hashMCPServer(s mcp.Server) string {
	data, _ := json.Marshal(s)
	sum := sha256.Sum256(bytes.TrimSpace(data))
	return hex.EncodeToString(sum[:])
}

// markServerMentions records, for each skill, the portable MCP servers its
// SKILL.md names as a whole word.
func markServerMentions(info *PluginInfo) {
	if len(info.MCPServers) == 0 {
		return
	}
	patterns := make([]*regexp.Regexp, len(info.MCPServers))
	for i, srv := range info.MCPServers {
		patterns[i] = mentionPattern(srv.Name)
	}
	for i := range info.Skills {
		data, err := os.ReadFile(filepath.Join(info.Skills[i].Dir, "SKILL.md"))
		if err != nil {
			continue
		}
		for j, srv := range info.MCPServers {
			if patterns[j].Match(data) {
				info.Skills[i].Mentions = append(info.Skills[i].Mentions, srv.Name)
			}
		}
	}
}

// mentionPattern matches name with no name character (letter, digit, '-' or '_')
// on either side, so aws-mcp does not match aws-mcp-legacy.
func mentionPattern(name string) *regexp.Regexp {
	return regexp.MustCompile(`(^|[^A-Za-z0-9_-])` + regexp.QuoteMeta(name) + `($|[^A-Za-z0-9_-])`)
}
