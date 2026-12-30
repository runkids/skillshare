//go:build !windows

package install

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/audit"
)

func TestInstallFromConfig_InterruptedBeforeAuditConfirm(t *testing.T) {
	ctx := auditConfigContext(t)
	pipe := filepath.Join(ctx.skills[1].Source, "asset")
	if err := syscall.Mkfifo(pipe, 0600); err != nil {
		t.Fatal(err)
	}

	// The second copy holds the batch open just before the audit decision.
	done := make(chan error, 1)
	go func() {
		_, err := InstallFromConfig(ctx, InstallOptions{Quiet: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: func(*AuditGateResult) (bool, error) {
			t.Error("asked for confirmation after interrupt")
			return false, nil
		}})
		done <- err
	}()
	signalDuringCopy(t, pipe, syscall.SIGINT, done)
	if err := <-done; err == nil || !strings.Contains(err.Error(), "install interrupted") {
		t.Fatalf("install error: %v", err)
	}
	if LoadMetadataOrNew(ctx.dir).Get("clean") == nil {
		t.Error("missing clean skill record")
	}
	if _, err := os.Stat(filepath.Join(ctx.dir, "flagged")); !os.IsNotExist(err) {
		t.Fatalf("flagged: %v", err)
	}
}

func TestInstallFromConfig_FinishesDespiteSignal(t *testing.T) {
	for _, tc := range []struct {
		name   string
		sig    syscall.Signal
		ignore bool
		during int // index of the skill being copied
	}{
		{"closed_connection", syscall.SIGPIPE, false, 1},
		{"interrupts_ignored", syscall.SIGURG, true, 1},
		{"interrupt_with_nothing_left", syscall.SIGINT, false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.ignore {
				signals := []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP}
				signal.Ignore(signals...)
				defer func() {
					// Reset alone leaves signal.Ignored true for later tests.
					c := make(chan os.Signal, 1)
					signal.Notify(c, signals...)
					signal.Stop(c)
				}()
			}
			ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}}
			for _, name := range []string{"one", "two", "three"} {
				ctx.skills = append(ctx.skills, localConfigSkill(t, name, cleanSkill))
			}
			pipe := filepath.Join(ctx.skills[tc.during].Source, "asset")
			if err := syscall.Mkfifo(pipe, 0600); err != nil {
				t.Fatal(err)
			}

			done := make(chan error, 1)
			go func() {
				_, err := InstallFromConfig(ctx, InstallOptions{Quiet: true})
				done <- err
			}()
			signalDuringCopy(t, pipe, tc.sig, done)
			if err := <-done; err != nil {
				t.Fatalf("install error: %v", err)
			}
			if LoadMetadataOrNew(ctx.dir).Get("three") == nil {
				t.Error("missing record for three")
			}
		})
	}
}

// The interrupt lands on the first copy after a full batch was saved.
func TestInstallFromConfig_InterruptedAfterFullBatch(t *testing.T) {
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}}
	for i := range maxPendingRecords + 2 {
		ctx.skills = append(ctx.skills, localConfigSkill(t, fmt.Sprintf("s%02d", i), cleanSkill))
	}
	pipe := filepath.Join(ctx.skills[maxPendingRecords].Source, "asset")
	if err := syscall.Mkfifo(pipe, 0600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := InstallFromConfig(ctx, InstallOptions{Quiet: true})
		done <- err
	}()
	signalDuringCopy(t, pipe, syscall.SIGINT, done)
	if err := <-done; err == nil || !strings.Contains(err.Error(), "install interrupted") {
		t.Fatalf("install error: %v", err)
	}
	if got := len(LoadMetadataOrNew(ctx.dir).Entries); got != maxPendingRecords+1 {
		t.Errorf("records = %d, want %d", got, maxPendingRecords+1)
	}
}

// interruptingContext sends the signal while it handles batch number at.
type interruptingContext struct {
	*declaredInstallContext
	at int
}

func (c interruptingContext) PostInstallSkills(names []string) error {
	if len(c.batches) == c.at {
		_ = syscall.Kill(os.Getpid(), syscall.SIGINT)
		time.Sleep(100 * time.Millisecond)
	}
	return c.declaredInstallContext.PostInstallSkills(names)
}

