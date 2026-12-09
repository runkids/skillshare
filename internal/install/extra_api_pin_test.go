package install

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// An extra's pin must name the bytes the Contents API served, so the commit is
// resolved first and every listing asks for it.
func TestExtraAPIPinsBeforeDownload(t *testing.T) {
	sha := strings.Repeat("a", 40)
	var order []string
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		order = append(order, r.URL.Path+"?"+r.URL.RawQuery)
		switch {
		case strings.HasSuffix(r.URL.Path, "/commits"):
			fmt.Fprintf(w, `[{"sha":%q}]`, sha)
		case strings.Contains(r.URL.Path, "/git/trees/"):
			fmt.Fprint(w, `{"truncated":false,"tree":[]}`)
		case strings.Contains(r.URL.Path, "/contents/"):
			fmt.Fprintf(w, `[{"type":"file","name":"x","path":"rules/x","download_url":%q}]`, server.URL+"/raw")
		case r.URL.Path == "/raw":
			fmt.Fprint(w, "data")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	for name, download := range map[string]func(*Source) error{
		"github": func(s *Source) error {
			_, err := downloadGitHubDirWithAPIBase("acme", "repo", "rules", t.TempDir(), server.URL, s, nil)
			return err
		},
		"gitea": func(s *Source) error {
			s.CloneURL = server.URL + "/o/r.git"
			_, err := downloadGiteaDir("o", "r", "rules", t.TempDir(), s, nil)
			return err
		},
	} {
		order = nil
		source := &Source{RequireCommit: true}
		if err := download(source); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		contents := slices.IndexFunc(order, func(req string) bool { return strings.Contains(req, "/contents/") })
		unpinnedTree := slices.ContainsFunc(order, func(req string) bool { return strings.Contains(req, "/git/trees/") && !strings.Contains(req, sha) })
		if len(order) == 0 || !strings.Contains(order[0], "/commits?") || contents < 0 || !strings.Contains(order[contents], "ref="+sha) || unpinnedTree || source.Commit != sha {
			t.Errorf("%s: requests = %v, commit = %q", name, order, source.Commit)
		}
	}
}
