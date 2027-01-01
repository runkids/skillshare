package main

import (
	"fmt"
	"strings"

	"skillshare/internal/memory"
	"skillshare/internal/ui"
)

// memoryNothing says why a search has no hits.
func memoryNothing(state string) string {
	switch state {
	case memory.StateMissing:
		return "No matching passages: the notes folder does not exist yet. `skillshare extras memory init` creates it."
	case memory.StateEmpty:
		return "No matching passages: there are no notes yet."
	}
	return "No matching passages."
}

// memoryDiagnostics names the files a search could not read and, when it found
// nothing, how to reach the notes left out that hold every word.
func memoryDiagnostics(nothing bool, leftOut map[string]int, unreadable []string) []string {
	var lines []string
	if len(unreadable) > 0 {
		lines = append(lines, "Could not be read: "+strings.Join(unreadable, ", "))
	}
	if !nothing {
		return lines
	}
	var left []string
	if n := leftOut[memory.LeftArchived]; n > 0 {
		left = append(left, fmt.Sprintf("%d archived (recall --include-archived)", n))
	}
	if n := leftOut[memory.LeftSuperseded]; n > 0 {
		left = append(left, fmt.Sprintf("%d superseded (recall --include-superseded)", n))
	}
	if skipped := memorySkipped(leftOut); skipped != "" {
		left = append(left, skipped+" (recall --include-skipped)")
	}
	if len(left) > 0 {
		lines = append(lines, "Every word is in notes that search leaves out: "+strings.Join(left, ", "))
	}
	return lines
}

// memorySkipped lists how many notes a search left out, by reason.
func memorySkipped(counts map[string]int) string {
	var parts []string
	for _, reason := range []struct{ key, label string }{
		{memory.SkipIndex, "index"}, {memory.SkipLog, "log"}, {memory.SkipDraft, "draft"},
		{memory.SkipDeprecated, "deprecated"}, {memory.SkipStatus, "unknown status"},
	} {
		if n := counts[reason.key]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, reason.label))
		}
	}
	return strings.Join(parts, ", ")
}

// printMemoryRecap prints paths, kinds and counts; a recap holds no note text.
func printMemoryRecap(report memory.RecapReport) {
	since := report.Since
	if len(since) >= 10 {
		since = since[:10]
	}
	switch {
	case report.Mode == memory.RecapLog:
		fmt.Printf("Last %d days (since %s), as recorded in log.md\n", report.Days, since)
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
	for _, kind := range []string{"added", "edited", "superseded", "archived", "restored", "moved", "removed", "uncommitted", "modified"} {
		if count := report.Counts[kind]; count > 0 {
			fmt.Printf("%s\t%d\n", kind, count)
		}
	}
	for _, change := range report.Changes {
		line := change.Kind + "\t" + change.Path
		if change.From != "" {
			line += "\tfrom " + change.From
		}
		if len(change.Events) > 1 {
			var events []string
			for _, e := range change.Events {
				events = append(events, e.Date+" "+e.Kind)
			}
			line += "\t" + strings.Join(events, ", ")
		}
		fmt.Println(line)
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

func printSuggestions(report memory.Suggestions) {
	if report.Action != "" {
		fmt.Println("Preview:", report.Action)
	}
	if len(report.Items) == 0 {
		fmt.Println("No suggestions.")
	}
	location := func(p memory.PassageLocation) string {
		if p.Start == 0 {
			return p.Path
		}
		return fmt.Sprintf("%s:%d-%d", p.Path, p.Start, p.End)
	}
	for _, item := range report.Items {
		fmt.Printf("%s\t%s", item.Reason, location(item.Location))
		if item.Peer != nil {
			fmt.Printf("\t%s", location(*item.Peer))
		}
		fmt.Println()
	}
	if report.Omitted > 0 || report.Unreadable > 0 {
		fmt.Printf("Omitted: %d. Unreadable: %d.\n", report.Omitted, report.Unreadable)
	}
	fmt.Println("Review the evidence before merging or archiving. Nothing was written.")
}
