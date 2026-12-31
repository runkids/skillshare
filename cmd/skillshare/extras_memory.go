package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"skillshare/internal/memory"
)

type memoryOptions struct {
	lines                                                        *memory.LineRange
	preview, suggest                                             bool
	related, compact                                             bool
	command, path, from, version, search, mode                   string
	json                                                         bool
	query, claim, reason                                         string
	limit, budget, days                                          int
	includeSuperseded, includeSkipped, handoffs, apply, complete bool
	completed, deleteHandoff, includeArchived, log               bool
}

func memoryTextOutput(args []string) bool {
	if len(args) < 3 || args[0] != "extras" || args[1] != "memory" {
		return false
	}
	for _, arg := range args[2:] {
		switch arg {
		case "-p", "--project", "-g", "--global":
			continue
		default:
			return arg == "brief" || arg == "resume" || arg == "show" && slices.Contains(args, "--lines")
		}
	}
	return false
}

func cmdExtrasMemory(args []string) error {
	mode, rest, err := parseModeArgs(args, "--lines", "--from", "--version", "--search", "--update-mode", "--limit", "--query", "--budget", "--claim", "--reason", "--days")
	if err != nil {
		return err
	}
	flags := rest
	if i := slices.Index(rest, "--"); i >= 0 {
		flags = rest[:i]
	}
	if len(rest) == 0 || hasFlag(flags, "--help") || hasFlag(flags, "-h") {
		printMemoryHelp()
		return nil
	}
	opts := memoryOptions{command: rest[0], limit: memory.DefaultRecallLimit, budget: memory.DefaultBriefBudget, days: memory.DefaultRecapDays}
	allowed := map[string]string{
		"--preview": "write", "--suggest": "doctor", "--log": "init", "--search": "list", "--update-mode": "instructions",
		"--limit": "recall", "--include-superseded": "recall", "--include-archived": "recall", "--include-skipped": "recall",
		"--reason": "archive", "--days": "recap",
		"--compact": "brief", "--query": "brief", "--budget": "brief", "--handoffs": "brief",
		"--apply": "handoff", "--completed": "handoff", "--delete": "handoff", "--claim": "resume", "--complete": "resume",
	}
	for i := 1; i < len(rest); i++ {
		if command := allowed[rest[i]]; command != "" && command != opts.command {
			return fmt.Errorf("%s is only supported by %s", rest[i], command)
		}
		switch rest[i] {
		case "--":
			if opts.command != "recall" || opts.path != "" || i+2 != len(rest) {
				return fmt.Errorf("expected one recall query after --")
			}
			i++
			opts.path = rest[i]
		case "--json":
			opts.json = true
		case "--log":
			opts.log = true
		case "--include-superseded":
			opts.includeSuperseded = true
		case "--include-archived":
			opts.includeArchived = true
		case "--include-skipped":
			opts.includeSkipped = true
		case "--related":
			if opts.command != "recall" && opts.command != "brief" {
				return fmt.Errorf("--related is only supported by recall and brief")
			}
			opts.related = true
		case "--preview":
			opts.preview = true
		case "--suggest":
			opts.suggest = true
		case "--compact":
			opts.compact = true
		case "--handoffs":
			opts.handoffs = true
		case "--delete":
			opts.deleteHandoff = true
		case "--completed":
			opts.completed = true
		case "--apply":
			opts.apply = true
		case "--complete":
			opts.complete = true
		case "--lines", "--from", "--version", "--search", "--update-mode", "--limit", "--query", "--budget", "--claim", "--reason", "--days":
			flag := rest[i]
			if i+1 == len(rest) {
				return fmt.Errorf("%s requires a value", flag)
			}
			i++
			switch flag {
			case "--lines":
				if opts.command != "show" && opts.command != "write" || opts.lines != nil {
					return fmt.Errorf("--lines is only supported once for show or write")
				}
				lines, err := memory.ParseLineRange(rest[i])
				if err != nil {
					return err
				}
				opts.lines = &lines
			case "--from":
				opts.from = rest[i]
			case "--version":
				opts.version = rest[i]
			case "--search":
				opts.search = rest[i]
			case "--update-mode":
				opts.mode = rest[i]
			case "--query":
				opts.query = rest[i]
			case "--reason":
				opts.reason = rest[i]
			case "--days":
				opts.days, err = strconv.Atoi(rest[i])
				if err != nil {
					return fmt.Errorf("--days must be between 1 and %d", memory.MaxRecapDays)
				}
			case "--limit":
				opts.limit, err = strconv.Atoi(rest[i])
				if err != nil {
					return fmt.Errorf("--limit must be between 1 and 50")
				}
			case "--budget":
				opts.budget, err = strconv.Atoi(rest[i])
				if err != nil {
					return fmt.Errorf("--budget must be between 1 and 20000")
				}
			case "--claim":
				opts.claim = strings.TrimSpace(rest[i])
				if opts.claim == "" {
					return fmt.Errorf("--claim requires an owner")
				}
			}
		default:
			if opts.path != "" || len(rest[i]) > 0 && rest[i][0] == '-' {
				return fmt.Errorf("unexpected argument: %s", rest[i])
			}
			opts.path = rest[i]
		}
	}
	if opts.compact && !opts.json {
		return fmt.Errorf("--compact requires --json")
	}
	if opts.related && opts.command == "brief" && strings.TrimSpace(opts.query) == "" {
		return fmt.Errorf("--related requires --query for brief")
	}
	switch opts.command {
	case "init", "list", "instructions", "doctor", "brief", "recap":
		if opts.path != "" || opts.from != "" || opts.version != "" {
			return fmt.Errorf("%s does not accept a note or write options", opts.command)
		}
	case "recall":
		if strings.TrimSpace(opts.path) == "" || opts.from != "" || opts.version != "" {
			return fmt.Errorf("recall requires a search query and no write options")
		}
	case "handoff":
		if opts.deleteHandoff {
			if opts.completed || opts.from != "" || opts.path == "" || opts.version == "" {
				return fmt.Errorf("use handoff <id> --delete --version <hash> [--apply]")
			}
			break
		}
		if opts.completed && opts.path != "" {
			return fmt.Errorf("--completed only lists handoffs")
		}
		if opts.version != "" || (opts.path == "") != (opts.from == "") || opts.apply && opts.path == "" {
			return fmt.Errorf("use handoff to list tasks or handoff <id> --from <file|-> [--apply]")
		}
	case "resume":
		if opts.path == "" || opts.from != "" || opts.complete && opts.claim != "" {
			return fmt.Errorf("use resume <id> [--claim <owner> | --complete]")
		}
		if (opts.complete || opts.claim != "") != (opts.version != "") {
			return fmt.Errorf("--version is required only with --claim or --complete")
		}
	case "show":
		if opts.path == "" || opts.from != "" || opts.version != "" {
			return fmt.Errorf("show requires a note path")
		}
	case "write":
		if opts.lines != nil && opts.version == "" {
			return fmt.Errorf("write --lines requires --version")
		}
		if opts.path == "" || opts.from == "" {
			return fmt.Errorf("write requires a note path and --from <file|->")
		}
	case "delete":
		if opts.path == "" || opts.version == "" || opts.from != "" {
			return fmt.Errorf("delete requires a note path and --version <hash>")
		}
	case "archive":
		if opts.path == "" || opts.version == "" || opts.from != "" || strings.TrimSpace(opts.reason) == "" {
			return fmt.Errorf("archive requires a note path, --reason <text> and --version <hash>")
		}
	case "restore":
		if opts.path == "" || opts.version == "" || opts.from != "" {
			return fmt.Errorf("restore requires a note path and --version <hash>")
		}
	default:
		return fmt.Errorf("unknown memory command: %s", opts.command)
	}
	if opts.mode, err = memory.ParseMode(opts.mode); err != nil {
		return err
	}
	return runMemory(mode, opts)
}

