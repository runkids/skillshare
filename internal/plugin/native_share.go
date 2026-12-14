package plugin

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// nativeShareAgent reports whether a binding of agent can declare its native ID in
// shared config: the ID names the same plugin on every machine, and the Agent
// installs it from its own marketplace without asking anything.
func nativeShareAgent(agent string) bool { return agent == "claude" || agent == "codex" }

var (
	githubRepo   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9_.-]+$`)
	marketGitURL = regexp.MustCompile(`^(https://[^\s@]+|git@[A-Za-z0-9.-]+:[^\s]+)$`)
)

// validMarketplaceSource accepts what another machine can add a marketplace from:
// a GitHub owner/repo, an HTTPS URL or an SSH Git URL. A local path names a
// folder only one machine has.
func validMarketplaceSource(source string) bool {
	// owner/. and owner/.. would read as relative paths, not GitHub repositories.
	_, repo, _ := strings.Cut(source, "/")
	return githubRepo.MatchString(source) && strings.Trim(repo, ".") != "" || marketGitURL.MatchString(source)
}

// validateNative checks a binding that declares its native ID, for agent.
func validateNative(b declaration, agent, name string) error {
	if b.Native == "" {
		return fmt.Errorf("marketplace needs native for %s", name)
	}
	// An account whose Agent is not known yet is checked when it is loaded.
	if agent != "" && !nativeShareAgent(agent) {
		return fmt.Errorf("native is only supported for Claude and Codex bindings, not %s, for %s", agent, name)
	}
	if !validID(b.Native) {
		return fmt.Errorf("native must be a plugin@marketplace ID for %s", name)
	}
	if b.Source != "" || b.SourceRef != "" || b.Plugin != "" || b.Entry != "" {
		return fmt.Errorf("native binding cannot have a source for %s", name)
	}
	if b.Marketplace != "" && !validMarketplaceSource(b.Marketplace) {
		return fmt.Errorf("marketplace must be a GitHub owner/repo or a Git URL for %s", name)
	}
	return nil
}

// sharedMarketplace is where target's marketplace market can be added from on
// another machine. It fails when the marketplace is missing, or when it is a
// local folder or pinned to a ref, which another machine cannot add the same way.
func (s *Service) sharedMarketplace(ctx context.Context, target, market string) (string, error) {
	entries, err := s.marketplaceList(ctx, target)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(entries, func(e marketplaceEntry) bool { return e.Name == market })
	if i < 0 {
		return "", agentError{key: "plugins.error.shareMarketplaceMissing", message: fmt.Sprintf("marketplace %s is not registered in %s", market, target), args: map[string]string{"market": market, "target": target}}
	}
	e := entries[i]
	source := ""
	switch agent := s.agentOf(target); {
	case agent == "codex" && e.MarketplaceSource.SourceType == "git":
		pinned, err := s.codexMarketplacePinned(target, market)
		if err != nil {
			return "", err
		}
		if !pinned {
			source = e.MarketplaceSource.Source
		}
	case agent == "claude" && e.Ref == "" && e.Source == "github":
		source = e.Repo
	case agent == "claude" && e.Ref == "" && (e.Source == "git" || e.Source == "url"):
		source = e.URL
	}
	if !validMarketplaceSource(source) {
		return "", agentError{key: "plugins.error.shareMarketplaceLocal", message: fmt.Sprintf("marketplace %s is a local folder or pinned to a ref, which other machines cannot add the same way; share a plugin from a GitHub or Git marketplace", market), args: map[string]string{"market": market}}
	}
	return source, nil
}

// nativeChange plans the install a declared native ID asks for on a machine that
// has no receipt for it. One already installed natively is adopted as an import.
// A new install runs the Agent's own marketplace code, which Skillshare did not
// review, so it waits for an explicit approval (AcceptNative).
func (s *Service) nativeChange(name, target string, decl declaration, b Binding, h Host, r Request) Change {
	c := Change{Name: name, Target: target, ID: decl.Native}
	b.ID, b.Imported, b.Native = decl.Native, true, decl.Native
	c.Binding = b
	if i := slices.IndexFunc(h.Installed, func(i Installed) bool { return i.ID == decl.Native }); i >= 0 {
		c.Binding.Version = h.Installed[i].Version
		c.Action, c.Message, c.MessageKey = "import", "Record the existing native installation locally.", "plugins.note.nativeAdopted"
		return c
	}
	if r.Action == "check" {
		c.Binding.ID = ""
		c.Action, c.Message, c.MessageKey = "native-check", "Native installation required on this machine; sync to install it from the Agent's marketplace.", "plugins.note.nativeInstallRequired"
		return c
	}
	if !r.AcceptNative {
		c.Binding.ID = ""
		c.Action, c.Message, c.MessageKey = "skip", "Installs from the Agent's own marketplace, which Skillshare does not review; run skillshare plugin sync --accept-native to install it.", "plugins.note.nativeApproval"
		return c
	}
	c.Action, c.nativeMarket = "install", decl.Marketplace
	_, market, _ := strings.Cut(decl.Native, "@")
	// Approval also fetches a missing marketplace, so the review names where from;
	// when the list could not be read, it names it too.
	if _, known := h.Marketplaces[market]; !known && decl.Marketplace != "" {
		c.Message, c.MessageKey, c.MessageArgs = fmt.Sprintf("Add marketplace %s from %s, then install %s from it; Skillshare does not review its content.", market, decl.Marketplace, decl.Native), "plugins.note.nativeInstallAdd", map[string]string{"id": decl.Native, "market": market, "source": decl.Marketplace}
		return c
	}
	c.Message, c.MessageKey, c.MessageArgs = fmt.Sprintf("Install %s from the Agent's own marketplace; Skillshare does not review its content.", decl.Native), "plugins.note.nativeInstall", map[string]string{"id": decl.Native}
	return c
}

// codexMarketplacePinned reports whether target's Codex config adds marketplace
// market at a ref. Codex's marketplace list leaves the ref out; config.toml keeps it.
func (s *Service) codexMarketplacePinned(target, market string) (bool, error) {
	path := filepath.Join(s.agentConfigDir(target), "config.toml")
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var config struct {
		Marketplaces map[string]struct {
			Ref string `toml:"ref"`
		} `toml:"marketplaces"`
	}
	if err := toml.Unmarshal(data, &config); err != nil {
		return false, fmt.Errorf("read Codex config %s: %w", path, err)
	}
	return config.Marketplaces[market].Ref != "", nil
}

// addNativeMarketplace adds the marketplace a declared native ID comes from when
// target does not have it yet.
func (s *Service) addNativeMarketplace(ctx context.Context, target string, c Change) error {
	markets, err := s.marketplaces(ctx, target)
	if err != nil {
		return err
	}
	_, market, _ := strings.Cut(c.ID, "@")
	if _, ok := markets[market]; ok {
		return nil
	}
	if c.nativeMarket == "" {
		return agentError{key: "plugins.error.nativeMarketplaceMissing", message: fmt.Sprintf("marketplace %s is not registered here and the declaration names no marketplace to add it from", market), args: map[string]string{"market": market}}
	}
	return s.addMarketplace(ctx, target, c.nativeMarket)
}

// PortableSource reports a remote package or marketplace a second machine
// can fetch without carrying a local checkout path or embedded credentials.
func PortableSource(source string, marketplace bool) bool {
	if strings.ContainsAny(source, "?#") {
		return false
	}
	if marketplace {
		return validMarketplaceSource(source)
	}
	if isNpmSource(source) {
		return validNpmSource(source)
	}
	_, err := remoteURL(source)
	return err == nil && validMarketplaceSource(source)
}
