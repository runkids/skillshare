package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// extraDiffResult holds diff for one extra → one target.
type extraDiffResult struct {
	extraName  string
	targetPath string
	mode       string
	synced     bool
	errMsg     string
	items      []extraDiffItem
}

// differences counts the files that sync would change or cannot write.
func (r extraDiffResult) differences() int {
	n := 0
	for _, item := range r.items {
		if item.action != "skip" {
			n++
		}
	}
	return n
}

// Diff reasons for a file in the place of a link or a copy. The Kept ones are
// for files that a plain sync leaves alone.
const (
	localExtraFileReason     = "not a symlink (local file)"
	localExtraFileKeptReason = "not a symlink (local file; sync extras --force to replace)"
	extraCopyDiffersReason   = "content differs"
	extraCopyKeptReason      = "content differs (sync extras --force to replace)"

	extraFolderHoldsOwnFilesReason = sync.ExtraFolderHoldsOwnFiles + " (move them out first)"
)

// extraNeedsUser holds the reasons that no sync solves, not even with --force.
var extraNeedsUser = map[string]bool{
	extraFolderHoldsOwnFilesReason: true,
	sync.UnreadableExtraReason:     true,
	sync.FolderBlocksReason:        true,
	sync.OwnSourceReason:           true,
	sync.FolderLinkCopiedReason:    true,
	sync.SourceFileReason:          true,
}

type extraDiffItem struct {
	action string // "add", "remove", "modify", or "skip" for what sync keeps for an empty source folder
	file   string // relative path
	reason string
}

type extraDiffJSONEntry struct {
	Name   string              `json:"name"`
	Target string              `json:"target"`
	Mode   string              `json:"mode"`
	Synced bool                `json:"synced"`
	Error  string              `json:"error,omitempty"`
	Items  []extraDiffJSONItem `json:"items"`
}

type extraDiffJSONItem struct {
	Action string `json:"action"`
	File   string `json:"file"`
	Reason string `json:"reason"`
}

// collectExtrasDiff computes diff for all configured extras. resolveTarget turns
// a configured target path into the one sync writes to; results name the target
// as configured. agentPaths holds the folders that agents sync manages, where
// sync leaves the "agents" extra out.
func collectExtrasDiff(extras []config.ExtraConfig, extensionsDir string, sourceResolver func(config.ExtraConfig) string, resolveTarget func(string) string, agentPaths map[string]bool) []extraDiffResult {
	return previewExtrasDiff(extras, extensionsDir, sourceResolver, resolveTarget, agentPaths, map[string]bool{})
}

