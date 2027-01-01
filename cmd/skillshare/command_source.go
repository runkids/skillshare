package main

import (
	"errors"
	"fmt"
	"path"

	"skillshare/internal/clisource"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
)

// newCommandRunner runs the commands approved on this machine. On a terminal it
// asks about others; with --json or without a terminal it refuses them.
func newCommandRunner(jsonOutput bool) *install.CommandRunner {
	runner := &install.CommandRunner{StateDir: config.StateDir()}
	if !jsonOutput && canAsk() {
		runner.Ask = func(command string) (ok bool, err error) {
			ui.WithLivePaused(func() {
				fmt.Println()
				ui.Row(ui.MarkNone, "Command", command, ui.RowWidth("Command"))
				ui.Note("Runs on this computer with a temporary home folder; Skillshare then copies the skill it writes.")
				ok, err = askConfirm("Run it now and in later updates?", false)
				if errors.Is(err, ui.ErrCancelled) {
					ok, err = false, nil
				}
			})
			return ok, err
		}
	}
	return runner
}

// forgetReplacedCommands returns the step that ends an install: it withdraws the
// approval of a command nothing uses any more, because the install replaced it
// or it provided no skill.
func (a *installArgs) forgetReplacedCommands(sourceDir string) func() {
	if a.opts.DryRun {
		return func() {}
	}
	commands := install.LoadMetadataOrNew(sourceDir).Commands()
	if a.fromCommand != "" {
		commands = append(commands, a.fromCommand)
	}
	return func() {
		if err := config.ForgetUnusedCommands(commands, sourceDir); err != nil && !a.jsonOutput {
			ui.Warning("Failed to withdraw the approval of an unused install command: %v", err)
		}
	}
}

// keepCopyInTrash is install.InstallOptions.KeepCopy; projectRoot is empty in global mode.
func keepCopyInTrash(projectRoot string) func(path, name string) error {
	return func(path, name string) error {
		_, err := trash.CopyToTrash(path, name, skillTrashDir(projectRoot))
		return err
	}
}

func skillTrashDir(projectRoot string) string {
	if projectRoot != "" {
		return trash.ProjectTrashDir(projectRoot)
	}
	return trash.TrashDir()
}

// printCommandFailed says what to do when the install command of the skill at
// rel, its path below the skills folder, stopped working. source is its source.
func printCommandFailed(rel, source string, err error) {
	failed := asCommandError(err)
	if failed == nil {
		return
	}
	ui.Note("The installed copy was not changed.")
	if errors.Is(failed, clisource.ErrNotInstalled) {
		scopedNext("skillshare uninstall "+shellArg(rel), "if you no longer use that CLI")
		return
	}
	label, command, hint := "the CLI", "<new command>", ""
	if p, ok := clisource.ForCommand(failed.Command); ok {
		label = p.Label
		if p.Command != "" && p.Command != failed.Command {
			command, hint = p.Command, "use the command Skillshare knows for "+label
		}
	}
	if hint == "" {
		ui.Note(label + " may have renamed its install command.")
		hint = "update from the new command; see " + label + "'s help"
	}
	next := fmt.Sprintf("skillshare install --from-command %q", command)
	if parsed, err := install.ParseSource(source); err == nil && parsed.Subdir != "" && parsed.Subdir != path.Base(rel) {
		next += " -s " + shellArg(parsed.Subdir) + " --name " + shellArg(path.Base(rel))
	}
	if into := path.Dir(rel); into != "." {
		next += " --into " + shellArg(into)
	}
	scopedNext(next, hint)
}

func asCommandError(err error) *install.CommandError {
	var failed *install.CommandError
	errors.As(err, &failed)
	return failed
}

func notApprovedWarning(name, suggested string, err error) string {
	return fmt.Sprintf("%s was not updated: %v; run 'skillshare update %s' in a terminal to approve it", name, err, suggested)
}
