package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The disk is read on every search, so the time grows with the number of notes.
func BenchmarkMemorySearch(b *testing.B) {
	for _, count := range []int{1000, 5000, 10000} {
		root := benchNotes(b, count)
		for _, q := range []string{"release", "build", "檢查測試筆記內容", "デプロイを確認して 배포를 ค้นหาข้อมูล"} {
			b.Run(fmt.Sprintf("Recall/%d/%s", count, q), func(b *testing.B) {
				for b.Loop() {
					if _, err := recallHits(root, q, 20, History{}); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
		b.Run(fmt.Sprintf("Brief/%d", count), func(b *testing.B) {
			for b.Loop() {
				if _, err := Brief(root, "", "release", 20000, false); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func benchNotes(b *testing.B, count int) string {
	b.Helper()
	root := b.TempDir()
	var index strings.Builder
	index.WriteString("# Notes\n\n")
	for i := range count {
		name := fmt.Sprintf("note-%05d.md", i)
		fmt.Fprintf(&index, "- [Note %d](%s)\n", i, name)
		body := fmt.Sprintf("# Note %d\n\n> Keywords: build, topic%d\n\n%s", i, i, strings.Repeat("Check the project status. 測試筆記。\n", 20))
		if i%100 == 0 {
			body += "\n## Release\n\nPublish the release.\n"
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			b.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "INDEX.md"), []byte(index.String()), 0600); err != nil {
		b.Fatal(err)
	}
	return root
}
