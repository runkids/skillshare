//go:build !windows

package install

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMetadataBatch_InterruptFinishesCurrentSkillAndSavesCompletedRecords(t *testing.T) {
	t.Run("first copy", func(t *testing.T) { interruptBatchCopy(t, 0) })
	t.Run("after a flush", func(t *testing.T) { interruptBatchCopy(t, maxPendingRecords+1) })
}

func interruptBatchCopy(t *testing.T, interruptIdx int) {
	total := maxPendingRecords + 3
	srcRoot := t.TempDir()
	skills := make([]SkillInfo, total)
	for i := range total {
		name := fmt.Sprintf("skill-%03d", i)
		dir := filepath.Join(srcRoot, name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# "+name+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
		skills[i] = SkillInfo{Name: name, Path: name}
	}

	// Block the selected copy until SIGINT arrives.
	pipe := filepath.Join(srcRoot, skills[interruptIdx].Path, "asset")
	if err := syscall.Mkfifo(pipe, 0600); err != nil {
		t.Fatal(err)
	}

	discovery := &DiscoveryResult{
		RepoPath: srcRoot,
		Skills:   skills,
		Source:   &Source{Type: SourceTypeLocalPath, Path: srcRoot},
	}
	sourceDir := t.TempDir()
	done := make(chan error, 1)
	installed := 0
	go func() {
		batch := NewMetadataBatch(sourceDir, MetadataBatchOptions{CatchSignals: true})
		opts := batch.InstallOptions(InstallOptions{SourceDir: sourceDir, SkipAudit: true})
		for _, skill := range skills {
			if batch.Halted() {
				break
			}
			if _, err := InstallFromDiscovery(discovery, skill, filepath.Join(sourceDir, skill.Name), opts); err != nil {
				_ = batch.Close()
				done <- err
				return
			}
			installed++
			_ = batch.FlushIfFull()
		}
		done <- batch.Close()
	}()

	signalDuringCopy(t, pipe, syscall.SIGINT, done)
	err := <-done
	if err == nil || !strings.Contains(err.Error(), "install interrupted") {
		t.Fatalf("expected interrupt error, got: %v", err)
	}
	wantCompleted := interruptIdx + 1
	if installed != wantCompleted {
		t.Fatalf("installed = %d, want %d", installed, wantCompleted)
	}
	store := LoadMetadataOrNew(sourceDir)
	if len(store.Entries) != wantCompleted {
		t.Fatalf("saved metadata entries = %d, want %d", len(store.Entries), wantCompleted)
	}
	// The remaining skill after the interrupted one was never copied.
	if _, err := os.Stat(filepath.Join(sourceDir, skills[total-1].Name)); !os.IsNotExist(err) {
		t.Fatalf("expected trailing skill not to be installed, stat err=%v", err)
	}
}

// The second signal ends the process at once, but keeps the finished skills.
func TestMetadataBatch_SecondSignalSavesFinishedSkills(t *testing.T) {
	setSaveInterval(t, time.Hour)
	srcRoot, sourceDir := t.TempDir(), t.TempDir()
	skills := []SkillInfo{{Name: "one", Path: "one"}, {Name: "two", Path: "two"}}
	for _, skill := range skills {
		writeSkillAt(t, srcRoot, skill.Path, skill.Name)
	}
	pipe := filepath.Join(srcRoot, "two", "asset")
	if err := syscall.Mkfifo(pipe, 0600); err != nil {
		t.Fatal(err)
	}
	discovery := &DiscoveryResult{RepoPath: srcRoot, Skills: skills, Source: &Source{Type: SourceTypeLocalPath, Path: srcRoot}}
	exited := make(chan int, 1)
	exitProcess = func(code int) { exited <- code }
	defer func() { exitProcess = os.Exit }()

	batch := NewMetadataBatch(sourceDir, MetadataBatchOptions{CatchSignals: true})
	done := make(chan error, 1)
	go func() {
		opts := batch.InstallOptions(InstallOptions{SourceDir: sourceDir, SkipAudit: true})
		for _, skill := range skills {
			if _, err := InstallFromDiscovery(discovery, skill, filepath.Join(sourceDir, skill.Name), opts); err != nil {
				_ = batch.Close()
				done <- err
				return
			}
		}
		done <- batch.Close()
	}()

	// Opening the pipe succeeds once the second copy reads it.
	var writer *os.File
	for deadline := time.Now().Add(10 * time.Second); writer == nil; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the second copy never started")
		}
		writer, _ = os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0)
	}
	for range 2 {
		if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	select {
	case code := <-exited:
		if code != 130 {
			t.Errorf("exit code = %d, want 130", code)
		}
	case <-time.After(10 * time.Second):
		t.Error("the second signal did not end the process")
	}
	if store := LoadMetadataOrNew(sourceDir); !store.Has("one") || store.Has("two") {
		t.Errorf("records = %v, want only the finished skill", store.List())
	}
	// A real exit ends here; let the copy finish so the goroutine does.
	batch.mu.Unlock()
	writer.Close()
	<-done
}

// Only a second signal ends the process, also when both landed as the hold ended.
func TestConfigStop_SignalsDuringRelease(t *testing.T) {
	defer func() { exitProcess = os.Exit }()
	for signals, want := range []int{0, 0, 1} {
		for range 100 { // select picks at random
			exits := 0
			exitProcess = func(int) { exits++ }
			seen, released := make(chan os.Signal, 2), make(chan struct{})
			for range signals {
				seen <- syscall.SIGINT
			}
			close(released)
			(&configStop{saveNow: func() {}}).watch(seen, released, func() {})
			if exits != want {
				t.Fatalf("%d signals: exited %d times, want %d", signals, exits, want)
			}
		}
	}
}

// A config install has no saveNow: its second signal ends the process as usual.
func TestConfigStop_SecondSignalWithoutSaveNowEndsTheProcess(t *testing.T) {
	if os.Getenv("SKILLSHARE_TEST_HOLD") != "" {
		(&configStop{}).hold()
		fmt.Println("held")
		time.Sleep(10 * time.Second)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run", "^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), "SKILLSHARE_TEST_HOLD=1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := out.Read(make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { _ = cmd.Wait(); close(ended) }()
	for signals := 0; ; signals++ {
		select {
		case <-ended:
			status, _ := cmd.ProcessState.Sys().(syscall.WaitStatus)
			if signals < 2 || !status.Signaled() {
				t.Errorf("ended with %v after %d signals, want a signal after the second", cmd.ProcessState, signals)
			}
			return
		case <-time.After(50 * time.Millisecond):
			_ = cmd.Process.Signal(syscall.SIGTERM)
		}
	}
}

// A signal between two copies must stop the batch, not end the process.
func TestMetadataBatch_KeepsHoldingSignalsBetweenSaves(t *testing.T) {
	batch := NewMetadataBatch(t.TempDir(), MetadataBatchOptions{CatchSignals: true})
	defer batch.Close()
	if err := batch.beginCopy(); err != nil {
		t.Fatal(err)
	}
	held := batch.stop.held
	batch.queue(filepath.Join(batch.sourceDir, "a"), &SkillMeta{Source: "x"})
	batch.savedAt = time.Time{}
	if err := batch.FlushIfFull(); err != nil || len(batch.writes) != 0 {
		t.Fatalf("save = %v, %d records left", err, len(batch.writes))
	}
	if batch.stop.release == nil || batch.stop.held != held {
		t.Error("the save let go of the signals")
	}
}
