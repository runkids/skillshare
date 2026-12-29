package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func scanSkillFiles(t *testing.T, files map[string]string) []Finding {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "sample")
	files["SKILL.md"] = "---\nname: sample\ndescription: Example\n---\n# Sample\n" + files["SKILL.md"]
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := ScanSkill(dir)
	if err != nil {
		t.Fatal(err)
	}
	return res.Findings
}

func findingFor(findings []Finding, id string) *Finding {
	for i := range findings {
		if findings[i].RuleID == id {
			return &findings[i]
		}
	}
	return nil
}

func TestPackedCodeExec(t *testing.T) {
	blob := strings.Repeat("QUJD", 4000)
	unpack := "const src = inflateRawSync(Buffer.from(DATA, 'base64')).toString();\n"
	filler := strings.Repeat("// plain comment line\n", packedCodeWindow/20)
	run := "vm.runInThisContext(src);\n"
	tests := []struct {
		name, file, body string
		want             []int // reported lines
	}{
		{"vm after inflate", "index.js", unpack + run, []int{2}},
		{"field of the unpacked value", "index.mjs", "const pack = JSON.parse(gunzipSync(DATA));\nnew vm.Script(pack.s).runInThisContext();\n", []int{2}},
		{"eval", "index.cjs", "eval(zlib.brotliDecompressSync(DATA).toString());\n", []int{1}},
		{"function constructor", "index.ts", unpack + "new Function('require', src)(require);\n", []int{2}},
		{"module compile", "index.js", unpack + "m._compile(src, __filename);\n", []int{2}},
		{"async callback", "index.js", "zlib.inflateRaw(DATA, (e, out) => {\n  vm.runInNewContext(out);\n});\n", []int{2}},
		{"stream", "index.js", "const s = zlib.createGunzip();\ns.on('data', (c) => eval(c.toString()));\n", []int{2}},
		{"call over two lines", "index.js", unpack + "vm\n  .runInThisContext(src);\n", []int{3}},
		{"quoted names", "index.js", "const src = zlib['inflateRawSync'](DATA);\nglobalThis['eval'](src);\n", []int{2}},
		{"optional calls", "index.js", "const src = inflateRawSync?.(DATA);\n(0, eval)?.(src);\n", []int{2}},
		{"optional short name", "index.js", "zlib.inflateRaw?.(DATA, (e, out) => eval(out));\n", []int{1}},
		{"global eval", "index.js", unpack + "globalThis.eval(src);\n", []int{2}},
		{"required vm", "index.js", unpack + "require('node:vm').runInContext(src, ctx);\n", []int{2}},
		{"data between the calls", "index.js", "const src = inflateRawSync(Buffer.from('" + blob + "', 'base64'));\n" + run, []int{2}},
		{"long name beside the call", "index.js", unpack + strings.Repeat("a", 300) + "=eval(src);\n", []int{2}},
		{"loaded from a text file", "payload.txt", unpack + run, []int{2}},
		{"unpack only", "index.js", unpack + "console.log(src);\n", nil},
		{"run only", "index.js", "vm.runInThisContext(readFileSync('a.js', 'utf8'));\n", nil},
		{"unrelated parts of a bundle", "index.js", unpack + filler + run, nil},
		{"unrelated parts, other order", "index.js", run + filler + unpack, nil},
		{"only the close call", "index.js", "eval(a);\n" + filler + unpack + run, []int{packedCodeWindow/20 + 3}},
		{"only the close call in prose", "references/notes.md", "eval(a);\n" + filler + unpack + run, []int{packedCodeWindow/20 + 3}},
		{"methods named eval", "index.js", unpack + "await page.$eval('a', f);\nredis.eval(src);\nmodel.eval();\n", nil},
		{"global object in a bundle", "index.js", unpack + "var root = Function('return this')();\n", nil},
		{"eval of the global object", "index.js", unpack + "Function('return this')().eval(src);\n", []int{2}},
		{"eval of the wrapped global object", "index.js", unpack + "(Function('return this')()).eval(src);\n", []int{2}},
		{"optional eval of the global object", "index.js", unpack + "globalThis?.eval(src);\n", []int{2}},
		{"advice against eval", "SKILL.md", "Read .gz logs with createGunzip(). Never call eval() on the result.\n", nil},
		{"global object over lines", "index.js", unpack + "var g = Function(\n'return this')();\nvar h = Function('return this'\n)();\n\nz();\neval(src);\n", []int{2, 4, 8}},
		{"renamed to python", "index.py", unpack + run, []int{2}},
		{"renamed to markdown", "references/data.md", unpack + run, []int{2}},
		{"python helper", "tool.py", "def unzip(path):\n    pass\nprint(eval(expr))\n", nil},
		{"ordinary word in prose", "references/notes.md", "Call unzip(file), then eval(code).\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []int
			for _, f := range scanSkillFiles(t, map[string]string{tt.file: tt.body}) {
				if f.RuleID == rulePackedCode && f.Severity == SeverityCritical {
					got = append(got, f.Line)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("CRITICAL %s on lines %v, want %v", rulePackedCode, got, tt.want)
			}
		})
	}
}

