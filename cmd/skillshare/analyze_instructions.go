package main

import (
	"maps"
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/instructions"
	"skillshare/internal/tokens"
	"skillshare/internal/ui"
)

type analyzeInstructionFile struct {
	Name            string `json:"name"`
	EstimatedTokens int    `json:"estimated_tokens"`
}

type analyzeInstructionTarget struct {
	Name            string                   `json:"name"`
	EstimatedTokens int                      `json:"estimated_tokens"`
	Files           []analyzeInstructionFile `json:"files"`
}

func analyzeInstructions(cfg *config.Config, opts *analyzeOptions) []analyzeInstructionTarget {
	if opts.filter != "" {
		return nil
	}
	shared := instructions.Shared(cfg.Extras)
	if len(shared) == 0 {
		return nil
	}
	res := instructions.Resolver{
		SourceDir: func(extra config.ExtraConfig) string {
			return config.ResolveExtrasSourceDir(extra, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
		},
		TargetDir: config.ExpandPath,
	}
	sizes := make(map[string]int)
	for _, extra := range shared {
		if data, err := instructions.ReadLimited(filepath.Join(res.SourceDir(extra), extra.File)); err == nil {
			sizes[extra.Name] = tokens.Estimate(string(data))
		}
	}

	paths := make(map[string]string)
	for name, target := range cfg.Targets {
		if it, ok := config.TargetInstructions(name, target, false); ok {
			paths[name] = it.Path
		}
	}
	for _, rider := range config.InstructionRiders("universal", cfg.Targets) {
		paths[rider.Name] = rider.Path
	}
	var out []analyzeInstructionTarget
	for _, name := range slices.Sorted(maps.Keys(paths)) {
		if opts.targetName != "" && opts.targetName != name {
			continue
		}
		target := analyzeInstructionTarget{Name: name}
		for _, a := range instructions.Assignments(shared, paths[name], res) {
			n := sizes[a.Name]
			target.Files = append(target.Files, analyzeInstructionFile{Name: a.Name, EstimatedTokens: n})
			target.EstimatedTokens += n
		}
		if len(target.Files) > 0 {
			out = append(out, target)
		}
	}
	return out
}

func printAnalyzeInstructions(targets []analyzeInstructionTarget) {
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
			ui.Row(ui.MarkNone, "  "+file.Name, formatTokensStr(file.EstimatedTokens)+" tokens", width)
		}
	}
}
