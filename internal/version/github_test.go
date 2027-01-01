package version

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchGitHubLatestVersionReadsTheReleaseRedirect(t *testing.T) {
	tests := []struct {
		name     string
		location string
		want     string
	}{
		{name: "release", location: "https://github.com/runkids/skillshare/releases/tag/v0.39.0", want: "0.39.0"},
		{name: "no release", location: "https://github.com/runkids/skillshare/releases"},
		{name: "not a version", location: "https://github.com/runkids/skillshare/releases/tag/vnext"},
		{name: "no redirect"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.location != "" {
					w.Header().Set("Location", tt.location)
					w.WriteHeader(http.StatusFound)
				}
			}))
			defer srv.Close()
			old := latestReleaseURL
			latestReleaseURL = srv.URL
			t.Cleanup(func() { latestReleaseURL = old })

			got, err := FetchGitHubLatestVersion(time.Second)
			if got != tt.want || (err == nil) != (tt.want != "") {
				t.Fatalf("FetchGitHubLatestVersion() = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}
