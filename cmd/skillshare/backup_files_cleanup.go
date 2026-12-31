package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/memory"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
)

func backupFilesRetention(scope []string, args []string) error {
	start := time.Now()
	limits, err := sync.ReadFileRetention()
	if err != nil {
		return err
	}
	if len(args) > 0 {
		if len(scope) > 0 {
			return fmt.Errorf("change file retention in global mode (-g)")
		}
		for i := 0; i < len(args); i += 2 {
			var dst *int
			switch args[i] {
			case "--keep":
				dst = &limits.Keep
			case "--days":
				dst = &limits.Days
			case "--max-mb":
				dst = &limits.MaxMB
			default:
				return unknownArg(args[i])
			}
			if i+1 == len(args) {
				return sync.ErrInvalidFileRetention
			}
			*dst, err = strconv.Atoi(args[i+1])
			if err != nil {
				return sync.ErrInvalidFileRetention
			}
		}
		err = sync.SaveFileRetention(limits)
		logFileCleanup(scope, start, map[string]any{"action": "file-retention", "limits": limits}, err)
		if err != nil {
			return err
		}
		ui.Note("Applies on future backups. Preview existing history with skillshare backup files cleanup -g.")
	}
	ui.Row(ui.MarkNone, "Retention", fmt.Sprintf("%d per file and kind · %d days · %d MiB total (0 = unlimited)", limits.Keep, limits.Days, limits.MaxMB), ui.RowWidth("Retention"))
	return nil
}

func backupFilesCleanup(scope []string, sub string, args []string) error {
	start := time.Now()
	req := sync.CleanupRequest{Action: sub}
	if sub == "cleanup" {
		req.Action = "prune"
	}
	var positional []string
	var dryRun bool
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--missing":
			if sub != "cleanup" {
				return unknownArg(args[i])
			}
			req.Action = "missing"
		case "--dry-run", "-n":
			dryRun = true
		case "--confirm":
			if i+1 == len(args) || args[i+1] == "" || req.Token != "" {
				return fmt.Errorf("expected one --confirm <token> from the preview")
			}
			i++
			req.Token = args[i]
		default:
			if strings.HasPrefix(args[i], "-") {
				return unknownArg(args[i])
			}
			positional = append(positional, args[i])
		}
	}
	if dryRun && req.Token != "" {
		return fmt.Errorf("--dry-run and --confirm cannot be combined")
	}
	if len(positional) != map[string]int{"delete": 2, "purge": 1, "cleanup": 0}[sub] {
		return fmt.Errorf("invalid arguments for backup files %s (see --help)", sub)
	}
	if len(positional) > 0 {
		if positional[0] == "" {
			return sync.ErrCleanupInvalid
		}
		path, err := resolveBackupFilePath(scope, positional[0])
		if err != nil {
			return err
		}
		req.Path = path
		if sub == "delete" {
			req.ID = positional[1]
		}
	}
	plan, err := sync.CleanupFiles(req, func(path string) bool { return inFileScope(scope, path) })
	if req.Token != "" {
		logFileCleanup(scope, start, map[string]any{"action": "file-cleanup", "mode": req.Action, "versions": len(plan.Items), "bytes": plan.Bytes}, err)
	}
	if err != nil {
		return err
	}
	for _, item := range plan.Items {
		ui.Row(ui.MarkNone, item.ID, fmt.Sprintf("%q (%d bytes)", memory.Loggable(item.Path), item.Size), ui.RowWidth(item.ID))
	}
	if req.Token != "" {
		ui.Done(ui.MarkOK, fmt.Sprintf("Removed %d versions (%d bytes)", len(plan.Items), plan.Bytes), time.Since(start))
	} else {
		ui.Note(fmt.Sprintf("Preview: %d versions (%d bytes). Nothing deleted.", len(plan.Items), plan.Bytes))
		if len(plan.Items) > 0 {
			if req.Action != "prune" {
				ui.Warning("This can remove the last recovery copy.")
			}
			fmt.Printf("To permanently delete these versions repeat the command without --dry-run and add --confirm %s\n", plan.Token)
		}
	}
	return nil
}

func logFileCleanup(scope []string, start time.Time, args map[string]any, err error) {
	e := oplog.NewEntry("backup", statusFromErr(err), time.Since(start))
	e.Args = args
	if err != nil {
		e.Message = "file history operation did not finish"
	}
	path := config.ConfigPath()
	if len(scope) > 0 {
		path = backupOplogConfigPath(modeProject, scope[0])
	}
	oplog.WriteWithLimit(path, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}
