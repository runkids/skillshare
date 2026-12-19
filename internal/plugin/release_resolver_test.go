package plugin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type releaseTransport func(*http.Request) (*http.Response, error)

func (f releaseTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const (
	releaseSHA = "0123456789012345678901234567890123456789"
	tagSHA     = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	stablePage = `[{"tag_name":"v1.0.0","published_at":"2026-01-01T00:00:00Z"}]`
)

func releaseResponse(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestPluginReleaseResolve(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "fixture")
	for _, prefix := range []string{"codex/v", "", "v"} {
		t.Run("prefix="+prefix, func(t *testing.T) {
			tag := prefix + "1.10.0+build.2"
			calls := 0
			client := &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.Scheme != "https" || r.URL.Host != "api.github.com" || r.Header.Get("Authorization") != "token fixture" || r.Method != "GET" {
					t.Fatal("unexpected release request")
				}
				switch strings.TrimPrefix(r.URL.Path, "/repos/org/repo/") {
				case "releases":
					switch r.URL.Query().Get("page") {
					case "1":
						resp := releaseResponse(200, fmt.Sprintf(`[{"tag_name":"%s1.9.0","published_at":"2026-01-01T00:00:00Z"}]`, prefix))
						resp.Header.Set("Link", `<https://api.github.com/repos/org/repo/releases?page=2>; rel="next", <https://api.github.com/repos/org/repo/releases?page=2>; rel="last"`)
						return resp, nil
					case "2":
						return releaseResponse(200, fmt.Sprintf(`[
 {"tag_name":"%[1]s2.0.0","draft":true},
 {"tag_name":"%[1]s3.0.0","published_at":"2026-01-01T00:00:00Z","prerelease":true},
 {"tag_name":"%[1]s4.0.0-rc.1","published_at":"2026-01-01T00:00:00Z"},
 {"tag_name":"%[1]sv8.0.0","published_at":"2026-01-01T00:00:00Z"},
 {"tag_name":"claude-v9.0.0","published_at":"2026-01-01T00:00:00Z"},
 {"tag_name":"%[2]s","published_at":"2026-01-01T00:00:00Z"}]`, prefix, tag)), nil
					}
				case "git/ref/tags/" + tag:
					if prefix != "" {
						return releaseResponse(200, `{"object":{"type":"tag","sha":"`+tagSHA+`"}}`), nil
					}
					return releaseResponse(200, `{"object":{"type":"commit","sha":"`+releaseSHA+`"}}`), nil
				case "git/tags/" + tagSHA:
					return releaseResponse(200, `{"object":{"type":"commit","sha":"`+releaseSHA+`"}}`), nil
				}
				t.Fatalf("unexpected path %s", r.URL)
				return nil, nil
			})}
			got, sha, err := resolveReleaseWithClient(t.Context(), client, "https://github.com/org/repo.git", prefix)
			if err != nil || got != tag || sha != releaseSHA || calls < 3 {
				t.Fatalf("got %q %q %v", got, sha, err)
			}
		})
	}
}

func TestPluginReleaseFailures(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "fixture")
	for _, tc := range []struct {
		name, page, ref string
		status          int
	}{
		{"missing", "[]", "", 200}, {"bad page", stablePage + "!", "", 200}, {"unpublished", `[{"tag_name":"v1.0.0","published_at":null}]`, "", 200},
		{"rate limit", "private", "", 429}, {"server", "private", "", 500},
		{"short sha", stablePage, `{"object":{"type":"commit","sha":"abcdef1"}}`, 200},
		{"tree", stablePage, `{"object":{"type":"tree","sha":"` + releaseSHA + `"}}`, 200},
		{"cycle", stablePage, `{"object":{"type":"tag","sha":"` + tagSHA + `"}}`, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls > 20 {
					t.Fatal("unbounded lookup")
				}
				if calls == 1 {
					return releaseResponse(tc.status, tc.page), nil
				}
				return releaseResponse(200, tc.ref), nil
			})}
			tag, sha, err := resolveReleaseWithClient(t.Context(), client, "org/repo", "v")
			if err == nil || tag != "" || sha != "" || strings.Contains(err.Error(), "private") {
				t.Fatalf("unsafe failure %q %q %v", tag, sha, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := resolvePluginRelease(ctx, "org/repo", "v"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestPluginReleasePolicyHelpers(t *testing.T) {
	for _, source := range []string{"org/repo", "https://GitHub.com/org/repo.git/"} {
		if repo, err := pluginReleaseRepo(source); err != nil || repo != "org/repo" {
			t.Errorf("%q -> %q %v", source, repo, err)
		}
	}
	for _, source := range []string{"../repo", "/tmp/local", "https://github.com.evil/org/repo", "https://private@github.com/org/repo", "https://github.com/org/repo/tree/main", "npm:plugin"} {
		if _, err := pluginReleaseRepo(source); err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("unsafe source handling %q", source)
		}
	}
	for _, bad := range []string{"1.2", "01.0.0", "1.0.00", "1.0.0+", "1.0.0+x..y", "1.0.0-rc", "v1.0.0", "V1.0.0"} {
		if _, err := comparePluginReleaseTags(bad, "1.0.0", ""); err == nil {
			t.Error(bad)
		}
	}
	for _, tc := range []struct {
		a, b string
		want int
	}{{"v1.10.0", "v1.9.9", 1}, {"v1.0.0+x", "v1.0.0+y", 0}, {"v1.0.0", "v10000000000000000000000.0.0", -1}} {
		if got, err := comparePluginReleaseTags(tc.a, tc.b, "v"); err != nil || got != tc.want {
			t.Errorf("%v: %d %v", tc, got, err)
		}
	}
}

func TestPluginReleaseIncompleteLookup(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "fixture")
	for _, cancelLookup := range []bool{false, true} {
		ctx, cancel := context.WithCancel(t.Context())
		client := &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Query().Get("page") == "1" {
				resp := releaseResponse(200, stablePage)
				resp.Header.Add("Link", `<https://api.github.com/repos/org/repo/releases?page=2>; rel="last"`)
				resp.Header.Add("Link", `<https://api.github.com/repos/org/repo/releases?page=2>; rel="next"`)
				return resp, nil
			}
			if r.URL.Query().Get("page") != "2" {
				t.Fatal("tried resolving a tag before reading all pages")
			}
			if cancelLookup {
				cancel()
				return nil, r.Context().Err()
			}
			return releaseResponse(503, "private"), nil
		})}
		tag, sha, err := resolveReleaseWithClient(ctx, client, "org/repo", "v")
		cancel()
		if err == nil || tag != "" || sha != "" || cancelLookup && !errors.Is(err, context.Canceled) {
			t.Fatalf("partial result %q %q %v", tag, sha, err)
		}
	}
}
