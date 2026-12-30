package server

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/clisource"
	"skillshare/internal/duplicates"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/resource"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/sync"
	"skillshare/internal/uninstall"
	"skillshare/internal/utils"
	versioncheck "skillshare/internal/version"
)

type skillItem struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"` // "skill" or "agent"
	FlatName    string   `json:"flatName"`
	RelPath     string   `json:"relPath"`
	SourcePath  string   `json:"sourcePath"`
	LinkName    string   `json:"linkName,omitempty"`
	LinkTarget  string   `json:"linkTarget,omitempty"`
	IsInRepo    bool     `json:"isInRepo"`
	RepoPath    string   `json:"repoPath,omitempty"`
	Targets     []string `json:"targets,omitempty"`
	InstalledAt string   `json:"installedAt,omitempty"`
	Source      string   `json:"source,omitempty"`
	Type        string   `json:"type,omitempty"`
	RepoURL     string   `json:"repoUrl,omitempty"`
	// RepoKey is RepoURL in the form every clone URL of the repository shares, so
	// the Skills page groups an https and an ssh install of it together.
	RepoKey string `json:"repoKey,omitempty"`
	Version string `json:"version,omitempty"`
	Branch  string `json:"branch,omitempty"`
	// Bundle names the unpacked plugin that owns the skill; per-skill update, move and source edits refuse it.
	Bundle string `json:"bundle,omitempty"`
	// CLI is the program whose own installer, or public repository, provides the skill.
	CLI      *skillCLI `json:"cli,omitempty"`
	Disabled bool      `json:"disabled"`
	// ManualOnly mirrors disable-model-invocation: installed and invocable by name, but the
	// model does not load it on its own. The list TUI toggles it with M.
	ManualOnly bool `json:"manualOnly,omitempty"`
	// Description is the source file's frontmatter description, shown under the name in the list.
	Description string `json:"description,omitempty"`
	// MetadataVersion is the frontmatter's metadata.version as written; Version is the installed commit.
	MetadataVersion string `json:"metadataVersion,omitempty"`
	// FolderInstall is the install a skill without a record of its own came
	// with: a folder of skills that is installed, checked and updated as one.
	FolderInstall *folderInstallItem `json:"folderInstall,omitempty"`
}

type skillCLI struct {
	ID    string `json:"id,omitempty"` // empty for a CLI that is not on Skillshare's list
	Label string `json:"label"`
}

func skillCLIOf(source string) *skillCLI {
	if command, ok := install.SourceCommand(source); ok {
		id, label := commandLabel(command)
		return &skillCLI{ID: id, Label: label}
	}
	if p, ok := clisource.ForSource(source); ok {
		return &skillCLI{ID: p.ID, Label: p.Label}
	}
	return nil
}

type folderInstallItem struct {
	Path    string `json:"path"` // relative to the source
	Source  string `json:"source"`
	Type    string `json:"type,omitempty"`
	RepoURL string `json:"repoUrl,omitempty"`
	Branch  string `json:"branch,omitempty"`
	Version string `json:"version,omitempty"`
}

// folderInstallOf returns the folder install that relPath, a skill without a
// record of its own, lies in. seen keeps the folders already looked up.
func (s *Server) folderInstallOf(source, relPath string, seen map[string]*folderInstallItem) *folderInstallItem {
	dir := path.Dir(filepath.ToSlash(relPath))
	if dir == "." {
		return nil
	}
	if item, ok := seen[dir]; ok {
		return item
	}
	var item *folderInstallItem
	entry := s.skillEntry(dir)
	if entry != nil && entry.Source != "" && !entry.Tracked && entry.Bundle == "" &&
		install.IsFolderInstall(filepath.Join(source, filepath.FromSlash(dir)), entry) {
		item = &folderInstallItem{Path: dir, Source: entry.Source, Type: entry.Type, RepoURL: entry.RepoURL, Branch: entry.Branch, Version: entry.Version}
	} else {
		item = s.folderInstallOf(source, dir, seen)
	}
	seen[dir] = item
	return item
}

