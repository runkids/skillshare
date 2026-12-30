package install

import (
	"path"
	"strings"
)

// repoTreeIndex caches HEAD's tree, blob, and symlink entries from a single
// `git ls-tree -r -t -z --full-tree HEAD` call so batch installs from one
// DiscoveryResult avoid spawning git subprocesses per skill or agent.
type repoTreeIndex struct {
	repoPath string
	extraEnv []string
	raw      []byte
	trees    map[string]string // slash path -> tree OID
	blobs    map[string]string // slash path -> regular file blob OID (excludes symlinks)
	links    map[string]string // slash path -> symlink blob OID (mode 120000)
	// hasSymlink marks every directory path that contains a symlink at any depth.
	hasSymlink map[string]bool
	// linkTexts lazily caches resolved symlink blob targets so blobless clones
	// fetch only the links ResolveTreeLinks actually traverses.
	linkTexts map[string]string
}

func buildRepoTreeIndex(repoPath string, extraEnv []string) *repoTreeIndex {
	out, err := gitBytesOutput(repoPath, extraEnv, "ls-tree", "-r", "-t", "-z", "--full-tree", "HEAD")
	if err != nil {
		return nil
	}
	return indexRepoTree(repoPath, extraEnv, out, parseLsTreeEntries(out))
}

func indexRepoTree(repoPath string, extraEnv []string, out []byte, entries []gitTreeEntry) *repoTreeIndex {
	idx := &repoTreeIndex{
		repoPath:   repoPath,
		extraEnv:   extraEnv,
		raw:        out,
		trees:      make(map[string]string),
		blobs:      make(map[string]string),
		links:      make(map[string]string),
		hasSymlink: make(map[string]bool),
	}
	for _, e := range entries {
		switch {
		case e.kind == "tree":
			idx.trees[e.path] = e.oid
		case e.mode == "120000":
			idx.links[e.path] = e.oid
			for dir := path.Dir(e.path); dir != "." && dir != "/"; dir = path.Dir(dir) {
				if idx.hasSymlink[dir] {
					break
				}
				idx.hasSymlink[dir] = true
			}
		case e.kind == "blob":
			idx.blobs[e.path] = e.oid
		}
	}
	return idx
}

func (idx *repoTreeIndex) linkLookup(p string) (string, bool, error) {
	oid, isLink := idx.links[p]
	if !isLink {
		return "", false, nil
	}
	if text, ok := idx.linkTexts[p]; ok {
		return text, true, nil
	}
	texts, err := LinkTexts(idx.repoPath, map[string]string{p: oid}, idx.extraEnv)
	if err != nil {
		return "", false, err
	}
	if idx.linkTexts == nil {
		idx.linkTexts = make(map[string]string)
	}
	text := texts[p]
	idx.linkTexts[p] = text
	return text, true, nil
}

func (idx *repoTreeIndex) treeHashAt(subdir string) (hash string, isTree bool) {
	oid, ok := idx.trees[subdir]
	if !ok {
		return "", false
	}
	if idx.hasSymlink[subdir] {
		return "", true
	}
	return oid, true
}

func (idx *repoTreeIndex) subdirTreeHash(subdir string) string {
	if idx == nil || subdir == "" {
		return ""
	}
	subdir = strings.TrimPrefix(subdir, "/")
	if subdir == "" {
		return ""
	}
	if hash, isTree := idx.treeHashAt(subdir); isTree {
		return hash
	}
	resolved, ok := ResolveTreeLinks(subdir, idx.linkLookup)
	if !ok || resolved == subdir {
		return ""
	}
	hash, _ := idx.treeHashAt(resolved)
	return hash
}

func (idx *repoTreeIndex) fileBlobHash(file string) string {
	if idx == nil || file == "" {
		return ""
	}
	return idx.blobs[file]
}

func (d *DiscoveryResult) gitTreeIndex() *repoTreeIndex {
	if d == nil || (d.Source != nil && d.Source.Type == SourceTypeArchive) {
		return nil
	}
	if d.treeIndexDone {
		return d.treeIndex
	}
	d.treeIndexDone = true
	repoPath := discoverySourceRoot(d)
	if repoPath == "" {
		return nil
	}
	var extraEnv []string
	if d.Source != nil {
		extraEnv = d.Source.authEnv()
	}
	d.treeIndex = buildRepoTreeIndex(repoPath, extraEnv)
	return d.treeIndex
}

func (d *DiscoveryResult) subdirTreeHash(subdir string) string {
	if d == nil {
		return ""
	}
	return d.gitTreeIndex().subdirTreeHash(subdir)
}

func (d *DiscoveryResult) fileBlobHash(file string) string {
	if d == nil {
		return ""
	}
	return d.gitTreeIndex().fileBlobHash(file)
}

func (d *DiscoveryResult) commitHash() string {
	if d == nil {
		return ""
	}
	if d.CommitHash != "" {
		return d.CommitHash
	}
	if !d.commitDone && (d.Source == nil || d.Source.Type != SourceTypeArchive) {
		// A local path may sit in an unrelated repository. Its enclosing HEAD
		// must not become the advertised version of agents in this discovery.
		d.commitDone = true
		d.fallbackCommit, _ = getGitCommit(discoverySourceRoot(d))
	}
	return d.fallbackCommit
}
