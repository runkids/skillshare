//go:build !windows

package install

import (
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
