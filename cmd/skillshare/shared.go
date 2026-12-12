package main

import (
	"fmt"
	"slices"
	"strings"
)

type sharedOptions struct {
	action, name, path string
	move, dryRun, json bool
}

func parseSharedArgs(args []string) (sharedOptions, error) {
	var o sharedOptions
	mode, rest, err := parseModeArgs(args, "--path", "--move")
	if err != nil {
		return o, err
	}
	if mode == modeProject {
		return o, fmt.Errorf("shared is global mode only")
	}
	var words []string
	seenMove, seenAll := false, false
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		flag, value, equal := strings.Cut(arg, "=")
		switch flag {
		case "--path", "--move":
			if !equal {
				if i+1 == len(rest) {
					return o, fmt.Errorf("%s requires a value", flag)
				}
				i++
				value = rest[i]
			}
			if flag == "--path" {
				if value == "" {
					return o, fmt.Errorf("%s requires a value", flag)
				}
				o.path = value
			} else {
				seenMove = true
				for _, kind := range strings.Split(value, ",") {
					if err := sharedKindError(kind); err != nil {
						return o, err
					}
				}
				o.move = true
			}
		case "--all":
			seenAll = true
			o.move = true
		case "--dry-run", "-n":
			o.dryRun = true
		case "--json":
			o.json = true
		case "--help", "-h":
			o.action = "help"
			return o, nil
		default:
			if strings.HasPrefix(arg, "-") {
				return o, fmt.Errorf("unknown flag: %s", arg)
			}
			words = append(words, arg)
		}
	}
	if seenMove && seenAll {
		return o, fmt.Errorf("--move and --all are mutually exclusive")
	}
	if len(words) == 0 {
		o.action = "help"
		return o, nil
	}
	o.action = words[0]
	switch o.action {
	case "help":
		if len(words) != 1 {
			return o, fmt.Errorf("unexpected arguments")
		}
	case "init":
		if len(words) != 1 || o.json {
			return o, fmt.Errorf("usage: shared init [--path P] [--move extras | --all] [--dry-run]")
		}
	case "status":
		if len(words) != 1 || o.path != "" || o.move || o.dryRun {
			return o, fmt.Errorf("usage: shared status [--json]")
		}
	case "add", "localize", "skip", "unskip":
		if len(words) != 3 || o.path != "" || o.move || o.json {
			return o, fmt.Errorf("usage: shared %s extras <name> [--dry-run]", o.action)
		}
		if err := sharedKindError(words[1]); err != nil {
			return o, err
		}
		o.name = words[2]
	default:
		return o, fmt.Errorf("unknown shared action %q", o.action)
	}
	if o.action != "init" && (o.path != "" || o.move) {
		return o, fmt.Errorf("--path and --move are for init")
	}
	return o, nil
}
func sharedKindError(kind string) error {
	if kind == "extras" {
		return nil
	}
	if slices.Contains([]string{"hooks", "mcp", "plugins"}, kind) {
		return fmt.Errorf("kind %q is added by a later version", kind)
	}
	return fmt.Errorf("unknown kind %q", kind)
}
func sharedSkipsMaintenance(args []string) bool {
	o, err := parseSharedArgs(args)
	return err != nil || o.action == "help" || o.action == "status" || o.dryRun || o.json
}
func cmdShared(args []string) error {
	o, err := parseSharedArgs(args)
	if err != nil {
		if slices.Contains(args, "--json") {
			return writeJSONError(err)
		}
		return err
	}
	if o.action == "help" {
		printHelp("skillshare shared <action> [options]", "Manage shared extras.", helpGroup{title: "Commands", rows: []helpRow{{"init", "Create or adopt a shared file"}, {"status", "Show shared entries"}, {"add|localize|skip|unskip extras <name>", "Manage an extra"}}}, helpGroup{title: "Options", rows: []helpRow{{"--path P", "Shared file path for init"}, {"--move extras", "Move extras on init"}, {"--all", "Move all supported kinds"}, {"-n, --dry-run", "Preview changes"}, {"--json", "Output status as JSON"}, {"-g, --global", "Use global configuration"}, {"-h, --help", "Show help"}}})
		return nil
	}
	err = runShared(o)
	if err != nil && o.json {
		return writeJSONError(err)
	}
	return err
}
