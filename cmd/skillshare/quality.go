package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/quality"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
)

type qualityOptions struct {
	skill     string
	json      bool
	failUnder *int
}

type qualityOutput struct {
	quality.Result
	Passed    bool `json:"passed"`
	FailUnder *int `json:"fail_under,omitempty"`
}

func parseQualityArgs(args []string) (*qualityOptions, bool, error) {
	opts := &qualityOptions{}
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--json" || arg == "-j":
			opts.json = true
		case arg == "--fail-under":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--fail-under requires a value")
			}
			i++
			if err := setQualityThreshold(opts, args[i]); err != nil {
				return nil, false, err
			}
		case strings.HasPrefix(arg, "--fail-under="):
			if err := setQualityThreshold(opts, strings.TrimPrefix(arg, "--fail-under=")); err != nil {
				return nil, false, err
			}
		case arg == "--help" || arg == "-h":
			return nil, true, nil
		case strings.HasPrefix(arg, "-"):
			return nil, false, fmt.Errorf("unknown option: %s", arg)
		default:
			if opts.skill != "" {
				return nil, false, fmt.Errorf("unexpected argument: %s", arg)
			}
			opts.skill = arg
		}
	}
	if opts.skill == "" {
		return nil, false, fmt.Errorf("quality requires a skill name")
	}
	return opts, false, nil
}

func setQualityThreshold(opts *qualityOptions, raw string) error {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > 100 {
		return fmt.Errorf("--fail-under must be an integer from 0 to 100")
	}
	opts.failUnder = &n
	return nil
}

func cmdQuality(args []string) error {
	mode, rest, err := parseModeArgs(args, "--fail-under")
	if err != nil {
		return err
	}
	opts, showHelp, err := parseQualityArgs(rest)
	if err != nil {
		if hasFlag(args, "--json") || hasFlag(args, "-j") {
			return writeJSONError(err)
		}
		return err
	}
	if showHelp {
		printQualityHelp()
		return nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}
	mode = resolveAutoMode(mode, cwd)
	applyModeLabel(mode)

	var source string
	var walk sourcewalk.Options
	if mode == modeProject {
		if !projectConfigExists(cwd) {
			return qualityError(opts, fmt.Errorf("no project config found in %s", cwd))
		}
		runtime, loadErr := loadProjectRuntime(cwd)
		if loadErr != nil {
			return qualityError(opts, loadErr)
		}
		source, walk = runtime.sourcePath, runtime.skillsWalk()
	} else {
		cfg, loadErr := config.Load()
		if loadErr != nil {
			return qualityError(opts, loadErr)
		}
		source, walk = cfg.EffectiveSkillsSource(), cfg.SkillsWalk()
	}
	return runQuality(source, walk, opts)
}

func qualityError(opts *qualityOptions, err error) error {
	if opts != nil && opts.json {
		return writeJSONError(err)
	}
	return err
}

func runQuality(source string, walk sourcewalk.Options, opts *qualityOptions) error {
	discovered, err := ssync.DiscoverSourceSkillsForAnalyze(source, walk)
	if err != nil {
		return qualityError(opts, err)
	}
	skill, ok := selectQualitySkill(discovered, opts.skill)
	if !ok {
		return qualityError(opts, fmt.Errorf("skill %q not found in %s", opts.skill, source))
	}
	report, err := quality.Evaluate(skill)
	if err != nil {
		return qualityError(opts, fmt.Errorf("score skill %q: %w", opts.skill, err))
	}
	passed := opts.failUnder == nil || report.Score >= *opts.failUnder
	if opts.json {
		return writeJSONResult(qualityOutput{Result: report, Passed: passed, FailUnder: opts.failUnder}, qualityThresholdError(report, opts.failUnder))
	}
	fmt.Printf("%s: %d/100 (%s)\n", report.Name, report.Score, report.Grade)
	for _, check := range report.Checks {
		fmt.Printf("  -%d %s: %s\n", check.Deduction, check.Name, check.Message)
	}
	return qualityThresholdError(report, opts.failUnder)
}

func qualityThresholdError(report quality.Result, threshold *int) error {
	if threshold != nil && report.Score < *threshold {
		return fmt.Errorf("quality score %d is below --fail-under %d", report.Score, *threshold)
	}
	return nil
}

func selectQualitySkill(skills []ssync.DiscoveredSkill, query string) (ssync.DiscoveredSkill, bool) {
	query = filepath.ToSlash(query)
	for _, skill := range skills {
		if skill.RelPath == query {
			return skill, true
		}
	}
	for _, skill := range skills {
		if skill.FlatName == query {
			return skill, true
		}
	}
	return ssync.DiscoveredSkill{}, false
}

func printQualityHelp() {
	printHelp("skillshare quality <skill> [options]", "Score one skill's deterministic quality from 0–100.",
		helpGroup{title: "Arguments", rows: []helpRow{{"skill", "Skill path or flat name in the source"}}},
		helpGroup{title: "Options", rows: []helpRow{
			{"--fail-under <score>", "Exit 1 when the score is below this value (0–100)"},
			{"--json", "Output the score and checks as JSON"},
			{"-p, --project", "Use this project's config"},
			{"-g, --global", "Use the global config"},
		}},
		helpExamples(
			helpRow{"skillshare quality pdf-tools", "Score a skill"},
			helpRow{"skillshare quality pdf-tools --fail-under 80", "Gate a CI check"},
			helpRow{"skillshare quality pdf-tools --json", "Write a machine-readable report"},
		),
	)
}
