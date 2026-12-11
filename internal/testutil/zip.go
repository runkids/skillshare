package testutil

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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

// Tar returns a tar archive holding files, gzip-compressed when gz is set;
// names ending in "/" are directories. headers are written first, as given.
func Tar(t testing.TB, files map[string]string, gz bool, headers ...*tar.Header) []byte {
	t.Helper()
	var b bytes.Buffer
	var out io.Writer = &b
	var zw *gzip.Writer
	if gz {
		zw = gzip.NewWriter(&b)
		out = zw
	}
	w := tar.NewWriter(out)
	for _, h := range headers {
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range files {
		h := &tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0644, Size: int64(len(content))}
		if strings.HasSuffix(name, "/") {
			h.Typeflag, h.Mode, h.Size = tar.TypeDir, 0755, 0
		}
		err := w.WriteHeader(h)
		if err == nil {
			_, err = w.Write([]byte(content))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	err := w.Close()
	if err == nil && zw != nil {
		err = zw.Close()
	}
	if err != nil {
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
