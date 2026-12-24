package plugin

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// HostReads lets reads of one Agent that run at the same time share one run of its CLI. The
// dashboard asks every Agent for its state and checks for updates together when the Plugins
// page opens, and both would otherwise start the same commands. Only a read still running
// is shared: a read that starts after it ends asks the Agent again. A check of Codex that can skip
// its remote catalog reads by itself instead of waiting on the page's read (see sharedHost).
//
// A read that has run longer than joinWindow is not joined either: its CLI may be hung, and
// a refresh should ask again instead of waiting on it. The page's two requests start well
// inside the window.
type HostReads struct {
	mu      sync.Mutex
	running map[string]*hostRead
}

const joinWindow = 5 * time.Second

type hostRead struct {
	done    chan struct{}
	host    Host
	started time.Time
}

// Forget keeps later reads from joining one already running, so a read after a change to an
// Agent never answers with what the Agent had before it.
func (r *HostReads) Forget() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.running = nil
}

func (r *HostReads) read(ctx context.Context, key string, read func(context.Context) Host) (Host, bool) {
	r.mu.Lock()
	c, ok := r.running[key]
	if !ok || time.Since(c.started) > joinWindow {
		c = &hostRead{done: make(chan struct{}), started: time.Now()}
		if r.running == nil {
			r.running = map[string]*hostRead{}
		}
		r.running[key] = c
		// The read is not the first caller's alone, so leaving that caller does not stop it;
		// each command still has its own time limit.
		go func() {
			c.host = read(context.WithoutCancel(ctx))
			r.mu.Lock()
			if r.running[key] == c {
				delete(r.running, key)
			}
			r.mu.Unlock()
			close(c.done)
		}()
	}
	r.mu.Unlock()
	select {
	case <-c.done:
		return c.host, true
	case <-ctx.Done():
		return Host{}, false
	}
}

// readHost reads an Agent, joining a read of it that another request has running.
func (s *Service) readHost(ctx context.Context, target string) Host {
	if s.HostReads == nil {
		return s.host(ctx, target)
	}
	// An account edited since a read started is another Agent to ask, though its name is the same.
	account, _ := s.account(target)
	key := strings.Join([]string{s.ProjectRoot, target, account.Agent, account.Dir, account.CLI, account.DataDir}, "\x00")
	h, ok := s.HostReads.read(ctx, key, func(ctx context.Context) Host { return s.host(ctx, target) })
	if !ok {
		h = Host{Target: target}
		h.fail(agentError{key: "plugins.error.timeout", message: fmt.Sprintf("%s timed out or was cancelled; inspect native status before retrying", target)})
	}
	return h
}
