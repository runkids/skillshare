package main

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// isGlobPattern returns true if the string contains glob metacharacters.
func isGlobPattern(s string) bool {
	return strings.ContainsAny(s, "*?[")
}

// exactOrGlob resolves a name that contains glob characters. An item can be
// called exactly that, and it wins: acting on what the pattern matches instead
// would change or remove an item the user did not name. exact returns nothing
// when no item has the name; an error from it stops the pattern as well.
func exactOrGlob[T any](name string, exact func(name string) ([]T, error), glob func() ([]T, error)) ([]T, error) {
	// A cleaned path without glob characters, such as "*/..", is not a name.
	if literal := path.Clean(filepath.ToSlash(name)); isGlobPattern(literal) {
		if items, err := exact(literal); err != nil || len(items) > 0 {
			return items, err
		}
	}
	return glob()
}

// matchGlob performs a case-insensitive glob match of name against pattern.
func matchGlob(pattern, name string) bool {
	ok, _ := filepath.Match(strings.ToLower(pattern), strings.ToLower(name))
	return ok
}

// pathExists returns true if the given path exists on disk.
func pathExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

// removeEmptyDir removes a directory only if it exists and is empty.
func removeEmptyDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err == nil && len(entries) == 0 {
		os.Remove(dir)
	}
}

// capitalize returns s with the first Unicode character upper-cased.
func capitalize(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
