package server

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
)

// editorContentRequest is shared by the dashboard file editors.
type editorContentRequest struct {
	Content         string `json:"content"`
	ExpectedVersion string `json:"expectedVersion,omitempty"`
}

const missingVersion = "missing"

var errEditorConflict = errors.New("file changed on disk. Copy your draft and reload before saving")

func contentVersion(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// The caller holds s.mu through the write. Older clients omit expectedVersion.
func checkEditorVersion(w http.ResponseWriter, path, expected string) bool {
	if expected == "" {
		return true
	}
	current := missingVersion
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		h := sha256.New()
		if _, err = io.Copy(h, f); err == nil {
			current = fmt.Sprintf("%x", h.Sum(nil))
		}
	}
	if err != nil && !os.IsNotExist(err) {
		writeError(w, http.StatusInternalServerError, "failed to read file: "+err.Error())
		return false
	}
	if current != expected {
		writeError(w, http.StatusConflict, errEditorConflict.Error())
		return false
	}
	return true
}