// listMeta reads what a list row shows from a skill's SKILL.md or an agent's file, in one pass.
// An unquoted ": " in a description makes the YAML invalid, so a failed decode falls back to the line scanners.
// ponytail: one small read per resource on the list; carry it on DiscoveredSkill if lists get slow.
func listMeta(path string) (manualOnly bool, description, metadataVersion string) {
	fields := []string{"disable-model-invocation", "description", "metadata.version"}
	m := utils.ParseFrontmatterFields(path, fields)
	if len(m) == 0 {
		for _, f := range fields[:2] {
			m[f] = utils.ParseFrontmatterField(path, f)
		}
		m["metadata.version"] = versioncheck.ParseMetadataVersion(path)
	}
	return strings.EqualFold(m["disable-model-invocation"], "true"), strings.TrimSpace(m["description"]), strings.TrimSpace(m["metadata.version"])
}

// enrichSkillBranch fills item.Branch from metadata, falling back to
// git.GetCurrentBranch for tracked repos without branch in metadata.
func enrichSkillBranch(item *skillItem) {
	if item.Branch == "" && item.IsInRepo {
		if branch, err := git.GetCurrentBranch(item.SourcePath); err == nil {
			item.Branch = branch
		}
	}
}

func enrichSkillLink(item *skillItem, source string, walk sourcewalk.Options, linkTargets map[string]string) {
	if walk.Follow == nil {
		return
	}
	name := strings.SplitN(filepath.ToSlash(item.RelPath), "/", 2)[0]
	target, checked := linkTargets[name]
	if !checked {
		target, _ = walk.Follow.Resolve(filepath.Join(source, name))
		linkTargets[name] = target
	}
	if target != "" {
		item.LinkName, item.LinkTarget = name, target
	}
}

