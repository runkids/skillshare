// Package clisource knows the CLIs that ship their own agent skills, and which
// install commands the user allowed Skillshare to run on this machine.
package clisource

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// Provider is a CLI that ships skills. Exactly one of Repo and Command is set.
type Provider struct {
	ID    string
	Label string
	Bin   string
	// AppPaths are files below an Applications folder on macOS that hold the
	// CLI when it is not on PATH.
	AppPaths []string
	// Repo is the folder of a public repository that holds the same files the
	// CLI installs, one folder per skill.
	Repo string
	// Command makes the CLI write its skills into the home folder.
	Command string
	Skills  []string
}

// providers lists what was compared with the files each CLI writes (2026-12-30).
// Repo is used only when they are the same: Yaak's repository holds a template
// the CLI fills in, roborev's main branch describes unreleased behavior, and
// msgvault generates its skills. Herdr and Herdr Core only print their skill;
// their public files are the same as in the current releases.
var providers = []Provider{
	{
		ID: "orca", Label: "Orca", Bin: "orca",
		AppPaths: []string{"Orca.app"},
		Repo:     "stablyai/orca/skills",
		Skills: []string{
			"jira-tickets", "linear-tickets", "orca-cli", "orca-computer-use", "orca-emulator",
			"orca-emulator-android", "orca-jira", "orca-linear", "orca-per-workspace-env",
			"orca-plugin-authoring", "orchestration",
		},
	},
	{
		ID: "herdr", Label: "Herdr", Bin: "herdr",
		Repo:   "herdrdev/herdr/skills",
		Skills: []string{"herdr"},
	},
	{
		ID: "herdr-core", Label: "Herdr Core", Bin: "hc",
		Repo:   "herdrdev/herdr-core/skills",
		Skills: []string{"herdr-core"},
	},
	{
		ID: "rex", Label: "Rex", Bin: "rex",
		AppPaths: []string{"Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex"},
		Command:  "rex skill setup --agent claude --autostart=false",
		Skills:   []string{"rex"},
	},
	{
		ID: "yaak", Label: "Yaak", Bin: "yaak",
		Command: "yaak agent install",
		Skills:  []string{"use-yaak"},
	},
	{
		ID: "msgvault", Label: "msgvault", Bin: "msgvault",
		Command: "msgvault skills install",
		Skills:  []string{"msgvault-analytics", "msgvault-attachments", "msgvault-feedback", "msgvault-search"},
	},
	{
		ID: "roborev", Label: "roborev", Bin: "roborev",
		Command: "roborev agent skills install",
		Skills: []string{
			"roborev-design-review", "roborev-design-review-branch", "roborev-fix", "roborev-kata-swarm",
			"roborev-lookahead-review", "roborev-lookahead-review-branch", "roborev-refine", "roborev-respond",
			"roborev-review", "roborev-review-branch", "roborev-setup-review", "roborev-snooze", "roborev-superpowers",
		},
	},
}

// ForSkill returns the listed CLI that ships a skill of this name.
func ForSkill(name string) (Provider, bool) {
	return find(func(p Provider) bool { return slices.Contains(p.Skills, name) })
}

// ForCommand returns the listed CLI a command runs.
func ForCommand(command string) (Provider, bool) {
	args, err := Split(command)
	if err != nil {
		return Provider{}, false
	}
	bin := Program(args[0])
	return find(func(p Provider) bool { return p.Bin == bin })
}

// Program returns the name of the program at path.
func Program(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".exe")
}

// ForSource returns the listed CLI whose public repository folder holds source.
func ForSource(source string) (Provider, bool) {
	return find(func(p Provider) bool {
		return p.Repo != "" && strings.Contains(source+"/", p.Repo+"/")
	})
}

// Installed returns the listed CLIs that are on this machine.
func Installed() []Provider {
	return slices.DeleteFunc(slices.Clone(providers), func(p Provider) bool { return !p.Installed() })
}

// Listed reports whether command is exactly one that ships with Skillshare.
func Listed(command string) bool {
	_, ok := find(func(p Provider) bool { return p.Command != "" && p.Command == command })
	return ok
}

func find(match func(Provider) bool) (Provider, bool) {
	if i := slices.IndexFunc(providers, match); i >= 0 {
		return providers[i], true
	}
	return Provider{}, false
}

// Installed reports whether the CLI is on this machine. A skill name alone is
// too generic to say where a skill came from.
func (p Provider) Installed() bool {
	_, err := Locate(p.Bin)
	return err == nil
}

// applicationDirs is replaced in tests.
var applicationDirs = func() []string {
	dirs := []string{"/Applications"}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, "Applications"))
	}
	return dirs
}

// ErrNotInstalled is wrapped by Locate when the program is not on this machine.
var ErrNotInstalled = errors.New("not installed, or not on PATH")

// Locate finds the program a command starts with: on PATH, or inside the app of
// a listed CLI, which macOS apps do not always put on PATH.
func Locate(bin string) (string, error) {
	if strings.ContainsAny(bin, `/\`) && !filepath.IsAbs(bin) {
		return "", fmt.Errorf("%s is a relative path; use a name on PATH or an absolute path", bin)
	}
	path, err := exec.LookPath(bin)
	if err == nil {
		return path, nil
	}
	if p, ok := find(func(p Provider) bool { return p.Bin == bin }); ok {
		for _, dir := range applicationDirs() {
			for _, app := range p.AppPaths {
				candidate := filepath.Join(dir, filepath.FromSlash(app))
				if _, statErr := os.Stat(candidate); statErr == nil {
					return candidate, nil
				}
			}
		}
	}
	return "", fmt.Errorf("%s is %w", bin, ErrNotInstalled)
}

// Split breaks a command into its program and arguments. Quotes group words.
// The command runs without a shell, so shell syntax outside quotes is an error
// instead of being passed on as text.
func Split(command string) ([]string, error) {
	var args []string
	var word strings.Builder
	inWord, quote := false, rune(0)
	for _, r := range command {
		switch {
		case unicode.IsControl(r):
			return nil, fmt.Errorf("the command must be a single line")
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote, inWord = r, true
		case unicode.IsSpace(r):
			if inWord {
				args = append(args, word.String())
				word.Reset()
				inWord = false
			}
		case strings.ContainsRune("|&;<>`$", r):
			return nil, fmt.Errorf("the command runs without a shell, so %q cannot be used; enter one command", r)
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("the command has an unclosed quote")
	}
	if inWord {
		args = append(args, word.String())
	}
	if len(args) == 0 || args[0] == "" {
		return nil, fmt.Errorf("the command is empty")
	}
	return args, nil
}
