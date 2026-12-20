//go:build linux

package plugin

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestT3ManagedDiscoveryReadsSnapshotOnce(t *testing.T) {
	fx := newHostFixture(t, false)
	s := fx.service
	b := Binding{ID: "demo", Source: "https://example.invalid/demo.git", Plugin: "demo", Commit: "abc"}
	root := s.snapshotPath(b, "t3")
	writePluginFile(t, root, "content/index.html", "frontend")
	var err error
	b.Digest, _, err = hashTree(filepath.Join(root, "content"), nil)
	if err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, root, ".skillshare-owner", b.Source+"\n"+b.Plugin)
	writePluginFile(t, root, ".skillshare-digest", b.Digest)
	writePluginFile(t, fx.home, "config.yaml", "plugins:\n  version: 2\n  packages:\n    demo:\n      bindings:\n        t3:\n          source: "+b.Source+"\n          plugin: demo\n")
	seedLocalBinding(t, s, "demo", "t3", b)
	fd, err := syscall.InotifyInit1(syscall.IN_NONBLOCK | syscall.IN_CLOEXEC)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fd)
	watches := map[int32]string{}
	for _, name := range []string{"content/index.html", ".skillshare-digest"} {
		wd, err := syscall.InotifyAddWatch(fd, filepath.Join(root, name), syscall.IN_OPEN|syscall.IN_CLOSE_NOWRITE)
		if err != nil {
			t.Fatal(err)
		}
		watches[int32(wd)] = name
	}
	d := s.discoverSnapshot(context.Background(), "demo", b.Source, "", "")
	if d == nil || d.Frontend == nil || d.Frontend.Build != filepath.Join(root, "content") {
		t.Fatalf("discovery: %+v", d)
	}
	counts := map[string]int{}
	buf := make([]byte, 4096)
	for {
		n, err := syscall.Read(fd, buf)
		if err == syscall.EAGAIN {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		for off := 0; off < n; {
			wd := int32(binary.NativeEndian.Uint32(buf[off:]))
			mask := binary.NativeEndian.Uint32(buf[off+4:])
			length := int(binary.NativeEndian.Uint32(buf[off+12:]))
			if mask&syscall.IN_OPEN != 0 {
				counts[watches[wd]]++
			}
			off += syscall.SizeofInotifyEvent + length
		}
	}
	for _, name := range []string{"content/index.html", ".skillshare-digest"} {
		if counts[name] != 1 {
			t.Errorf("%s opened %d times, want one", name, counts[name])
		}
	}
	if err := os.WriteFile(filepath.Join(root, "content/index.html"), []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	if s.discoverSnapshot(context.Background(), "demo", b.Source, "", "") != nil {
		t.Fatal("accepted edited snapshot")
	}
}
