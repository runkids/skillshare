package main

import (
	"fmt"
	"os"

	"skillshare/internal/memory"
	"skillshare/internal/ui"
)

func (opts memoryOptions) handoffAction() string {
	switch {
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
		list, err := memory.ListHandoffs(project)
		if err != nil {
			return nil, err
		}
		if !opts.json {
			for _, file := range list.Invalid {
				fmt.Fprintf(os.Stderr, "Warning: skipping handoff %q: %s\n", file.Path, file.Error)
			}
			if len(list.Active) == 0 {
				ui.Note("No active handoffs.")
			}
			for _, task := range list.Active {
				fmt.Printf("%s\t%s\t%s\n", task.ID, task.Status, task.Owner)
				if task.Warning != "" {
					fmt.Fprintf(os.Stderr, "Warning: %s: %s\n", task.ID, task.Warning)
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
	preview := req.Action == "create" && !opts.apply
	switch {
	case preview:
		task, err = memory.PreviewHandoff(project, req)
	case req.Action == "read":
		task, err = memory.ReadHandoff(project, req.ID)
	default:
		task, err = memory.UpdateHandoff(project, req)
	}
	if err != nil || opts.json {
		return task, err
	}
	if task.Warning != "" {
		fmt.Fprintln(os.Stderr, "Warning:", task.Warning)
	}
	switch {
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
