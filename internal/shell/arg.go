package shell

import (
	"runtime"
	"strings"
)

// Arg leaves simple arguments bare, including non-leading tildes. Unix
// shells use literal single quotes; ordinary Windows arguments use double
// quotes for cmd.exe too. Windows expansion characters require PowerShell's
// literal quotes and a shell label at the command's call site.
func Arg(s string) string {
	safe := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-.~/:@+="
	if runtime.GOOS == "windows" {
		safe += `\`
	}
	if s != "" && !strings.HasPrefix(s, "~") && strings.Trim(s, safe) == "" {
		return s
	}
	if runtime.GOOS == "windows" {
		if strings.ContainsAny(s, "$`%!") {
			return "'" + strings.ReplaceAll(s, "'", "''") + "'"
		}
		return `"` + s + `"`
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
