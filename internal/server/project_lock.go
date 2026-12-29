package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/projects"
)

// projectLockWait stays below the server's write timeout, so a request that
// gives up can still say why.
var projectLockWait = 10 * time.Second

// projectHold is the project lock as the requests of one dashboard share it.
// s.mu already keeps them apart, so one only has to wait for other processes:
// an update of everything must not refuse the user's next change.
type projectHold struct {
	mu      sync.Mutex
	holders int
	release func()
}

func (h *projectHold) take(ctx context.Context, path string) (release func(), warning string, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.holders == 0 {
		if h.release, warning, err = projects.LockProject(ctx, path, nil); err != nil {
			return nil, "", err
		}
	}
	h.holders++
	return h.drop, warning, nil
}

func (h *projectHold) drop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.holders--; h.holders == 0 {
		h.release()
	}
}

// lockProject takes the project lock that commands changing install records
// take, then reloads what another process saved while this one waited. Global
// mode has no such lock. Call it before s.mu, so waiting does not block the
// rest of the dashboard.
func (s *Server) lockProject(ctx context.Context) (func(), error) {
	release, err := s.takeProjectLock(ctx)
	if err != nil {
		return nil, err
	}
	if s.IsProjectMode() {
		if err := s.refreshConfig(); err != nil {
			release()
			return nil, err
		}
	}
	return release, nil
}

// Config edits must also work when the current YAML needs repair.
func (s *Server) takeProjectLock(ctx context.Context) (func(), error) {
	if !s.IsProjectMode() {
		return func() {}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, projectLockWait)
	defer cancel()
	release, warning, err := s.projectHold.take(ctx, config.ProjectConfigPath(s.projectRoot))
	if err != nil {
		return nil, err
	}
	if warning != "" {
		log.Printf("warning: %s", warning)
	}
	return release, nil
}

// projectBusyCode is the error code of a request that gave up waiting.
const projectBusyCode = "project_busy"

// writeLockError answers a request that lockProject stopped.
func writeLockError(w http.ResponseWriter, err error) {
	if errors.Is(err, projects.ErrBusy) {
		writeCodedError(w, http.StatusConflict, projectBusyCode, err.Error(), nil)
		return
	}
	writeError(w, http.StatusInternalServerError, err.Error())
}

// changesProject runs a handler that changes install records under lockProject.
func (s *Server) changesProject(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		release, err := s.lockProject(r.Context())
		if err != nil {
			writeLockError(w, err)
			return
		}
		defer release()
		next(w, r)
	}
}
