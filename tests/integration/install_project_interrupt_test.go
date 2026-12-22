//go:build !online && !windows

package integration

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestInstallProject_FromConfig_Interrupted(t *testing.T) {
	for _, tc := range []struct {
		name   string
		sig    os.Signal
		repeat bool
	}{
		{os.Interrupt.String(), os.Interrupt, false},
		{syscall.SIGTERM.String(), syscall.SIGTERM, false},
		{syscall.SIGHUP.String(), syscall.SIGHUP, false},
		{"closed_stdout", syscall.SIGPIPE, false},
		{"second_interrupt", os.Interrupt, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			dir := filepath.Join(root, ".skillshare")
			skills := filepath.Join(dir, "skills")
			config := "targets: [claude]\nskills:\n"
			names := []string{"one", "two", "three", "four"}
			for _, name := range names {
				sb.WriteFile(filepath.Join(root, "vendor", name, "SKILL.md"), "---\nname: "+name+"\n---\n# Skill\n")
				config += "  - name: " + name + "\n    source: ./vendor/" + name + "\n"
			}
			sb.WriteFile(filepath.Join(dir, "config.yaml"), config)
			pipe := filepath.Join(root, "vendor", "three", "asset")
			if err := syscall.Mkfifo(pipe, 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, sb.BinaryPath, "install", "-p")
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "HOME="+sb.Home, "SKILLSHARE_CONFIG="+sb.ConfigPath, "PWD="+root)
			var output bytes.Buffer
			cmd.Stderr = &output
			var reader io.ReadCloser
			if tc.sig == syscall.SIGPIPE {
				r, err := cmd.StdoutPipe()
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				reader = r
			} else {
				cmd.Args = append(cmd.Args, "--json")
				cmd.Stdout = &output
			}
			cmd.WaitDelay = time.Second
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				done <- cmd.Wait()
				close(done)
			}()
			defer func() {
				cancel()
				select {
				case <-done:
				case <-time.After(2 * time.Second):
					t.Error("timed out waiting for install cleanup")
				}
			}()
			// Wait for the copy to open the FIFO before interrupting it.
			for {
				writer, err := os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0)
				if ctx.Err() != nil {
					t.Fatal(ctx.Err())
				}
				if err != nil {
					if !errors.Is(err, syscall.ENXIO) {
						t.Fatal(err)
					}
					time.Sleep(10 * time.Millisecond)
					continue
				}
				if reader != nil {
					reader.Close()
					writer.Close()
					break
				}
				if err := cmd.Process.Signal(tc.sig); err != nil {
					writer.Close()
					t.Fatal(err)
				}
				if tc.repeat {
					defer writer.Close()
					// Keep the FIFO open so the copy cannot finish on its own.
					select {
					case err := <-done:
						t.Fatalf("exited before second interrupt: %v", err)
					case <-time.After(100 * time.Millisecond):
					}
					if err := cmd.Process.Signal(os.Interrupt); err != nil {
						t.Fatal(err)
					}
					select {
					case err := <-done:
						if err == nil || ctx.Err() != nil {
							t.Fatalf("expected interrupted exit, got %v (context: %v)", err, ctx.Err())
						}
					case <-time.After(2 * time.Second):
						t.Fatal("second interrupt did not stop blocked copy")
					}
					return
				}
				time.Sleep(100 * time.Millisecond)
				writer.Close()
				break
			}
			select {
			case err := <-done:
				if reader == nil && (err == nil || !strings.Contains(output.String(), "install interrupted")) {
					t.Fatalf("exit: %v, output: %s", err, output.String())
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			store := install.LoadMetadataOrNew(skills)
			ignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(ignore), "skills/.metadata.json") {
				t.Error("missing metadata ignore rule")
			}
			for _, name := range names[:3] {
				if store.Get(name) == nil || !strings.Contains(string(ignore), "skills/"+name+"/") {
					t.Errorf("missing record or ignore rule for %s", name)
				}
			}
			// SIGPIPE may arrive after the fourth copy starts.
			if _, err := os.Stat(filepath.Join(skills, "four")); reader == nil && !os.IsNotExist(err) {
				t.Fatalf("four: %v", err)
			}
			sb.RunCLIInDir(root, "install", "-p", "--json").AssertSuccess(t)
			if install.LoadMetadataOrNew(skills).Get("four") == nil {
				t.Error("missing fourth record after retry")
			}
		})
	}
}
