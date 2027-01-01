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

var (
	shimProgram = regexp.MustCompile(`(?m)^"%dp0%\\([^"%]+)"\s+%\*$`)
	shimScript  = regexp.MustCompile(`(?m)^(?:endLocal & goto #_undefined_# 2>NUL \|\| title %COMSPEC% & )?"%_prog%" +([^"%]*)"%dp0%\\([^"%]+)"\s+%\*$`)
	shimRuntime = regexp.MustCompile(`(?m)^  SET "_prog=([A-Za-z0-9_.-]+)"$`)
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
	script, runtime := shimScript.FindStringSubmatch(body), shimRuntime.FindStringSubmatch(body)
	if script == nil || runtime == nil {
		return "", nil, false
	}
	program = beside(runtime[1] + ".exe")
	if _, err := os.Stat(program); err != nil {
		if program, err = exec.LookPath(runtime[1]); err != nil || isBatch(program) {
			return "", nil, false
		}
	}
	return program, append(strings.Fields(script[1]), beside(script[2])), true
}

// batchArgsError refuses arguments cmd.exe would change on their way through the batch file at
// path. Go puts an argument in quotes only when it holds a space.
func batchArgsError(path string, args []string) error {
	for _, arg := range args {
		unsafe := "\"%\r\n"
		if !strings.ContainsAny(arg, " \t") {
			unsafe += "^&|<>()"
		}
		if i := strings.IndexAny(arg, unsafe); i >= 0 {
			return fmt.Errorf("%s is a batch file, and Windows would change the %q in an argument; leave it out, or set the target's cli to the program the batch file starts", path, arg[i])
		}
	}
	return nil
}
