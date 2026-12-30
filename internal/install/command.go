package install

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"skillshare/internal/clisource"
)

// commandPrefix marks a recorded source that is a command. Text without it is
// never taken for a command.
const commandPrefix = "command:"

const (
	commandTimeout     = 2 * time.Minute
	commandOutputLimit = 4 << 10
)

// ErrCommandNotApproved is wrapped by the refusal to run a command the user has
// not allowed on this machine.
var ErrCommandNotApproved = errors.New("not approved on this machine")

// What CommandError wraps when the command itself reports no error.
var (
	ErrCommandTimeout = fmt.Errorf("did not finish within %s", commandTimeout)
	ErrCommandNoSkill = errors.New("the command wrote no skill")
)

// CommandError reports a command that ran, or could not start, and gave no
// usable skill. The installed copy is untouched.
type CommandError struct {
	Command string
	Output  string // the end of what the CLI printed
	Err     error
}

func (e *CommandError) Error() string {
	message := fmt.Sprintf("%s: %v", e.Command, e.Err)
	if e.Output != "" {
		message += "\n" + e.Output
	}
	return message
}

func (e *CommandError) Unwrap() error { return e.Err }

// CommandSource returns the source string that records command. member is the
// skill it installs; empty means every skill the command writes.
func CommandSource(command, member string) string {
	source := commandPrefix + strings.TrimSpace(command)
	if member != "" {
		source += "#skill=" + url.QueryEscape(member)
	}
	return source
}

// SourceCommand returns the command a recorded source runs.
func SourceCommand(raw string) (string, bool) {
	command, ok := strings.CutPrefix(raw, commandPrefix)
	if !ok {
		return "", false
	}
	if i := strings.LastIndex(command, "#skill="); i >= 0 {
		command = command[:i]
	}
	return command, true
}

// Commands lists the CLI commands that provide skills in the store.
func (s *MetadataStore) Commands() []string {
	var commands []string
	for _, key := range s.List() {
		if command, ok := SourceCommand(s.Get(key).Source); ok && !slices.Contains(commands, command) {
			commands = append(commands, command)
		}
	}
	return commands
}

func parseCommandSource(source *Source) (*Source, error) {
	command, _ := SourceCommand(source.Raw)
	args, err := clisource.Split(command)
	if err != nil {
		return nil, err
	}
	name := clisource.Program(args[0])
	if i := strings.LastIndex(source.Raw, "#skill="); i >= 0 {
		if source.Subdir, err = url.QueryUnescape(source.Raw[i+len("#skill="):]); err != nil {
			return nil, fmt.Errorf("invalid skill name in %q: %w", source.Raw, err)
		}
		if err := archiveRelativePath(source.Subdir); err != nil {
			return nil, err
		}
		name = filepath.Base(source.Subdir)
	}
	source.Type, source.Name = SourceTypeCommand, ArchiveSkillName(name)
	return source, nil
}

// CommandRunner is the only place that runs install commands. Each command runs
// once, however many skills it provides. A nil runner refuses every command.
type CommandRunner struct {
	// StateDir holds the commands approved on this machine.
	StateDir string
	// Ask is asked before a command that is not approved runs; nil refuses.
	Ask func(command string) (bool, error)

	runs map[string]*commandRun
}

type commandRun struct {
	dir string // <dir>/repo holds one folder per skill
	err error
}

// Approve records that the user allowed command, such as by typing it.
func (r *CommandRunner) Approve(command string) error {
	return clisource.Approve(r.StateDir, command)
}

// Run runs an allowed command now; the installs that follow reuse its output.
func (r *CommandRunner) Run(command string) error {
	_, err := r.tree(command, nil)
	return err
}

// Close removes what the commands wrote.
func (r *CommandRunner) Close() {
	if r == nil {
		return
	}
	for _, run := range r.runs {
		if run.dir != "" {
			cleanupTempRepo(run.dir)
		}
	}
	r.runs = nil
}

func (r *CommandRunner) allow(command string) error {
	refused := fmt.Errorf("%w: %s", ErrCommandNotApproved, command)
	if r == nil || r.StateDir == "" {
		return fmt.Errorf("%w; install it with: skillshare install --from-command %q", refused, command)
	}
	approved, err := clisource.Approved(r.StateDir, command)
	if err != nil || approved {
		return err
	}
	if r.Ask == nil {
		return refused
	}
	if ok, err := r.Ask(command); err != nil {
		return err
	} else if !ok {
		return refused
	}
	return r.Approve(command)
}

// tree returns the folder with the skills command writes.
func (r *CommandRunner) tree(command string, progress ProgressCallback) (string, error) {
	if r != nil {
		if run, ok := r.runs[command]; ok {
			return filepath.Join(run.dir, "repo"), run.err
		}
	}
	err := r.allow(command)
	run := &commandRun{err: err}
	if err == nil {
		if progress != nil {
			progress("Running " + command + "...")
		}
		run.dir, run.err = runSkillCommand(command)
	}
	if r != nil {
		if r.runs == nil {
			r.runs = map[string]*commandRun{}
		}
		r.runs[command] = run
	}
	return filepath.Join(run.dir, "repo"), run.err
}

