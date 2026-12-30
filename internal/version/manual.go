package version

import "time"

// CheckNow bypasses the automatic-check policy and cache for an explicit request.
// It caches the answer, which replaces a failed attempt that Check recorded.
func CheckNow(current string, method InstallMethod) (*CheckResult, error) {
	latest, err := FetchLatestVersionFor(method)
	if err != nil {
		return nil, err
	}
	available, err := compareVersions(current, latest)
	if err != nil {
		return nil, err
	}
	_ = saveCache(&Cache{LastChecked: time.Now(), LatestVersion: latest}) // Ignore save errors
	return &CheckResult{CurrentVersion: current, LatestVersion: latest, UpdateAvailable: available, InstallMethod: method}, nil
}
