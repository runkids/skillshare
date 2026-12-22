package plugin

import (
	"context"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"
	"strings"
)

// GitSubdir is a Claude marketplace pointer, not a path in the catalog checkout.
// Discovery only reports it. Preview downloads the selected folder, not every entry.
type GitSubdir struct {
	Repo string `json:"repo"`
	Path string `json:"path"`
	Ref  string `json:"ref"`
}

func validPluginSubdir(dir string) bool {
	return fs.ValidPath(dir) && dir != "." && !strings.ContainsAny(dir, "\\:\x00\r\n")
}

func gitSubdirRepo(source string) string {
	source = strings.TrimSuffix(strings.TrimSuffix(source, "/"), ".git")
	source = strings.TrimPrefix(source, "https://github.com/")
	if !githubRepo.MatchString(source) || !fs.ValidPath(source) {
		return ""
	}
	return source
}

func marketplaceRepo(root, source string) string {
	if link, kind := githubPluginLink(source); kind == "tree" {
		parts := strings.SplitN(strings.TrimPrefix(link.Path, "/"), "/", 3)
		return gitSubdirRepo(parts[0] + "/" + parts[1])
	}
	if filepath.IsAbs(source) {
		// Read only this checkout's origin, never an enclosing repository.
		config := filepath.Join(root, ".git", "config")
		if !isRegularFile(config) || noSymlink(root, config) != nil {
			return ""
		}
		out, err := runCommand(context.Background(), root, nil, "git", "config", "--no-includes", "--file", config, "--get", "remote.origin.url")
		if err != nil {
			return ""
		}
		source = strings.TrimSpace(string(out))
		if !strings.HasPrefix(source, "https://github.com/") && !strings.HasPrefix(source, "git@github.com:") {
			return ""
		}
		source = strings.TrimPrefix(source, "git@github.com:")
	}
	return gitSubdirRepo(source)
}

func (g GitSubdir) folder() string {
	// HEAD keeps the folder boundary unambiguous even for refs containing '/'.
	// The binding's separate source_ref selects the checkout.
	return (&url.URL{Scheme: "https", Host: "github.com", Path: "/" + g.Repo + "/tree/HEAD/" + g.Path}).String()
}

func (g GitSubdir) String() string {
	ref := g.Ref
	if ref == "" {
		ref = "HEAD"
	}
	return g.Repo + " · " + g.Path + " · " + ref
}

func (s *Service) subdirPackage(ctx context.Context, catalog *Discovery, g GitSubdir, name string) (*Discovery, Candidate, error) {
	var d *Discovery
	var err error
	if catalog.Track != "" {
		recipe := declaration{Source: g.folder(), Track: catalog.Track, TagPrefix: catalog.TagPrefix}
		d, err = s.discoverRelease(ctx, recipe, resolvedRelease{tag: catalog.ReleaseTag, commit: catalog.Commit})
	} else {
		d, err = s.discover(ctx, g.folder(), g.Ref, "")
	}
	if err != nil {
		return nil, Candidate{}, err
	}
	c, err := updateCandidate(d, name, "claude")
	if err != nil {
		return nil, Candidate{}, err
	}
	if c.Path != "." {
		return nil, Candidate{}, pluginFolderError(g.Path)
	}
	return d, *c, nil
}

func (g GitSubdir) changedSource(name string) error {
	return agentError{
		key:     "plugins.error.claudeSourceChanged",
		message: fmt.Sprintf("Plugin %s now uses %s. Preview plugin add to review the new source and ID.", name, g),
		args:    map[string]string{"name": name, "source": g.String()},
	}
}

func claudeIDChange(c Change, previous string) Change {
	c.Action = "blocked"
	c.Message = fmt.Sprintf("Claude plugin ID would change from %s to %s. Settings do not carry over automatically. Resolve the existing installation first.", previous, c.ID)
	c.MessageKey = "plugins.note.claudeIdChange"
	c.MessageArgs = map[string]string{"old": previous, "new": c.ID}
	return c
}
