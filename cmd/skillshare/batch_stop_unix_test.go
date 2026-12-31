//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
)

// The agent whose audit runs when the signal lands is left out like the ones
// after it, not reported as failed.
func TestInstallDiscoveredAgents_InterruptedInHand(t *testing.T) {
	received := make(chan os.Signal, 1)
	signal.Notify(received, syscall.SIGINT) // it must not end the test
	defer signal.Stop(received)
	src, root := t.TempDir(), t.TempDir()
	discovery := &install.DiscoveryResult{RepoPath: src, Source: &install.Source{Type: install.SourceTypeLocalPath, Path: src, Raw: src}}
	for i := range 5 {
		name := fmt.Sprintf("a-%d", i)
		writeTestFile(t, src, name+".md", skillBody(name)+strings.Repeat("Review one paragraph and keep its table tidy.\n", 15000))
		discovery.Agents = append(discovery.Agents, install.AgentInfo{Name: name, Path: name + ".md", FileName: name + ".md"})
	}
	newMetadataBatch = func(dir string, opts install.MetadataBatchOptions) *install.MetadataBatch {
		checks := 0
		opts.Stop = func() bool {
			if checks++; checks == 3 {
				time.AfterFunc(10*time.Millisecond, func() { _ = syscall.Kill(os.Getpid(), syscall.SIGINT) })
			}
			return false
		}
		return install.NewMetadataBatch(dir, opts)
	}
	defer func() { newMetadataBatch = install.NewMetadataBatch }()
	var summary installLogSummary
	out := captureStdoutStderr(t, func() {
		_ = installDiscoveredAgents(discovery, &config.Config{Source: t.TempDir(), AgentsSource: root}, install.InstallOptions{All: true}, &summary)
	})
	<-received
	left := 5 - len(summary.InstalledSkills)
	if left == 0 || len(summary.FailedSkills) != left || !strings.Contains(out, fmt.Sprintf("%d agents not attempted", left)) {
		t.Errorf("installed %v, failed %v\n%s", summary.InstalledSkills, summary.FailedSkills, out)
	}
}
