package plugin

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

// ompProfileName is OMP's rule for named profiles (packages/utils/src/dirs.ts).
var ompProfileName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

var ompReservedProfileName = regexp.MustCompile(`^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\..*)?$`)

func ompNormalizeProfile(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || name == "default" {
		return "", nil
	}
	if strings.HasSuffix(name, ".") || !ompProfileName.MatchString(name) || ompReservedProfileName.MatchString(name) {
		return "", fmt.Errorf("invalid OMP profile")
	}
	return name, nil
}

// ompEnvProfile resolves the active profile the way OMP does: OMP_PROFILE wins whenever it is
// defined, even when empty, and PI_PROFILE is its legacy fallback.
func ompEnvProfile() (string, error) {
	raw, ok := os.LookupEnv("OMP_PROFILE")
	if !ok {
		raw, ok = os.LookupEnv("PI_PROFILE")
	}
	if !ok {
		return "", nil
	}
	return ompNormalizeProfile(raw)
}

// OMPProfile is the named OMP profile whose agent directory dir is, if any.
func OMPProfile(dir string) (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	return ompAccountProfile(home, dir)
}

// ompAccountProfile reports the named profile whose agent directory dir is under ~/.omp.
func ompAccountProfile(home, dir string) (string, bool) {
	if !filepath.IsAbs(dir) {
		return "", false
	}
	rel, err := filepath.Rel(filepath.Join(home, ".omp"), filepath.Clean(dir))
	if err != nil {
		return "", false
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 3 || parts[0] != "profiles" || parts[2] != "agent" {
		return "", false
	}
	name, err := ompNormalizeProfile(parts[1])
	if err != nil || name != parts[1] {
		return "", false
	}
	return name, true
}

type ompRoots struct {
	profile     string
	dataRoot    string
	pluginsRoot string
	cacheRoot   string
}

// ompProfileRoots resolves the config, data and plugin roots OMP uses for profile ("" is the
// default profile), including its XDG data choice (packages/utils/src/dirs.ts).
func ompProfileRoots(home, profile string) (ompRoots, error) {
	base := filepath.Join(home, ".omp")
	configRoot := base
	if profile != "" {
		configRoot = filepath.Join(base, "profiles", profile)
	}
	dataRoot := configRoot
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			if !filepath.IsAbs(xdg) {
				return ompRoots{}, fmt.Errorf("XDG_DATA_HOME must be absolute")
			}
			candidate := filepath.Join(xdg, "omp")
			if profile != "" {
				candidate = filepath.Join(candidate, "profiles", profile)
			}
			if st, err := os.Stat(candidate); err == nil && st.IsDir() {
				dataRoot = candidate
			}
		}
	}
	pluginsRoot := filepath.Join(dataRoot, "plugins")
	return ompRoots{
		profile:     profile,
		dataRoot:    dataRoot,
		pluginsRoot: pluginsRoot,
		cacheRoot:   filepath.Join(pluginsRoot, "cache", "plugins"),
	}, nil
}

// ompAccountForProfile names the OMP account whose config_dir is the named profile's agent
// directory, "" when none is declared.
func (s *Service) ompAccountForProfile(profile string) string {
	if profile == "" {
		return ""
	}
	for _, name := range s.accountNames() {
		if a := s.Accounts[name]; a.Agent == "omp" {
			if p, ok := a.ompProfile(); ok && p == profile {
				return name
			}
		}
	}
	return ""
}

// ompStoreTarget names the target that manages the plugin store under root: the account of
// that profile, else the plain target.
func (s *Service) ompStoreTarget(home, root string) string {
	for _, name := range s.accountNames() {
		if profile, ok := s.Accounts[name].ompProfile(); ok {
			if roots, err := ompProfileRoots(home, profile); err == nil && root == roots.dataRoot {
				return name
			}
		}
	}
	return "omp"
}

// ompRoots resolves the OMP plugin roots a target manages. It refuses the plain target the
// store of an account, unless plain omp still has plugins of its own there.
func (s *Service) ompRoots(target string) (ompRoots, string, string, map[string]string) {
	roots, key, message, args := s.ompSelectedRoots(target)
	if _, account := s.account(target); key != "" || account {
		return roots, key, message, args
	}
	if name := s.ompAccountForProfile(roots.profile); name != "" && s.ompPlainInstalled(roots, nil) == "" {
		key, message, args := ompAccountStoreError(name)
		return ompRoots{}, key, message, args
	}
	return roots, "", "", nil
}