func (s *Server) handleListSkills(w http.ResponseWriter, r *http.Request) {
	kindFilter := r.URL.Query().Get("kind") // "", "skill", "agent"

	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	source := s.skillsSource()
	agentsSource := s.agentsSource()
	walk := s.skillsWalk()
	s.mu.RUnlock()

	items := []skillItem{}
	sourceLinks := []sourceLinkItem{}
	dupes := []duplicates.Set{}

	// Skills
	if kindFilter == "" || kindFilter == "skill" {
		discovered, err := sync.DiscoverSourceSkillsAll(source, walk)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// After discovery, so a traversal failure inside a target shows on its link.
		if sourceLinks, err = listSourceLinks(source, walk); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if found := duplicates.Find(discovered, s.skillEntry); found != nil {
			duplicates.MarkDiffer(found, discovered, walk.Follow)
			dupes = found
		}

		// Resolve each first-level entry once with the same policy used for discovery.
		linkTargets := make(map[string]string)
		branches := make(map[string]string) // branch of each tracked repo, read once
		folders := make(map[string]*folderInstallItem)
		for _, d := range discovered {
			item := skillItem{
				Name:       filepath.Base(d.SourcePath),
				Kind:       "skill",
				FlatName:   d.FlatName,
				RelPath:    d.RelPath,
				SourcePath: d.SourcePath,
				IsInRepo:   d.IsInRepo,
				RepoPath:   d.RepoRelPath,
				Targets:    d.Targets,
				Disabled:   d.Disabled,
			}
			item.ManualOnly, item.Description, item.MetadataVersion = listMeta(filepath.Join(d.SourcePath, "SKILL.md"))
			enrichSkillLink(&item, source, walk, linkTargets)

			if entry := s.discoveredSkillEntry(d.RelPath, d.RepoRelPath); entry != nil {
				if !entry.InstalledAt.IsZero() {
					item.InstalledAt = entry.InstalledAt.Format(time.RFC3339)
				}
				item.Source = entry.Source
				item.Type = entry.Type
				item.RepoURL = entry.RepoURL
				item.Version = entry.Version
				item.Branch = entry.Branch
				item.Bundle = entry.Bundle
				if !d.IsInRepo {
					item.CLI = skillCLIOf(entry.Source)
				}
			} else if !d.IsInRepo {
				item.FolderInstall = s.folderInstallOf(source, d.RelPath, folders)
			}
			if item.Branch == "" && item.IsInRepo {
				branch, seen := branches[item.RepoPath]
				if !seen {
					enrichSkillBranch(&item)
					branch = item.Branch
					branches[item.RepoPath] = branch
				}
				item.Branch = branch
			}
			item.RepoKey = install.CloneURLKey(item.RepoURL)

			items = append(items, item)
		}
	}

	// Agents — recursive discovery (supports --into subdirectories)
	if (kindFilter == "" || kindFilter == "agent") && agentsSource != "" {
		discovered, _ := resource.AgentKind{}.DiscoverAll(agentsSource)
		type gitInfo struct{ url, version, branch string }
		repos := map[string]gitInfo{} // each tracked repo is read once
		for _, d := range discovered {
			item := skillItem{
				Name:       d.Name,
				Kind:       "agent",
				FlatName:   d.FlatName,
				RelPath:    d.RelPath,
				SourcePath: d.SourcePath,
				IsInRepo:   d.IsInRepo,
				RepoPath:   d.RepoRelPath,
				Disabled:   d.Disabled,
				Targets:    d.Targets,
			}
			_, item.Description, item.MetadataVersion = listMeta(d.SourcePath)

			// Read from centralized agents metadata store
			agentKey := strings.TrimSuffix(d.RelPath, ".md")
			if entry := s.agentEntry(agentKey); entry != nil {
				if !entry.InstalledAt.IsZero() {
					item.InstalledAt = entry.InstalledAt.Format(time.RFC3339)
				}
				item.Source = entry.Source
				item.Type = entry.Type
				item.RepoURL = entry.RepoURL
				item.Version = entry.Version
				item.Branch = entry.Branch
			} else if d.RepoRelPath != "" {
				repo, seen := repos[d.RepoRelPath]
				if !seen {
					repoPath := filepath.Join(agentsSource, filepath.FromSlash(d.RepoRelPath))
					repo.url, _ = git.GetRemoteURL(repoPath)
					repo.version, _ = git.GetCurrentFullHash(repoPath)
					repo.branch, _ = git.GetCurrentBranch(repoPath)
					repos[d.RepoRelPath] = repo
				}
				item.Source, item.RepoURL = repo.url, repo.url
				item.Version, item.Branch = repo.version, repo.branch
			}
			item.RepoKey = install.CloneURLKey(item.RepoURL)

			items = append(items, item)
		}
	}

	_, linked := dashboardRepos(source, walk)
	writeJSON(w, map[string]any{"resources": items, "sourceLinks": sourceLinks, "sourceLinkWarnings": sync.SourceLinkWarnings(walk, false), "linked_repos": linked, "duplicates": dupes})
}

