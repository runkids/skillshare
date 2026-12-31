package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/projects"
	"skillshare/internal/sourcelink"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
	"skillshare/internal/uninstall"
	"skillshare/internal/utils"
)

// linkScope is what link and unlink need from the global or project config.
type linkScope struct {
	source       string
	targets      []string // skills paths of the active sync targets
	trashDir     string
	configPath   string // oplog location
	follow       bool   // follow_source_links
	enable       func() error
	ignoreLink   func(name string) (string, error)
	unignoreLink func(name string) error
	flags        string // appended to suggested commands
	release      func() // gives the project back to other commands
}

// splitLinkArgs separates the mode flags from the command's own arguments.
func splitLinkArgs(args []string) (runMode, []string, error) {
	// Keep mode flags after -- as positional names or paths.
	var positional []string
	if i := slices.Index(args, "--"); i >= 0 {
		positional, args = args[i:], args[:i]
	}
	mode, rest, err := parseModeArgs(args, "--name")
	if err != nil {
		return mode, nil, err
	}
	return mode, append(rest, positional...), nil
}

// linkConfigPath is where link logs a request it rejects before loading the
// scope. A project folder not set up yet gets no log; oplog skips it.
func linkConfigPath(mode runMode) string {
	if cwd, err := os.Getwd(); err == nil && resolveAutoMode(mode, cwd) == modeProject {
		return config.ProjectConfigPath(cwd)
	}
	return config.ConfigPath()
}

// loadLinkScope loads, and in project mode initializes, the config. Callers
// check their arguments first, so a usage error leaves a fresh folder alone,
// and call release when they are done.
func loadLinkScope(mode runMode) (*linkScope, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("cannot determine working directory: %w", err)
	}
	mode = resolveAutoMode(mode, cwd)
	applyModeLabel(mode)

	if mode == modeProject {
		release, err := lockProjectChange(cwd, false, false)
		if err != nil {
			return nil, err
		}
		scope, err := loadProjectLinkScope(cwd)
		if err != nil {
			release()
			return nil, err
		}
		scope.release = release
		return scope, nil
	}

	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return &linkScope{
		source:     cfg.EffectiveSkillsSource(),
		targets:    config.SkillsTargetPaths(cfg.Targets),
		trashDir:   trash.TrashDir(),
		configPath: config.ConfigPath(),
		follow:     cfg.FollowSourceLinks,
		enable: func() error {
			cfg.FollowSourceLinks = true
			return cfg.Save()
		},
		release: func() {},
	}, nil
}

func loadProjectLinkScope(cwd string) (*linkScope, error) {
	if err := ensureProjectConfig(cwd); err != nil {
		return nil, err
	}
	cfg, err := config.LoadProject(cwd)
	if err != nil {
		return nil, fmt.Errorf("failed to load project config: %w", err)
	}
	resolved, _ := config.ResolveValidProjectTargets(cwd, cfg)
	source := cfg.EffectiveSkillsSource(cwd)
	return &linkScope{
		source:     source,
		targets:    config.SkillsTargetPaths(resolved),
		trashDir:   trash.ProjectTrashDir(cwd),
		configPath: config.ProjectConfigPath(cwd),
		follow:     cfg.FollowSourceLinks,
		enable: func() error {
			cfg.FollowSourceLinks = true
			return cfg.Save(cwd)
		},
		ignoreLink: func(name string) (string, error) {
			return config.IgnoreProjectSourceLink(cwd, source, name)
		},
		unignoreLink: func(name string) error {
			return config.UnignoreProjectSourceLink(cwd, source, name, cfg)
		},
		flags: " --project",
	}, nil
}

