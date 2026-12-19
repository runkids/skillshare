package git

import (
	"fmt"
	"strings"

	"skillshare/internal/gitenv"
	"skillshare/internal/install"
)

// OutgoingBlob identifies a changed blob in a commit that would be pushed.
type OutgoingBlob struct {
	Commit, Path, ID, Text string
	Symlink                bool
}

// OutgoingBlobs lists additions and modifications, including earlier versions
// later removed or fixed. Merge diffs include only newly resolved changes.
func OutgoingBlobs(dir string, paths []string, opts install.ParseOptions) ([]OutgoingBlob, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	revs, stdin, _, err := unpushedRange(dir, opts)
	if err != nil {
		return nil, fmt.Errorf("check shared history: %w", err)
	}
	if len(revs) == 0 {
		return nil, nil // no commits yet
	}
	specs := make([]string, 0, len(paths))
	for _, path := range paths {
		specs = append(specs, ":(literal,icase)"+path)
	}
	args := []string{"--no-replace-objects", "log", "--format=%x00%H", "--full-history", "--relative", "--root", "-c", "--diff-filter=AMT", "--no-renames", "--no-show-signature", "--raw", "--no-abbrev", "-z"}
	args = append(args, revs...)
	args = append(args, "--")
	args = append(args, specs...)
	cmd := gitenv.Command(args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("check shared history: %w", err)
	}
	var blobs []OutgoingBlob
	parts := strings.Split(string(raw), "\x00")
	commit := ""
	for i := 0; i < len(parts); i++ {
		part := strings.TrimPrefix(parts[i], "\n")
		if part == "" {
			continue
		}
		if !strings.HasPrefix(part, ":") {
			commit = part
			continue
		}
		fields := strings.Fields(part)
		if len(fields) < 5 || commit == "" || i+1 >= len(parts) {
			return nil, fmt.Errorf("invalid shared history record")
		}
		i++
		blobs = append(blobs, OutgoingBlob{Commit: commit, Path: parts[i], ID: fields[len(fields)-2], Symlink: fields[(len(fields)-3)/2] == "120000"})
	}
	if len(blobs) == 0 {
		return blobs, nil
	}
	ids := map[string]string{}
	for _, b := range blobs {
		ids[b.ID] = b.ID
	}
	texts, err := install.LinkTexts(dir, ids, []string{"GIT_NO_REPLACE_OBJECTS=1"})
	if err != nil {
		return nil, fmt.Errorf("read shared history blobs: %w", err)
	}
	for i := range blobs {
		blobs[i].Text = texts[blobs[i].ID]
	}
	return blobs, nil
}