func (s *Server) handleGetSkill(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	source := s.skillsSource()
	walk := s.skillsWalk()
	agentsSource := s.agentsSource()
	s.mu.RUnlock()

	name := r.PathValue("name")
	kind := r.URL.Query().Get("kind")
	if kind != "" && kind != "skill" && kind != "agent" {
		writeError(w, http.StatusBadRequest, "invalid kind: "+kind)
		return
	}

	// Find the skill by flat name (exact) first, then fall back to base name.
	if kind != "agent" {
		discovered, err := sync.DiscoverSourceSkillsAll(source, walk)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if match := findDiscovered(discovered, name); match != nil {
			d := match
			baseName := filepath.Base(d.SourcePath)
			item := skillItem{
				Name:       baseName,
				Kind:       "skill",
				FlatName:   d.FlatName,
				RelPath:    d.RelPath,
				SourcePath: d.SourcePath,
				IsInRepo:   d.IsInRepo,
				RepoPath:   d.RepoRelPath,
				Targets:    d.Targets,
				Disabled:   d.Disabled,
			}
			item.ManualOnly, item.Description, item.MetadataVersion = listMeta(filepath.Join(d.SourcePath, "SKILL.md"))
			enrichSkillLink(&item, source, walk, make(map[string]string))

			if entry := s.discoveredSkillEntry(d.RelPath, d.RepoRelPath); entry != nil {
				if !entry.InstalledAt.IsZero() {
					item.InstalledAt = entry.InstalledAt.Format(time.RFC3339)
				}
				item.Source = entry.Source
				item.Type = entry.Type
				item.RepoURL = entry.RepoURL
				item.Version = entry.Version
				item.Branch = entry.Branch
				item.Bundle = entry.Bundle
			}
			enrichSkillBranch(&item)

			// Read SKILL.md content
			skillMdContent := ""
			skillMdPath := filepath.Join(d.SourcePath, "SKILL.md")
			if data, err := os.ReadFile(skillMdPath); err == nil {
				skillMdContent = string(data)
			}

			// List files from the followed root, keeping response paths relative to it.
			walkRoot := d.SourcePath
			if resolved, ok := walk.Follow.Resolve(walkRoot); ok {
				walkRoot = resolved
			}
			files := make([]string, 0)
			filepath.Walk(walkRoot, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return nil
				}
				if info.IsDir() && path != walkRoot && utils.IsHidden(info.Name()) {
					return filepath.SkipDir
				}
				if !info.IsDir() {
					rel, _ := filepath.Rel(walkRoot, path)
					// Normalize separators
					rel = strings.ReplaceAll(rel, "\\", "/")
					files = append(files, rel)
				}
				return nil
			})

			writeJSON(w, map[string]any{
				"resource":       item,
				"skillMdContent": skillMdContent,
				"contentVersion": contentVersion([]byte(skillMdContent)),
				"files":          files,
			})
			return
		}
	}

	// Fallback: check agents source (recursive — supports --into subdirectories)
	if kind != "skill" && agentsSource != "" {
		if d, err := findAgent(agentsSource, name); err == nil {
			data, readErr := os.ReadFile(d.SourcePath)
			if readErr != nil {
				writeError(w, http.StatusNotFound, "skill not found: "+name)
				return
			}

			item := skillItem{
				Name:       d.Name,
				Kind:       "agent",
				FlatName:   d.FlatName,
				RelPath:    d.RelPath,
				SourcePath: d.SourcePath,
				IsInRepo:   d.IsInRepo,
				RepoPath:   d.RepoRelPath,
				Disabled:   d.Disabled,
				Targets:    d.Targets,
			}
			_, item.Description, item.MetadataVersion = listMeta(d.SourcePath)

			agentKey := strings.TrimSuffix(d.RelPath, ".md")
			if entry := s.agentEntry(agentKey); entry != nil {
				if !entry.InstalledAt.IsZero() {
					item.InstalledAt = entry.InstalledAt.Format(time.RFC3339)
				}
				item.Source = entry.Source
				item.Type = entry.Type
				item.RepoURL = entry.RepoURL
				item.Version = entry.Version
				item.Branch = entry.Branch
			} else if d.RepoRelPath != "" {
				repoPath := filepath.Join(agentsSource, filepath.FromSlash(d.RepoRelPath))
				if repoURL, err := git.GetRemoteURL(repoPath); err == nil {
					item.Source = repoURL
					item.RepoURL = repoURL
				}
				if version, err := git.GetCurrentFullHash(repoPath); err == nil {
					item.Version = version
				}
				if branch, err := git.GetCurrentBranch(repoPath); err == nil {
					item.Branch = branch
				}
			}

			writeJSON(w, map[string]any{
				"resource":       item,
				"skillMdContent": string(data),
				"contentVersion": contentVersion(data),
				"files":          []string{filepath.Base(d.RelPath)},
			})
			return
		}
	}

	writeError(w, http.StatusNotFound, "skill not found: "+name)
}

