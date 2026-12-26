//go:build !online

package integration

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/testutil"
)

func TestUI_NoConfig_ReturnsInitError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("ui", "--no-open")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "run 'skillshare init' first")
}

func TestUI_SourceMissing_ReturnsInitError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	missingSource := filepath.Join(sb.Root, "missing-source")
	sb.WriteConfig(`source: ` + missingSource + `
targets: {}
`)

	result := sb.RunCLI("ui", "--no-open")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "global source directory not found")
	result.AssertAnyOutputContains(t, "mkdir -p "+missingSource)
}

func TestUI_ClearCache(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create a fake UI cache to clear
	cacheDir := filepath.Join(sb.Root, ".cache", "skillshare", "ui", "0.99.0")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(cacheDir, "index.html"), []byte("<html>"), 0644)

	// Set XDG_CACHE_HOME so the binary uses our sandbox cache
	sb.SetEnv("XDG_CACHE_HOME", filepath.Join(sb.Root, ".cache"))

	result := sb.RunCLI("ui", "--clear-cache")

	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "UI cache cleared")

	// Verify cache directory was removed
	if _, err := os.Stat(filepath.Join(sb.Root, ".cache", "skillshare", "ui")); !os.IsNotExist(err) {
		t.Error("expected UI cache directory to be removed after --clear-cache")
	}
}

func TestUI_BasePathFlag_MissingValue(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("ui", "--base-path")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--base-path requires a value")
}

func TestUI_BasePathShortFlag_MissingValue(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("ui", "-b")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--base-path requires a value")
}

func TestUI_BasePathEnvVar(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// With env var but no config — should fail on missing config, not on unknown flag
	sb.SetEnv("SKILLSHARE_UI_BASE_PATH", "/myapp")
	result := sb.RunCLI("ui", "--no-open")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "run 'skillshare init' first")
	result.AssertOutputNotContains(t, "unknown flag")
}

func TestUI_PortFlag_Validation(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"zero", []string{"ui", "--no-open", "--port", "0"}, "--port must be a number between 1 and 65535"},
		{"negative", []string{"ui", "--no-open", "--port", "-1"}, "--port must be a number between 1 and 65535"},
		{"too-high", []string{"ui", "--no-open", "--port", "65536"}, "--port must be a number between 1 and 65535"},
		{"non-numeric", []string{"ui", "--no-open", "--port", "abc"}, "--port must be a number between 1 and 65535"},
		{"signed-plus", []string{"ui", "--no-open", "--port", "+8080"}, "--port must be a number between 1 and 65535"},
		{"empty-value", []string{"ui", "--no-open", "--port", ""}, "--port requires a value"},
		{"missing-value", []string{"ui", "--no-open", "--port"}, "--port requires a value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			cmd := exec.CommandContext(ctx, sb.BinaryPath, tc.args...)
			cmd.Env = append(os.Environ(),
				"HOME="+sb.Home,
				"SKILLSHARE_CONFIG="+sb.ConfigPath,
			)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err := cmd.Run()
			combined := stdout.String() + stderr.String()
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				t.Fatalf("command timed out (server started instead of rejecting port): output=%q", combined)
			}
			if err == nil {
				t.Fatalf("expected non-zero exit for %v, got success: output=%q", tc.args, combined)
			}
			if !strings.Contains(combined, tc.want) {
				t.Fatalf("expected output to contain %q, got %q", tc.want, combined)
			}
			if strings.Contains(combined, "Skillshare UI running") {
				t.Fatalf("unexpected server startup output: %q", combined)
			}
		})
	}
}

func TestUI_PortFlag_ValidPortReachesConfigCheck(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("ui", "--no-open", "--port", "8080")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "run 'skillshare init' first")
}
