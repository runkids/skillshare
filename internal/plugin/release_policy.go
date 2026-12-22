package plugin

import (
	"context"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

var lookupPluginRelease = resolvePluginRelease

type resolvedRelease struct{ tag, commit string }

func releasePrefix(p *string) string {
	if p == nil {
		return "v"
	}
	return *p
}

// Only valid release policies have a default prefix. A stray prefix on
// an ordinary ref must never satisfy a checked recipe.
func samePrefix(track, ref string, a, b *string) bool {
	if track == "" {
		return a == nil && b == nil
	}
	return validatePolicy("", ref, track, a) == nil && validatePolicy("", ref, track, b) == nil && releasePrefix(a) == releasePrefix(b)
}

func (d declaration) samePolicy(b Binding) bool {
	return d.SourceRef == b.SourceRef && d.Track == b.Track && samePrefix(d.Track, d.SourceRef, d.TagPrefix, b.TagPrefix)
}

func validatePolicy(source, ref, track string, prefix *string) error {
	if track == "" && prefix == nil {
		return nil
	}
	if track != "release" {
		return fmt.Errorf("release tracking requires --track release; --tag-prefix cannot be used alone")
	}
	if ref != "" {
		return fmt.Errorf("--source-ref conflicts with --track release")
	}
	if strings.ContainsAny(releasePrefix(prefix), "\x00\r\n") {
		return fmt.Errorf("invalid release tag prefix")
	}
	if source != "" {
		if _, err := pluginReleaseRepo(source); err != nil {
			return err
		}
		if info, err := os.Stat(source); err == nil && info.IsDir() {
			return fmt.Errorf("release tracking requires a remote GitHub source")
		}
	}
	return nil
}

// DiscoverRequest prefers a managed snapshot with the requested policy.
func (s *Service) DiscoverRequest(ctx context.Context, r Request) (*Discovery, error) {
	if err := validatePolicy(r.Source, r.SourceRef, r.Track, r.TagPrefix); err != nil {
		return nil, err
	}
	if d := s.discoverSnapshot(ctx, r); d != nil {
		return s.withAccounts(d), nil
	}
	if r.Track == "" {
		return s.Discover(ctx, r.Source, r.SourceRef, r.Entry)
	}
	preview := *s
	preview.reads = &reads{}
	d, err := preview.discoverPolicy(ctx, declaration{Source: r.Source, Track: r.Track, TagPrefix: r.TagPrefix, Entry: r.Entry})
	if err != nil {
		return nil, err
	}
	return s.withAccounts(d), nil
}

// A checkout can be shared between policies. Annotate a copy so one
// binding's tag never appears on another binding that chose the same SHA.
func (s *Service) discoverPolicy(ctx context.Context, d declaration) (*Discovery, error) {
	if d.Track == "" {
		return s.discover(ctx, d.Source, d.SourceRef, d.Entry)
	}
	prefix := releasePrefix(d.TagPrefix)
	rel, err := cachedRelease(ctx, &s.reads.releases, d.Source, prefix)
	if err != nil {
		return nil, err
	}
	if rel.commit == "" || rel.tag == "" {
		return nil, fmt.Errorf("release lookup returned an invalid tag or commit")
	}
	return s.discoverRelease(ctx, d, rel)
}

func (s *Service) discoverRelease(ctx context.Context, d declaration, rel resolvedRelease) (*Discovery, error) {
	found, err := s.discover(ctx, d.Source, rel.commit, d.Entry)
	if err != nil {
		return nil, err
	}
	if found.Commit != rel.commit {
		return nil, fmt.Errorf("release %s checkout does not match reviewed commit %s", rel.tag, rel.commit)
	}
	out := *found
	out.Candidates = slices.Clone(found.Candidates)
	for i, candidate := range out.Candidates {
		info := candidate.TargetInfo["claude"]
		if info.GitSubdir == nil {
			continue
		}
		folder := *info.GitSubdir
		folder.Ref = rel.tag
		info.GitSubdir = &folder
		out.Candidates[i].TargetInfo = maps.Clone(candidate.TargetInfo)
		out.Candidates[i].TargetInfo["claude"] = info
	}
	out.SourceRef, out.Track, out.TagPrefix, out.ReleaseTag = "", d.Track, d.TagPrefix, rel.tag
	return &out, nil
}

func checkReleaseProgress(old Binding, next Discovery) error {
	if old.ReleaseTag == "" || next.Track == "" || releasePrefix(old.TagPrefix) != releasePrefix(next.TagPrefix) {
		return nil
	}
	if old.ReleaseTag == next.ReleaseTag && old.Commit != next.Commit {
		return fmt.Errorf("release tag %s moved from %s to %s; pin the desired SHA with --source-ref", old.ReleaseTag, old.Commit, next.Commit)
	}
	before := strings.TrimPrefix(old.ReleaseTag, releasePrefix(old.TagPrefix))
	after := strings.TrimPrefix(next.ReleaseTag, releasePrefix(next.TagPrefix))
	cmp, err := comparePluginReleaseTags(after, before, "")
	if err != nil {
		return err
	}
	if cmp < 0 {
		return fmt.Errorf("refusing release downgrade from %s to %s; pin the desired SHA with --source-ref", old.ReleaseTag, next.ReleaseTag)
	}
	return nil
}

// A shallow checkout cannot prove ancestry. Fetch commit history only on
// policy switches. If the proof is unavailable require explicit review.
func releaseContains(ctx context.Context, source, commit, installed string) bool {
	if installed == commit {
		return true
	}
	if len(installed) != 40 {
		return false
	}
	if _, err := hex.DecodeString(installed); err != nil {
		return false
	}
	repo, err := pluginReleaseRepo(source)
	if err != nil {
		return false
	}
	url, err := remoteURL(repo)
	if err != nil {
		return false
	}
	dir, err := os.MkdirTemp("", "skillshare-plugin-history-")
	if err != nil {
		return false
	}
	defer os.RemoveAll(dir)
	for _, args := range [][]string{
		{"init", "--bare"},
		{"fetch", "--no-tags", "--filter=blob:none", "--", url, commit},
		{"merge-base", "--is-ancestor", installed, commit},
	} {
		if _, err := runCommand(ctx, dir, nil, "git", args...); err != nil {
			return false
		}
	}
	return true
}

// Check both ordinary updates and source replacements before scheduling
// native work. Only a named update can approve a non-forward switch.
func (s *Service) reviewReleaseSwitch(ctx context.Context, r Request, old Binding, c *Change) {
	next := c.Binding
	key := next.Source + "\x00" + next.Commit + "\x00" + old.Commit
	contains, _ := s.reads.ancestry.get(key, func() (bool, error) {
		return releaseContains(ctx, next.Source, next.Commit, old.Commit), nil
	})
	if contains {
		return
	}
	c.RequiresRevision = true
	c.MessageKey = "plugins.note.releaseReview"
	c.MessageArgs = map[string]string{"tag": next.ReleaseTag}
	installed := "the installed commit"
	if old.Commit != "" {
		// The CLI prints the release's commit above this, but the installed one only here.
		installed += " " + old.Commit[:min(7, len(old.Commit))]
	}
	c.Message = fmt.Sprintf("%s doesn't include %s, or that couldn't be confirmed, so switching may drop changes you have now. Preview an update of only this plugin with --dry-run, then apply it with --revision.", next.ReleaseTag, installed)
	if r.Action == "sync" || r.All || r.batch {
		c.Action = "skip"
		c.Guidance = true
	}
}
