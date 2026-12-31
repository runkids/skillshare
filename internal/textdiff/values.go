package textdiff

import (
	"bytes"
	"encoding/json"
	"net/url"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/sergi/go-diff/diffmatchpatch"
)

// mask stands for a value Values hides.
const mask = "••••"

// changedMark follows a hidden value that differs from the old one. A mark,
// not a word: the dashboard shows this text in every language.
const changedMark = "*"

// secretName is a field whose value may be a credential. It errs towards
// hiding: env and header values are hidden whatever their own names are.
var secretName = regexp.MustCompile(`(?i)(env|header|token|secret|passw|api.?key|auth|credential|key|bearer|cookie|jwt|private|session)`)

// inlineSecret is a credential written inside a longer string, such as
// "Authorization: Bearer x" in a command, "--token=x" in an argument or
// "GH_TOKEN=x" before a command. A name may sit inside a longer one; the
// generic key and auth count only before ":" or "=".
var inlineSecret = regexp.MustCompile(`(?i)([\w-]*(?:(?:authorization|api[-_]?key|token|secret|password|passwd|bearer|cookie|credential)[\w-]*["']?(?:\s*[:=]\s*|\s+)|(?:key|auth|sid|session)[\w-]*["']?\s*[:=]\s*)["']?)((?:(?:bearer|basic|token|digest|bot)\s+)?)([^\s"',;&]+)`)

// cookieHeader is a Cookie header, whose every pair may be a session.
var cookieHeader = regexp.MustCompile(`(?i)(cookie["']?\s*:\s*)([^"'\n]+)`)

// userFlag is curl's -u user:password, quoted or not.
var userFlag = regexp.MustCompile(`((?:^|\s)(?:-u|--user)(?:\s+|=)["']?)([^\s:"']+:)([^\s"']+)`)

// urlPattern is a URL anywhere in a string.
var urlPattern = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^\s"'<>]+`)

// envRef is a whole environment reference, which names a secret without holding it.
var envRef = regexp.MustCompile(`^(\$\{[A-Za-z_]\w*\}|\$[A-Za-z_]\w*|\{env:[A-Za-z_]\w*\}|env:[A-Za-z_]\w*)$`)

// Values renders the two settings as indented JSON, with credentials hidden,
// and returns Lines of them. A nil side renders as empty. A hidden value that
// differs between the sides still reads as a change.
func Values(old, new any) string {
	a, b := maskPair(old, new, false)
	return Lines(render(a), render(b))
}

func render(v any) string {
	if v == nil {
		return ""
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return mask + "\n"
	}
	return buf.String()
}

// maskPair hides credentials in a and b, walking them together so a hidden
// value that changed is told apart. Under sensitive every leaf is hidden.
func maskPair(a, b any, sensitive bool) (any, any) {
	am, aMap := a.(map[string]any)
	bm, bMap := b.(map[string]any)
	if aMap && bMap {
		ra, rb := map[string]any{}, map[string]any{}
		for _, k := range unionKeys(am, bm) {
			va, okA := am[k]
			vb, okB := bm[k]
			x, y := maskPair(va, vb, sensitive || secretName.MatchString(k))
			if okA {
				ra[k] = x
			}
			if okB {
				rb[k] = y
			}
		}
		return ra, rb
	}
	al, aList := a.([]any)
	bl, bList := b.([]any)
	if aList && bList {
		ra, rb := make([]any, len(al)), make([]any, len(bl))
		for i := 0; i < max(len(al), len(bl)); i++ {
			var va, vb any
			if i < len(al) {
				va = al[i]
			}
			if i < len(bl) {
				vb = bl[i]
			}
			x, y := maskPair(va, vb, sensitive || secretFlag(al, i) || secretFlag(bl, i))
			if i < len(al) {
				ra[i] = x
			}
			if i < len(bl) {
				rb[i] = y
			}
		}
		return ra, rb
	}
	if aMap || aList || bMap || bList {
		// Different shapes: hide each side on its own.
		x, _ := maskPair(a, a, sensitive)
		y, _ := maskPair(b, b, sensitive)
		return x, y
	}
	x, y := leaf(a, sensitive), leaf(b, sensitive)
	if a != nil && b != nil && reflect.DeepEqual(x, y) && !reflect.DeepEqual(a, b) {
		if s, ok := y.(string); ok {
			y = s + changedMark
		} else {
			y = mask + changedMark
		}
	}
	return x, y
}

