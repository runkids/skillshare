package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/memory"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

func runMemory(mode runMode, opts memoryOptions) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	mode = resolveAutoMode(mode, cwd)
	var root, cfgPath, projectRoot string
	var extras []config.ExtraConfig
	var initialize func() error
	if mode == modeProject {
		cfg, err := config.LoadProject(cwd)
		if err != nil {
			return err
		}
		root, err = memory.ProjectRoot(cfg, cwd)
		if err != nil {
			return err
		}
		cfgPath, projectRoot = config.ProjectConfigPath(cwd), cwd
		extras = cfg.Extras
		initialize = func() error {
			if err := memory.Init(root); err != nil {
				return err
			}
			extra, found, err := memory.Extra(cfg.Extras)
			if err != nil || found {
				return err
			}
			cfg.Extras = append(cfg.Extras, extra)
			return cfg.Save(cwd)
		}
	} else {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		root, err = memory.GlobalRoot(cfg)
		if err != nil {
			return err
		}
		cfgPath = config.ConfigPath()
		extras = cfg.Extras
		initialize = func() error {
			if err := memory.Init(root); err != nil {
				return err
			}
			extra, found, err := memory.Extra(cfg.Extras)
			if err != nil || found {
				return err
			}
			cfg.Extras = append(cfg.Extras, extra)
			return cfg.Save()
		}
	}
	start := time.Now()
	if slices.Contains([]string{"init", "write", "delete", "archive", "restore"}, opts.command) || opts.apply || opts.complete || opts.claim != "" {
		defer func() {
			entry := oplog.NewEntry("memory-"+opts.command, statusFromErr(err), time.Since(start))
			entry.Args = map[string]any{"path": opts.path, "scope": modeString(mode)}
			if opts.command == "handoff" || opts.command == "resume" {
				entry.Args["action"] = opts.handoffAction()
			}
			oplog.WriteWithLimit(cfgPath, oplog.OpsFile, entry, logMaxEntries()) //nolint:errcheck
		}()
	}
	var result any
	switch opts.command {
	case "init":
		err = initialize()
		result = map[string]any{"root": root}
	case "recall":
		var hits []memory.Hit
		hits, err = memory.Recall(root, opts.path, opts.limit, memory.History{Superseded: opts.includeSuperseded, Archived: opts.includeArchived})
		result = map[string]any{"hits": hits}
		if err == nil && !opts.json {
			if len(hits) == 0 {
				ui.Note("No matching passages.")
			}
			for _, hit := range hits {
				fmt.Printf("%s:%d-%d  %s\n%s\n", hit.Path, hit.Start, hit.End, hit.Heading, hit.Excerpt)
				if hit.Topic != "" && hit.Topic != hit.Heading {
					fmt.Println("Topic:", hit.Topic)
				}
				label := "Matched"
				if hit.Partial {
					label = "Partial match"
				}
				fmt.Printf("%s: %s\n", label, strings.Join(hit.Matched, ", "))
				if len(hit.Keywords) > 0 {
					fmt.Println("Keywords:", strings.Join(hit.Keywords, ", "))
				}
				if hit.Archived {
					fmt.Println("Archived")
				}
				if hit.Replaces != "" {
					fmt.Println("Replaces:", hit.Replaces)
				}
				if hit.Warning != "" {
					fmt.Println("Warning:", hit.Warning)
				}
			}
		}
	case "doctor":
		var findings []memory.Finding
		findings, err = memory.Doctor(root, projectRoot)
		result = map[string]any{"findings": findings}
		if err == nil && !opts.json {
			if len(findings) == 0 {
				ui.Note("No memory issues found.")
			}
			for _, finding := range findings {
				fmt.Printf("%s\t%s\t%s\n", finding.Code, finding.Path, finding.Detail)
			}
		}
	case "brief":
		var brief memory.Briefing
		brief, err = memory.Brief(root, projectRoot, opts.query, opts.budget, opts.handoffs)
		result = brief
		if err == nil && !opts.json {
			fmt.Print(brief.Text)
		}
	case "handoff", "resume":
		result, err = runMemoryHandoff(projectRoot, opts)
	case "list":
		var notes []memory.Note
		notes, err = memory.List(root, opts.search)
		result = map[string]any{"root": root, "notes": notes}
		if err == nil && !opts.json {
			for _, note := range notes {
				if note.Archived != "" {
					fmt.Printf("%s\t%s\tarchived %s: %s\n", note.Path, note.Title, note.Archived, note.ArchiveReason)
					continue
				}
				fmt.Printf("%s\t%s\n", note.Path, note.Title)
			}
			return nil
		}
	case "show":
		var note memory.Note
		note, err = memory.Read(root, opts.path)
		result = note
		if err == nil && !opts.json {
			fmt.Print(note.Content)
			return nil
		}
	case "write":
		var content string
		content, err = readMemoryInput(opts.from)
		if err != nil {
			return err
		}
		result, err = memory.Write(root, opts.path, content, opts.version)
	case "delete":
		err = memory.Delete(root, opts.path, opts.version)
		result = map[string]any{"success": err == nil, "path": opts.path}
	case "archive":
		result, err = memory.Archive(root, opts.path, opts.reason, opts.version, time.Now())
	case "restore":
		result, err = memory.Restore(root, opts.path, opts.version)
	case "recap":
		var report memory.RecapReport
		report, err = memory.Recap(root, projectRoot, opts.days, time.Now())
		result = report
		if err == nil && !opts.json {
			printMemoryRecap(report)
			return nil
		}
	case "instructions":
		text := memory.Instructions(root, projectRoot, opts.mode)
		if !opts.json {
			fmt.Print(text)
			return nil
		}
		result = map[string]any{"root": root, "mode": opts.mode, "instructions": text}
	}
	if err != nil {
		return err
	}
	if opts.json {
		return json.NewEncoder(os.Stdout).Encode(result)
	}
	switch opts.command {
	case "init":
		ui.Done(ui.MarkOK, "Memory ready at "+shortenPath(root), 0)
	case "write":
		ui.Done(ui.MarkOK, "Saved "+opts.path, 0)
	case "archive":
		ui.Done(ui.MarkOK, "Archived "+opts.path, 0)
	case "restore":
		ui.Done(ui.MarkOK, "Restored "+opts.path, 0)
	case "delete":
		ui.Done(ui.MarkOK, "Deleted "+opts.path, 0)
		extra, _, _ := memory.Extra(extras)
		linked := slices.ContainsFunc(extra.Targets, func(t config.ExtraTargetConfig) bool {
			return sync.EffectiveMode(t.EffectiveMode()) == "merge"
		})
		if linked && utils.EmptyFolderAt(root) != "" {
			// A plain sync keeps the links that lead into an empty source folder.
			command := "skillshare sync extras --force"
			if mode == modeGlobal && resolveAutoMode(modeAuto, cwd) == modeProject {
				command += " -g"
			}
			ui.Next(command, "remove the last note from the targets too")
		}
	}
	return nil
}

