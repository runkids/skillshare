package plugin

import (
	"bytes"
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
	ctx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctx, bin, "serve", "--stdio", "--port", "0")
	cmd.Dir = dir
	cmd.Env = append(append(gitenv.Environ(), "GIT_TERMINAL_PROMPT=0"), env...) // the server runs git for the update
	// As in runCommand: a CLI that is a shim can leave the real one holding its output.
	cmd.WaitDelay = 2 * time.Second
	line := make(chan []byte, 1)
	cmd.Stdout = &lineWriter{line: line}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return "", nil, err
	}
	failed := agentError{key: "plugins.error.commandFailed", message: fmt.Sprintf("%s command failed; open the native client to resolve authentication, trust, or configuration", bin)}
	if err := cmd.Start(); err != nil {
		cancel()
		return "", nil, failed
	}
	exited := make(chan struct{})
	go func() {
		cmd.Wait() // it was told to exit; the update's own result is what counts
		close(exited)
	}()
	stop = func() {
		stdin.Close()
		kill := time.AfterFunc(openCodeServerWait, cancel)
		<-exited
		kill.Stop()
		cancel()
	}
	startCtx, done := context.WithTimeout(ctx, openCodeServerWait)
	defer done()
	var ready struct {
		URL string `json:"url"`
	}
	select {
	case text := <-line:
		if json.Unmarshal(text, &ready) == nil && ready.URL != "" {
			return ready.URL, stop, nil
		}
	case <-exited:
	case <-startCtx.Done():
		failed = agentError{key: "plugins.error.timeout", message: fmt.Sprintf("%s timed out or was cancelled; inspect native status before retrying", bin)}
	}
	cancel()
	stop()
	return "", nil, failed
}

// lineWriter sends the first line written to it and drops the rest, so the writer never blocks.
type lineWriter struct {
	line chan []byte
	text []byte
	sent bool
}

func (w *lineWriter) Write(p []byte) (int, error) {
	if !w.sent {
		w.text = append(w.text, p...)
		if text, _, ok := bytes.Cut(w.text, []byte("\n")); ok {
			w.line <- text
			w.sent = true
		}
	}
	return len(p), nil
}
