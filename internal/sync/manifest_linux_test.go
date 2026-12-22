package sync

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
)

func TestWriteManifest_PartialWritePreservesOwnership(t *testing.T) {
	const targetEnv = "SKILLSHARE_TEST_MANIFEST_TARGET"
	if dir := os.Getenv(targetEnv); dir != "" {
		m, err := ReadManifest(dir)
		if err != nil {
			t.Fatal(err)
		}
		m.Managed["beta"] = strings.Repeat("b", 64)

		// Limit only the child so the write succeeds for a prefix, then fails.
		signal.Ignore(syscall.SIGXFSZ)
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 128, Max: 128}); err != nil {
			t.Fatal(err)
		}
		if err := WriteManifest(dir, m); !errors.Is(err, syscall.EFBIG) {
			t.Fatalf("expected file size limit error, got %v", err)
		}
		return
	}

	dir := t.TempDir()
	checksum := strings.Repeat("a", 64)
	if err := WriteManifest(dir, &Manifest{Managed: map[string]string{"alpha": checksum}}); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestWriteManifest_PartialWritePreservesOwnership$")
	cmd.Env = append(os.Environ(), targetEnv+"="+dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("limited writer: %v\n%s", err, out)
	}

	m, err := ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m.Managed["alpha"] != checksum {
		t.Fatalf("partial write lost alpha's ownership record: managed = %v", m.Managed)
	}
}
