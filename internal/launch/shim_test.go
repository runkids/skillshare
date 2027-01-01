package launch

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Written by npm/cmd-shim: 9.0.0 and earlier, and 9.0.2, which npm 12 brings.
const (
	npmScript = `
IF EXIST "%dp0%\node.exe" (
  SET "_prog=%dp0%\node.exe"
) ELSE (
  SET "_prog=node"
  SET PATHEXT=%PATHEXT:;.JS;=;%
)

endLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & "%_prog%"  "%dp0%\node_modules\tool\cli.js" %*
`
	npm12Script = `
IF EXIST "%dp0%\node.exe" (
  SET "_prog=%dp0%\node.exe"
) ELSE (
  SET "_prog=node"
)

endLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & set PATHEXT=%PATHEXT:;.JS;=;% & "%_prog%" --no-warnings "%dp0%\node_modules\tool\cli.js" %*
`
)

func TestReadShim(t *testing.T) {
	dir := t.TempDir()
	node := filepath.Join(dir, "node.exe")
	for _, tt := range []struct {
		name, body string
		want       []string // program, then leading arguments; nil when not recognized
	}{
		{"program", shimHeader + `"%dp0%\node_modules\@anthropic-ai\claude-code\bin\claude.exe"   %*` + "\n",
			[]string{filepath.Join(dir, "node_modules/@anthropic-ai/claude-code/bin/claude.exe")}},
		{"script", shimHeader + npmScript, []string{node, filepath.Join(dir, "node_modules/tool/cli.js")}},
		{"script, npm 12", shimHeader + npm12Script, []string{node, "--no-warnings", filepath.Join(dir, "node_modules/tool/cli.js")}},
		{"script with variables", shimHeader + "@SET NODE_ENV=production\n" + npmScript, nil},
		{"batch file behind npm's", shimHeader + `"%dp0%\node_modules\tool\run.cmd"   %*` + "\n", nil},
		{"another batch file", "@echo off\nset X=1\nclaude.exe %*\n", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(node, nil, 0o755); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "tool.cmd")
			if err := os.WriteFile(path, []byte(strings.ReplaceAll(tt.body, "\n", "\r\n")), 0o644); err != nil {
				t.Fatal(err)
			}
			program, leading, ok := readShim(path)
			if got := append([]string{program}, leading...); ok != (tt.want != nil) || ok && !slices.Equal(got, tt.want) {
				t.Errorf("got %q, %v; want %q", got, ok, tt.want)
			}
		})
	}
}

func TestBatchArgsError(t *testing.T) {
	for arg, refused := range map[string]bool{
		"--resume": false, "fix (this) & that!": false, `C:\my dir\`: false, "": false,
		"a&b": false, "(a)": false, "100%": true, `say "hi"`: true, "two\nlines": true,
	} {
		if err := batchArgsError("tool.cmd", []string{"-p", arg}); (err != nil) != refused {
			t.Errorf("%q: error = %v, want refused %v", arg, err, refused)
		}
	}
}

func TestBatchCommandLine(t *testing.T) {
	got := batchCommandLine(`C:\my tools\agent.cmd`, []string{"--resume", "a&b", `C:\my dir\`, ""})
	if want := `cmd.exe /d /s /c ""C:\my tools\agent.cmd" --resume "a&b" "C:\my dir\\" """`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