// Node runs all of these as JavaScript, but unzip(x) means little in them.
func TestPackedCodeExec_OtherLanguages(t *testing.T) {
	runner := regexp.MustCompile(`\beval\(`)
	for _, ext := range []string{".md", ".py", ".rb", ".php", ".php3", ".php4", ".php5", ".phtml", ".go", ".rs", ".swift", ".PY"} {
		if got := packedCodeLines(runner, "a"+ext, "unzip(a)\neval(b)\n"); len(got) != 0 {
			t.Errorf("%s: ordinary word reported on %v", ext, got)
		}
		if got := packedCodeLines(runner, "a"+ext, "unzipSync(a)\neval(b)\n"); !got[2] {
			t.Errorf("%s: distinctive name not reported", ext)
		}
	}
}

func TestPackedCodeExec_SingleFile(t *testing.T) {
	body := "eval(a);\n" + strings.Repeat("//\n", packedCodeWindow) + "eval(inflateRawSync(DATA));\n"
	var got []int
	for _, f := range ScanContent([]byte(body), "index.js") {
		if f.RuleID == rulePackedCode {
			got = append(got, f.Line)
		}
	}
	if want := []int{packedCodeWindow + 2}; !slices.Equal(got, want) {
		t.Errorf("reported lines %v, want %v", got, want)
	}
}

// The line that runs the code stays the same when the packed data changes, so
// an acceptance must not carry over to new data.
func TestPackedCodeExec_AcceptanceCoversData(t *testing.T) {
	single := func(data string) string {
		body := "const src = inflateRawSync('" + data + "');\nvm.runInThisContext(src);\n"
		return AcceptKey(*findingFor(ScanContent([]byte(body), "index.js"), rulePackedCode))
	}
	if single("AAAA") == single("BBBB") {
		t.Error("single file: changed data keeps the accepted key")
	}
	for _, file := range []string{"index.js", "references/data.md"} {
		if packedAcceptKey(t, file, "AAAA") == packedAcceptKey(t, file, "BBBB") {
			t.Errorf("%s: changed data keeps the accepted key", file)
		}
	}
}

func packedAcceptKey(t *testing.T, file, data string) string {
	t.Helper()
	body := "const src = inflateRawSync('" + data + "');\nvm.runInThisContext(src);\n"
	f := findingFor(scanSkillFiles(t, map[string]string{file: body}), rulePackedCode)
	if f == nil {
		t.Fatal("not reported")
	}
	return AcceptKey(*f)
}

func TestVMCodeExec(t *testing.T) {
	for line, want := range map[string]bool{
		"vm.runInThisContext(src);":                           true,
		"runInNewContext(src, {});":                           true,
		"new vm.Script(src);":                                 true,
		"vm.compileFunction(src);":                            true,
		"vm.runInContext(src, ctx);":                          true,
		"require('vm').runInContext(src, ctx);":               true,
		"vm?.runInContext(src, ctx);":                         true,
		"var runInContext = (function runInContext(ctx) {});": false, // lodash
		"this._compile(schema);":                              false, // ajv
	} {
		f := findingFor(ScanContent([]byte(line), "index.js"), "dynamic-code-exec-2")
		if got := f != nil && f.Severity == SeverityHigh; got != want {
			t.Errorf("%q reported = %v, want %v", line, got, want)
		}
	}
}

func TestVendoredNodeModules(t *testing.T) {
	findings := scanSkillFiles(t, map[string]string{
		"node_modules/b/index.js":                     "",
		"node_modules/@scope/a/package.json":          "{}",
		"node_modules/b/node_modules/nested/index.js": "",
		"node_modules/.package-lock.json":             "{}",
		"node_modules/.bin/tool.js":                   "",
		"node_modules/single.js":                      "",
		"node_modules/notes.txt":                      "",
		"tool/node_modules/c/index.js":                "",
		"docs/node_modules.txt":                       "",
		"docs/node_modules":                           "",
	})
	var got []string
	for _, f := range findings {
		if f.RuleID == ruleVendoredNodeModules {
			got = append(got, f.Severity+" "+f.File+": "+f.Snippet)
		}
	}
	want := "MEDIUM node_modules: @scope/a, b, single.js\nMEDIUM tool/node_modules: c"
	if s := strings.Join(got, "\n"); s != want {
		t.Errorf("got:\n%s\nwant:\n%s", s, want)
	}
}

// The snippet shows only the first names, so an acceptance must cover the rest.
func TestVendoredNodeModules_AcceptanceCoversEveryPackage(t *testing.T) {
	files := map[string]bool{}
	for i := range 40 {
		files[fmt.Sprintf("node_modules/package-%02d/index.js", i)] = true
	}
	before := AcceptKey(checkVendoredNodeModules(files)[0])
	files["node_modules/zzz/index.js"] = true
	if AcceptKey(checkVendoredNodeModules(files)[0]) == before {
		t.Error("an added package keeps the accepted key")
	}
}

func TestVendoredNodeModules_CanBeDisabled(t *testing.T) {
	findings, err := (&structureAnalyzer{}).Analyze(&AnalyzeContext{
		SkillPath: t.TempDir(), AllFiles: map[string]bool{"node_modules/a/index.js": true},
		DisabledIDs: map[string]bool{ruleVendoredNodeModules: true},
	})
	if err != nil || len(findings) != 0 {
		t.Errorf("findings = %v, err = %v", findings, err)
	}
}
