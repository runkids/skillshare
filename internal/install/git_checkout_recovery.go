package install

import (
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/gitenv"
	"skillshare/internal/utils"
)

// gitStatusPaths returns every path git status reports, tracked or not.
func gitStatusPaths(dir string) map[string]bool {
	paths, _ := readStatusPaths(dir, "")
	return paths
}

func readStatusPaths(dir, workTree string) (map[string]bool, error) {
	var args []string
	if workTree != "" {
		// Git resolves both options from cmd.Dir, not the caller's directory.
		gitDir, err := filepath.Abs(filepath.Join(dir, ".git"))
		if err != nil {
			return nil, err
		}
		workTree, err = filepath.Abs(workTree)
		if err != nil {
			return nil, err
		}
		args = append(args, "--git-dir="+gitDir, "--work-tree="+workTree)
	}
	args = append(args, "status", "--porcelain", "-z", "-uall", "--no-renames")
	cmd := gitenv.Command(args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	paths := map[string]bool{}
	if err != nil {
		return paths, err
	}
	for entry := range strings.SplitSeq(string(out), "\x00") {
		if len(entry) > 3 {
			p := entry[3:]
			if workTree != "" && entry[:2] == "??" && (utils.IsOSMetadataFile(filepath.Base(p)) || p == ".skillignore.local") {
				continue
			}
			paths[p] = true
		}
	}
	return paths, nil
}

// GitCheckoutRecovery snapshots dirty paths and returns best-effort cleanup for a
// failed checkout. Only previously clean paths holding the incoming revision are
// restored, so compatible user edits are never touched.
func GitCheckoutRecovery(dir, revision string) func() {
	dirtyBefore := gitStatusPaths(dir)
	return func() {
		blob := func(rev, path string) string {
			cmd := gitenv.Command("rev-parse", "--verify", "--quiet", rev+":"+path)
			cmd.Dir = dir
			out, _ := cmd.Output() // empty when the path is absent at rev
			return strings.TrimSpace(string(out))
		}
		for path := range gitStatusPaths(dir) {
			if dirtyBefore[path] {
				continue
			}
			upstream := blob(revision, path)
			full := filepath.Join(dir, path)
			if info, err := os.Lstat(full); err == nil {
				hash := gitenv.Command("hash-object", "--", path)
				if info.Mode()&os.ModeSymlink != 0 {
					target, err := os.Readlink(full)
					if err != nil {
						continue
					}
					hash = gitenv.Command("hash-object", "--stdin")
					hash.Stdin = strings.NewReader(target)
				}
				hash.Dir = dir
				out, err := hash.Output()
				if err != nil || upstream == "" || strings.TrimSpace(string(out)) != upstream {
					continue
				}
			} else if upstream != "" {
				continue // missing here but present upstream: not the pull's doing
			}
			if blob("HEAD", path) != "" {
				restore := gitenv.Command("checkout", "HEAD", "--", ":(literal)"+path)
				restore.Dir = dir
				restore.Run() // best-effort; the pull error is what gets reported
				continue
			}
			unstage := gitenv.Command("rm", "--cached", "--quiet", "--ignore-unmatch", "--", ":(literal)"+path)
			unstage.Dir = dir
			unstage.Run()
			clean := gitenv.Command("clean", "-f", "--", ":(literal)"+path)
			clean.Dir = dir
			clean.Run() // only this newly introduced path, never a broad clean
		}
	}
}
