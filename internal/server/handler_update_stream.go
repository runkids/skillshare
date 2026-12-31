package server

import (
	"net/http"
	"path/filepath"
	"strings"
	gosync "sync"
	"time"

	"skillshare/internal/install"
)

// handleUpdateStream serves an SSE endpoint that streams update progress in real time.
// Events:
//   - "start"  → {"total": N}                    after collecting updatable items
//   - "result" → updateResultItem                 after each item is updated
//   - "done"   → {"results":…,"summary":…}       final payload
//
// Query params: names (comma-separated), kind (skill or agent), force, merge, skipAudit,
// all (the names are everything that needs an update, not items someone picked)
func (s *Server) handleUpdateStream(w http.ResponseWriter, r *http.Request) {
	// Agents are updated by name only; nothing updates them all at once.
	kind := r.URL.Query().Get("kind")
	if kind != "" && kind != "skill" && kind != "agent" {
		writeError(w, http.StatusBadRequest, "invalid kind: "+kind)
		return
	}
	if r.URL.Query().Get("force") == "true" && r.URL.Query().Get("merge") == "true" {
		writeError(w, http.StatusBadRequest, "force and merge cannot be combined")
		return
	}
	if kind == "agent" && r.URL.Query().Get("names") == "" {
		writeError(w, http.StatusBadRequest, "names are required for agents")
		return
	}

	safeSend, ok := initSSE(w)
	if !ok {
		return
	}

	start := time.Now()
	ctx := r.Context()
	release, err := s.lockProject(ctx)
	if err != nil {
		safeSend("error", map[string]string{"error": err.Error()})
		return
	}
	defer release()

	force := r.URL.Query().Get("force") == "true"
	merge := r.URL.Query().Get("merge") == "true"
	skipAudit := r.URL.Query().Get("skipAudit") == "true"

	// Snapshot source under RLock, then release before slow I/O.
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	walk := s.skillsWalk()
	s.mu.RUnlock()

	// Collect items to update based on "names" query param.
	// If names is empty, update all updatable items.
	namesParam := r.URL.Query().Get("names")
	all := namesParam == "" || r.URL.Query().Get("all") == "true"

	type updateItem struct {
		name    string
		isRepo  bool
		agent   bool
		path    string
		skip    string
		invalid bool // the name would resolve outside the source; reported, never touched
	}

	var items []updateItem

	if namesParam != "" {
		// Update specific items by name
		for name := range strings.SplitSeq(namesParam, ",") {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if !validSourceName(name) {
				items = append(items, updateItem{name: name, invalid: true})
				continue
			}
			if kind == "agent" {
				items = append(items, updateItem{name: name, agent: true})
				continue
			}
			// A tracked repo (a _-prefixed checkout; an unprefixed one is a regular skill)
			if repoName, repoPath := install.FindTrackedCheckoutUnlessSkill(source, name); repoPath != "" {
				items = append(items, updateItem{name: repoName, isRepo: true, path: repoPath})
				continue
			}
			// Regular skill
			items = append(items, updateItem{name: name})
		}
	} else {
		// Update all: tracked repos + regular skills
		repos, err := install.GetTrackedRepos(source, walk)
		if err == nil {
			for _, repo := range repos {
				items = append(items, updateItem{
					name:   repo,
					isRepo: true,
					path:   filepath.Join(source, repo),
				})
			}
		}
		s.mu.RLock()
		skills, skipped, err := getServerUpdatableSkills(source, s.skillsStore, walk, repos, s.projectRoot)
		s.mu.RUnlock()
		if err == nil {
			for _, item := range skipped {
				items = append(items, updateItem{name: item.Name, skip: item.Message})
			}
			for _, skill := range skills {
				items = append(items, updateItem{name: skill})
			}
		}
	}

	if all && namesParam != "" && kind != "agent" {
		repos, _ := install.GetTrackedRepos(source, walk)
		s.mu.RLock()
		_, skipped, _ := getServerUpdatableSkills(source, s.skillsStore, walk, repos, s.projectRoot)
		s.mu.RUnlock()
		for _, skip := range skipped {
			for i := range items {
				if items[i].name == skip.Name && !items[i].isRepo {
					items[i].skip = skip.Message
				}
			}
		}
	}

	var skillNames []string
	for _, item := range items {
		if item.skip == "" && !item.invalid && !item.agent && !item.isRepo {
			skillNames = append(skillNames, item.name)
		}
	}
	batch := s.newSkillBatch(skillNames, force, skipAudit, merge, walk.Follow)
	batch.all = all
	defer batch.commands.Close()

	// As in handleUpdate. It also runs when the client left: what was updated
	// until then keeps its pin.
	s.mu.Lock()
	done := s.trackProjectUpdate(kind == "agent")
	s.mu.Unlock()
	saveProject := gosync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		done()
	})
	defer saveProject()

	safeSend("start", map[string]int{"total": len(items)})

	var results []updateResultItem
	summary := struct {
		Updated  int `json:"updated"`
		UpToDate int `json:"upToDate"`
		Blocked  int `json:"blocked"`
		Errors   int `json:"errors"`
		Skipped  int `json:"skipped"`
	}{}

	for _, item := range items {
		// Check if client disconnected
		select {
		case <-ctx.Done():
			return
		default:
		}

		var result updateResultItem

		// Lock per-item for write operations
		s.mu.Lock()
		switch {
		case item.skip != "":
			result = updateResultItem{Name: item.name, Action: "skipped", Message: item.skip}
		case item.invalid:
			result = updateResultItem{Name: item.name, Action: "error", Message: "invalid skill name: " + item.name}
		case s.stopping.Load() && (item.agent || item.isRepo):
			result = notAttempted(item.name)
			if item.agent {
				result.Kind = "agent"
			}
		case item.agent:
			result = s.updateSingleByKind(item.name, "agent", force, skipAudit, merge)
		case item.isRepo:
			result = s.updateTrackedRepo(item.name, item.path, s.cfg.EffectiveSkillsSource(), force, skipAudit, walk.Follow)
		default:
			result = batch.update(item.name)
		}
		s.mu.Unlock()

		results = append(results, result)

		switch result.Action {
		case "updated":
			summary.Updated++
		case "up-to-date":
			summary.UpToDate++
		case "blocked":
			summary.Blocked++
		case "error":
			summary.Errors++
		case "skipped":
			summary.Skipped++
		}

		safeSend("result", result)
	}

	// Surface tracked repos declared in metadata but absent on disk (issue #212).
	// Only relevant for the update-all flow, not targeted updates.
	// Write ops log
	s.mu.Lock()
	status, msg, _, _ := updateAllLogOutcome(results)
	s.writeOpsLog("update", status, start, map[string]any{
		"name":            "--all-stream",
		"force":           force,
		"merge":           merge,
		"skip_audit":      skipAudit,
		"results_total":   len(results),
		"results_failed":  summary.Errors,
		"results_blocked": summary.Blocked,
		"scope":           "ui",
	}, msg)
	s.mu.Unlock()

	saveProject()
	safeSend("done", map[string]any{
		"results": results,
		"summary": summary,
	})
}
