//go:build (darwin || linux) && !online

package integration

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"skillshare/internal/testutil"
)

const backgroundQuery = "\x1b]11;?"

// runInTerminal runs the CLI as the session leader of a fresh pseudo-terminal
// that is its stdin, stdout and stderr. When reply is set, the terminal sends
// it once the CLI asks for the cursor position; otherwise it never answers.
func runInTerminal(t *testing.T, sb *testutil.Sandbox, reply string, env map[string]string, args ...string) (string, time.Duration) {
	t.Helper()
	return runInTerminalOn(t, sb, "\x1b[6n", reply, env, args...)
}

func runInTerminalOn(t *testing.T, sb *testutil.Sandbox, prompt, reply string, env map[string]string, args ...string) (string, time.Duration) {
	t.Helper()
	master, slave := openPTY(t)
	defer master.Close()
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: 24, Col: 100}); err != nil {
		slave.Close()
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, sb.BinaryPath, args...)
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + sb.Home,
		"SKILLSHARE_CONFIG=" + sb.ConfigPath,
		"TERM=xterm-256color",
		"SKILLSHARE_AUTO_UPDATE_CHECK=false",
	}
	for k, v := range sb.MachineEnv() {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}

	var out bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		answered := false
		for {
			k, err := master.Read(buf)
			out.Write(buf[:k])
			if reply != "" && !answered && bytes.Contains(out.Bytes(), []byte(prompt)) {
				answered = true
				master.WriteString(reply) //nolint:errcheck
			}
			if err != nil {
				return
			}
		}
	}()

	start := time.Now()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	slave.Close()
	cmd.Wait() //nolint:errcheck
	elapsed := time.Since(start)
	<-done
	return out.String(), elapsed
}

// A terminal that a script opens without a display never answers. An
// explicit theme must keep the CLI from asking it anything (issue #1321).
func TestThemeProbe_ExplicitThemeSkipsTerminalQuery(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	out, _ := runInTerminal(t, sb, "", map[string]string{"SKILLSHARE_THEME": "dark"}, "version")

	if strings.Contains(out, backgroundQuery) {
		t.Errorf("background color query sent despite SKILLSHARE_THEME=dark:\n%q", out)
	}
}

func TestThemeProbe_SilentTerminalGivesUpQuickly(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	_, elapsed := runInTerminal(t, sb, "", nil, "version")

	if elapsed > 2*time.Second {
		t.Errorf("version took %v in a terminal that never answers", elapsed)
	}
}

func TestThemeProbe_DetectsLightBackground(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	out, _ := runInTerminal(t, sb, "\x1b]11;rgb:ffff/ffff/ffff\x1b\\\x1b[1;1R", nil, "doctor", "--json")

	var theme doctorJSONCheck
	if i := strings.Index(out, "{"); i >= 0 {
		for _, c := range parseDoctorJSON(t, out[i:]).Checks {
			if c.Name == "theme" {
				theme = c
			}
		}
	}
	if !strings.Contains(theme.Message, "light (auto-detected") {
		t.Errorf("theme check = %q, want light auto-detected\nraw output:\n%q", theme.Message, out)
	}
}

// screen and tmux may pass the question to another terminal and answer late,
// so they are not asked, as termenv did not ask them.
func TestThemeProbe_MultiplexerIsNotAsked(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	out, _ := runInTerminal(t, sb, "", map[string]string{"TERM": "tmux-256color"}, "version")

	if strings.Contains(out, backgroundQuery) {
		t.Errorf("background color query sent under tmux:\n%q", out)
	}
}
