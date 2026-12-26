package main

import (
	"fmt"
	"os"

	"skillshare/internal/memory"
	"skillshare/internal/ui"
)

func (opts memoryOptions) handoffAction() string {
	switch {
	case opts.deleteHandoff:
		return "delete"
	case opts.command == "handoff":
		return "create"
	case opts.complete:
		return "complete"
	case opts.claim != "":
		return "claim"
	default:
		return "read"
	}
}

func runMemoryHandoff(project string, opts memoryOptions) (any, error) {
	if opts.path == "" {
		list, err := memory.SelectHandoffs(project, opts.completed)
		if err != nil {
			return nil, err
		}
		if !opts.json {
			for _, file := range list.Invalid {
				fmt.Fprintf(os.Stderr, "Warning: skipping handoff %q: %s\n", file.Path, file.Error)
			}
			tasks, label := list.Active, "active"
			if opts.completed {
				tasks, label = list.Completed, "completed"
			}
			if len(tasks) == 0 {
				ui.Note("No " + label + " handoffs.")
			}
			for _, task := range tasks {
				scope := task.Project
				if scope == "" {
					scope = "global"
				} else if task.ProjectMissing {
					scope += " (missing)"
				}
				fmt.Printf("%s\t%s\t%s\t%s\n", task.ID, task.Status, task.Owner, scope)
				if task.Warning != "" {
					fmt.Fprintf(os.Stderr, "Warning: %s (%s): %s\n", task.ID, scope, task.Warning)
				}
			}
		}
		return list, nil
	}
	req := memory.HandoffRequest{Action: opts.handoffAction(), ID: opts.path, Version: opts.version, Owner: opts.claim}
	var err error
	if req.Action == "create" {
		req.Content, err = readMemoryInput(opts.from)
		if err != nil {
			return nil, err
		}
	}
	var task memory.Handoff
	preview := (req.Action == "create" || req.Action == "delete") && !opts.apply
	switch {
	case preview:
		task, err = memory.PreviewHandoff(project, req)
	case req.Action == "read":
		task, err = memory.ReadHandoff(project, req.ID)
	default:
		task, err = memory.UpdateHandoff(project, req)
	}
	if err == nil && req.Action == "delete" && !preview {
		if !opts.json {
			ui.Done(ui.MarkOK, "Deleted "+task.Path+" (backup "+task.BackupID+")", 0)
		}
		return task.Deletion(), nil
	}
	if err != nil || opts.json {
		return task, err
	}
	if task.Warning != "" {
		fmt.Fprintln(os.Stderr, "Warning:", task.Warning)
	}
	switch {
	case preview && opts.deleteHandoff:
		ui.Note("Preview only. Use --apply to back up and delete " + task.Path)
		fmt.Print(task.Content)
	case preview:
		ui.Note("Preview only. Use --apply to save to " + task.Path)
		fmt.Print(task.Content)
	case req.Action == "read":
		fmt.Print(task.Content)
	default:
		ui.Done(ui.MarkOK, task.ID+" ("+task.Status+")", 0)
	}
	return task, nil
}
