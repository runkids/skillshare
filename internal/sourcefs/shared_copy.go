package sourcefs

import (
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
)

const SharedCopyTempPrefix = ".skillshare-copy-"

// CopyFileNew streams src to a temporary file and publishes it only if name
// does not exist. Both names are anchored to the same open root.
func (r *Root) CopyFileNew(src, name string) error {
	if err := r.CheckNoLink(name); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(name), SharedCopyTempPrefix+rand.Text())
	out, err := r.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer r.Remove(tmp)
	if err = out.Chmod(info.Mode().Perm()); err != nil {
		_ = out.Close()
		return err
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := r.CheckNoLink(name); err != nil {
		return err
	}
	return r.root.Link(tmp, name)
}
