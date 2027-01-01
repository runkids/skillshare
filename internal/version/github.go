package version

import (
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"
)

// latestReleaseURL redirects to the latest release's tag page; tests point it
// elsewhere. GitHub's API would answer too, but it allows a network only 60
// requests an hour without a token.
var latestReleaseURL = "https://github.com/" + githubRepo + "/releases/latest"

// BuildDownloadURL constructs download URL from version string
func BuildDownloadURL(version string) (string, error) {
	osName := runtime.GOOS
	archName := runtime.GOARCH

	// Windows uses .zip, others use .tar.gz
	ext := "tar.gz"
	if osName == "windows" {
		ext = "zip"
	}

	// Construct URL directly (avoids needing asset list from API)
	filename := fmt.Sprintf("skillshare_%s_%s_%s.%s", version, osName, archName, ext)
	url := fmt.Sprintf("https://github.com/%s/releases/download/v%s/%s", githubRepo, version, filename)
	return url, nil
}

// BuildUIDistURL constructs the direct download URL for the UI dist tarball
func BuildUIDistURL(ver string) string {
	return fmt.Sprintf("https://github.com/%s/releases/download/v%s/skillshare-ui-dist.tar.gz", githubRepo, ver)
}

// BuildChecksumsURL constructs the direct download URL for the checksums file
func BuildChecksumsURL(ver string) string {
	return fmt.Sprintf("https://github.com/%s/releases/download/v%s/checksums.txt", githubRepo, ver)
}

// FetchGitHubLatestVersion reads the latest version from where GitHub redirects
// the latest release page.
func FetchGitHubLatestVersion(timeout time.Duration) (string, error) {
	client := &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Get(latestReleaseURL)
	if err != nil {
		return "", fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	_, tag, ok := strings.Cut(resp.Header.Get("Location"), "/releases/tag/v")
	if !ok {
		return "", fmt.Errorf("GitHub returned %d without a release", resp.StatusCode)
	}
	if _, err := parseVersionParts(tag); err != nil {
		return "", err
	}
	return tag, nil
}