// previewExtrasDiff is collectExtrasDiff for a caller that goes through the
// extras one by one and hands each call the same previewed, which is
// sync.ExtraRunOptions.Previewed.
func previewExtrasDiff(extras []config.ExtraConfig, extensionsDir string, sourceResolver func(config.ExtraConfig) string, resolveTarget func(string) string, agentPaths, previewed map[string]bool) []extraDiffResult {
	var results []extraDiffResult
	preview := sync.ExtraRunOptions{
		AgentTargetPaths: agentPaths,
		ResolveExtension: func(ext string) (*sync.ExtensionSpec, error) { return resolveExtension(ext, extensionsDir) },
		Previewed:        previewed,
	}

	for _, extra := range extras {
		sourceDir := sourceResolver(extra)

		if extra.File != "" {
			results = append(results, collectExtraFileDiff(extra, sourceDir, resolveTarget, previewed)...)
			continue
		}

		for _, t := range extra.Targets {
			configured := t.Path
			t.Path = resolveTarget(t.Path)
			mode := sync.ExtraTargetMode(t.EffectiveMode(), false)
			files, _, err := sync.DiscoverExtraTargetFiles(sourceDir, "", t)
			if err != nil {
				// Source doesn't exist
				results = append(results, extraDiffResult{
					extraName:  extra.Name,
					targetPath: configured,
					mode:       mode,
					errMsg:     "source directory not found",
				})
				continue
			}
			r := extraDiffResult{
				extraName:  extra.Name,
				targetPath: configured,
				mode:       mode,
			}

			// Symlink mode links the whole folder, so only the folder itself is checked.
			if mode == "symlink" {
				r.items = extraDirLinkDiff(sourceDir, t.Path)
				r.synced = len(r.items) == 0
				results = append(results, r)
				continue
			}

			if sync.LeftSymlinkMode(mode, t.Path, sourceDir) {
				r.items = []extraDiffItem{{action: "modify", file: filepath.Base(t.Path), reason: sync.FolderLinkReason}}
				results = append(results, r)
				continue
			}

			if sync.ExtraOverlapsSource(t.Path, sourceDir) {
				r.items = []extraDiffItem{{action: "modify", file: filepath.Base(t.Path), reason: sync.OwnSourceReason}}
				results = append(results, r)
				continue
			}

			spec, err := resolveExtension(t.Extension, extensionsDir)
			if err != nil {
				r.errMsg = err.Error()
				results = append(results, r)
				continue
			}
			outputExt := ""
			var converted func(rel, srcPath string) (current, recorded bool)
			if spec != nil {
				outputExt = spec.OutputExt
				converted = sync.ConvertedFileMatches(t.Path)
			}
			replaces := sync.ReplacesExtraCopy(t.Path, t.EffectiveMode())
			_, dirErr := os.Stat(t.Path)
			seen := make(map[string]string)
			allSynced := true
			for _, rel := range files {
				tgtRel, prev := sync.ExtraOutputRel(rel, t.Flatten, outputExt, seen)
				if prev != "" {
					continue
				}
				sourceFile := filepath.Join(sourceDir, rel)
				targetFile := filepath.Join(t.Path, tgtRel)
				current, reason := sync.ExtraFilePlace(sourceFile, targetFile, mode, spec != nil)
				if current {
					continue
				}
				if reason != "" {
					if reason == sync.FolderInPlaceReason {
						reason += " (sync extras --force to replace)"
					}
					r.items = append(r.items, extraDiffItem{action: "modify", file: tgtRel, reason: reason})
					allSynced = false
					continue
				}
				if os.IsNotExist(dirErr) {
					r.items = append(r.items, extraDiffItem{action: "add", file: tgtRel, reason: "target directory missing"})
					allSynced = false
					continue
				}

				tInfo, statErr := os.Lstat(targetFile)
				if statErr != nil {
					r.items = append(r.items, extraDiffItem{
						action: "add",
						file:   tgtRel,
						reason: "missing in target",
					})
					allSynced = false
					continue
				}

				switch mode {
				case "merge":
					if utils.IsLinkMode(targetFile, tInfo.Mode()) {
						if !sync.ExtraLinkCurrent(targetFile, sourceDir, sourceFile) {
							link, _ := utils.ResolveLinkTarget(targetFile)
							reason := fmt.Sprintf("symlink points to %s", link)
							if sync.KeepsLink(targetFile, sourceDir, sourceFile) {
								reason = sync.ForeignExtraLinkReason
							}
							r.items = append(r.items, extraDiffItem{
								action: "modify",
								file:   tgtRel,
								reason: reason,
							})
							allSynced = false
						}
					} else {
						reason := localExtraFileReason
						if !replaces(tgtRel) {
							reason = localExtraFileKeptReason
						}
						r.items = append(r.items, extraDiffItem{
							action: "modify",
							file:   tgtRel,
							reason: reason,
						})
						allSynced = false
					}
				case "copy":
					if !tInfo.Mode().IsRegular() {
						reason := "not a regular file"
						if utils.IsLinkMode(targetFile, tInfo.Mode()) && sync.KeepsLink(targetFile, sourceDir, sourceFile) {
							reason = sync.ForeignExtraLinkReason
						}
						r.items = append(r.items, extraDiffItem{
							action: "modify",
							file:   tgtRel,
							reason: reason,
						})
						allSynced = false
					} else if converted != nil {
						if current, recorded := converted(tgtRel, sourceFile); !current {
							reason := extraCopyDiffersReason
							if sync.HoldsSource(targetFile, sourceFile) {
								reason = sync.OwnSourceReason
							} else if recorded {
								reason = extraCopyKeptReason
							}
							r.items = append(r.items, extraDiffItem{action: "modify", file: tgtRel, reason: reason})
							allSynced = false
						}
					} else {
						if equal, err := sync.CompareContent(sourceFile, targetFile); !equal {
							reason := extraCopyDiffersReason
							if err != nil {
								reason = sync.UnreadableExtraReason
							} else if !replaces(tgtRel) {
								reason = extraCopyKeptReason
							}
							r.items = append(r.items, extraDiffItem{action: "modify", file: tgtRel, reason: reason})
							allSynced = false
						}
					}
				}
			}

			removed, kept := sync.ExtraRemovals(extra.Name, sourceDir, t, files, preview)
			for _, rel := range removed {
				r.items = append(r.items, extraDiffItem{action: "remove", file: rel, reason: "orphaned file"})
				allSynced = false
			}
			for _, k := range kept {
				r.items = append(r.items, extraDiffItem{action: "skip", file: k.Row, reason: k.Warning})
			}

			r.synced = allSynced
			results = append(results, r)
		}
	}

	return results
}

