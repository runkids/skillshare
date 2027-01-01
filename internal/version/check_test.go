package version

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name string
		v1   string
		v2   string
		want bool
	}{
		{name: "older major", v1: "1.0.0", v2: "2.0.0", want: true},
		{name: "older patch", v1: "1.0.0", v2: "1.0.1", want: true},
		{name: "equal", v1: "1.0.0", v2: "1.0.0", want: false},
		{name: "newer", v1: "1.0.1", v2: "1.0.0", want: false},
		{name: "missing patch treated as zero", v1: "1.0", v2: "1.0.1", want: true},
		{name: "current version v prefix", v1: "v1.0.0", v2: "1.0.1", want: true},
		{name: "latest version v prefix", v1: "1.0.0", v2: "v1.0.1", want: true},
		{name: "dev build skipped", v1: "dev", v2: "9.9.9", want: false},
		{name: "empty build skipped", v1: "", v2: "9.9.9", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := compareVersions(tt.v1, tt.v2)
			if err != nil {
				t.Fatalf("compareVersions(%q, %q) returned error: %v", tt.v1, tt.v2, err)
			}
			if got != tt.want {
				t.Fatalf("compareVersions(%q, %q) = %v, want %v", tt.v1, tt.v2, got, tt.want)
			}
		})
	}
}