func cmdLink(args []string) error {
	start := time.Now()
	if wantsHelp(optionArgs(args)) {
		printLinkHelp()
		return nil
	}
	mode, rest, err := splitLinkArgs(args)
	if err != nil {
		return err
	}

	var path, name string
	enable := false
	options := true
	for i := 0; i < len(rest); i++ {
		switch arg := rest[i]; {
		case options && arg == "--":
			options = false
		case options && arg == "--name":
			i++
			if i >= len(rest) {
				return fmt.Errorf("--name requires a value")
			}
			name = rest[i]
		case options && arg == "--enable":
			enable = true
		case options && (arg == "--help" || arg == "-h"):
			printLinkHelp()
			return nil
		case options && strings.HasPrefix(arg, "-"):
			return fmt.Errorf("unknown option: %s", arg)
		case path != "":
			return fmt.Errorf("unexpected argument: %s", arg)
		default:
			path = arg
		}
	}
	if path == "" {
		printLinkHelp()
		return fmt.Errorf("path is required")
	}
	if err := sourcelink.Check(path, name); err != nil {
		logLinkOp(linkConfigPath(mode), "link", map[string]any{"name": name, "target": path}, start, statusFromErr(err), err)
		return fmt.Errorf("cannot link %s: %w", path, err)
	}
	scope, err := loadLinkScope(mode)
	if err != nil {
		if errors.Is(err, projects.ErrBusy) {
			logLinkOp(linkConfigPath(mode), "link", map[string]any{"name": name, "target": path}, start, statusFromErr(err), err)
		}
		return err
	}
	defer scope.release()

	res, err := sourcelink.Create(scope.source, scope.targets, path, name)
	if err == nil && enable && !scope.follow {
		// Enabling is part of the request: a failed config write must not
		// leave a link discovery ignores behind a logged success.
		if err = scope.enable(); err != nil {
			_ = sourcelink.Discard(scope.source, filepath.Base(res.Path))
			err = fmt.Errorf("failed to enable follow_source_links: %w", err)
		}
	}
	if err != nil {
		logLinkOp(scope.configPath, "link", map[string]any{"name": name, "target": path}, start, statusFromErr(err), err)
		return fmt.Errorf("cannot link %s: %w", path, err)
	}
	linkName := filepath.Base(res.Path)
	status := "ok"
	var opErr error
	var gitignorePath string
	if scope.ignoreLink != nil {
		var igErr error
		gitignorePath, igErr = scope.ignoreLink(linkName)
		if igErr != nil {
			status = "partial"
			opErr = fmt.Errorf("Linked, but .gitignore may not protect this link: %w", igErr)
		}
	}
	logLinkOp(scope.configPath, "link", map[string]any{"name": name, "target": path}, start, status, opErr)
	fmt.Printf("%s Linked %s %s\n", ui.StyledMark(ui.MarkOK), linkName, ui.DimText("→ "+utils.FoldHomePath(res.Target)+" · "+res.Kind))
	if gitignorePath != "" {
		fmt.Printf("%s Ignored %s in %s\n", ui.StyledMark(ui.MarkOK), linkName, ui.DimText(utils.FoldHomePath(gitignorePath)))
	}
	if opErr != nil {
		ui.Warning("%v", opErr)
	}
	if res.Warning != "" {
		ui.Warning("%s; skillshare update cannot pull it", res.Warning)
	}

	switch {
	case scope.follow:
	case enable:
		fmt.Printf("%s Set follow_source_links: true %s\n", ui.StyledMark(ui.MarkOK), ui.DimText(utils.FoldHomePath(scope.configPath)))
	default:
		ui.Note(unfollowedLinkHint(linkName, true))
		return nil
	}
	ui.Next("skillshare sync"+scope.flags, "link its skills into your targets")
	return nil
}