// secretFlag reports an argument following a flag that names a credential, as
// the value of "--api-key value".
func secretFlag(list []any, i int) bool {
	if i == 0 || i > len(list) {
		return false
	}
	flag, ok := list[i-1].(string)
	return ok && strings.HasPrefix(flag, "-") && !strings.Contains(flag, "=") && (secretName.MatchString(flag) || flag == "-u" || flag == "--user")
}

func leaf(v any, sensitive bool) any {
	switch x := v.(type) {
	case nil:
		return nil
	case string:
		if sensitive && !envRef.MatchString(x) {
			return mask
		}
		return scrub(x)
	default:
		if sensitive {
			return mask
		}
		return v
	}
}

// scrub hides the credentials a string may carry: in a URL, its user, query and
// token-like path segments; a Cookie header; curl's -u password; and a
// credential written after its name.
func scrub(s string) string {
	s = urlPattern.ReplaceAllStringFunc(s, maskURL)
	s = cookieHeader.ReplaceAllString(s, "${1}"+mask)
	s = userFlag.ReplaceAllString(s, "${1}${2}"+mask)
	return inlineSecret.ReplaceAllString(s, "${1}${2}"+mask)
}

// Scrub hides the credentials a string may carry behind Mask.
func Scrub(s string) string { return scrub(s) }

// Mask stands for a hidden credential.
const Mask = mask

// maskURL keeps a URL's scheme, host and readable path. A webhook or a keyed
// endpoint carries its secret as a path segment, which reads as a token: long,
// or mixing letters and digits.
func maskURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return mask
	}
	out := u.Scheme + "://"
	if u.User != nil {
		out += mask + "@"
	}
	segments := strings.Split(u.EscapedPath(), "/")
	for i, seg := range segments {
		if tokenLike(seg) {
			segments[i] = mask
		}
	}
	out += u.Host + strings.Join(segments, "/")
	if u.RawQuery != "" || u.ForceQuery {
		out += "?" + mask
	}
	if u.Fragment != "" {
		out += "#" + mask
	}
	return out
}

func tokenLike(seg string) bool {
	letters := strings.IndexFunc(seg, func(r rune) bool { return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' }) >= 0
	digits := strings.IndexFunc(seg, func(r rune) bool { return r >= '0' && r <= '9' }) >= 0
	return len(seg) >= 24 || len(seg) >= 16 && letters && digits
}

func unionKeys(a, b map[string]any) []string {
	keys := make([]string, 0, len(a)+len(b))
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

// Scrubbed is Lines with the credentials written inside each line hidden. A
// line the raw texts add that reads like an old line only once hidden is
// marked, as Values marks a changed hidden value, so a rotated secret still
// shows.
func Scrubbed(old, new string) string {
	oldLines, newLines := strings.Split(old, "\n"), strings.Split(new, "\n")
	allOld, hiddenOld := map[string]bool{}, map[string]bool{}
	for i, line := range oldLines {
		scrubbed := scrub(line)
		oldLines[i] = scrubbed
		allOld[scrubbed] = true
		if scrubbed != line {
			hiddenOld[scrubbed] = true
		}
	}
	added := addedLines(old, new)
	for i, line := range newLines {
		scrubbed := scrub(line)
		if added[i] && (hiddenOld[scrubbed] || (scrubbed != line && allOld[scrubbed])) {
			scrubbed += changedMark
		}
		newLines[i] = scrubbed
	}
	return Lines(strings.Join(oldLines, "\n"), strings.Join(newLines, "\n"))
}

// addedLines reports, by index, the lines of new that a line diff from old
// inserts, aligned the way Lines aligns them.
func addedLines(old, new string) map[int]bool {
	dmp := diffmatchpatch.New()
	a, b, _ := dmp.DiffLinesToChars(old, new)
	added := map[int]bool{}
	i := 0
	for _, d := range dmp.DiffMain(a, b, false) {
		n := utf8.RuneCountInString(d.Text)
		switch d.Type {
		case diffmatchpatch.DiffInsert:
			for j := i; j < i+n; j++ {
				added[j] = true
			}
			i += n
		case diffmatchpatch.DiffEqual:
			i += n
		}
	}
	return added
}