func TestCompareVersionsRejectsNonNumericSegments(t *testing.T) {
	tests := []struct {
		name string
		v1   string
		v2   string
		want string
	}{
		{name: "current version segment", v1: "1.0.abc", v2: "1.0.0", want: `non-numeric version segment "abc" in "1.0.abc"`},
		{name: "latest version segment", v1: "1.0.0", v2: "1.0.beta", want: `non-numeric version segment "beta" in "1.0.beta"`},
		{name: "pre-release segment", v1: "1.2.3-beta", v2: "1.2.3", want: `non-numeric version segment "3-beta" in "1.2.3-beta"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compareVersions(tt.v1, tt.v2)
			if err == nil {
				t.Fatalf("compareVersions(%q, %q) returned nil error", tt.v1, tt.v2)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("compareVersions(%q, %q) error = %q, want to contain %q", tt.v1, tt.v2, err, tt.want)
			}
		})
	}
}

func TestCheckRejectsMalformedCurrentVersionBeforeCacheHandling(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	if err := saveCache(&Cache{
		LastChecked:   time.Now().Add(checkInterval),
		LatestVersion: "9.9.9",
	}); err != nil {
		t.Fatalf("save cache: %v", err)
	}

	if result := Check("1.0.abc", InstallDirect); result != nil {
		t.Fatalf("Check returned %#v, want nil", result)
	}

	if got := GetCachedVersion(); got != "9.9.9" {
		t.Fatalf("cached version = %q, want %q", got, "9.9.9")
	}
}

func TestCheckAcceptsCurrentVersionWithVPrefix(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	if err := saveCache(&Cache{
		LastChecked:   time.Now().Add(checkInterval),
		LatestVersion: "1.0.1",
	}); err != nil {
		t.Fatalf("save cache: %v", err)
	}

	result := Check("v1.0.0", InstallDirect)
	if result == nil {
		t.Fatal("Check returned nil, want update result")
	}
	if !result.UpdateAvailable {
		t.Fatalf("UpdateAvailable = false, want true")
	}
	if result.CurrentVersion != "v1.0.0" || result.LatestVersion != "1.0.1" {
		t.Fatalf("result = %#v, want current v1.0.0 latest 1.0.1", result)
	}
}

func TestCheckRespectsFreshCacheWhenUpToDate(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = w.Write([]byte(`{"info": {"version": "1.2.3"}}`))
	}))
	defer srv.Close()
	old := pypiJSONURL
	pypiJSONURL = srv.URL
	t.Cleanup(func() { pypiJSONURL = old })

	if res := Check("1.2.3", InstallPip); res != nil {
		t.Fatalf("first Check = %#v, want nil", res)
	}
	if res := Check("1.2.3", InstallPip); res != nil {
		t.Fatalf("second Check = %#v, want nil", res)
	}
	if hits != 1 {
		t.Fatalf("remote fetched %d times within checkInterval, want 1", hits)
	}
}

func TestCheckClearsStaleCacheWhenCurrentIsNewer(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	if err := saveCache(&Cache{
		LastChecked:   time.Now(),
		LatestVersion: "1.2.0",
	}); err != nil {
		t.Fatalf("save cache: %v", err)
	}

	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = w.Write([]byte(`{"info": {"version": "1.3.0"}}`))
	}))
	defer srv.Close()
	old := pypiJSONURL
	pypiJSONURL = srv.URL
	t.Cleanup(func() { pypiJSONURL = old })

	res := Check("1.2.3", InstallPip)
	if hits != 1 {
		t.Fatalf("remote fetched %d times after manual upgrade, want 1", hits)
	}
	if res == nil || !res.UpdateAvailable || res.LatestVersion != "1.3.0" {
		t.Fatalf("Check = %#v, want update to 1.3.0", res)
	}
}

func TestCheckGivesUpSoonAndCountsTheFailure(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		<-r.Context().Done() // never answers, like a firewall that drops packets
	}))
	defer srv.Close()
	old := pypiJSONURL
	pypiJSONURL = srv.URL
	t.Cleanup(func() { pypiJSONURL = old })

	start := time.Now()
	for range 2 {
		if res := Check("1.2.3", InstallPip); res != nil {
			t.Fatalf("Check = %#v, want nil", res)
		}
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("remote fetched %d times within checkInterval, want 1", got)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("Check waited %s for a server that never answers", took)
	}
}

func TestCheckKeepsKnownVersionWhenFetchFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	if err := saveCache(&Cache{
		LastChecked:   time.Now().Add(-2 * checkInterval),
		LatestVersion: "1.3.0",
	}); err != nil {
		t.Fatalf("save cache: %v", err)
	}

	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	old := pypiJSONURL
	pypiJSONURL = srv.URL
	t.Cleanup(func() { pypiJSONURL = old })

	for range 2 {
		if res := Check("1.2.3", InstallPip); res == nil || res.LatestVersion != "1.3.0" {
			t.Fatalf("Check = %#v, want the known update to 1.3.0", res)
		}
	}
	if hits != 1 {
		t.Fatalf("remote fetched %d times within checkInterval, want 1", hits)
	}
}

// The dashboard's Update now asks Check after a manual check found the update.
func TestCheckNowReplacesFailedCheck(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	online := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !online {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"info": {"version": "1.3.0"}}`))
	}))
	defer srv.Close()
	old := pypiJSONURL
	pypiJSONURL = srv.URL
	t.Cleanup(func() { pypiJSONURL = old })

	if res, failed := CheckWithStatus("1.2.3", InstallPip); res != nil || !failed {
		t.Fatalf("offline check = %#v, %v; want a failed check", res, failed)
	}
	online = true
	if _, err := CheckNow("1.2.3", InstallPip); err != nil {
		t.Fatalf("CheckNow: %v", err)
	}
	if res, failed := CheckWithStatus("1.2.3", InstallPip); res == nil || res.LatestVersion != "1.3.0" || failed {
		t.Fatalf("check = %#v, %v; want the update CheckNow found", res, failed)
	}
}

func TestCheckReportsAFailureItCannotSave(t *testing.T) {
	file := filepath.Join(t.TempDir(), "cache")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CACHE_HOME", file) // a file, so nothing can be saved below it
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	old := pypiJSONURL
	pypiJSONURL = srv.URL
	t.Cleanup(func() { pypiJSONURL = old })

	if res, failed := CheckWithStatus("1.2.3", InstallPip); res != nil || !failed {
		t.Fatalf("check = %#v, %v; want a failed check", res, failed)
	}
}
