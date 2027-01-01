package plugin

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"

	"skillshare/internal/gitenv"
	"skillshare/internal/opencode"
)

// openCodeServerWait bounds how long an OpenCode server may take to say where it listens, and
// to exit once it is told to.
const openCodeServerWait = 15 * time.Second

// updateOpenCode runs `opencode plugin update` for a target. OpenCode 2 sends the command to
// one shared background server, which keeps the folder it was started with. An account's
// update would miss the account's plugins there, or start the server on the account's folder
// for every later opencode. So an account gets a server of its own, which also lives long
// enough to load the plugins; --standalone starts a new one for each try.
func (s *Service) updateOpenCode(ctx context.Context, target, id string) error {
	update := func() error {
		_, err := s.run(ctx, target, "plugin", "update", id)
		return err
	}
	if account, ok := s.account(target); ok {
		bin := account.CLI
		if bin == "" {
			bin = opencode.FindCLI()
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		// The server answers anyone on this machine who has the password.
		password := rand.Text()
		env := append(account.env(), "OPENCODE_SERVER_PASSWORD="+password, "OPENCODE_PASSWORD="+password)
		url, stop, err := startOpenCodeServer(ctx, home, env, bin)
		if err != nil {
			return err
		}
		defer stop()
		update = func() error {
			_, err := runCommand(ctx, home, env, bin, "plugin", "update", "--server", url, id)
			return err
		}
	}
	return retryOpenCodeLoad(ctx, update)
}

// startOpenCodeServer starts `opencode serve --stdio`, which prints its address as JSON and
// exits when its input closes, so it never outlives skillshare.
func startOpenCodeServer(ctx context.Context, dir string, env []string, bin string) (url string, stop func(), err error) {
	failed := agentError{key: "plugins.error.commandFailed", message: fmt.Sprintf("%s command failed; open the native client to resolve authentication, trust, or configuration", bin)}
	ctx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctx, bin, "serve", "--stdio", "--port", "0")
	cmd.Dir = dir
	cmd.Env = append(gitenv.Environ(), env...)
	cmd.WaitDelay = 2 * time.Second
	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return "", nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return "", nil, err
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return "", nil, failed
	}
	stop = func() {
		stdin.Close()
		kill := time.AfterFunc(openCodeServerWait, cancel)
		cmd.Wait() // it was told to exit; the update's own result is what counts
		kill.Stop()
		cancel()
	}
	timeout := time.AfterFunc(openCodeServerWait, cancel)
	defer timeout.Stop()
	var ready struct {
		URL string `json:"url"`
	}
	line, _ := bufio.NewReader(stdout).ReadBytes('\n')
	if json.Unmarshal(line, &ready) != nil || ready.URL == "" {
		stop()
		return "", nil, failed
	}
	return ready.URL, stop, nil
}
