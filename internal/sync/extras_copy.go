package sync

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"skillshare/internal/config"
	"skillshare/internal/sourcefs"
)

type sharedCopyFile struct {
	from, to, root string
	exists         bool
}
type SharedCopyPlan struct {
	files []sharedCopyFile
	dirs  []config.SharedCopy
}

func sameCopy(a, b string) (bool, error) {
	x, err := os.Open(a)
	if err != nil {
		return false, err
	}
	defer x.Close()
	y, err := os.Open(b)
	if err != nil {
		return false, err
	}
	defer y.Close()
	xi, err := x.Stat()
	if err != nil {
		return false, err
	}
	yi, err := y.Stat()
	if err != nil {
		return false, err
	}
	if !xi.Mode().IsRegular() || !yi.Mode().IsRegular() || xi.Mode().Perm()&0111 != yi.Mode().Perm()&0111 || xi.Size() != yi.Size() {
		return false, nil
	}
	buf1, buf2 := make([]byte, 32768), make([]byte, 32768)
	for {
		n, e := io.ReadFull(x, buf1)
		m, f := io.ReadFull(y, buf2)
		if n != m || !bytes.Equal(buf1[:n], buf2[:m]) {
			return false, nil
		}
		if e == io.EOF || e == io.ErrUnexpectedEOF {
			return f == e, nil
		}
		if e != nil {
			return false, e
		}
		if f != nil {
			return false, f
		}
	}
}

func PlanSharedCopies(copies []config.SharedCopy) (*SharedCopyPlan, error) {
	p := &SharedCopyPlan{}
	destinations := map[string]string{}
	for _, c := range copies {
		files := []string{c.File}
		var err error
		if c.File == "" {
			files, err = DiscoverExtraFiles(c.From)
			if err != nil {
				return nil, err
			}
			// Empty directories need the same collision and link checks as files.
			anchor := c.Root
			for {
				_, e := os.Stat(anchor)
				if e == nil {
					break
				}
				if !os.IsNotExist(e) {
					return nil, e
				}
				parent := filepath.Dir(anchor)
				if parent == anchor {
					return nil, e
				}
				anchor = parent
			}
			root, e := sourcefs.Open(anchor)
			if e != nil {
				return nil, e
			}
			rel, e := filepath.Rel(anchor, c.To)
			if e == nil {
				e = root.CheckNoLink(rel)
			}
			_ = root.Close()
			if e != nil {
				return nil, fmt.Errorf("cannot copy %s to %s: %w", c.From, c.To, e)
			}
			info, e := os.Lstat(c.To)
			if e != nil && !os.IsNotExist(e) {
				return nil, e
			}
			if e == nil && !info.IsDir() {
				return nil, fmt.Errorf("destination collision: %s and %s differ", c.From, c.To)
			}
			if e == nil {
				existing, err := DiscoverExtraFiles(c.To)
				if err != nil {
					return nil, err
				}
				present := make(map[string]bool, len(files))
				for _, name := range files {
					present[name] = true
				}
				for _, name := range existing {
					if !present[name] {
						return nil, fmt.Errorf("destination collision: %s and %s differ", filepath.Join(c.From, name), filepath.Join(c.To, name))
					}
				}
			}
			p.dirs = append(p.dirs, c)
		}
		for _, rel := range files {
			src, dst := filepath.Join(c.From, rel), filepath.Join(c.To, rel)
			input, openErr := os.Open(src)
			if openErr != nil {
				return nil, openErr
			}
			info, statErr := input.Stat()
			_ = input.Close()
			if statErr != nil {
				return nil, statErr
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("cannot copy non-file %s to %s", src, dst)
			}
			if prior, ok := destinations[dst]; ok {
				same, e := sameCopy(prior, src)
				if e != nil {
					return nil, e
				}
				if !same {
					return nil, fmt.Errorf("destination collision: %s and %s differ", prior, src)
				}
				continue
			}
			destinations[dst] = src
			// Open the nearest existing directory so preflight checks every destination component.
			anchor := c.Root
			for {
				_, e := os.Stat(anchor)
				if e == nil {
					break
				}
				if !os.IsNotExist(e) {
					return nil, e
				}
				parent := filepath.Dir(anchor)
				if parent == anchor {
					return nil, e
				}
				anchor = parent
			}
			root, e := sourcefs.Open(anchor)
			if e != nil {
				return nil, e
			}
			name, e := filepath.Rel(anchor, dst)
			if e == nil {
				e = root.CheckNoLink(name)
			}
			_ = root.Close()
			if e != nil {
				return nil, fmt.Errorf("cannot copy %s to %s: %w", src, dst, e)
			}
			info, e = os.Lstat(dst)
			exists := e == nil
			if e != nil && !os.IsNotExist(e) {
				return nil, e
			}
			if exists {
				if !info.Mode().IsRegular() {
					return nil, fmt.Errorf("destination collision: %s and %s differ", src, dst)
				}
				same, e := sameCopy(src, dst)
				if e != nil {
					return nil, e
				}
				if !same {
					return nil, fmt.Errorf("destination collision: %s and %s differ", src, dst)
				}
			}
			p.files = append(p.files, sharedCopyFile{src, dst, c.Root, exists})
		}
	}
	return p, nil
}

// Copies reports the files that will be created, in the same order as Lines.
func (p *SharedCopyPlan) Copies() []config.SharedCopy {
	out := []config.SharedCopy{}
	for _, f := range p.files {
		if !f.exists {
			out = append(out, config.SharedCopy{From: f.from, To: f.to})
		}
	}
	return out
}
func (p *SharedCopyPlan) Lines() []string {
	var lines []string
	for _, f := range p.files {
		if !f.exists {
			lines = append(lines, fmt.Sprintf("Copy: %s -> %s", f.from, f.to))
		}
	}
	return lines
}
func (p *SharedCopyPlan) Apply() error {
	for _, f := range p.files {
		if f.exists {
			info, err := os.Lstat(f.to)
			if err != nil || !info.Mode().IsRegular() {
				return fmt.Errorf("destination collision: %s and %s differ", f.from, f.to)
			}
			same, err := sameCopy(f.from, f.to)
			if err != nil {
				return err
			}
			if !same {
				return fmt.Errorf("destination collision: %s and %s differ", f.from, f.to)
			}
		}
	}
	for _, c := range p.dirs {
		r, e := sourcefs.Create(c.Root)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(c.Root, c.To)
		if e == nil {
			e = r.MkdirAll(rel, 0755)
		}
		_ = r.Close()
		if e != nil {
			return e
		}
	}
	for _, f := range p.files {
		if f.exists {
			continue
		}
		r, e := sourcefs.Create(f.root)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(f.root, f.to)
		if e == nil {
			e = r.MkdirAll(filepath.Dir(rel), 0755)
		}
		if e == nil {
			e = r.CopyFileNew(f.from, rel)
		}
		_ = r.Close()
		if e != nil {
			return fmt.Errorf("cannot copy %s to %s: %w", f.from, f.to, e)
		}
	}
	return nil
}
