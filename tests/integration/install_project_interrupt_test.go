//go:build !online && !windows

package integration

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projects"
	"skillshare/internal/testutil"
)

func TestInstallProject_FromConfig_Interrupted(t *testing.T) {
	for _, tc := range []struct {
		name                                  string
		sig                                   os.Signal
		repeat, closePipe, ignored, dashboard bool
	}{
		{name: os.Interrupt.String(), sig: os.Interrupt},
		{name: syscall.SIGTERM.String(), sig: syscall.SIGTERM},
		{name: syscall.SIGHUP.String(), sig: syscall.SIGHUP},
		{name: "closed_stdout", closePipe: true},
		{name: "interrupt_then_closed_stdout", sig: os.Interrupt, closePipe: true},
		{name: "ignored_sigint", sig: os.Interrupt, ignored: true},
		{name: "dashboard_hangup", sig: syscall.SIGHUP, dashboard: true},
		{name: "second_interrupt", sig: os.Interrupt, repeat: true},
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
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, sb.BinaryPath, "install", "-p")
			var addr string
			if tc.dashboard {
				ln, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				addr = ln.Addr().String()
				port := ln.Addr().(*net.TCPAddr).Port
				ln.Close()
				cmd = exec.CommandContext(ctx, sb.BinaryPath, "ui", "-p", "--no-open", "--host", "127.0.0.1", "--port", strconv.Itoa(port))
			} else if tc.ignored {
				cmd = exec.CommandContext(ctx, "sh", "-c", `trap '' INT; exec "$@"`, "sh", sb.BinaryPath, "install", "-p")
			}
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "HOME="+sb.Home, "SKILLSHARE_CONFIG="+sb.ConfigPath, "PWD="+root)
			var output bytes.Buffer
			cmd.Stderr = &output
			var reader io.ReadCloser
			if tc.closePipe {
				r, err := cmd.StdoutPipe()
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				reader = r
			} else {
				if !tc.dashboard {
					cmd.Args = append(cmd.Args, "--json")
				}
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
				<-done
			}()
			if tc.dashboard {
				req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+"/api/install/from-config", nil)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Origin", "http://"+addr)
				req.Header.Set("Content-Type", "application/json")
				go func() {
					for {
						resp, err := http.DefaultClient.Do(req)
						if err == nil {
							resp.Body.Close()
							return
						}
						if !errors.Is(err, syscall.ECONNREFUSED) || ctx.Err() != nil {
							return
						}
						time.Sleep(10 * time.Millisecond)
					}
				}()
			}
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
				if tc.sig == nil {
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
					time.Sleep(100 * time.Millisecond)
					if err := cmd.Process.Signal(os.Interrupt); err != nil {
						t.Fatal(err)
					}
					if err := <-done; err == nil || ctx.Err() != nil {
						t.Fatalf("expected interrupted exit, got %v (context: %v)", err, ctx.Err())
					}
					return
				}
				time.Sleep(100 * time.Millisecond)
				if reader != nil {
					reader.Close()
				}
				writer.Close()
				break
			}
			select {
			case err := <-done:
				if tc.dashboard {
					if ctx.Err() != nil {
						t.Fatal("dashboard still running after SIGHUP")
					}
					return
				}
				if tc.ignored {
					if err != nil || install.LoadMetadataOrNew(skills).Get("four") == nil {
						t.Fatalf("ignored SIGINT should allow all four installs, exit: %v, output: %s", err, output.String())
					}
					return
				}
				if reader == nil && (err == nil || !strings.Contains(output.String(), "Stopping after the current skill") || !strings.Contains(output.String(), "install interrupted")) {
					t.Fatalf("exit: %v, output: %s", err, output.String())
				}
			case <-ctx.Done():
				if tc.dashboard {
					t.Fatal("dashboard still running after SIGHUP")
				}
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
		})
	}
}

// The lock has to last until the install is done, not only while it starts.
func TestInstallProject_HoldsTheLockWhileCopying(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	writeSkill(t, root, "alpha", "alpha", "Notes")
	pipe := filepath.Join(root, "alpha", "asset")
	if err := syscall.Mkfifo(pipe, 0600); err != nil {
		t.Fatal(err)
	}
	done := make(chan *testutil.Result, 1)
	go func() { done <- sb.RunCLIInDir(root, "install", "./alpha", "-p", "--json") }()
	// Opening the FIFO succeeds once the copy reads it, and keeps the copy waiting.
	var writer *os.File
	for deadline := time.Now().Add(5 * time.Second); writer == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the install never started to copy")
		}
		writer, _ = os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	release, err := projects.LockConfig(ctx, config.ProjectConfigPath(root))

	if err == nil {
		release()
	}
	writer.Close()
	(<-done).AssertSuccess(t)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("lock during the copy = %v, want it held", err)
	}
}
