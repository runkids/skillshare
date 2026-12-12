//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package theme

import "testing"

func TestParseBackgroundReply(t *testing.T) {
	tests := []struct {
		reply string
		want  Mode
		ok    bool
	}{
		{"\x1b]11;rgb:ffff/ffff/ffff\x1b\\\x1b[1;1R", ModeLight, true},
		{"\x1b]11;rgb:1e1e/1e1e/1e1e\x07\x1b[3;9R", ModeDark, true},
		{"\x1b]11;rgb:fd/f6/e3\x07", ModeLight, true},
		{"\x1b[1;1R", "", false},
		{"\x1b]11;rgb:ffff/ffff\x07", "", false},
	}
	for _, tt := range tests {
		got, ok := parseBackgroundReply([]byte(tt.reply))
		if got != tt.want || ok != tt.ok {
			t.Errorf("parseBackgroundReply(%q) = %q, %v; want %q, %v", tt.reply, got, ok, tt.want, tt.ok)
		}
	}
}

func TestColorFGBGMode(t *testing.T) {
	tests := []struct {
		value string
		want  Mode
		ok    bool
	}{
		{"15;0", ModeDark, true},
		{"0;15", ModeLight, true},
		{"0;default;7", ModeLight, true},
		{"", "", false},
		{"15;default", "", false},
	}
	for _, tt := range tests {
		got, ok := colorFGBGMode(tt.value)
		if got != tt.want || ok != tt.ok {
			t.Errorf("colorFGBGMode(%q) = %q, %v; want %q, %v", tt.value, got, ok, tt.want, tt.ok)
		}
	}
}
