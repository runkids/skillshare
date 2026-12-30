package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkMemorySearch(b *testing.B) {
	root := b.TempDir()
	var index strings.Builder
	index.WriteString("# Notes\n\n")
	for i := 0; i < 1000; i++ {
		name := fmt.Sprintf("note-%04d.md", i)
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
	for _, q := range []string{"release", "build", "檢查測試筆記內容"} {
		b.Run("Recall/"+q, func(b *testing.B) {
			for b.Loop() {
				if _, err := Recall(root, q, 20, History{}); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("Brief/"+q, func(b *testing.B) {
			for b.Loop() {
				if _, err := Brief(root, "", q, 20000, false); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