func printMemoryHelp() {
	printHelp("skillshare extras memory <command> [options]", "Manage user-owned Markdown notes under extras/memory.",
		helpGroup{title: "Commands", rows: []helpRow{
			{"init [--log]", "Create the memory extra with index.md and learned.md; keeps files you have"},
			{"", "A new folder records changes in log.md. --log turns that on for a folder you already use."},
			{"list [--search <text>]", "List notes, searching names and content"},
			{"recall <query> [--limit <n>] [--include-superseded] [--include-archived] [--include-skipped] [--related]", ""},
			{"", "Rank passages by task terms and topic (1–50, default 5). Use -- before a query starting with a dash."},
			{"", "Archived and superseded notes are left out unless their flag is given."},
			{"", "An index with okf_version also leaves out indexes, logs, drafts and deprecated notes; --include-skipped adds them."},
			{"recap [--days <n>]", "Summarize which notes changed (1–365 days, default 7). Read-only."},
			{"doctor [--suggest]", "Check notes, frontmatter, index and watched project files without editing"},
			{"", "--suggest lists possible duplicates, conflicts and notes to review instead of diagnostics."},
			{"brief [--query <text>] [--budget <n>] [--handoffs] [--related] [--compact]", ""},
			{"", "Prepare context (1–20000 characters, default 2000). Use --json for budget use and match reasons."},
			{"handoff [--completed]", "List active or completed tasks (-g includes projects)."},
			{"handoff <id> --delete --version <hash> [--apply]", ""},
			{"", "Preview deleting a completed task. --apply backs it up and frees its ID."},
			{"handoff <id> --from <file|-> [--apply]", ""},
			{"", "Preview a local handoff. Use --apply to save."},
			{"resume <id> [--claim <owner> | --complete] [--version <hash>]", ""},
			{"", "Read a snapshot in the selected scope. Claiming or completing requires its version."},
			{"show <note.md> [--lines A:B]", "Read a note; --json includes its version"},
			{"write <note.md> --from <file|-> [--version <hash>] [--lines A:B] [--preview]", ""},
			{"", "Create or update. --preview checks the draft for similar passages without saving."},
			{"", "--lines selects inclusive source lines (1-based). Replace body lines with --version."},
			{"instructions [--update-mode passive|active]", ""},
			{"", "Print guidance to add to your agent instructions"},
			{"delete <note.md> --version <hash>", ""},
			{"", "Back up and delete the last read version"},
			{"archive <note.md> --reason <text> --version <hash>", ""},
			{"", "Mark advice that no longer applies. The note stays, out of recall and brief."},
			{"restore <note.md> --version <hash>", ""},
			{"", "Make an archived note current again"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"--json", "Emit JSON"},
			{"--related", "Follow links and backlinks one hop after direct matches (recall or brief with --query)"},
			{"--compact", "For brief --json, return selected sections only and skip unrelated index paths for a query"},
			{"-g, --global", "Use global extras"},
			{"-p, --project", "Use project extras"},
		}},
		helpNotes("Notes",
			"An empty --version creates a new note. To update, use the version from show --json.",
			"Changes are backed up; a stale version is rejected. Native automatic memory is separate.",
			"A section can start with `> Keywords: 發版, publishing` to be found by words it does not use.",
			"To replace a note, set `status: deprecated` and `superseded_by: ./new.md` in the old note's frontmatter.",
			"With `stale_after: 2027-03-01` in the frontmatter, doctor asks for a review from that day.",
			"recap compares with local Git history when the notes are committed, otherwise it lists what log.md recorded, or else file modification times only. It never fetches.",
			"log.md holds dates, events and paths only. A note is saved even when the log cannot be updated; log_error in the JSON output says why.",
			"Both modes read the index at the start of each task. --update-mode passive (default) points out facts worth keeping and saves them only when asked; active saves them here instead of the tool's own memory and proposes ones it is unsure of.",
		),
	)
}
