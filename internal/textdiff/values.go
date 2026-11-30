package textdiff

import (
	"bytes"
	"encoding/json"
	"net/url"
	"reflect"
	"regexp"
	"sort"
	"strings"
)

// mask stands for a value Values hides.
const mask = "••••"

// secretName is a field whose value may be a credential. It errs towards
// hiding: env and header values are hidden whatever their own names are.
var secretName = regexp.MustCompile(`(?i)(env|header|token|secret|passw|api.?key|auth|credential|key|bearer|cookie|jwt|private|session)`)

// inlineSecret is a credential written inside a longer string, such as
// "Authorization: Bearer x" in a command or "--token=x" in an argument.
var inlineSecret = regexp.MustCompile(`(?i)\b((?:authorization|x-api-key|api[-_]?key|access[-_]?token|token|secret|password|passwd|bearer|cookie)["']?(?:\s*[:=]\s*|\s+)["']?)((?:bearer\s+)?)([^\s"',;&]+)`)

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
			y = s + " (changed)"
		} else {
			y = mask + " (changed)"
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
	return ok && strings.HasPrefix(flag, "-") && !strings.Contains(flag, "=") && secretName.MatchString(flag)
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

// scrub hides the credentials a string may carry: a URL's user and query, and
// a credential written after its name.
func scrub(s string) string {
	if u, err := url.Parse(s); err == nil && u.Scheme != "" && u.Host != "" && (u.User != nil || u.RawQuery != "") {
		out := u.Scheme + "://"
		if u.User != nil {
			out += mask + "@"
		}
		out += u.Host + u.EscapedPath()
		if u.RawQuery != "" {
			out += "?" + mask
		}
		return out
	}
	return inlineSecret.ReplaceAllString(s, "${1}${2}"+mask)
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

// Scrubbed is Lines with the credentials written inside each line hidden.
func Scrubbed(old, new string) string {
	return Lines(scrubLines(old), scrubLines(new))
}

func scrubLines(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = inlineSecret.ReplaceAllString(line, "${1}${2}"+mask)
	}
	return strings.Join(lines, "\n")
}
