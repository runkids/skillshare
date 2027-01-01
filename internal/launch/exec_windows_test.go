package launch

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"skillshare/internal/childproc"
	"skillshare/internal/config"
)

const roleEnv = "LAUNCH_TEST_ROLE"

// TestMain doubles as skillshare ("run <program> <args>") and as the Agent it starts.
func TestMain(m *testing.M) {
	switch os.Getenv(roleEnv) {
	case "run":
		childproc.BindToProcess()
		os.Setenv(roleEnv, "agent")
		program := os.Args[1]
		targets := map[string]config.TargetConfig{"work": {Agent: "claude", ConfigDir: os.Args[2], CLI: program}}
		plan, err := New(targets, "work", os.Args[3:], os.Environ())
		if err == nil {
			err = plan.Exec(os.Environ())
		}
		fmt.Println("error:", err)
		os.Exit(99)
	case "agent":
		agent()
	}
	os.Exit(m.Run())
}

func agent() {
	args := os.Args[1:]
	switch {
	case len(args) == 1 && args[0] == "wait":
		// Takes the Ctrl event itself and ends with a code of its own, as an Agent does.
		got := make(chan struct{})
		stop := syscall.NewCallback(func(uint32) uintptr { close(got); time.Sleep(time.Second); return 1 })
		windows.NewLazySystemDLL("kernel32.dll").NewProc("SetConsoleCtrlHandler").Call(stop, 1)
		fmt.Println("ready")
		<-got
		os.Exit(42)
	case len(args) == 1 && args[0] == "background":
		cmd := exec.Command("ping", "-n", "60", "127.0.0.1")
		if err := cmd.Start(); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println(cmd.Process.Pid)
		os.Exit(0)
	}
	out, _ := json.Marshal(append([]string{os.Getenv("CLAUDE_CONFIG_DIR")}, args...))
	fmt.Println(string(out))
	os.Exit(7)
}

// starter runs this test program as skillshare, starting program.
func starter(program string, args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], append([]string{program, `C:\acct`}, args...)...)
	cmd.Env = append(os.Environ(), roleEnv+"=run")
	return cmd
}

// npmAgent installs this test program the way npm does and returns the batch file.
func npmAgent(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "node_modules", "agent", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "agent.exe"), data, 0o755); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(dir, "agent.cmd")
	body := shimHeader + `"%dp0%\node_modules\agent\bin\agent.exe"   %*` + "\n"
	if err := os.WriteFile(shim, []byte(strings.ReplaceAll(body, "\n", "\r\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	return shim
}

func TestExec_PassesArgumentsAndExitCode(t *testing.T) {
	args := []string{"-p", "two words", "a & echo INJECTED", "a&b", "%OS%", "p %OS% q", "a^b", "wow!", `say "hi"`, `q" & echo INJECTED & "`, "a|b>c", `C:\my dir\`, "", "line1\nline2", "(a)", "中文 é"}
	for _, program := range []string{os.Args[0], npmAgent(t)} {
		t.Run(filepath.Ext(program), func(t *testing.T) {
			cmd := starter(program, args...)
			out, _ := cmd.CombinedOutput()
			var got []string
			if err := json.Unmarshal(out, &got); err != nil || !slices.Equal(got, append([]string{`C:\acct`}, args...)) {
				t.Errorf("the Agent got %s", out)
			}
			if code := cmd.ProcessState.ExitCode(); code != 7 {
				t.Errorf("exit code = %d, want the Agent's 7", code)
			}
		})
	}
}

// A batch file that is not npm's goes through cmd.exe, so what batchArgsError lets through must
// arrive unchanged.
func TestExec_OtherBatchFile(t *testing.T) {
	shim := filepath.Join(t.TempDir(), "agent.cmd")
	body := "@SETLOCAL\r\n@IF EXIST \"%~dp0\\node.exe\" (\r\n  echo no\r\n) ELSE (\r\n  \"" + os.Args[0] + "\" %*\r\n)\r\n"
	if err := os.WriteFile(shim, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"--resume", "fix (this) & that!", "x | y > z ^ w", `C:\my dir\`, ""}
	out, _ := starter(shim, args...).CombinedOutput()
	var got []string
	if err := json.Unmarshal(out, &got); err != nil || !slices.Equal(got[1:], args) {
		t.Errorf("the Agent got %s", out)
	}
	if out, _ := starter(shim, "100%").CombinedOutput(); !strings.Contains(string(out), "batch file") {
		t.Errorf("an argument cmd.exe changes was not refused: %s", out)
	}
}

func TestExec_CtrlEventIsTheAgents(t *testing.T) {
	cmd := starter(os.Args[0], "wait")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	timer := time.AfterFunc(20*time.Second, func() { _ = cmd.Process.Kill() })
	defer timer.Stop()
	if line, _ := bufio.NewReader(out).ReadString('\n'); strings.TrimSpace(line) != "ready" {
		t.Fatalf("the Agent said %q", line)
	}
	// Only Ctrl+Break can be sent to one group; Go reports it and Ctrl+C alike.
	if err := windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(cmd.Process.Pid)); err != nil {
		t.Skip("no console to send the event through:", err)
	}
	_, _ = io.Copy(io.Discard, out)
	_ = cmd.Wait()
	if code := cmd.ProcessState.ExitCode(); code != 42 {
		t.Errorf("exit code = %d, want the 42 the Agent chose after the event", code)
	}
}

func TestExec_BackgroundProcessOutlivesTheAgent(t *testing.T) {
	out, err := starter(os.Args[0], "background").Output()
	pid, parseErr := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || parseErr != nil {
		t.Fatalf("the Agent said %q, %v", out, err)
	}
	time.Sleep(500 * time.Millisecond)
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		t.Fatal("the background process is gone:", err)
	}
	defer windows.CloseHandle(h)
	var code uint32
	if windows.GetExitCodeProcess(h, &code) != nil || code != 259 { // STILL_ACTIVE
		t.Error("the background process stopped with the Agent")
	}
	_ = windows.TerminateProcess(h, 1)
}

func TestApply_IgnoresCaseOfNames(t *testing.T) {
	env := Env{Set: map[string]string{"CLAUDE_CONFIG_DIR": "new"}, Unset: []string{"ANTHROPIC_API_KEY"}}
	got := env.Apply([]string{"Claude_Config_Dir=old", "Anthropic_Api_Key=secret", "Path=x"})
	if want := []string{"Path=x", "CLAUDE_CONFIG_DIR=new"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
