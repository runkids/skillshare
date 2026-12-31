package memory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every search checks the filesystem. Use BenchmarkMemoryIndex to isolate cache states.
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
	b.Setenv("XDG_CACHE_HOME", b.TempDir())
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

func BenchmarkMemoryIndex(b *testing.B) {
	root := benchNotes(b, 10000)
	search := func(b *testing.B, query string) {
		b.Helper()
		r, err := Recall(root, query, 20, History{})
		if err != nil || len(r.Hits) != 20 {
			b.Fatalf("hits=%d err=%v", len(r.Hits), err)
		}
	}
	for _, name := range []string{"Cold", "Restart", "Warm", "Common", "EditOne"} {
		b.Run(name, func(b *testing.B) {
			query := "release"
			if name == "Common" {
				query = "build"
			}
			search(b, query)
			p := signaturePath(root)
			file := filepath.Join(root, "note-00001.md")
			for i := 0; b.Loop(); i++ {
				switch name {
				case "Cold", "Restart":
					b.StopTimer()
					recentSearch.Store(nil)
					if name == "Cold" {
						if err := os.Remove(p); err != nil {
							b.Fatal(err)
						}
					}
					b.StartTimer()
				case "EditOne":
					if err := os.WriteFile(file, fmt.Appendf(nil, "# Build\nEdit %d\n", i), 0600); err != nil {
						b.Fatal(err)
					}
				}
				search(b, query)
			}
			if info, err := os.Stat(p); err == nil {
				b.ReportMetric(float64(info.Size()), "bytes/cache")
			}
		})
	}
	for _, compact := range []bool{false, true} {
		b.Run(fmt.Sprintf("BriefCompact=%t", compact), func(b *testing.B) {
			search(b, "release")
			var size int
			for b.Loop() {
				brief, err := TaskBrief(root, "", "release", 2000, false, BriefOptions{Related: compact, Compact: compact})
				if err != nil {
					b.Fatal(err)
				}
				out, err := json.Marshal(brief)
				if err != nil {
					b.Fatal(err)
				}
				size = len(out)
			}
			b.ReportMetric(float64(size), "bytes/response")
		})
	}
}
