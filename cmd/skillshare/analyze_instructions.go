package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/instructions"
	"skillshare/internal/tokens"
	"skillshare/internal/ui"
)

type analyzeInstructionFile struct {
	Name            string `json:"name"`
	EstimatedTokens *int   `json:"estimated_tokens,omitempty"`
	Status          string `json:"status,omitempty"`
}

type analyzeInstructionTarget struct {
	Name            string                   `json:"name"`
	EstimatedTokens int                      `json:"estimated_tokens"`
	Files           []analyzeInstructionFile `json:"files"`
}

type analyzeInstructionReport struct {
	Instructions []analyzeInstructionTarget `json:"instructions,omitempty"`
	Files        []analyzeInstructionFile   `json:"instruction_files,omitempty"`
}

func analyzeInstructions(cfg *config.Config, opts *analyzeOptions) analyzeInstructionReport {
	res := instructions.Resolver{
		SourceDir: func(extra config.ExtraConfig) string {
			return config.ResolveExtrasSourceDir(extra, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
		},
		TargetDir: config.ExpandPath,
	}
	return collectInstructions(cfg.Extras, res, cfg.Targets, "", opts)
}

func collectInstructions(extras []config.ExtraConfig, res instructions.Resolver, targets map[string]config.TargetConfig, root string, opts *analyzeOptions) analyzeInstructionReport {
	var out analyzeInstructionReport
	shared := instructions.Shared(extras)
	if opts.filter != "" || len(shared) == 0 {
		return out
	}
	paths := make(map[string]string)
	for name, target := range targets {
		if it, ok := config.TargetInstructions(name, target, root != ""); ok {
			paths[name] = instructions.Resolve(it, root).Path
		}
	}
	if root == "" {
		for _, rider := range config.InstructionRiders("universal", targets) {
			paths[rider.Name] = rider.Path
		}
	}
	sources := make(map[string]config.ExtraConfig)
	for _, extra := range shared {
		sources[extra.Name] = extra
	}
	sizes := make(map[string]analyzeInstructionFile)
	estimate := func(name string) analyzeInstructionFile {
		if f, ok := sizes[name]; ok {
			return f
		}
		extra := sources[name]
		f := analyzeInstructionFile{Name: name}
		if data, err := os.ReadFile(filepath.Join(res.SourceDir(extra), extra.File)); err == nil {
			size := tokens.Estimate(string(data))
			f.EstimatedTokens = &size
		} else {
			f.Status = "no source"
		}
		sizes[name] = f
		return f
	}
	for _, name := range slices.Sorted(maps.Keys(paths)) {
		if opts.targetName != "" && opts.targetName != name {
			continue
		}
		target := analyzeInstructionTarget{Name: name}
		for _, a := range instructions.Assignments(shared, paths[name], res) {
			f := estimate(a.Name)
			f.Status = a.Status
			target.Files = append(target.Files, f)
			if f.Status == "synced" && f.EstimatedTokens != nil {
				target.EstimatedTokens += *f.EstimatedTokens
			}
		}
		if len(target.Files) > 0 {
			out.Instructions = append(out.Instructions, target)
		}
	}
	if opts.targetName == "" {
		for _, extra := range shared {
			out.Files = append(out.Files, estimate(extra.Name))
		}
	}
	return out
}

func (f analyzeInstructionFile) description() string {
	if f.EstimatedTokens == nil {
		return f.Status
	}
	size := formatTokensStr(*f.EstimatedTokens) + " tokens"
	if f.Status != "" && f.Status != "synced" {
		return size + " (" + f.Status + ", not in total)"
	}
	return size
}

func printAnalyzeInstructions(report analyzeInstructionReport) {
	if len(report.Files) > 0 {
		ui.Section("All shared instruction files")
		var names []string
		for _, f := range report.Files {
			names = append(names, f.Name)
		}
		width := ui.RowWidth(names...)
		for _, f := range report.Files {
			ui.Row(ui.MarkNone, f.Name, f.description(), width)
		}
	}
	targets := report.Instructions
	if len(targets) == 0 {
		return
	}
	ui.Section("Shared instruction files")
	var labels []string
	for _, target := range targets {
		labels = append(labels, target.Name)
		for _, file := range target.Files {
			labels = append(labels, "  "+file.Name)
		}
	}
	width := ui.RowWidth(labels...)
	for _, target := range targets {
		ui.Row(ui.MarkNone, target.Name, formatTokensStr(target.EstimatedTokens)+" tokens", width)
		for _, file := range target.Files {
			ui.Row(ui.MarkNone, "  "+file.Name, file.description(), width)
		}
	}
}