// findDiscovered returns the skill a dashboard name refers to: the one with that
// exact flat name, else the first whose folder has that name. A top-level skill
// shares its name with any copy of it in a folder, which may be discovered first.
func findDiscovered(discovered []sync.DiscoveredSkill, name string) *sync.DiscoveredSkill {
	if i := slices.IndexFunc(discovered, func(d sync.DiscoveredSkill) bool { return d.FlatName == name }); i >= 0 {
		return &discovered[i]
	}
	if i := slices.IndexFunc(discovered, func(d sync.DiscoveredSkill) bool { return filepath.Base(d.SourcePath) == name }); i >= 0 {
		return &discovered[i]
	}
	return nil
}

func (s *Server) handleGetSkillFile(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	s.mu.RUnlock()

	name := r.PathValue("name")
	fp := r.PathValue("filepath")

	// Reject path traversal attempts
	if strings.Contains(fp, "..") {
		writeError(w, http.StatusBadRequest, "invalid file path")
		return
	}

	// Find the skill
	discovered, err := sync.DiscoverSourceSkills(source, s.skillsWalk())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if d := findDiscovered(discovered, name); d != nil {

		// Resolve and verify the file is within the skill directory
		absPath := filepath.Join(d.SourcePath, filepath.FromSlash(fp))
		absPath = filepath.Clean(absPath)
		skillDir := filepath.Clean(d.SourcePath) + string(filepath.Separator)
		if !strings.HasPrefix(absPath, skillDir) {
			writeError(w, http.StatusBadRequest, "invalid file path")
			return
		}

		data, err := os.ReadFile(absPath)
		if err != nil {
			if os.IsNotExist(err) {
				writeError(w, http.StatusNotFound, "file not found: "+fp)
			} else {
				writeError(w, http.StatusInternalServerError, "failed to read file: "+err.Error())
			}
			return
		}

		// Determine content type from extension
		ct := "text/plain"
		switch strings.ToLower(filepath.Ext(absPath)) {
		case ".md":
			ct = "text/markdown"
		case ".json":
			ct = "application/json"
		case ".yaml", ".yml":
			ct = "text/yaml"
		}

		writeJSON(w, map[string]any{
			"content":     string(data),
			"contentType": ct,
			"filename":    filepath.Base(absPath),
		})
		return
	}

	writeError(w, http.StatusNotFound, "skill not found: "+name)
}

func (s *Server) handleUninstallRepo(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	name := strings.TrimSpace(r.PathValue("name"))
	if !validSourceName(name) {
		writeError(w, http.StatusBadRequest, "invalid or missing tracked repository name")
		return
	}
	cleanName := filepath.Clean(filepath.FromSlash(name))
	recordOnly := r.URL.Query().Get("recordOnly") == "true"
	if recordOnly && writeUninstallConflict(w, uninstall.Result{Err: uninstall.CheckRecordOnly(s.skillsSource(), cleanName)}) {
		return
	}

	var store *install.MetadataStore
	if !s.IsProjectMode() {
		if err := s.reloadSkillsStore(); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to reload skills metadata: "+err.Error())
			return
		}
		store = s.skillsStore
	}
	item, err := uninstall.ResolveName(s.skillsSource(), store, name, recordOnly, func() (uninstall.Item, error) {
		repoName, repoPath, err := s.resolveTrackedRepo(cleanName)
		if err != nil || repoPath == "" {
			return uninstall.Item{}, err
		}
		return s.repoUninstallItem(repoName, repoPath), nil
	})
	if writeUninstallConflict(w, uninstall.Result{Err: err}) {
		return
	}
	if err != nil {
		message := err.Error()
		if errors.Is(err, uninstall.ErrNotDeclared) {
			message = "not a tracked repository: " + cleanName
			if recordOnly {
				message = "no tracked repository declaration at: " + name
			}
		}
		writeError(w, http.StatusBadRequest, message)
		return
	}
	repoName := item.Name
	force := !item.MetadataOnly && r.URL.Query().Get("force") == "true"

	res := s.uninstallSkills([]uninstall.Item{item}, force)[0]
	if writeUninstallConflict(w, res) {
		return
	}
	if res.Err != nil {
		status, message := uninstallErrorStatus(res.Err), uninstallErrorMessage(res)
		if item.MetadataOnly {
			status, message = http.StatusInternalServerError, res.Err.Error()
			if errors.Is(res.Err, uninstall.ErrNotDeclared) {
				status, message = http.StatusBadRequest, "not a tracked repository: "+repoName
			} else if err := s.reloadSkillsStore(); err != nil {
				log.Printf("warning: failed to reload skills metadata: %v", err)
			}
		}
		writeError(w, status, message)
		return
	}

	s.writeOpsLog("uninstall", "ok", start, map[string]any{"name": repoName, "type": "repo", "recordOnly": item.MetadataOnly, "movedToTrash": !item.MetadataOnly, "scope": "ui"}, "")
	writeJSON(w, map[string]any{"success": true, "name": repoName, "movedToTrash": !item.MetadataOnly})
}

