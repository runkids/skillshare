//go:build linux || darwin

package memory

import "golang.org/x/sys/unix"

// A new inode catches atomic replaces. The change time also covers chmod
// and in-place writes that preserve mtime. Never follow a link here.
func stamp(path string) fileStamp {
	var st unix.Stat_t
	if unix.Lstat(path, &st) != nil || st.Mode&unix.S_IFMT == unix.S_IFLNK {
		return fileStamp{}
	}
	return fileStamp{uint64(st.Dev), st.Ino, st.Size, int64(st.Ctim.Sec), int64(st.Ctim.Nsec), int64(st.Mtim.Sec), int64(st.Mtim.Nsec)}
}
