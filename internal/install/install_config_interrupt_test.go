//go:build !windows

package install

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/audit"
)

func TestInstallFromConfig_InterruptedBeforeAuditConfirm(t *testing.T) {
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}}
	flagged := localConfigSkill(t, "flagged", flaggedSkill)
	ctx.skills = []SkillEntryDTO{localConfigSkill(t, "clean", cleanSkill), flagged}
	pipe := filepath.Join(flagged.Source, "asset")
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
	deadline := time.After(10 * time.Second)
	for {
		writer, err := os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if err == nil {
			err = syscall.Kill(os.Getpid(), syscall.SIGINT)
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
