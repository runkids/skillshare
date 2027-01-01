package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/projectdir"
	"skillshare/internal/ui"
)

// loadGlobalConfigIfAny returns nil when there is no global config. One that
// exists but does not load is an error, not a reason to go on with defaults.
func loadGlobalConfigIfAny() (*config.Config, error) {
	cfg, err := config.Load()
	if err == nil {
		return cfg, nil
	}
	if _, statErr := os.Lstat(config.ConfigPath()); os.IsNotExist(statErr) {
		return nil, nil
	}
	return nil, err
}

// errProjectNotInitialized is what a project-mode command reports when the
// folder has no project and the command will not create one.
var errProjectNotInitialized = errors.New("project not initialized: run 'skillshare init -p' first")

type runMode int

const (
	modeAuto runMode = iota
	modeProject
	modeGlobal
)

// Preserve explicit scope in suggestions before auto detection.
func (mode runMode) hintSuffix() string {
	switch mode {
	case modeGlobal:
		return " -g"
	case modeProject:
		return " -p"
	default:
		return ""
	}
}

// Like ui.ModeLabel, this is presentation state for a single CLI invocation.
var hintFlag string

func useHintScope(mode runMode) func() {
	previous := hintFlag
	hintFlag = mode.hintSuffix()
	return func() { hintFlag = previous }
}

// scopedNext is for commands that accept the same scope as the caller.
func scopedNext(pairs ...string) {
	for i := 0; i < len(pairs); i += 2 {
		pairs[i] += hintFlag
	}
	ui.Next(pairs...)
}

// parseModeArgs preserves the next token of each value-taking option for the
// command parser, even when that value looks like a mode flag.
func parseModeArgs(args []string, valueFlags ...string) (runMode, []string, error) {
	mode := modeAuto
	rest := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		if slices.Contains(valueFlags, args[i]) {
			rest = append(rest, args[i])
			if i+1 < len(args) {
				i++
				rest = append(rest, args[i])
			}
			continue
		}
		switch args[i] {
		case "--project", "-p":
			if mode == modeGlobal {
				return modeAuto, nil, fmt.Errorf("--project and --global are mutually exclusive")
			}
			mode = modeProject
		case "--global", "-g":
			if mode == modeProject {
				return modeAuto, nil, fmt.Errorf("--project and --global are mutually exclusive")
			}
			mode = modeGlobal
		default:
			rest = append(rest, args[i])
		}
	}

	return mode, rest, nil
}

// unknownArg is the error for an argument a command does not take. A command
// that skipped it would run without what the user asked for: with --dryrun,
// for real.
func unknownArg(arg string) error {
	if strings.HasPrefix(arg, "-") {
		return fmt.Errorf("unknown option: %s", arg)
	}
	return fmt.Errorf("unexpected argument: %s", arg)
}

// applyModeLabel sets ui.ModeLabel when in project mode.
// Call after mode is resolved and before any UI output.
func applyModeLabel(mode runMode) {
	if mode == modeProject {
		ui.ModeLabel = "project"
	}
}

func modeString(mode runMode) string {
	if mode == modeProject {
		return "project"
	}
	return "global"
}

// resolveAutoMode turns modeAuto into modeProject when cwd has a project
// config and into modeGlobal otherwise. Explicit modes pass through unchanged.
func resolveAutoMode(mode runMode, cwd string) runMode {
	if mode != modeAuto {
		return mode
	}
	if projectConfigExists(cwd) {
		return modeProject
	}
	return modeGlobal
}

func projectConfigExists(root string) bool {
	_, ok := projectdir.Find(root)
	return ok
}

func ensureProjectConfig(root string) error {
	return prepareProjectConfig(root, false, true)
}

// ensureProjectConfigFor is ensureProjectConfig for a command with --dry-run:
// a preview only reads, so it refuses an uninitialized project instead of
// creating one. The caller reports the error, as with ensureProjectConfig.
func ensureProjectConfigFor(root string, dryRun bool) error {
	return prepareProjectConfig(root, false, !dryRun)
}

// projectSetupError is a failure to find or create the project, before the
// command did any work, so --json reports it as a bare error object.
type projectSetupError struct{ error }

func (e projectSetupError) Unwrap() error { return e.error }

// requireProjectConfig refuses to run a read-only command in a project that is
// not initialized. Under --json the error is printed as a JSON object.
func requireProjectConfig(root string, jsonOutput bool) error {
	return prepareProject(root, jsonOutput, false)
}

// prepareProject readies a project for a command that writes (writes is true),
// initializing it when that is safe, or that only reads, refusing it when it is
// not initialized. Under --json a failure is printed as a JSON object.
func prepareProject(root string, jsonOutput, writes bool) error {
	err := prepareProjectConfig(root, jsonOutput, writes)
	if err != nil && jsonOutput {
		return writeJSONError(err)
	}
	return err
}

// prepareProjectConfig initializes a project that has no config when that is
// safe. A command that writes (allowFresh) initializes a folder with no project
// directory. Any command regenerates the config of a shared skills repo from
// 'init -p --config local', which gitignores config.yaml so every developer
// writes their own. A project directory that holds skills or agents but lost a
// config it does not ignore is never re-initialized, since an empty config would
// drop its targets. A read-only command initializes nothing else, including a
// project directory left with only logs or empty folders.
func prepareProjectConfig(root string, jsonOutput, allowFresh bool) error {
	if projectConfigExists(root) {
		return nil
	}
	if dir, ok := projectdir.FindPartial(root); ok {
		gitignored, err := isConfigGitignored(dir)
		if err != nil || !gitignored {
			if projectDirHasContent(dir) {
				return fmt.Errorf(
					"%s/ in %s holds skills or agents but has no %s\n"+
						"Restore it from version control, or run 'skillshare init -p' to write a new one",
					filepath.Base(dir), root, projectdir.ConfigFileName)
			}
			if !allowFresh {
				return errProjectNotInitialized
			}
		}
	} else if !allowFresh {
		return errProjectNotInitialized
	}

	setupUI := newJSONUISuppressor(jsonOutput)
	defer setupUI.Flush()
	return performProjectInit(root, projectInitOptions{})
}

// regeneratesProjectConfig reports whether prepareProjectConfig writes a config
// even for a command that only reads: the project ignores it and it is missing.
func regeneratesProjectConfig(root string) bool {
	if projectConfigExists(root) {
		return false
	}
	dir, ok := projectdir.FindPartial(root)
	if !ok {
		return false
	}
	gitignored, err := isConfigGitignored(dir)
	return err == nil && gitignored
}

// projectDirHasContent reports whether the project directory holds authored
// skills or agents that a regenerated config would no longer describe.
func projectDirHasContent(dir string) bool {
	for _, name := range []string{"skills", "agents"} {
		entries, err := os.ReadDir(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), ".") {
				return true
			}
		}
	}
	return false
}

func parseSingleName(args []string, noun string, printHelp func()) (string, error) {
	var names []string
	options := true
	for _, arg := range args {
		switch {
		case options && arg == "--":
			options = false
		case options && strings.HasPrefix(arg, "-"):
			return "", fmt.Errorf("unknown option: %s", arg)
		default:
			names = append(names, arg)
		}
	}
	if len(names) > 1 {
		return "", fmt.Errorf("unexpected argument: %s", names[1])
	}
	if len(names) == 0 || names[0] == "" {
		printHelp()
		return "", fmt.Errorf("%s name is required", noun)
	}
	return names[0], nil
}
