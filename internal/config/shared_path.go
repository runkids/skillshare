package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/utils"
)

// SharedCopy describes source files needed by a declaration in its new home.
type SharedCopy struct {
	Extra ExtraConfig `json:"-"`
	From  string      `json:"from"`
	To    string      `json:"to"`
	File  string      `json:"-"`
	Root  string      `json:"-"`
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
	home, _ := os.UserHomeDir()
	if p == "~" {
		p = home
	} else if strings.HasPrefix(p, "~/") {
		p = filepath.Join(home, p[2:])
	}
	return filepath.Abs(p)
}

func isContainedRelative(p string) bool {
	c := filepath.Clean(p)
	return p != "" && !filepath.IsAbs(p) && !strings.HasPrefix(p, "~") && c != ".." && !strings.HasPrefix(c, ".."+string(filepath.Separator))
}

func toShared(e ExtraConfig, dir string) (ExtraConfig, []SharedCopy, error) {
	original := e
	if credentialsURL.MatchString(e.Source) {
		return e, nil, fmt.Errorf("cannot publish extra %q: source contains credentials", e.Name)
	}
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
			home, _ := os.UserHomeDir()
			e.Source = utils.FoldHomePathWith(src, home)
		}
	}
	for i := range e.Targets {
		t := &e.Targets[i]
		if credentialsURL.MatchString(t.Path) || credentialsURL.MatchString(t.Extension) {
			return e, nil, fmt.Errorf("cannot publish extra %q: target contains credentials", e.Name)
		}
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
				dst := filepath.Join(dir, filepath.Clean(t.Extension))
				a, err := resolvedAbsolutePath(p)
				if err != nil {
					return e, nil, err
				}
				b, err := resolvedAbsolutePath(dst)
				if err != nil {
					return e, nil, err
				}
				if a != b {
					info, err := os.Stat(p)
					if err != nil {
						return e, nil, err
					}
					c := SharedCopy{From: p, To: dst, Root: dir}
					if !info.IsDir() {
						c.From, c.To, c.File = filepath.Dir(p), filepath.Dir(dst), filepath.Base(p)
					}
					copies = append(copies, c)
				}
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
		home, _ := os.UserHomeDir()
		resolved.Source = utils.FoldHomePathWith(dst, home)
	}
	for i, target := range e.Targets {
		if !IsExtensionPath(target.Extension) || !isContainedRelative(target.Extension) {
			continue
		}
		from := resolved.Targets[i].Extension
		dst := filepath.Join(filepath.Dir(local), filepath.Clean(target.Extension))
		a, err := resolvedAbsolutePath(from)
		if err != nil {
			return e, nil, err
		}
		b, err := resolvedAbsolutePath(dst)
		if err != nil {
			return e, nil, err
		}
		if a != b {
			info, err := os.Stat(from)
			if err != nil {
				return e, nil, err
			}
			c := SharedCopy{From: from, To: dst, Root: filepath.Dir(local)}
			if !info.IsDir() {
				c.From = filepath.Dir(from)
				c.To = filepath.Dir(dst)
				c.File = filepath.Base(from)
			}
			copies = append(copies, c)
		}
		home, _ := os.UserHomeDir()
		resolved.Targets[i].Extension = utils.FoldHomePathWith(dst, home)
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
