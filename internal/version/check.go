package version

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/config"
)

// Version is set by main.go at startup
var Version = "dev"

const (
	githubRepo    = "runkids/skillshare"
	checkInterval = 24 * time.Hour
	cacheFileName = "version-check.json"

	fetchTimeout = 15 * time.Second // for a lookup the user asked for
	checkTimeout = time.Second      // for an automatic check, which commands wait for
)

// Cache holds version check cache data
type Cache struct {
	LastChecked   time.Time `json:"last_checked"`
	LatestVersion string    `json:"latest_version"`
	// Failed marks a lookup that got no answer; LatestVersion is then from an earlier one.
	Failed bool `json:"failed,omitempty"`
}

// CheckResult holds the result of a version check
type CheckResult struct {
	CurrentVersion  string
	LatestVersion   string
	UpdateAvailable bool
	InstallMethod   InstallMethod
}

// getCachePath returns the path to the cache file
func getCachePath() string {
	return filepath.Join(config.CacheDir(), cacheFileName)
}

// legacyCachePath returns the old cache path for migration cleanup
func legacyCachePath() string {
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".skillshare", cacheFileName)
}

// cleanupLegacyCache removes cache from old location
func cleanupLegacyCache() {
	legacyPath := legacyCachePath()
	if _, err := os.Stat(legacyPath); err == nil {
		os.Remove(legacyPath)
		// Try to remove parent dir if empty
		parentDir := filepath.Dir(legacyPath)
		os.Remove(parentDir) // Fails silently if not empty
	}
}

// ClearCache removes the version check cache file
func ClearCache() {
	os.Remove(getCachePath())
}

// GetCachedVersion returns the cached latest version if available
func GetCachedVersion() string {
	cache, err := loadCache()
	if err != nil || cache == nil {
		return ""
	}
	return cache.LatestVersion
}

// loadCache loads the version check cache from disk
func loadCache() (*Cache, error) {
	return loadCacheAt(getCachePath())
}

func loadCacheAt(cachePath string) (*Cache, error) {
	data, err := os.ReadFile(cachePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // No cache yet
		}
		return nil, err
	}

	var cache Cache
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil, err
	}

	return &cache, nil
}

// saveCache saves the version check cache to disk
func saveCache(cache *Cache) error {
	return saveCacheAt(getCachePath(), cache)
}

func saveCacheAt(cachePath string, cache *Cache) error {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(cachePath), 0755); err != nil {
		return err
	}

	data, err := json.Marshal(cache)
	if err != nil {
		return err
	}

	return os.WriteFile(cachePath, data, 0644)
}

// compareVersions returns true if v1 < v2.
func compareVersions(v1, v2 string) (bool, error) {
	if v1 == "dev" || v1 == "" {
		return false, nil // Don't prompt for dev builds
	}

	parts1, err := parseVersionParts(v1)
	if err != nil {
		return false, err
	}
	parts2, err := parseVersionParts(v2)
	if err != nil {
		return false, err
	}

	// Compare each part numerically
	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		var n1, n2 int
		if i < len(parts1) {
			n1 = parts1[i]
		}
		if i < len(parts2) {
			n2 = parts2[i]
		}

		if n1 < n2 {
			return true, nil // v1 < v2
		}
		if n1 > n2 {
			return false, nil // v1 > v2
		}
	}

	return false, nil // v1 == v2
}

func parseVersionParts(ver string) ([]int, error) {
	normalized := strings.TrimPrefix(ver, "v")
	rawParts := strings.Split(normalized, ".")
	parts := make([]int, len(rawParts))
	for i, part := range rawParts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("non-numeric version segment %q in %q", part, ver)
		}
		parts[i] = n
	}
	return parts, nil
}

// FetchLatestVersionFor asks the source the install updates from: Homebrew
// for a brew install, PyPI for a wheel, and GitHub releases otherwise.
func FetchLatestVersionFor(method InstallMethod) (string, error) {
	return fetchLatestVersionFor(method, fetchTimeout)
}

// fetchLatestVersionFor limits the HTTP lookups to timeout. brew has no limit,
// since starting it can take longer than checkTimeout.
func fetchLatestVersionFor(method InstallMethod, timeout time.Duration) (string, error) {
	switch {
	case method == InstallBrew:
		return FetchBrewLatestVersion()
	case method.IsPyPI():
		return FetchPyPILatestVersion(timeout)
	}
	return FetchGitHubLatestVersion(timeout)
}

// Check checks if a new version is available, asking the source that
// FetchLatestVersionFor picks for method. A failed attempt counts as the check
// for this checkInterval, so an unreachable source does not delay every command.
// Returns nil if no check is needed or if there's no update.
func Check(currentVersion string, method InstallMethod) *CheckResult {
	result, _ := CheckWithStatus(currentVersion, method)
	return result
}

// CheckWithStatus is Check that also reports whether the last lookup got no
// answer, so a nil result does not mean the CLI is up to date.
func CheckWithStatus(currentVersion string, method InstallMethod) (result *CheckResult, failed bool) {
	// Don't check for dev builds
	if currentVersion == "dev" || currentVersion == "" {
		return nil, false
	}
	if _, err := parseVersionParts(currentVersion); err != nil {
		return nil, false
	}

	// Clean up legacy cache location (~/.skillshare/)
	cleanupLegacyCache()

	cache, _ := loadCache()

	// If current version > cached latest, clear stale cache (user may have manually updated)
	if cache != nil && cache.LatestVersion != "" {
		cachedOlderThanCurrent, err := compareVersions(cache.LatestVersion, currentVersion)
		if err != nil || cache.LatestVersion == "dev" || cachedOlderThanCurrent {
			ClearCache()
			cache = nil
		}
	}

	// Check if we need to fetch
	needsFetch := cache == nil || time.Since(cache.LastChecked) > checkInterval

	if needsFetch {
		if cache == nil {
			cache = &Cache{}
		}
		// Silently fail - don't bother user with network errors, and keep the version already known
		latestVersion, err := fetchLatestVersionFor(method, checkTimeout)
		if err == nil {
			cache.LatestVersion = latestVersion
		}
		cache.Failed = err != nil

		// Update cache
		cache.LastChecked = time.Now()
		_ = saveCache(cache) // Ignore save errors
	}

	if cache.LatestVersion == "" {
		return nil, true
	}

	// Compare versions
	updateAvailable, err := compareVersions(currentVersion, cache.LatestVersion)
	if err != nil {
		return nil, false
	}
	if updateAvailable {
		return &CheckResult{
			CurrentVersion:  currentVersion,
			LatestVersion:   cache.LatestVersion,
			UpdateAvailable: true,
			InstallMethod:   method,
		}, cache.Failed
	}

	return nil, cache.Failed
}