// ompSelectedRoots resolves the roots a target's profile has, whoever manages them. An
// account runs the named profile its config_dir belongs to; the plain target follows
// OMP_PROFILE/PI_PROFILE.
func (s *Service) ompSelectedRoots(target string) (ompRoots, string, string, map[string]string) {
	if os.Getenv("PI_CONFIG_DIR") != "" {
		return ompRoots{}, "plugins.error.ompRootEnv", "PI_CONFIG_DIR is set, so Skillshare cannot verify OMP's plugin roots; plugin writes are blocked.", nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ompRoots{}, "plugins.error.commandFailed", err.Error(), nil
	}
	var profile string
	if account, ok := s.account(target); ok {
		profile, _ = ompAccountProfile(home, account.Dir) // account() returns only named profiles.
	} else {
		profile, err = ompEnvProfile()
		if err != nil {
			return ompRoots{}, "plugins.error.ompRootEnv", "OMP_PROFILE or PI_PROFILE is not a valid OMP profile name; plugin writes are blocked.", nil
		}
		if profile == "" && os.Getenv("PI_CODING_AGENT_DIR") != "" {
			return ompRoots{}, "plugins.error.ompRootEnv", "PI_CODING_AGENT_DIR is set, so Skillshare cannot verify OMP's plugin roots; plugin writes are blocked.", nil
		}
	}
	roots, err := ompProfileRoots(home, profile)
	if err != nil {
		return ompRoots{}, "plugins.error.ompRootEnv", err.Error() + "; plugin writes are blocked.", nil
	}
	if ompSafePath(roots.pluginsRoot) != nil {
		roots.cacheRoot = ""
	}
	return roots, "", "", nil
}

func ompAccountStoreError(account string) (string, string, map[string]string) {
	return "plugins.error.ompAccountStore", fmt.Sprintf("OMP_PROFILE or PI_PROFILE selects the plugin store of the %s account; manage that profile through its account target, or unset the variable to manage the default profile", account), map[string]string{"account": account}
}

// ompOwnerConflict refuses an install or import that would give one profile's store two owners:
// the plain target adds nothing new to an account's store, and the account takes nothing the
// plain target still manages there.
func (s *Service) ompOwnerConflict(c Change) (string, string, map[string]string) {
	roots, key, _, _ := s.ompRoots(c.Target)
	if key != "" {
		return "", "", nil // The host already says why.
	}
	mine := s.ompPlainInstalled(roots, func(name, id string) bool { return name == c.Name || id == c.ID })
	if _, account := s.account(c.Target); account {
		if mine != "" {
			return "plugins.error.ompPlainOwns", fmt.Sprintf("the omp target still manages %s in this profile; with OMP_PROFILE=%s, run skillshare plugin remove %s --target omp first", mine, roots.profile, mine), map[string]string{"name": mine, "profile": roots.profile}
		}
		return "", "", nil
	}
	if name := s.ompAccountForProfile(roots.profile); name != "" && mine == "" {
		return ompAccountStoreError(name)
	}
	return "", "", nil
}

// ompPlainInstalled names a plugin the plain target still has in the store at roots, installed
// before an account was declared for that profile, "" when none; match narrows it to some. It
// keeps managing them, or nothing could remove them. An unreadable state counts as none;
// loading it reports why.
func (s *Service) ompPlainInstalled(roots ompRoots, match func(name, id string) bool) string {
	raw, err := os.ReadFile(s.statePath())
	if err != nil {
		return ""
	}
	var state localState
	if json.Unmarshal(raw, &state) != nil {
		return ""
	}
	store := s.storeKey("omp", "\x00"+roots.cacheRoot, "")
	for _, name := range slices.Sorted(maps.Keys(state.Bindings)) {
		local := state.Bindings[name]["omp"]
		for _, r := range []*receipt{local.Applied, local.Pending} {
			if r != nil && r.Store == store && (match == nil || match(name, r.Binding.ID)) {
				return name
			}
		}
	}
	return ""
}
