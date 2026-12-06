package server

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"skillshare/internal/profile"
)

func TestWriteProfileErrorClassifiesUnavailableProfile(t *testing.T) {
	err := &profile.UnavailableError{Name: "work", ConfigPath: "/tmp/state", Reason: "not defined"}
	w := httptest.NewRecorder()

	if !writeProfileError(w, err, nil) {
		t.Fatal("writeProfileError returned false")
	}
	if w.Code != 409 {
		t.Fatalf("status = %d, want 409", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got == "" {
		t.Fatal("missing content type")
	}
	if !errors.Is(err, profile.ErrProfileUnavailable) {
		t.Fatal("fixture must unwrap to ErrProfileUnavailable")
	}
	body := w.Body.String()
	if !containsAll(body, `"error_code":"profile_unavailable"`, `"error"`) {
		t.Fatalf("body = %s, missing unavailable error payload", body)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(s, part) {
			return false
		}
	}
	return true
}
