package shell

import (
	"runtime"
	"testing"
)

func TestShellArg(t *testing.T) {
	cases := map[string]string{
		"/a/b": "/a/b", "/tmp/RUNNER~1/app": "/tmp/RUNNER~1/app",
		"~app": "'~app'", "claude,cursor": "'claude,cursor'", "a b": "'a b'", "": "''",
		`a"$b`: `'a"$b'`, "a`b!": "'a`b!'", "a'b": `'a'\''b'`,
	}
	if runtime.GOOS == "windows" {
		cases = map[string]string{
			`C:\work\RUNNER~1\app`: `C:\work\RUNNER~1\app`,
			"~app":                 `"~app"`, "claude,cursor": `"claude,cursor"`, "a b": `"a b"`, "": `""`,
			`C:\work\$tmp\app`:   `'C:\work\$tmp\app'`,
			"C:\\work\\a`b\\app": "'C:\\work\\a`b\\app'",
			`C:\work\it's $app`:  `'C:\work\it''s $app'`,
		}
	}
	for in, want := range cases {
		if got := Arg(in); got != want {
			t.Errorf("Arg(%q) = %q, want %q", in, got, want)
		}
	}
}
