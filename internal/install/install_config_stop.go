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
	halted  bool           // a skill was left out because of it
	held    chan os.Signal // the signal caught by the latest hold
	release func()         // ends the current hold; nil without one
}

// hold catches any unignored interrupt, SIGTERM or hangup. Only the first is
// held: the signals then act as before, so a second one ends the process.
// SIGKILL and power loss cannot be caught and leave pending records unsaved.
func (s *configStop) hold() {
	if s.release != nil {
		return
	}
	var signals []os.Signal
	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(sig) { // nohup, trap ''
			signals = append(signals, sig)
		}
	}
	// A closed progress pipe would end the process at the next write, so absorb
	// it until the batch is saved. It is no stop request: in the dashboard, any
	// browser connection that closes early raises the same signal.
	pipe := make(chan os.Signal, 1)
	signal.Notify(pipe, syscall.SIGPIPE)
	held := make(chan os.Signal, 1)
	release := func() {}
	if len(signals) > 0 { // Notify without signals would catch all of them
		signal.Notify(held, signals...)
		// ctx ends on the first signal; held keeps one that lands during release.
		ctx, stop := signal.NotifyContext(context.Background(), signals...)
		release = func() { stop(); signal.Stop(held) }
		context.AfterFunc(ctx, func() {
			release()
			if len(held) > 0 {
				fmt.Fprintln(os.Stderr, "\nStopping after the current skill...")
			}
		})
	}
	s.held, s.release = held, func() { release(); signal.Stop(pipe) }
}

func (s *configStop) unhold() {
	if s.release != nil {
		s.release()
		s.release = nil
	}
}

// halt reports whether to leave out the skills that remain.
func (s *configStop) halt() bool {
	s.halted = s.halted || s.err() != nil
	return s.halted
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
