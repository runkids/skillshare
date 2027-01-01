package launch

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// npm installs a command on Windows as a batch file that starts a program next to it, or a
// script with Node.js (npm/cmd-shim). cmd.exe reads the arguments of a batch file again: it
// fills in %NAME% and can take & for a second command, which a prompt may well contain.
const shimHeader = "@ECHO off\nGOTO start\n:find_dp0\nSET dp0=%~dp0\nEXIT /b\n:start\nSETLOCAL\nCALL :find_dp0\n"

// The whole file has to match: a script that asks for environment variables sets them in a line
// of its own, and only cmd.exe can fill those in. npm 12 moved PATHEXT to the last line.
var (
	shimProgram = regexp.MustCompile(`^"%dp0%\\([^"%]+\.exe)" +%\*\n$`)
	shimScript  = regexp.MustCompile(`^\nIF EXIST "%dp0%\\([\w.-]+)\.exe" \(\n  SET "_prog=%dp0%\\[\w.-]+\.exe"\n\) ELSE \(\n  SET "_prog=[\w.-]+"\n(?:  SET PATHEXT=%PATHEXT:;\.JS;=;%\n)?\)\n\n` +
		`(?:endLocal & goto #_undefined_# 2>NUL \|\| title %COMSPEC% & )?(?:set PATHEXT=%PATHEXT:;\.JS;=;% & )?"%_prog%" ([^"%^&|<>\n]*)"%dp0%\\([^"%]+)" %\*\n$`)
)

// isBatch reports whether Windows runs path with cmd.exe.
func isBatch(path string) bool {
	ext := filepath.Ext(path)
	return strings.EqualFold(ext, ".cmd") || strings.EqualFold(ext, ".bat")
}

// readShim returns the program an npm batch file starts and the arguments it puts first. ok is
// false for any other batch file.
func readShim(path string) (program string, leading []string, ok bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", nil, false
	}
	body, found := strings.CutPrefix(strings.ReplaceAll(string(data), "\r\n", "\n"), shimHeader)
	if !found {
		return "", nil, false
	}
	beside := func(rel string) string {
		return filepath.Join(filepath.Dir(path), filepath.FromSlash(strings.ReplaceAll(rel, `\`, "/")))
	}
	if m := shimProgram.FindStringSubmatch(body); m != nil {
		return beside(m[1]), nil, true
	}
	m := shimScript.FindStringSubmatch(body)
	if m == nil {
		return "", nil, false
	}
	program = beside(m[1] + ".exe")
	if _, err := os.Stat(program); err != nil {
		if program, err = exec.LookPath(m[1]); err != nil || isBatch(program) {
			return "", nil, false
		}
	}
	return program, append(strings.Fields(m[2]), beside(m[3])), true
}

// batchArgsError refuses arguments cmd.exe would change on their way through the batch file at
// path, even between the quotes batchCommandLine puts around them.
func batchArgsError(path string, args []string) error {
	for _, arg := range args {
		if i := strings.IndexAny(arg, "\"%\r\n"); i >= 0 {
			return fmt.Errorf("%s is a batch file, and Windows would change the %q in an argument; leave it out, or set the target's cli to the program the batch file starts", path, arg[i])
		}
	}
	return nil
}

// batchCommandLine is the command line that makes cmd.exe run the batch file at path. With /s it
// drops the outer quotes and reads the rest as typed, and /d skips the user's AutoRun command.
// The full path matters: cmd.exe looks for a bare name in the current folder first.
func batchCommandLine(path string, args []string) string {
	line := `cmd.exe /d /s /c ""` + path + `"`
	for _, arg := range args {
		if !plainWindowsArg.MatchString(arg) {
			// The program reads \" as a quote, so backslashes at the end are doubled.
			arg = `"` + arg + arg[len(strings.TrimRight(arg, `\`)):] + `"`
		}
		line += " " + arg
	}
	return line + `"`
}