// extraDirLinkDiff reports a symlink-mode target as one item for its folder.
func extraDirLinkDiff(sourceDir, targetPath string) []extraDiffItem {
	name := filepath.Base(targetPath)
	switch sync.ExtraDirLinkState(sourceDir, targetPath) {
	case sync.ExtraLinkMissing:
		return []extraDiffItem{{action: "add", file: name, reason: "missing in target"}}
	case sync.ExtraLinkElsewhere:
		reason := "linked elsewhere (use --force)"
		if sync.CanRepairExtraDirLink(sourceDir, targetPath) {
			reason = "linked to previous project folder"
		}
		return []extraDiffItem{{action: "modify", file: name, reason: reason}}
	case sync.ExtraLinkNotLink:
		if own, _ := sync.OwnExtraFiles(targetPath, sourceDir, 1); len(own) > 0 {
			return []extraDiffItem{{action: "modify", file: name, reason: extraFolderHoldsOwnFilesReason}}
		}
		return []extraDiffItem{{action: "modify", file: name, reason: "not a symlink (local folder, use --force)"}}
	}
	return nil
}

// collectExtraFileDiff reports each target of a single-file extra as one item.
func collectExtraFileDiff(extra config.ExtraConfig, sourceDir string, resolveTarget func(string) string, previewed map[string]bool) []extraDiffResult {
	var results []extraDiffResult
	for _, t := range extra.Targets {
		f := sync.NewExtraFile(sourceDir, extra.File, resolveTarget(t.Path), t.As, t.Mode)
		sync.ClaimExtraFile(f.WithSiblings(extra, resolveTarget), previewed)
		r := extraDiffResult{extraName: extra.Name, targetPath: t.Path, mode: f.Mode}
		switch status := sync.ExtraFileStatus(f); status {
		case "synced":
			r.synced = true
		case "no source":
			r.errMsg = "source file not found"
		case "not synced":
			r.items = append(r.items, extraDiffItem{action: "add", file: filepath.Base(f.Target), reason: "missing in target"})
		default:
			reason := cmp.Or(sync.ExtraFileBlocked(f), status)
			r.items = append(r.items, extraDiffItem{action: "modify", file: filepath.Base(f.Target), reason: reason})
		}
		results = append(results, r)
	}
	return results
}

// renderExtrasDiffPlain prints one row per extra and target, with the
// differing files below it, and returns how many are out of sync.
func renderExtrasDiffPlain(results []extraDiffResult, scopeFlag string) int {
	labels := make([]string, len(results))
	for i, r := range results {
		labels[i] = r.extraName
	}
	width := ui.RowWidth(labels...)
	need := 0
	for _, r := range results {
		dest := shortenPath(r.targetPath)
		switch {
		case r.errMsg != "":
			need++
			ui.Row(ui.MarkFail, r.extraName, dest+ui.DimText(" · "+r.errMsg), width)
		case r.synced:
			ui.Row(ui.MarkOK, r.extraName, dest+ui.DimText(" · in sync"), width)
		default:
			need++
			ui.Row(ui.MarkWarn, r.extraName, dest+ui.DimText(" · "+plural(r.differences(), "difference")+" · "+r.mode), width)
		}
		for _, item := range r.items {
			line := scopedDiffReason(item.reason, scopeFlag)
			if item.action != "skip" {
				line = map[string]string{"add": "+", "remove": "-", "modify": "~"}[item.action] + " " + item.file + "  " + line
			}
			ui.Note(strings.Repeat(" ", width+2) + line)
		}
	}
	return need
}

// extrasDiffNext reports whether a plain sync has something to do for results,
// and whether something waits for --force, which its reason then names. Neither
// helps with what the user has to sort out first.
func extrasDiffNext(results []extraDiffResult) (plain, force bool) {
	for _, r := range results {
		plain = plain || r.errMsg != ""
		for _, item := range r.items {
			switch {
			case item.action == "skip": // the reason says what to do
			case strings.Contains(item.reason, "--force"):
				force = true
			case !extraNeedsUser[item.reason]:
				plain = true
			}
		}
	}
	return plain, force
}

// extrasDiffToJSON converts internal results to JSON-friendly structs.
func extrasDiffToJSON(results []extraDiffResult, scopeFlag string) []extraDiffJSONEntry {
	var entries []extraDiffJSONEntry
	for _, r := range results {
		entry := extraDiffJSONEntry{
			Name:   r.extraName,
			Target: r.targetPath,
			Mode:   r.mode,
			Synced: r.synced,
			Error:  r.errMsg,
		}
		for _, item := range r.items {
			entry.Items = append(entry.Items, extraDiffJSONItem{
				Action: item.action,
				File:   item.file,
				Reason: scopedDiffReason(item.reason, scopeFlag),
			})
		}
		entries = append(entries, entry)
	}
	return entries
}
