package ui

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/pterm/pterm"
)

type fakeLive struct {
	name string
	log  *[]string
}

func (f fakeLive) pause() func() {
	*f.log = append(*f.log, "pause "+f.name)
	return func() { *f.log = append(*f.log, "resume "+f.name) }
}

func TestWithLivePaused_ClearsInnermostFirstAndRedrawsOutermostFirst(t *testing.T) {
	var log []string
	bar, spinner := fakeLive{"bar", &log}, fakeLive{"spinner", &log}
	registerLive(bar)
	registerLive(spinner)
	defer unregisterLive(bar)
	defer unregisterLive(spinner)

	WithLivePaused(func() { log = append(log, "prompt") })

	want := []string{"pause spinner", "pause bar", "prompt", "resume bar", "resume spinner"}
	if !reflect.DeepEqual(log, want) {
		t.Fatalf("order = %v, want %v", log, want)
	}
}

func TestWithLivePaused_SkipsAStoppedIndicator(t *testing.T) {
	var log []string
	gone := fakeLive{"gone", &log}
	registerLive(gone)
	unregisterLive(gone)

	WithLivePaused(func() { log = append(log, "prompt") })

	if !reflect.DeepEqual(log, []string{"prompt"}) {
		t.Fatalf("log = %v, want only the prompt", log)
	}
}

// written returns what fn writes to ProgressWriter.
func written(fn func()) string {
	r, w, _ := os.Pipe()
	prev := ProgressWriter
	ProgressWriter = w
	fn()
	w.Close()
	ProgressWriter = prev
	buf, _ := io.ReadAll(r)
	return string(buf)
}

func TestProgressBar_PausedBarDoesNotDrawOverThePrompt(t *testing.T) {
	bar := &ProgressBar{total: 10, tty: true}
	var resume func()
	written(func() { resume = bar.pause() })

	got := written(func() {
		bar.Increment()
		bar.UpdateTitle("cloning")
		bar.SetHeader("Updating")
	})
	if strings.Contains(got, "%") || strings.Contains(got, "Updating") {
		t.Fatalf("paused bar drew %q", got)
	}

	if redrawn := written(resume); !strings.Contains(redrawn, "%") {
		t.Fatalf("resume did not redraw the bar: %q", redrawn)
	}
}

// spinnerFile sends ProgressWriter to a file for the test and returns a
// function reading what was written so far. A file, not a pipe: a spinner
// writes more than a pipe holds before it is read.
func spinnerFile(t *testing.T) func() string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "spinner")
	if err != nil {
		t.Fatal(err)
	}
	prev := ProgressWriter
	ProgressWriter = f
	t.Cleanup(func() { ProgressWriter = prev; f.Close() })
	return func() string {
		got, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		return string(got)
	}
}

// Git clone progress updates the text many times a second while the spinner
// animates. Run with -race: pterm's own spinner read its text and frame from
// its goroutine while they were rewritten, and a half-written string crashed
// install.
func TestLiveSpinner_UpdatesTextWhileItAnimates(t *testing.T) {
	read := spinnerFile(t)
	ls := startLiveSpinner("cloning")
	for i := 0; i < 300; i++ {
		ls.UpdateText(fmt.Sprintf("cloning %d%%", i%100))
		time.Sleep(time.Millisecond)
	}
	ls.Stop() //nolint:errcheck
	if !strings.Contains(read(), "cloning 99%") {
		t.Fatalf("last update not drawn: %q", read())
	}
}

func TestLiveSpinner_PausedSpinnerDoesNotDrawOverThePrompt(t *testing.T) {
	read := spinnerFile(t)
	ls := startLiveSpinner("installing")
	defer ls.Stop() //nolint:errcheck
	resume := ls.pause()
	before := read()

	ls.UpdateText("auditing")
	time.Sleep(2 * pterm.DefaultSpinner.Delay)
	if paused := read(); paused != before {
		t.Fatalf("paused spinner drew %q", strings.TrimPrefix(paused, before))
	}
	resume()
	if redrawn := strings.TrimPrefix(read(), before); !strings.Contains(redrawn, "auditing") {
		t.Fatalf("resume did not redraw the spinner: %q", redrawn)
	}
}