func (s *Server) handleUninstallSkill(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	name := r.PathValue("name")
	kind := r.URL.Query().Get("kind")
	if kind != "" && kind != "skill" && kind != "agent" {
		writeError(w, http.StatusBadRequest, "invalid kind: "+kind)
		return
	}

	if kind == "agent" {
		agentsSource := s.agentsSource()
		if agentsSource == "" {
			writeError(w, http.StatusNotFound, "agent not found: "+name)
			return
		}
		agent, err := resolveAgentResource(agentsSource, name)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		displayName := agentMetaKey(agent.RelPath)
		if err := s.uninstallAgents(agentsSource, []uninstall.Agent{{Name: displayName, File: agent.SourcePath}}, false)[0]; err != nil {
			if errors.Is(err, uninstall.ErrInsideRepo) {
				writeError(w, http.StatusConflict, err.Error())
				return
			}
			writeError(w, http.StatusInternalServerError, "failed to trash agent: "+err.Error())
			return
		}

		s.writeOpsLog("uninstall", "ok", start, map[string]any{
			"name":  displayName,
			"type":  "agent",
			"scope": "ui",
		}, "")

		writeJSON(w, map[string]any{"success": true, "name": displayName, "movedToTrash": true})
		return
	}

	// Find skill path. Disabled skills are listed in .skillignore, but the UI
	// still shows them, so single-resource uninstall must resolve them too (#190).
	source := s.skillsSource()
	walk := s.skillsWalk()
	discovered, err := sync.DiscoverSourceSkillsAll(source, walk)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	d, err := resolveUninstallSkill(discovered, name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if d != nil {
		// Followed checkouts allow single-skill removal; managed repos do not.
		_, followed := walk.Follow.Resolve(d.SourcePath)
		if d.IsInRepo && !followed {
			writeError(w, http.StatusBadRequest, "cannot uninstall skill from tracked repo; use 'skillshare uninstall' for the whole repo")
			return
		}

		res := s.uninstallSkills([]uninstall.Item{s.skillUninstallItem(d, followed)}, false)[0]
		if writeUninstallConflict(w, res) {
			return
		}
		if res.Err != nil {
			status := uninstallErrorStatus(res.Err)
			if errors.Is(res.Err, sourcefs.ErrLinkedSkillRoot) {
				status = http.StatusBadRequest
			}
			writeError(w, status, uninstallErrorMessage(res))
			return
		}

		s.writeOpsLog("uninstall", "ok", start, map[string]any{
			"name":  res.Item.TrashName,
			"type":  "skill",
			"scope": "ui",
		}, "")

		writeJSON(w, map[string]any{"success": true, "name": name, "movedToTrash": true})
		return
	}

	writeError(w, http.StatusNotFound, "skill not found: "+name)
}

// resolveTrackedRepo resolves a repo name (flat or nested) to its slash-form
// name and absolute path under s.cfg.EffectiveSkillsSource(). Returns ("", "", nil)
// if not found, and a non-nil error for ambiguous matches or internal failures.
func (s *Server) resolveTrackedRepo(input string, walks ...sourcewalk.Options) (string, string, error) {
	if len(walks) == 0 {
		walks = []sourcewalk.Options{s.skillsWalk()}
	}
	return install.ResolveTrackedRepo(s.cfg.EffectiveSkillsSource(), input, walks[0])
}
