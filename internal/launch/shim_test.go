package launch

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const npmRuntime = `
IF EXIST "%dp0%\node.exe" (
  SET "_prog=%dp0%\node.exe"
) ELSE (
  SET "_prog=node"
  SET PATHEXT=%PATHEXT:;.JS;=;%
)

`

func TestReadShim(t *testing.T) {
	dir := t.TempDir()
	node := filepath.Join(dir, "node.exe")
	for _, tt := range []struct {
		name, body string
		want       []string // program, then leading arguments; nil when not recognized
	}{
		{"program", shimHeader + `"%dp0%\node_modules\@anthropic-ai\claude-code\bin\claude.exe"   %*` + "\n",
			[]string{filepath.Join(dir, "node_modules/@anthropic-ai/claude-code/bin/claude.exe")}},
		{"script", shimHeader + npmRuntime + `endLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & "%_prog%"  "%dp0%\node_modules\@openai\codex\bin\codex.js" %*` + "\n",
			[]string{node, filepath.Join(dir, "node_modules/@openai/codex/bin/codex.js")}},
		{"script with node options", shimHeader + npmRuntime + `endLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & "%_prog%" --no-warnings "%dp0%\node_modules\tool\cli.js" %*` + "\n",
			[]string{node, "--no-warnings", filepath.Join(dir, "node_modules/tool/cli.js")}},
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
		"a&b": true, "100%": true, `say "hi"`: true, "two\nlines": true, "(a)": true,
	} {
		if err := batchArgsError("tool.cmd", []string{"-p", arg}); (err != nil) != refused {
			t.Errorf("%q: error = %v, want refused %v", arg, err, refused)
		}
	}
}
