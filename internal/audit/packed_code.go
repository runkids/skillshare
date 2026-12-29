package audit

import (
	"path/filepath"
	"regexp"
	"strings"
)

const (
	// rulePackedCode reports code that is unpacked and run in one place.
	rulePackedCode = "packed-code-exec-0"
	// packedCodeWindow is how close the two must be, in bytes without quoted
	// encoded data. A bundle can hold both for unrelated reasons.
	packedCodeWindow = 2000
)

var (
	// Names distinctive enough without a call, which also finds an import and
	// zlib["inflateRawSync"](x).
	packedDecoderRe = regexp.MustCompile(`\b(?:inflate|inflateRaw|gunzip|unzip|brotliDecompress|zstdDecompress)Sync\b` +
		`|\bcreate(?:Inflate|InflateRaw|Gunzip|Unzip|BrotliDecompress|ZstdDecompress)\b|\bDecompressionStream\b`)
	// Also the ordinary words, when called.
	packedAnyDecoderRe = regexp.MustCompile(packedDecoderRe.String() +
		`|\b(?:inflate|inflateRaw|gunzip|unzip|brotliDecompress|zstdDecompress)\s*(?:\?\.\s*)?\(`)
	// Quoted encoded data, which holds no call, and eval() without an argument,
	// which runs nothing and is how prose names the function.
	packedDataRe = regexp.MustCompile("[\"'`][A-Za-z0-9+/=_-]{40,}[\"'`]" + `|\beval\([ \t]*\)`)
	// The usual way to reach the global object, which runs no hidden code. Like
	// packedDataRe it stays on one line, so that line numbers hold.
	packedGlobalRe = regexp.MustCompile(`\bFunction\([ \t]*["']return this;?["'][ \t]*\)(?:[ \t]*\([ \t]*\))?`)
)

// packedCodeLines returns the lines, counted from 1, where a match of runner,
// the calls that run a string as code, is close to a decompression call.
// Every file counts, because Node's require runs an unknown extension as
// JavaScript. In prose and other languages unzip(x) can be anything, so only
// the distinctive names count there.
func packedCodeLines(runner *regexp.Regexp, filename, text string) map[int]bool {
	decoder := packedAnyDecoderRe
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".md", ".py", ".rb", ".php", ".php3", ".php4", ".php5", ".phtml", ".go", ".rs", ".swift":
		decoder = packedDecoderRe
	}
	if !decoder.MatchString(text) {
		return nil
	}
	text = packedGlobalRe.ReplaceAllString(packedDataRe.ReplaceAllString(text, ""), "globalThis")
	decoders := decoder.FindAllStringIndex(text, -1)
	lines := map[int]bool{}
	line, pos, d := 1, 0, 0
	for _, run := range runner.FindAllStringIndex(text, -1) {
		line += strings.Count(text[pos:run[0]], "\n")
		pos = run[0]
		for d < len(decoders) && decoders[d][0] < pos-packedCodeWindow {
			d++
		}
		if d < len(decoders) && decoders[d][0] <= pos+packedCodeWindow {
			lines[line+strings.Count(text[pos:run[1]], "\n")] = true
		}
	}
	return lines
}