func readMemoryInput(from string) (string, error) {
	input := os.Stdin
	if from != "-" {
		file, err := os.Open(from)
		if err != nil {
			return "", err
		}
		defer file.Close()
		input = file
	}
	data, err := io.ReadAll(io.LimitReader(input, memory.MaxNoteBytes+1))
	return string(data), err
}

// printMemoryRecap prints paths, kinds and counts; a recap holds no note text.
func printMemoryRecap(report memory.RecapReport) {
	since := report.Since
	if len(since) >= 10 {
		since = since[:10]
	}
	switch {
	case report.Mode == memory.RecapFileTimes:
		fmt.Printf("Last %d days (since %s), by file modification time\n", report.Days, since)
	case report.Baseline == "":
		fmt.Printf("Last %d days (since %s), compared with the start of the Git history\n", report.Days, since)
	default:
		fmt.Printf("Last %d days (since %s), compared with commit %.12s of %s\n", report.Days, since, report.Baseline, report.BaselineDate)
	}
	if len(report.Changes) == 0 {
		ui.Note("No note changed in this period.")
	}
	for _, kind := range []string{"added", "edited", "superseded", "archived", "restored", "removed", "uncommitted", "modified"} {
		if count := report.Counts[kind]; count > 0 {
			fmt.Printf("%s\t%d\n", kind, count)
		}
	}
	for _, change := range report.Changes {
		fmt.Printf("%s\t%s\n", change.Kind, change.Path)
	}
	for _, limit := range report.Limitations {
		ui.Note(limit.Text())
	}
	if len(report.Suggestions) > 0 {
		fmt.Println("To review:")
		for _, finding := range report.Suggestions {
			fmt.Printf("%s\t%s\t%s\n", finding.Code, finding.Path, finding.Detail)
		}
	}
}
