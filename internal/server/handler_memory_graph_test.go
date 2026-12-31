package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"skillshare/internal/memory"
)

func TestMemoryGraphAPI_NamesOnlyListedNotes(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(map[bool]string{false: "global", true: "project"}[project], func(t *testing.T) {
			var s *Server
			if project {
				s, _ = newTestProjectServerWithExtras(t, nil)
			} else {
				s, _ = newTestServerWithExtras(t, nil, "")
			}
			root, err := s.memoryRoot()
			if err != nil {
				t.Fatal(err)
			}
			for path, text := range map[string]string{
				"a.md":        "# A\n\nPrivate words. [B](topics/b.md) [Out](../../outside.md) [Gone](gone.md)\n",
				"topics/b.md": "# B\n",
			} {
				if _, err := memory.Write(root, path, text, ""); err != nil {
					t.Fatal(err)
				}
			}
			rr := httptest.NewRecorder()
			s.mux.ServeHTTP(rr, httptest.NewRequest("GET", "/api/extras/memory/graph", nil))
			got := strings.TrimSpace(rr.Body.String())
			if want := `{"links":{"a.md":["topics/b.md"]},"retired":[]}`; rr.Code != http.StatusOK || got != want {
				t.Fatalf("graph = %d %s, want %s", rr.Code, got, want)
			}
		})
	}
}
