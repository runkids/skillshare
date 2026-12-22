package audit

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// A JavaScript constant initialised from a regex literal or RegExp holds a
// RegExp, so `NAME.exec(` on it is a pattern match, not code execution. The
// constant is usually declared lines above its use, so the whole file is
// read. A name the file also binds any other way (a parameter, destructuring,
// catch, import, a plain assignment) may hold something else where it is
// used, as in minified code that reuses one-letter names, and is not trusted.
var (
	jsExecReceiverRe = regexp.MustCompile(`([A-Za-z_$][\w$]*)\s*\.\s*exec\s*\(`)
	jsRegexConstRe   = regexp.MustCompile(`\bconst\s+([A-Za-z_$][\w$]*)\s*=\s*`)
	jsAssignRe       = regexp.MustCompile(`(?:^|[^\w$.])([A-Za-z_$][\w$]*)\s*=(?:[^=>]|$)`)
	jsIdentRe        = regexp.MustCompile(`[A-Za-z_$][\w$]*`)
	jsRegexValueRe   = regexp.MustCompile(`^(?:/(?:\\.|\[(?:\\.|[^\]\\\n])*\]|[^/\\\n\[])+/[dgimsuvy]*|(?:new\s+)?RegExp\s*\([^()\n]*\))`)
	jsWordRe         = regexp.MustCompile(`^[A-Za-z_$][\w$]*`)
	// The `)` that closes a parameter list: before `{` or `=>`, with an
	// optional TypeScript return type.
	jsParamEndRe = regexp.MustCompile(`\)\s*(?::[^;{}=()]*)?(?:=>|\{)`)
	jsControlRe  = regexp.MustCompile(`(?:^|[^\w$.])(?:if|while|for|switch|with)\s*$`)
	// Bindings without a plain `=`; each match's first group lists names.
	jsOtherBindingRes = []*regexp.Regexp{
		regexp.MustCompile(`\b(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*(?:[^\s=]|$)`), // no initializer: for-of, `let x;`
		regexp.MustCompile(`\b(?:const|let|var)\s*([{\[][^=;]*)`),                     // destructuring
		regexp.MustCompile(`\b(?:function|class)\s*\*?\s*([A-Za-z_$][\w$]*)`),         // declared name
		regexp.MustCompile(`(?:^|[^\w$.])([A-Za-z_$][\w$]*)\s*=>`),                    // single arrow parameter
		regexp.MustCompile(`\bcatch\s*\(\s*([A-Za-z_$][\w$]*)`),
		regexp.MustCompile(`\bimport\b([^;'"]*?)\bfrom\b`),
	}
)

// regexReceiverExclude returns an exclude for `.exec(` on the file's trusted
// RegExp constants, or nil when there are none. `keep` is the character before
// the name, kept so `eval(re.exec(s))` still reports.
func regexReceiverExclude(text string) *regexp.Regexp {
	if !strings.Contains(text, ".exec") || !strings.Contains(text, "const") {
		return nil
	}
	receivers := map[string]bool{}
	for _, m := range jsExecReceiverRe.FindAllStringSubmatch(text, -1) {
		receivers[m[1]] = true
	}
	trusted := map[string]bool{}
	for _, m := range jsRegexConstRe.FindAllStringSubmatchIndex(text, -1) {
		if name := text[m[2]:m[3]]; receivers[name] && jsRegexValue(text[m[1]:]) {
			trusted[name] = true
		}
	}
	if len(trusted) == 0 {
		return nil
	}
	for _, m := range jsAssignRe.FindAllStringSubmatchIndex(text, -1) {
		name := text[m[2]:m[3]]
		rhs := strings.TrimLeft(text[strings.IndexByte(text[m[3]:], '=')+m[3]+1:], " \t\r\n")
		if !jsRegexValue(rhs) {
			delete(trusted, name)
		}
	}
	// Parameters, found by walking back from the closing `)` so defaults and
	// types that hold parentheses are covered.
	for _, m := range jsParamEndRe.FindAllStringIndex(text, -1) {
		open := jsOpenParen(text, m[0])
		if open < 0 {
			return nil
		}
		if jsControlRe.MatchString(text[max(0, open-16):open]) {
			continue
		}
		for _, name := range jsIdentRe.FindAllString(text[open:m[0]], -1) {
			delete(trusted, name)
		}
	}
	for _, re := range jsOtherBindingRes {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			for _, name := range jsIdentRe.FindAllString(m[1], -1) {
				delete(trusted, name)
			}
		}
	}
	if len(trusted) == 0 {
		return nil
	}
	names := make([]string, 0, len(trusted))
	for name := range trusted {
		names = append(names, regexp.QuoteMeta(name))
	}
	sort.Strings(names)
	return regexp.MustCompile(`(?P<keep>^|[^\w$.])(?:` + strings.Join(names, "|") + `)\s*\.\s*exec\s*\(`)
}

// jsRegexValue reports whether s starts with a whole RegExp value: a regex
// literal or RegExp call that ends the expression, so `/x/ && cp` or
// `/x/.test(s) ? cp : 0`, on one line or continued on the next, is not one.
func jsRegexValue(s string) bool {
	m := jsRegexValueRe.FindStringIndex(s)
	if m == nil {
		return false
	}
	rest := s[m[1]:]
	next := strings.TrimLeft(rest, " \t\r\n")
	if next == "" || strings.IndexByte(";,)}", next[0]) >= 0 {
		return true
	}
	// Without a semicolon a new statement can start on the next line.
	if !strings.Contains(rest[:len(rest)-len(next)], "\n") {
		return false
	}
	word := jsWordRe.FindString(next)
	return word != "" && word != "in" && word != "instanceof"
}

// jsSourceFile reports whether filename is JavaScript or TypeScript, the only
// files whose RegExp constants are trusted.
func jsSourceFile(filename string) bool {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".js", ".mjs", ".cjs", ".jsx", ".ts", ".mts", ".cts", ".tsx":
		return true
	}
	return false
}

// jsOpenParen returns the `(` matching the `)` at close, or -1 when none is
// found within jsParamScanLimit bytes; the caller then trusts no name.
func jsOpenParen(text string, close int) int {
	depth := 0
	for i := close; i >= 0 && close-i < jsParamScanLimit; i-- {
		switch text[i] {
		case ')':
			depth++
		case '(':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

const jsParamScanLimit = 4096
