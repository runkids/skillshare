package install

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// ErrInterrupted ends a batch that a signal stopped after its records were saved.
var ErrInterrupted = errors.New("install interrupted; run it again to finish")

// ErrStopping ends a batch whose process is shutting down.
// The dashboard translates this text and ErrNotAttempted's (ui/src/lib/batchStop.ts).
var ErrStopping = errors.New("skillshare is shutting down")

// ErrNotAttempted marks an item a stopped batch never started, as opposed to
// one that was copied but whose record could not be saved.
var ErrNotAttempted = errors.New("not attempted")

// NotAttempted is the error of an item left out because its batch ended with cause.
func NotAttempted(cause error) error {
	return fmt.Errorf("%w: %w", ErrNotAttempted, cause)
}

// exitProcess is os.Exit, replaced in tests.
var exitProcess = os.Exit

// configStop says why a config install must stop: its records could not be
// saved, or a signal arrived while they were still unsaved.
type configStop struct {
	saveErr error
	stopped bool           // the process is shutting down
	halted  bool           // a skill was left out because of it
	held    chan os.Signal // the signal caught by the latest hold
	release func()         // ends the current hold; nil without one
	// saveNow saves the pending records when a second signal ends the process.
	// It runs beside the copy in progress. Without it that signal acts as before.
	saveNow func()
}

// hold catches any unignored interrupt, SIGTERM or hangup. Only the first is
// held: a second one ends the process, after saveNow when there is one.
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
		// seen gets the same signals as held, which must keep the first one.
		seen := make(chan os.Signal, 2)
		signal.Notify(seen, signals...)
		end := func() { signal.Stop(seen); signal.Stop(held) }
		released := make(chan struct{})
		release = func() { end(); close(released) }
		go s.watch(seen, released, end)
	}
	s.held, s.release = held, func() { release(); signal.Stop(pipe) }
}

// watch acts on the signals of one hold. They are in seen before released closes.
func (s *configStop) watch(seen <-chan os.Signal, released <-chan struct{}, end func()) {
	select {
	case <-seen:
	case <-released:
		if len(seen) == 0 {
			return
		}
		<-seen // the first one, which landed during the release
	}
	fmt.Fprintln(os.Stderr, "\nStopping after the current skill...")
	if s.saveNow == nil {
		end()
		return
	}
	select {
	case sig := <-seen:
		s.saveNow()
		exitProcess(signalExitCode(sig))
	case <-released:
		if len(seen) > 0 { // it arrived before the release; all is saved
			exitProcess(signalExitCode(<-seen))
		}
	}
}

// signalExitCode is the code a shell reports for a process sig ended.
func signalExitCode(sig os.Signal) int {
	if n, ok := sig.(syscall.Signal); ok {
		return 128 + int(n)
	}
	return 1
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
		return ErrInterrupted
	}
	if s.stopped {
		return ErrStopping
	}
	return nil
}
