package install

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExtraGitHubAPIPinsBeforeDownload(t *testing.T) {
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
	source := &Source{RequireCommit: true}
	_, err := downloadGitHubDirWithAPIBase("acme", "repo", "rules", t.TempDir(), server.URL, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(order) < 3 || !strings.Contains(order[0], "/commits?") || !strings.Contains(order[1], sha) || !strings.Contains(order[2], "ref="+sha) || source.Commit != sha {
		t.Fatalf("requests = %v, commit = %q", order, source.Commit)
	}
}

func TestExtraGiteaAPIPinsBeforeDownload(t *testing.T) {
	sha := strings.Repeat("b", 40)
	var order []string
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		order = append(order, r.URL.Path+"?"+r.URL.RawQuery)
		switch {
		case strings.HasSuffix(r.URL.Path, "/commits"):
			fmt.Fprintf(w, `[{"sha":%q}]`, sha)
		case strings.Contains(r.URL.Path, "/contents/"):
			fmt.Fprintf(w, `[{"type":"file","name":"x","path":"rules/x","download_url":%q}]`, server.URL+"/raw")
		case r.URL.Path == "/raw":
			fmt.Fprint(w, "data")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	source := &Source{CloneURL: server.URL + "/o/r.git", RequireCommit: true}
	_, err := downloadGiteaDir("o", "r", "rules", t.TempDir(), source, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(order) < 2 || !strings.Contains(order[0], "/commits?") || !strings.Contains(order[1], "ref="+sha) || source.Commit != sha {
		t.Fatalf("requests = %v, commit = %q", order, source.Commit)
	}
}
