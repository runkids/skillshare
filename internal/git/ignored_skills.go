package git

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/gitenv"
	"skillshare/internal/sourcewalk"
)

// IgnoredSkillWarnings samples files Git leaves out even when the working
// tree looks clean. Let Git apply all ignore rules and skip indexed files.
func IgnoredSkillWarnings(root, skills string) []string {
	rel, err := filepath.Rel(sourcewalk.Canonical(root), sourcewalk.Canonical(skills))
	if err != nil || !filepath.IsLocal(rel) {
		return nil
	}
	cmd := gitenv.Command("ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--",
		":(literal)"+filepath.ToSlash(rel), ":(exclude,glob)**/.git.disabled", ":(exclude,glob)**/.git.disabled/**",
		":(exclude,glob)**/__pycache__/**", ":(exclude,glob)**/*.pyc",
		":(exclude,glob)**/.skillignore.local", ":(exclude,glob)**/.agentignore.local")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return []string{"Could not check for Git-ignored skill files"}
	}

	const limit = 5
	var files []string
entries:
	for entry := range bytes.SplitSeq(out, []byte{0}) {
		name := string(entry)
		if name == "" || strings.HasSuffix(name, "/") {
			continue
		}
		local, err := filepath.Rel(rel, filepath.FromSlash(name))
		if err != nil || !filepath.IsLocal(local) {
			continue
		}
		for dir := filepath.Dir(local); dir != "."; dir = filepath.Dir(dir) {
			info, err := os.Lstat(filepath.Join(skills, dir, "SKILL.md"))
			if err != nil || info.IsDir() {
				continue
			}
			if len(files) == limit {
				files = append(files, "…")
				break entries
			}
			files = append(files, fmt.Sprintf("%q", name))
			break
		}
	}
	if len(files) == 0 {
		return nil
	}
	return []string{"Git ignores these skill files, so they stay local: " + strings.Join(files, ", ")}
}
