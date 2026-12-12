//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package theme

import (
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/muesli/termenv"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// probeBackgroundWithTimeout asks the terminal for its background color and,
// like termenv, falls back to the COLORFGBG variable when it gets no answer.
// It returns ("", false) when neither gives a color.
func probeBackgroundWithTimeout(timeout time.Duration) (Mode, bool) {
	// Like termenv, do not ask screen or tmux: they may pass the question to
	// another terminal and answer it after the wait is over.
	if t := os.Getenv("TERM"); !strings.HasPrefix(t, "screen") && !strings.HasPrefix(t, "tmux") {
		if mode, ok := queryBackground(timeout); ok {
			return mode, true
		}
	}
	return colorFGBGMode(os.Getenv("COLORFGBG"))
}

// queryBackground sends the OSC 11 query and waits up to timeout.
//
// The query is followed by a cursor position request (CSI 6n), which
// terminals answer even when they ignore OSC 11, so such a terminal is
// recognised as soon as that answer arrives. Nothing keeps reading the
// terminal after this returns, and its settings are restored first.
func queryBackground(timeout time.Duration) (Mode, bool) {
	fd := int(os.Stdout.Fd())
	// A background job that touches the terminal is stopped by SIGTTOU.
	if pgrp, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP); err != nil || pgrp != unix.Getpgrp() {
		return "", false
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", false
	}
	defer term.Restore(fd, state) //nolint:errcheck

	if _, err := unix.Write(fd, []byte("\x1b]11;?\x1b\\\x1b[6n")); err != nil {
		return "", false
	}
	reply, ok := readUntilCursorReport(fd, time.Now().Add(timeout))
	if !ok {
		return "", false
	}
	return parseBackgroundReply(reply)
}

// readUntilCursorReport reads from fd until a cursor position report
// (ESC [ row ; col R) arrives or the deadline passes.
func readUntilCursorReport(fd int, deadline time.Time) ([]byte, bool) {
	var reply []byte
	buf := make([]byte, 64)
	for len(reply) < 512 {
		wait := time.Until(deadline)
		if wait <= 0 {
			return nil, false
		}
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, int(wait.Milliseconds())+1)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		// Without POLLIN (POLLNVAL for /dev/tty on macOS, for one), the
		// read below would block past the deadline.
		if err != nil || n == 0 || fds[0].Revents&unix.POLLIN == 0 {
			return nil, false
		}
		n, err = unix.Read(fd, buf)
		if errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) {
			continue
		}
		if err != nil || n == 0 {
			return nil, false
		}
		reply = append(reply, buf[:n]...)
		if cursorReportRE.Match(reply) {
			return reply, true
		}
	}
	return nil, false
}

var (
	// cursorReportRE matches a cursor position report: ESC [ row ; col R.
	cursorReportRE = regexp.MustCompile(`\x1b\[\d+;\d+R`)
	// backgroundReplyRE matches an OSC 11 answer such as
	// ESC ] 11 ; rgb:1e1e/1e1e/1e1e BEL, ended by BEL or ESC \.
	backgroundReplyRE = regexp.MustCompile(`\x1b\]11;rgb:([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})[\x07\x1b]`)
)

// parseBackgroundReply reads the color from an OSC 11 answer. Like termenv,
// a color whose HSL lightness is below one half counts as dark.
func parseBackgroundReply(reply []byte) (Mode, bool) {
	m := backgroundReplyRE.FindSubmatch(reply)
	if m == nil {
		return "", false
	}
	var rgb [3]float64
	for k, p := range m[1:] {
		v, _ := strconv.ParseUint(string(p), 16, 16)
		rgb[k] = float64(v) / float64(uint64(1)<<(4*len(p))-1)
	}
	lightness := (max(rgb[0], rgb[1], rgb[2]) + min(rgb[0], rgb[1], rgb[2])) / 2
	if lightness < 0.5 {
		return ModeDark, true
	}
	return ModeLight, true
}

// colorFGBGMode reads the background from COLORFGBG ("fg;bg" or
// "fg;default;bg"), an ANSI color index, as termenv does.
func colorFGBGMode(v string) (Mode, bool) {
	i := strings.LastIndexByte(v, ';')
	if i < 0 {
		return "", false
	}
	n, err := strconv.Atoi(v[i+1:])
	if err != nil || n < 0 || n > 255 {
		return "", false
	}
	if _, _, l := termenv.ConvertToRGB(termenv.ANSIColor(n)).Hsl(); l < 0.5 {
		return ModeDark, true
	}
	return ModeLight, true
}
