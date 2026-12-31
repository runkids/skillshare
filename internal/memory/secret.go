package memory

import (
	"errors"

	"skillshare/internal/audit"
)

// ErrSecret refuses a write before anything reaches the disk. It names
// neither the value nor the file, whose name may be the value.
var ErrSecret = errors.New("this looks like it holds a password, token or private key, so nothing was saved; take the value out, or name the environment variable that holds it, and try again")

// ErrSecretProject refuses a handoff that would record such a path.
var ErrSecretProject = errors.New("the path of this project looks like it holds a password, token or private key, and a handoff records that path, so nothing was saved; rename the folder, or save the handoff with -g, which records no project")

// ErrSecretBackup refuses to bring back a value that was taken out of a note.
var ErrSecretBackup = errors.New("this saved version holds what looks like a password, token or private key that the note no longer has, so it was not restored; the backup is kept; to get the rest of its text back, copy it into the note without that value")

// Hidden stands for a name or message that holds a credential.
const Hidden = "[hidden]"

func holdsSecret(text string) bool { return audit.AddsSecret("", text) }

// refuseSecret looks at what a write adds, so a note that already holds a
// value can still be changed, archived, or have that value taken out.
func refuseSecret(before, after string) error {
	if audit.AddsSecret(before, after) {
		return ErrSecret
	}
	return nil
}

// Loggable returns text as it may be written to a log. Any request can fail
// before its text is checked, so what is logged is checked on its own.
func Loggable(text string) string {
	if holdsSecret(text) {
		return Hidden
	}
	return text
}

// LoggableArgs returns a copy, because the caller still answers with its values.
func LoggableArgs(args map[string]any) map[string]any {
	safe := make(map[string]any, len(args))
	for key, value := range args {
		switch value := value.(type) {
		case string:
			safe[key] = Loggable(value)
		case []string:
			list := make([]string, len(value))
			for i, text := range value {
				list[i] = Loggable(text)
			}
			safe[key] = list
		case map[string]string:
			pairs := make(map[string]string, len(value))
			for name, text := range value {
				pairs[Loggable(name)] = Loggable(text)
			}
			safe[key] = pairs
		default:
			safe[key] = value
		}
	}
	return safe
}

type hiddenError struct{ err error }

func (e hiddenError) Error() string {
	return "the request failed; its name or path looks like a password, token or private key, so it is not repeated here"
}
func (e hiddenError) Unwrap() error { return e.err }

// SafeError keeps what err is and replaces its text when that holds a
// credential: a file that cannot be opened is named in the error.
func SafeError(err error) error {
	if err == nil || !holdsSecret(err.Error()) {
		return err
	}
	return hiddenError{err}
}

// SkipSensitive cannot be overridden by history filters. Direct reads remain
// available so the owner can remove a credential introduced outside Skillshare.
const SkipSensitive = "sensitive"

func sensitiveNote(n Note) bool {
	return holdsSecret(n.Path) || holdsSecret(n.Content) || holdsSecret(n.Title)
}

// listingNote keeps a manual repair route without advertising a private title.
func listingNote(n Note, query string) (Note, bool) {
	if !n.Sensitive {
		return n, true
	}
	if query != "" || holdsSecret(n.Path) {
		return Note{}, false
	}
	return Note{Path: n.Path, Title: n.Path, Version: n.Version, ModifiedAt: n.ModifiedAt, Sensitive: true}, true
}
