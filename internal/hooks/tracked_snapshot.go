package hooks

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"skillshare/internal/config"
	"skillshare/internal/install"
)

// Hash paths and file boundaries as well as contents. Copy through the same
// traversal, then check the digest again before publishing a reviewed tree.
func tree(root, dst string) (string, error) {
	info, err := os.Lstat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("setup needs a real directory: %s", root)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer r.Close()
	h := sha256.New()
	var total int64
	err = fs.WalkDir(r.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		if install.SkipsFileHash(d.Name(), d.IsDir()) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() || !filepath.IsLocal(filepath.FromSlash(name)) {
			return fmt.Errorf("unsafe setup file %q", name)
		}
		f, err := r.Open(filepath.FromSlash(name))
		if err != nil {
			return err
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			return err
		}
		total += st.Size()
		if total > 128<<20 {
			return fmt.Errorf("setup snapshot exceeds 128 MiB")
		}
		fmt.Fprintf(h, "%d:%s:%d:", len(name), name, st.Size())
		var out io.Writer = h
		if dst != "" {
			path := filepath.Join(dst, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				return err
			}
			w, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			defer w.Close()
			out = io.MultiWriter(h, w)
		}
		n, err := io.Copy(out, io.LimitReader(f, st.Size()+1))
		if err != nil {
			return err
		}
		if n != st.Size() {
			return fmt.Errorf("setup changed during review")
		}
		return nil
	})
	return fmt.Sprintf("%x", h.Sum(nil)), err
}

// PublishTrackedSnapshot publishes a copy only if its content still matches review.
func PublishTrackedSnapshot(root, dest, digest string) error {
	if _, err := os.Lstat(dest); err == nil {
		got, err := tree(dest, "")
		if err != nil || got != digest {
			return fmt.Errorf("reviewed snapshot modified: %s", dest)
		}
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	base := filepath.Dir(dest)
	if err := os.MkdirAll(base, 0700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(base, ".stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	got, err := tree(root, tmp)
	if err != nil {
		return err
	}
	if got != digest {
		return fmt.Errorf("checkout changed since preview, review again")
	}
	return os.Rename(tmp, dest)
}

// TrackedDigest covers every file install.ComputeFileHashes lists. Scripts can
// load sibling resources even if their own contents stay the same.
func TrackedDigest(root string) (string, error) { return tree(root, "") }

// A shared config may arrive before this machine has reviewed the snapshot.
// Refuse publication before changing native files, keeping prior hooks active.
func (s *Service) checkTrackedSnapshots(source *Source) error {
	records := field(&source.doc, "tracked_setups")
	if s.ProjectRoot != "" || records == nil {
		return nil
	}
	var setups map[string]config.TrackedSetup
	if err := records.Decode(&setups); err != nil {
		return err
	}
	for repo, setup := range setups {
		entry, ok := source.Entries[config.SetupName(repo)]
		if !ok || !entry.IsEnabled() {
			continue
		}
		if err := CheckTrackedSnapshot(s.StateDir, repo, setup.Digest); err != nil {
			return err
		}
	}
	return nil
}

// CheckTrackedSnapshot verifies a machine-local copy without fetching code.
func CheckTrackedSnapshot(state, repo, digest string) error {
	if _, err := hex.DecodeString(digest); err != nil || len(digest) != 64 {
		return fmt.Errorf("invalid snapshot for %s", repo)
	}
	got, err := TrackedDigest(filepath.Join(state, "tracked-hooks", digest))
	if err != nil || got != digest {
		return fmt.Errorf("%s: reviewed hook snapshot is missing or modified; repeat install --track --with-setup on this machine", repo)
	}
	return nil
}