func TestInstallFromConfig_InterruptedInsideGroup(t *testing.T) {
	setSaveInterval(t, time.Hour)
	names := make([]string, maxPendingRecords+2)
	for i := range names {
		names[i] = fmt.Sprintf("s%02d", i)
	}
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}, skills: remoteConfigSkills(t, names...)}
	result, err := InstallFromConfig(interruptingContext{ctx, 1}, InstallOptions{Quiet: true})
	if err == nil || !strings.Contains(err.Error(), "install interrupted") || result.Installed != maxPendingRecords+1 {
		t.Fatalf("installed %d, error: %v", result.Installed, err)
	}
}

// The dashboard's own shutdown handles signals; an install must not take them.
func TestInstallFromConfig_ServerKeepsItsSignals(t *testing.T) {
	received := make(chan os.Signal, 1)
	signal.Notify(received, syscall.SIGINT)
	defer signal.Stop(received)
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}, skills: remoteConfigSkills(t, "a", "b", "c")}
	result, err := InstallFromConfig(interruptingContext{ctx, 0}, InstallOptions{Quiet: true, StopBatch: func() bool { return false }})
	if err != nil || result.Installed != 3 {
		t.Errorf("installed %d, %v, want all 3", result.Installed, err)
	}
}

// signalDuringCopy sends sig to this process while an install copies pipe.
func signalDuringCopy(t *testing.T, pipe string, sig syscall.Signal, done <-chan error) {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		writer, err := os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if err == nil {
			err = syscall.Kill(os.Getpid(), sig)
			time.Sleep(100 * time.Millisecond)
			writer.Close()
			if err != nil {
				t.Fatal(err)
			}
			break
		}
		select {
		case err := <-done:
			t.Fatalf("install returned before copy: %v", err)
		case <-deadline:
			t.Fatalf("waiting for copy: %v", err)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// Every folder that moved has its record, and the next run moves the rest.
func TestFollowTeamMoves_Interrupted(t *testing.T) {
	received := make(chan os.Signal, 1)
	signal.Notify(received, syscall.SIGINT) // it must not end the tests
	defer signal.Stop(received)
	dir := t.TempDir()
	store := NewMetadataStore()
	var skills []SkillEntryDTO
	for i := range 200 {
		name := fmt.Sprintf("s%03d", i)
		writeSkillAt(t, dir, name, name)
		store.Set(name, &MetadataEntry{Source: name})
		skills = append(skills, SkillEntryDTO{Name: "web/" + name, Source: name})
	}
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			if _, err := os.Stat(filepath.Join(dir, "web", "s000")); err == nil {
				_ = syscall.Kill(os.Getpid(), syscall.SIGINT)
				return
			}
			time.Sleep(100 * time.Microsecond)
		}
	}()
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir}, skills: skills}

	if _, _, err := FollowTeamMoves(ctx, false); err == nil || !strings.Contains(err.Error(), "interrupted") {
		t.Errorf("error = %v, want interrupted", err)
	}
	if len(ctx.batches) != 1 || len(ctx.batches[0]) == 0 || len(ctx.batches[0]) == len(skills) {
		t.Errorf("batches = %v, want only what moved in .gitignore", ctx.batches)
	}
	saved, err := LoadMetadata(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range saved.List() {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			t.Errorf("no folder for the record %s", name)
		}
	}
	if rest, _, err := FollowTeamMoves(ctx, false); err != nil || len(rest) == 0 {
		t.Errorf("the next run moved %d, %v", len(rest), err)
	}
}

// A signal after the last move also stops the install that follows.
func TestFollowTeamMoves_InterruptedAfterTheLastMove(t *testing.T) {
	received := make(chan os.Signal, 1)
	signal.Notify(received, syscall.SIGINT)
	defer signal.Stop(received)
	dir := t.TempDir()
	store := NewMetadataStore()
	writeSkillAt(t, dir, "one", "one")
	store.Set("one", &MetadataEntry{Source: "S"})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	ctx := interruptingContext{&declaredInstallContext{metadataInstallContext: metadataInstallContext{dir}, skills: []SkillEntryDTO{{Name: "web/one", Source: "S"}}}, 0}

	moved, _, err := FollowTeamMoves(ctx, false)
	if err == nil || !strings.Contains(err.Error(), "interrupted") || moved["web/one"] != "one" {
		t.Errorf("moved %v, error %v, want the move and interrupted", moved, err)
	}
}
