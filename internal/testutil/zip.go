package testutil

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ZIP returns an archive holding files; names ending in "/" are directories.
func ZIP(t testing.TB, files map[string]string) []byte {
	t.Helper()
	return zipWith(t, files, zip.Deflate)
}

// StoredZIP is ZIP without compression: the same files in different bytes,
// as a repacked archive would be.
func StoredZIP(t testing.TB, files map[string]string) []byte {
	t.Helper()
	return zipWith(t, files, zip.Store)
}

func zipWith(t testing.TB, files map[string]string, method uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, content := range files {
		f, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err == nil && content != "" {
			_, err = f.Write([]byte(content))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// ServeZIP serves *payload over HTTPS at every path; see ServeHTTPS.
func ServeZIP(t testing.TB, payload *[]byte) string {
	t.Helper()
	return ServeHTTPS(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(*payload) }))
}

// ServeHTTPS serves h over HTTPS and points http.DefaultTransport at the
// server, trusting only its certificate, until the test ends. It returns the
// server URL.
func ServeHTTPS(t testing.TB, h http.Handler) string {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	old := http.DefaultTransport
	http.DefaultTransport = srv.Client().Transport
	t.Cleanup(func() { http.DefaultTransport = old; srv.Close() })
	return srv.URL
}
