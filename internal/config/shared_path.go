package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/utils"
)

// SharedCopy describes source files needed by a declaration in its new home.
type SharedCopy struct {
	Extra          ExtraConfig
	From, To, File string
	Root           string
}

func portable(abs, dir string) string {
	a, err := resolvedAbsolutePath(abs)
	if err != nil {
		a = abs
	}
	d, err := resolvedAbsolutePath(dir)
	if err == nil && withinDir(d, a) {
		rel, e := filepath.Rel(d, a)
		if e == nil {
			return filepath.ToSlash(rel)
		}
	}
	home, _ := os.UserHomeDir()
	return utils.FoldHomePathWith(abs, home)
}

func localPath(p string) (string, error) {
	return filepath.Abs(ExpandPath(p))
}

func isContainedRelative(p string) bool {
	c := filepath.Clean(p)
	return p != "" && !filepath.IsAbs(p) && !strings.HasPrefix(p, "~") && c != ".." && !strings.HasPrefix(c, ".."+string(filepath.Separator))
}

// extensionCopy plans copying a path-valued extension, a folder or one file,
// unless from and dst already resolve to the same place.
func extensionCopy(from, dst, root string) ([]SharedCopy, error) {
	a, err := resolvedAbsolutePath(from)
	if err != nil {
		return nil, err
	}
	b, err := resolvedAbsolutePath(dst)
	if err != nil || a == b {
		return nil, err
	}
	info, err := os.Stat(from)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return []SharedCopy{{From: from, To: dst, Root: root}}, nil
	}
	return []SharedCopy{{From: filepath.Dir(from), To: filepath.Dir(dst), File: filepath.Base(from), Root: root}}, nil
}

func toShared(e ExtraConfig, dir string) (ExtraConfig, []SharedCopy, error) {
	original := e
	e.Targets = slices.Clone(e.Targets)
	var copies []SharedCopy
	if e.Source != "" {
		src, err := localPath(e.Source)
		if err != nil {
			return e, nil, err
		}
		if isContainedRelative(e.Source) {
			dst := filepath.Join(dir, filepath.Clean(e.Source))
			e.Source = filepath.ToSlash(filepath.Clean(e.Source))
			a, _ := resolvedAbsolutePath(src)
			b, _ := resolvedAbsolutePath(dst)
			if a != b {
				copies = append(copies, SharedCopy{Extra: original, From: src, To: dst, File: e.File, Root: dir})
			}
		} else {
			e.Source = portable(src, dir)
		}
	}
	for i := range e.Targets {
		t := &e.Targets[i]
		if t.Path != "" {
			p, err := localPath(t.Path)
			if err != nil {
				return e, nil, err
			}
			t.Path = portable(p, dir)
		}
		if IsExtensionPath(t.Extension) {
			p, err := localPath(t.Extension)
			if err != nil {
				return e, nil, err
			}
			if isContainedRelative(t.Extension) {
				c, err := extensionCopy(p, filepath.Join(dir, filepath.Clean(t.Extension)), dir)
				if err != nil {
					return e, nil, err
				}
				copies = append(copies, c...)
				t.Extension = filepath.ToSlash(filepath.Clean(t.Extension))
			} else {
				t.Extension = portable(p, dir)
			}
			if !IsExtensionPath(t.Extension) {
				t.Extension = "./" + t.Extension
			}
		}
	}
	return e, copies, nil
}

func toLocal(e ExtraConfig, shared, local string) (ExtraConfig, []SharedCopy, error) {
	resolved, _, err := resolveSharedExtra(shared, e)
	if err != nil {
		return e, nil, err
	}
	var copies []SharedCopy
	if isContainedRelative(e.Source) {
		dst := filepath.Join(filepath.Dir(local), filepath.Clean(e.Source))
		a, _ := resolvedAbsolutePath(resolved.Source)
		b, _ := resolvedAbsolutePath(dst)
		if a != b {
			copies = append(copies, SharedCopy{Extra: resolved, From: resolved.Source, To: dst, File: e.File, Root: filepath.Dir(local)})
		}
		resolved.Source = dst
	}
	for i, target := range e.Targets {
		if !IsExtensionPath(target.Extension) || !isContainedRelative(target.Extension) {
			continue
		}
		dst := filepath.Join(filepath.Dir(local), filepath.Clean(target.Extension))
		c, err := extensionCopy(resolved.Targets[i].Extension, dst, filepath.Dir(local))
		if err != nil {
			return e, nil, err
		}
		copies = append(copies, c...)
		resolved.Targets[i].Extension = dst
	}
	home, _ := os.UserHomeDir()
	resolved.Source = utils.FoldHomePathWith(resolved.Source, home)
	for i := range resolved.Targets {
		resolved.Targets[i].Path = utils.FoldHomePathWith(resolved.Targets[i].Path, home)
		if IsExtensionPath(resolved.Targets[i].Extension) {
			resolved.Targets[i].Extension = utils.FoldHomePathWith(resolved.Targets[i].Extension, home)
		}
	}
	return resolved, copies, nil
}
