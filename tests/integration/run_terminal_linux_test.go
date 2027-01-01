//go:build !online

package integration

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// Skillshare asks a terminal for its background color. run must not: a late answer would be
// typed into the Agent it starts. Even a package variable that builds a style asks.
func TestRun_SendsNothingToTheTerminalBeforeTheAgent(t *testing.T) {
	sb, env := runSandbox(t)
	onTerminal := func(args ...string) string {
		master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
		if err != nil {
			t.Skipf("no pseudo-terminal: %v", err)
		}
		defer master.Close()
		if err := unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0); err != nil {
			t.Fatal(err)
		}
		n, err := unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPTN)
		if err != nil {
			t.Fatal(err)
		}
		tty, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|syscall.O_NOCTTY, 0)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(sb.BinaryPath, args...)
		cmd.Env = append(os.Environ(), "HOME="+sb.Home, "SKILLSHARE_CONFIG="+sb.ConfigPath, "TERM=xterm-256color", "CI=", "NO_COLOR=", "SKILLSHARE_THEME=")
		for name, value := range env {
			cmd.Env = append(cmd.Env, name+"="+value)
		}
		cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		tty.Close()
		var out bytes.Buffer
		out.ReadFrom(master) //nolint:errcheck // ends with EIO when the program closes the terminal
		cmd.Wait()           //nolint:errcheck // the fake Agent exits with 7
		return out.String()
	}
	if out := onTerminal("run"); !strings.Contains(out, "\x1b]11;?") {
		t.Fatalf("the list did not ask for the background, so this test proves nothing: %q", out)
	}
	if out := onTerminal("run", "claude"); !strings.HasPrefix(out, "dir=[") {
		t.Errorf("the terminal got %q before the Agent started", out)
	}
}
