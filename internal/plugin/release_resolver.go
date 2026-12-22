package plugin

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"skillshare/internal/github"
	"skillshare/internal/install"
)

func pluginReleaseRepo(source string) (string, error) {
	raw, err := remoteURL(source)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(raw)
	if err == nil && strings.EqualFold(u.Host, "github.com") {
		path := u.EscapedPath()
		// Claude git-subdir bindings save a folder URL with a separate policy.
		if base, folder, ok := strings.Cut(path, "/tree/HEAD/"); ok && validPluginSubdir(folder) {
			path = base
		}
		repo := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(path, "/"), "/"), ".git")
		if _, name, _ := strings.Cut(repo, "/"); githubRepo.MatchString(repo) && strings.Trim(name, ".") != "" {
			return repo, nil
		}
	}
	return "", errors.New("release tracking requires a GitHub owner/repo or HTTPS repository URL")
}

// Stable SemVer requires three decimal components. Build metadata has no precedence.
var stablePluginVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

func pluginReleaseVersion(tag, prefix string) []string {
	s, ok := strings.CutPrefix(tag, prefix)
	if !ok {
		return nil
	}
	return stablePluginVersion.FindStringSubmatch(s)
}

func comparePluginReleaseTags(a, b, prefix string) (int, error) {
	x, y := pluginReleaseVersion(a, prefix), pluginReleaseVersion(b, prefix)
	if x == nil || y == nil {
		return 0, errors.New("expected stable release tags with the configured prefix")
	}
	return compareReleaseVersions(x, y), nil
}

func compareReleaseVersions(x, y []string) int {
	// Compare digit lengths first to avoid imposing an integer size limit.
	for i := 1; i <= 3; i++ {
		if n := cmp.Or(cmp.Compare(len(x[i]), len(y[i])), strings.Compare(x[i], y[i])); n != 0 {
			return n
		}
	}
	return 0
}

func resolvePluginRelease(ctx context.Context, source, prefix string) (tag, commit string, err error) {
	return resolveReleaseWithClient(ctx, github.NewClient(), source, prefix)
}

type publishedRelease struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Published  string `json:"published_at"`
}

func resolveReleaseWithClient(ctx context.Context, client *http.Client, source, prefix string) (string, string, error) {
	repo, err := pluginReleaseRepo(source)
	if err != nil {
		return "", "", err
	}
	base := "https://api.github.com/repos/" + repo
	best := ""
	var bestVersion []string
	for page := 1; ; page++ {
		var releases []publishedRelease
		next, err := getReleaseJSON(ctx, client, fmt.Sprintf("%s/releases?per_page=100&page=%d", base, page), &releases)
		if err != nil {
			return "", "", err
		}
		if releases == nil {
			return "", "", errors.New("invalid GitHub releases page")
		}
		for _, r := range releases {
			if r.Draft || r.Prerelease || r.Published == "" {
				continue
			}
			version := pluginReleaseVersion(r.Tag, prefix)
			if version != nil && (bestVersion == nil || compareReleaseVersions(version, bestVersion) > 0) {
				best, bestVersion = r.Tag, version
			}
		}
		if !next {
			break
		}
	}
	if best == "" {
		return "", "", fmt.Errorf("no published stable release matching the tag prefix for %s", repo)
	}
	// Only the exact tag ref identifies the release. target_commitish may name a moving branch.
	endpoint := base + "/git/ref/tags/" + url.PathEscape(best)
	for range 16 {
		var ref struct {
			Object struct {
				Type string `json:"type"`
				SHA  string `json:"sha"`
			} `json:"object"`
		}
		if _, err := getReleaseJSON(ctx, client, endpoint, &ref); err != nil {
			return "", "", err
		}
		sha := ref.Object.SHA
		if len(sha) != 40 || !install.IsCommitSHA(sha) || strings.Trim(sha, "0") == "" {
			return "", "", errors.New("invalid GitHub release object SHA")
		}
		switch ref.Object.Type {
		case "commit":
			return best, sha, nil
		case "tag":
			endpoint = base + "/git/tags/" + sha
		default:
			return "", "", errors.New("GitHub release tag does not point to a commit")
		}
	}
	return "", "", errors.New("too many nested GitHub release tags")
}

// Construct each page locally so pagination never selects a new credential destination.
func getReleaseJSON(ctx context.Context, client *http.Client, endpoint string, out any) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	req, err := github.NewRequest(endpoint)
	if err != nil {
		return false, errors.New("invalid GitHub release request")
	}
	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		return false, errors.New("GitHub release lookup failed")
	}
	defer resp.Body.Close()
	if err := github.CheckRateLimit(resp); err != nil {
		return false, err
	}
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("GitHub release lookup returned HTTP %d", resp.StatusCode)
	}
	const limit = 32 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	if err != nil || len(data) > limit || json.Unmarshal(data, out) != nil {
		return false, errors.New("invalid GitHub release response")
	}
	for _, link := range resp.Header.Values("Link") {
		if strings.Contains(link, `rel="next"`) {
			return true, nil
		}
	}
	return false, nil
}
