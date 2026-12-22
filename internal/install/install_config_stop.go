package install

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// configStop says why a config install must stop: its records could not be
// saved, or a signal arrived while they were still unsaved.
type configStop struct {
	saveErr error
	held    chan os.Signal // the signal caught by the latest hold
	release func()         // ends the latest hold; nil before the first
}

// hold catches an interrupt, SIGTERM or hangup until release. Only the first is
// held: the signals then act as before, so a second one ends the process.
// SIGKILL and power loss cannot be caught and leave pending records unsaved.
func (s *configStop) hold() {
	signals := []os.Signal{os.Interrupt, syscall.SIGTERM}
	if !signal.Ignored(syscall.SIGHUP) { // nohup
		signals = append(signals, syscall.SIGHUP)
	}
	held := make(chan os.Signal, 1)
	// A closed progress pipe can signal on every write. Record it as a
	// stop request, but keep catching repeated writes until the batch is saved.
	signal.Notify(held, append(signals, syscall.SIGPIPE)...)
	// ctx ends on the first signal; held keeps one that lands during release.
	ctx, stop := signal.NotifyContext(context.Background(), signals...)
	release := func() { stop(); signal.Stop(held) }
	context.AfterFunc(ctx, release)
	s.held, s.release = held, release
}

func (s *configStop) unhold() {
	if s.release != nil {
		s.release()
	}
}

func (s *configStop) err() error {
	if s.saveErr != nil {
		return fmt.Errorf("failed to save install metadata: %w", s.saveErr)
	}
	if len(s.held) > 0 {
		return fmt.Errorf("install interrupted; run it again to finish")
	}
	return nil
}