// runSkillCommand runs command with an empty home folder and collects the
// skills it writes there, so the CLI does not touch the user's own files.
func runSkillCommand(command string) (dir string, err error) {
	args, err := clisource.Split(command)
	if err != nil {
		return "", err
	}
	bin, err := clisource.Locate(args[0])
	if err != nil {
		return "", &CommandError{Command: command, Err: err}
	}
	if dir, err = os.MkdirTemp("", "skillshare-command-*"); err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			cleanupTempRepo(dir)
			dir = ""
		}
	}()
	home := filepath.Join(dir, "home")
	// Some CLIs only write for the agents whose folder exists.
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0700); err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args[1:]...)
	cmd.Dir, cmd.Env = home, commandEnv(home)
	cmd.WaitDelay = 2 * time.Second
	output := &tailBuffer{}
	cmd.Stdout, cmd.Stderr = output, output
	runErr := cmd.Run()
	switch {
	case ctx.Err() != nil:
		runErr = ErrCommandTimeout
	case errors.Is(runErr, exec.ErrWaitDelay):
		runErr = nil // it exited; a helper it started kept the output open
	}
	if runErr == nil {
		var found int
		if found, runErr = collectCommandSkills(home, filepath.Join(dir, "repo")); runErr == nil && found == 0 {
			runErr = ErrCommandNoSkill
		}
	}
	if runErr != nil {
		return dir, &CommandError{Command: command, Output: output.String(), Err: runErr}
	}
	return dir, os.RemoveAll(home)
}

// commandEnv passes on what a program needs to start, not the user's tokens.
func commandEnv(home string) []string {
	env := []string{
		"HOME=" + home,
		"USERPROFILE=" + home,
		"APPDATA=" + filepath.Join(home, "AppData", "Roaming"),
		"LOCALAPPDATA=" + filepath.Join(home, "AppData", "Local"),
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local", "share"),
		"XDG_STATE_HOME=" + filepath.Join(home, ".local", "state"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"NO_COLOR=1",
		"TERM=dumb",
	}
	keep := []string{"PATH", "LANG", "LC_ALL", "TMPDIR"}
	if runtime.GOOS == "windows" {
		keep = append(keep, "SystemRoot", "SystemDrive", "ComSpec", "PATHEXT", "TEMP", "TMP", "windir")
	}
	for _, name := range keep {
		if value, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+value)
		}
	}
	return env
}

// collectCommandSkills copies the skills below home into dest. A CLI that
// writes for several agents gives the same skill more than once; the shared
// .agents copy wins because it is meant for every agent.
func collectCommandSkills(home, dest string) (int, error) {
	found := 0
	for _, root := range []string{".agents", ".claude"} {
		skills := filepath.Join(home, root, "skills")
		entries, err := os.ReadDir(skills)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return 0, err
		}
		for _, entry := range entries {
			from, to := filepath.Join(skills, entry.Name()), filepath.Join(dest, entry.Name())
			if _, err := os.Stat(filepath.Join(from, "SKILL.md")); err != nil {
				continue
			}
			if _, err := os.Stat(to); err == nil {
				continue
			}
			if err := copyDirWithin(from, to, home, nil); err != nil {
				return 0, fmt.Errorf("cannot copy %s: %w", entry.Name(), err)
			}
			found++
		}
	}
	return found, nil
}

// DiscoverCommand runs the command of source and lists the skills it wrote.
// The result owns a copy, which CleanupDiscovery removes.
func DiscoverCommand(source *Source, runner *CommandRunner, progress ProgressCallback) (*DiscoveryResult, error) {
	command, _ := SourceCommand(source.Raw)
	tree, err := runner.tree(command, progress)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "skillshare-command-*")
	if err != nil {
		return nil, err
	}
	root := filepath.Join(dir, "repo")
	var discovery *DiscoveryResult
	if err = copyDirWithin(tree, root, tree, nil); err == nil {
		discovery, err = discoverExtractedArchive(source, root)
	}
	if err != nil {
		cleanupTempRepo(dir)
		return nil, err
	}
	return discovery, nil
}

// tailBuffer keeps the end of what is written to it.
type tailBuffer struct{ buf bytes.Buffer }

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.buf.Write(p)
	if extra := b.buf.Len() - commandOutputLimit; extra > 0 {
		b.buf.Next(extra)
	}
	return len(p), nil
}

func (b *tailBuffer) String() string {
	return strings.TrimSpace(strings.ToValidUTF8(b.buf.String(), ""))
}

// repointsCommandSkill reports whether a new command may take over the skill at
// dest: one an earlier command installed, or an unrecorded copy that the CLI
// this command runs is known to provide.
func repointsCommandSkill(source *Source, entry *MetadataEntry, dest string) bool {
	command, ok := SourceCommand(source.Raw)
	if !ok {
		return false
	}
	if entry != nil && entry.Source != "" {
		return entry.IsCommand()
	}
	owner, known := clisource.ForSkill(filepath.Base(dest))
	runs, listed := clisource.ForCommand(command)
	return known && listed && owner.ID == runs.ID
}
