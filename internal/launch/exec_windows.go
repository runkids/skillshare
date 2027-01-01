package launch

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"

	"skillshare/internal/childproc"
)

// Exec runs the Agent in this terminal and exits with its exit code. Windows cannot replace a
// process, so this one stays until the Agent ends. It returns only when the Agent could not be
// started.
func (p *Plan) Exec(environ []string) error {
	cmd := exec.Command(p.Path, p.Args[1:]...)
	cmd.Args[0] = p.Args[0]
	if isBatch(p.Path) {
		system, err := windows.GetSystemDirectory()
		if err != nil {
			return fmt.Errorf("cannot start %s: %w", p.Path, err)
		}
		cmd = exec.Command(filepath.Join(system, "cmd.exe"))
		cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: batchCommandLine(p.Path, p.Args[1:])}
	}
	cmd.Env = p.Env.Apply(environ)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	// Ctrl+C and closing the window reach every process in the terminal. The Agent decides what
	// they mean; leaving first would take the terminal, or the time to clean up, away from it.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt, syscall.SIGTERM)
	// The Agent stops with this process, but what it leaves running in the background stays, as
	// it does elsewhere: the job main sets up would stop both. An Agent behind a batch file counts
	// as background here, so stopping this process by force leaves it running.
	err := childproc.StartDetached(cmd)
	if err != nil {
		return fmt.Errorf("cannot start %s: %w", p.Path, err)
	}
	childproc.BindChild(cmd.Process.Pid)
	err = cmd.Wait()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return fmt.Errorf("lost track of %s: %w", p.Path, err)
	}
	os.Exit(cmd.ProcessState.ExitCode())
	return nil
}
