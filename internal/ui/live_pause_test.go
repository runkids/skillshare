package ui

import (
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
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
