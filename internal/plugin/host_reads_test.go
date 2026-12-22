package plugin

import (
	"context"
	"slices"
	"testing"
	"time"
)

// A read that starts while another of the same Agent runs gets that read's answer.
func TestHostReadsShareARunningRead(t *testing.T) {
	var r HostReads
	started, release := make(chan struct{}), make(chan struct{})
	go r.read(t.Context(), "claude", func(context.Context) Host {
		close(started)
		<-release
		return Host{Target: "claude", Version: "first"}
	})
	<-started
	time.AfterFunc(100*time.Millisecond, func() { close(release) })
	h, ok := r.read(t.Context(), "claude", func(context.Context) Host {
		t.Error("asked the Agent again while a read of it was running")
		return Host{Target: "claude"}
	})
	if !ok || h.Version != "first" {
		t.Fatalf("got %+v %v", h, ok)
	}
}

// After Forget, a read asks the Agent again instead of joining one that started before.
func TestHostReadsAskAgainAfterForget(t *testing.T) {
	var r HostReads
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	go r.read(t.Context(), "claude", func(context.Context) Host {
		close(started)
		<-release
		return Host{Target: "claude", Version: "before"}
	})
	<-started
	r.Forget()
	h, _ := r.read(t.Context(), "claude", func(context.Context) Host { return Host{Target: "claude", Version: "after"} })
	if h.Version != "after" {
		t.Fatalf("got %+v", h)
	}
}

// The Agent list joins a read of an Agent that the update check already has running.
func TestInventoryJoinsARunningReadOfAnAgent(t *testing.T) {
	s, _, _ := fakeClaude(t)
	s.HostReads = &HostReads{}
	started, release := make(chan struct{}), make(chan struct{})
	go s.HostReads.read(t.Context(), "\x00claude\x00\x00\x00\x00", func(context.Context) Host {
		close(started)
		<-release
		return Host{Target: "claude", Status: HostReady, Version: "shared", Installed: []Installed{}}
	})
	<-started
	time.AfterFunc(100*time.Millisecond, func() { close(release) })
	inventory, err := s.Inventory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(inventory.Hosts, func(h Host) bool { return h.Target == "claude" })
	if i < 0 || inventory.Hosts[i].Version != "shared" {
		t.Fatalf("hosts %+v", inventory.Hosts)
	}
}

// A read that has run for a while, such as one waiting on a hung CLI, is not joined: a refresh asks again.
func TestHostReadsAskAgainWhenTheRunningReadIsOld(t *testing.T) {
	var r HostReads
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	go r.read(t.Context(), "claude", func(context.Context) Host {
		close(started)
		<-release
		return Host{Target: "claude", Version: "hung"}
	})
	<-started
	r.mu.Lock()
	r.running["claude"].started = time.Now().Add(-time.Minute)
	r.mu.Unlock()
	h, _ := r.read(t.Context(), "claude", func(context.Context) Host { return Host{Target: "claude", Version: "fresh"} })
	if h.Version != "fresh" {
		t.Fatalf("got %+v", h)
	}
}