func cmdUnlink(args []string) error {
	start := time.Now()
	if wantsHelp(optionArgs(args)) {
		printUnlinkHelp()
		return nil
	}
	mode, rest, err := splitLinkArgs(args)
	if err != nil {
		return err
	}

	name, err := parseSingleName(rest, "link", printUnlinkHelp)
	if err != nil {
		return err
	}
	scope, err := loadLinkScope(mode)
	if err != nil {
		if errors.Is(err, projects.ErrBusy) {
			logLinkOp(linkConfigPath(mode), "unlink", map[string]any{"name": name}, start, statusFromErr(err), err)
		}
		return err
	}
	defer scope.release()

	opArgs := map[string]any{"name": name}
	res, err := uninstall.Unlink(scope.source, scope.trashDir, name)
	if err != nil {
		logLinkOp(scope.configPath, "unlink", opArgs, start, statusFromErr(err), err)
		return fmt.Errorf("cannot unlink %s: %w", name, err)
	}
	name = res.Name
	opArgs["name"] = name
	status := "ok"
	var warnings []string
	if res.MetadataErr != nil {
		msg := fmt.Sprintf("Unlinked, but could not update metadata: %v", res.MetadataErr)
		warnings = append(warnings, msg)
		ui.Warning("%s", msg)
	}
	if scope.unignoreLink != nil {
		if igErr := scope.unignoreLink(name); igErr != nil {
			msg := fmt.Sprintf("Unlinked, but could not update .gitignore: %v", igErr)
			warnings = append(warnings, msg)
			ui.Warning("%s", msg)
		}
	}
	var opErr error
	if len(warnings) > 0 {
		status = "partial"
		opErr = errors.New(strings.Join(warnings, "; "))
	}
	logLinkOp(scope.configPath, "unlink", opArgs, start, status, opErr)
	fmt.Printf("%s Unlinked %s %s\n", ui.StyledMark(ui.MarkOK), name, ui.DimText("→ trash, kept 7 days; its target is untouched"))
	ui.Next(
		"skillshare sync"+scope.flags, "remove its skills from your targets",
		trashRestoreCommand(name, scope.flags), "undo",
	)
	return nil
}

func logLinkOp(cfgPath, op string, args map[string]any, start time.Time, status string, cmdErr error) {
	e := oplog.NewEntry(op, status, time.Since(start))
	e.Args = args
	if cmdErr != nil {
		e.Message = cmdErr.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

func printLinkHelp() {
	printHelp("skillshare link <path> [options]", "Link a folder, such as your own skills checkout, directly under the skills source.\nWith follow_source_links on, skillshare lists and syncs the skills inside it.\nFor a source inside the project, link -p adds a managed .gitignore rule.\nGit still tracks previously committed links until you untrack them.\nThe link is refused when the folder is the source or a parent of it, sits\ninside the source, overlaps a sync target, or is not a directory.\nOn Windows a junction is created, or a directory symlink when that fails.",
		helpGroup{title: "Options", rows: []helpRow{
			{"--name <name>", "Link name in the source (default: _<folder name>)"},
			{"--enable", "Also set follow_source_links: true"},
			{"-p, --project", "Use project-level config in current directory"},
			{"-g, --global", "Use global config (~/.config/skillshare)"},
			{"--", "End options; allow a path starting with -"},
		}},
		helpExamples(
			helpRow{"skillshare link ~/dev/my-skills", "Link as _my-skills"},
			helpRow{"skillshare link ~/dev/my-skills --enable", "Link and turn on following"},
			helpRow{"skillshare link ../team --name _team -p", "Link into the project source"},
			helpRow{"skillshare link -- -checkout", "Link a path starting with -"},
		),
	)
}

func printUnlinkHelp() {
	printHelp("skillshare unlink <name> [options]", "Remove a link created by skillshare link, or any first-level link in the\nskills source. Only the link moves to trash; the folder it points at is kept.\nThe leading _ prefix is optional when _<name> is a link and no exact entry\nexists. It also forgets the install records, audit acceptances and target\noverrides kept under that name. In project mode it removes the link's managed\n.gitignore entry while keeping config.yaml entries and lockfile pins, so\ninstall -p can install a missing skill again.",
		helpGroup{title: "Options", rows: []helpRow{
			{"-p, --project", "Use project-level config in current directory"},
			{"-g, --global", "Use global config (~/.config/skillshare)"},
			{"--", "End options; allow a name starting with -"},
		}},
		helpExamples(
			helpRow{"skillshare unlink _my-skills", "Remove the link"},
			helpRow{"skillshare unlink my-skills", "Remove _my-skills (leading _ optional)"},
			helpRow{"skillshare unlink _team -p", "Remove a project source link"},
			helpRow{"skillshare unlink -- -local", "Remove a link whose name starts with -"},
		),
	)
}

// optionArgs returns the arguments before a -- terminator, so help is shown
// before any config is loaded or created and a name after -- is left alone.
func optionArgs(args []string) []string {
	if i := slices.Index(args, "--"); i >= 0 {
		return args[:i]
	}
	return args
}
