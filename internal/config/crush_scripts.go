package config

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

// crushPlugins are the plugin scripts Crush runs from its global plugins folder, in its
// order (internal/plugins Scripts): the *.sh files in it or one folder down, without
// hidden ones, sorted by path.
func crushPlugins(root string) []string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var scripts []string
	add := func(dir string, entries []os.DirEntry) {
		for _, entry := range entries {
			if name := entry.Name(); !entry.IsDir() && strings.HasSuffix(name, ".sh") && !strings.HasPrefix(name, ".") {
				scripts = append(scripts, filepath.Join(dir, name))
			}
		}
	}
	add(root, entries)
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			dir := filepath.Join(root, entry.Name())
			inner, _ := os.ReadDir(dir)
			add(dir, inner)
		}
	}
	slices.Sort(scripts)
	return scripts
}

// isCrushScript reports whether Crush runs file as Bash rather than reading it as JSON.
func isCrushScript(file string) bool {
	return filepath.Base(file) == "crushrc" || strings.HasSuffix(file, ".sh")
}

// readCrushScript returns the folders a crushrc or plugin script adds with plain
// `option global-skill-path` lines at its top level, after its last
// `option reset global-skill-path`. Crush runs the script and skillshare does not, so a
// line inside a condition, loop or function is skipped, as is a folder that needs a
// command or a variable the script sets.
func readCrushScript(data []byte) []string {
	file, err := syntax.NewParser().Parse(bytes.NewReader(data), "")
	if err != nil {
		return nil
	}
	assigned := map[string]bool{}
	syntax.Walk(file, func(node syntax.Node) bool {
		if assign, ok := node.(*syntax.Assign); ok && assign.Name != nil {
			assigned[assign.Name.Value] = true
		}
		return true
	})
	cfg := &expand.Config{Env: expand.ListEnviron(os.Environ()...)}
	var dirs []string
	for _, stmt := range file.Stmts {
		// Keep only folders Crush certainly adds: a reset that may run clears the earlier
		// ones, and the script may stop where a statement may exit or return.
		reset, stops := mayRun(stmt)
		if reset {
			dirs = nil
		}
		if stops {
			break
		}
		call, ok := stmt.Cmd.(*syntax.CallExpr)
		if !ok || stmt.Negated || stmt.Background || len(call.Assigns) > 0 || len(call.Args) < 3 || call.Args[0].Lit() != "option" {
			continue
		}
		switch call.Args[1].Lit() {
		case "global-skill-path":
			if usesVariable(call.Args[2], assigned) {
				continue
			}
			dir, err := expand.Literal(cfg, call.Args[2])
			if err != nil {
				continue
			}
			if dir = crushPath(dir); filepath.IsAbs(dir) {
				dirs = append(dirs, filepath.Clean(dir))
			}
		}
	}
	return dirs
}

// mayRun reports whether stmt holds an `option reset global-skill-path`, anywhere in it,
// and whether it may exit the script: an exit or return outside a function body.
func mayRun(stmt *syntax.Stmt) (reset, stops bool) {
	syntax.Walk(stmt, func(node syntax.Node) bool {
		switch node := node.(type) {
		case *syntax.FuncDecl:
			reset = reset || mayReset(node)
			return false
		case *syntax.CallExpr:
			switch {
			case len(node.Args) >= 3 && node.Args[0].Lit() == "option" && node.Args[1].Lit() == "reset" && node.Args[2].Lit() == "global-skill-path":
				reset = true
			case len(node.Args) > 0 && (node.Args[0].Lit() == "exit" || node.Args[0].Lit() == "return"):
				stops = true
			}
		}
		return true
	})
	return reset, stops
}

// mayReset reports whether a function body holds an `option reset global-skill-path`.
func mayReset(fn *syntax.FuncDecl) bool {
	reset, _ := mayRun(fn.Body)
	return reset
}

// usesVariable reports whether word expands one of names.
func usesVariable(word *syntax.Word, names map[string]bool) bool {
	found := false
	syntax.Walk(word, func(node syntax.Node) bool {
		if param, ok := node.(*syntax.ParamExp); ok && param.Param != nil && names[param.Param.Value] {
			found = true
		}
		return !found
	})
	return found
}
