package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/projectdir"
	"skillshare/internal/ui"
)

type runMode int

const (
	modeAuto runMode = iota
	modeProject
	modeGlobal
)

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
	return ensureProjectConfigQuiet(root, false)
}

func ensureProjectConfigQuiet(root string, jsonOutput bool) error {
	return prepareProjectConfig(root, jsonOutput, true)
}

func requireProjectConfig(root string, jsonOutput bool) error {
	err := prepareProjectConfig(root, jsonOutput, false)
	if err != nil && jsonOutput {
		return writeJSONError(err)
	}
	return err
}

func prepareProjectConfig(root string, jsonOutput, allowFresh bool) error {
	if projectConfigExists(root) {
		return nil
	}
	if dir, ok := projectdir.FindPartial(root); ok {
		gitignored, err := isConfigGitignored(dir)
		if (err != nil || !gitignored) && projectDirHasContent(dir) {
			return fmt.Errorf(
				"%s/ in %s holds skills or agents but has no %s\n"+
					"Restore it from version control, or run 'skillshare init -p' to write a new one",
				filepath.Base(dir), root, projectdir.ConfigFileName)
		}
	} else if !allowFresh {
		return fmt.Errorf("project not initialized: run 'skillshare init -p' first")
	}

	setupUI := newJSONUISuppressor(jsonOutput)
	defer setupUI.Flush()
	return performProjectInit(root, projectInitOptions{})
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
