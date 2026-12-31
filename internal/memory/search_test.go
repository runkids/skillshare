package memory

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/text/unicode/norm"
)

func notesIn(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func paths(hits []Hit) []string {
	found := []string{}
	for _, hit := range hits {
		found = append(found, hit.Path)
	}
	return found
}

// Each query is a sentence as people write it, and the note holds only the word
// that matters. The other note shares the language and nothing else.
func TestSearchFindsAWordInASentenceOfAnyLanguage(t *testing.T) {
	for name, tc := range map[string]struct{ query, note, other, matched string }{
		"Japanese":              {"デプロイを確認して", "# 手順\n\nデプロイは金曜に行わない。\n", "# 買い物\n\nパンを買って帰る。\n", "デプロイ"},
		"Japanese, long mark":   {"サーバーを再起動して", "# 夜間\n\nサーバーは夜に止まる。\n", "# 買い物\n\nパンを買って帰る。\n", "サーバー"},
		"Korean":                {"배포를 확인해 줘", "# 절차\n\n배포 전에 시험한다.\n", "# 장보기\n\n우유와 빵.\n", "배포"},
		"Thai":                  {"ค้นหาข้อมูล", "# ขั้นตอน\n\nวิธีค้นหาในระบบ\n", "# ตลาด\n\nซื้อนมและขนมปัง\n", "ค้นหา"},
		"Persian":               {"جستجو،انتشار", "# راهنما\n\nجستجو در یادداشت‌ها\n", "# خرید\n\nشیر و نان\n", "جستجو"},
		"Chinese":               {"請檢查部署流程", "# 流程\n\n部署前先備份。\n", "# 採買\n\n牛奶和麵包。\n", "部署"},
		"composed query":        {norm.NFC.String("café"), norm.NFD.String("# Lieux\n\nLe café du coin.\n"), "# Courses\n\nDu lait.\n", norm.NFC.String("café")},
		"decomposed query":      {norm.NFD.String("café"), norm.NFC.String("# Lieux\n\nLe café du coin.\n"), "# Courses\n\nDu lait.\n", norm.NFC.String("café")},
		"Japanese, two letters": {"パンを買って", "# 朝食\n\nパンとお茶。\n", "# 手順\n\n金曜に行わない。\n", "パン"},
		"decomposed Hangul":     {norm.NFD.String("배포를"), "# 절차\n\n배포 전에 시험한다.\n", "# 장보기\n\n우유와 빵.\n", "배포"},
	} {
		t.Run(name, func(t *testing.T) {
			root := notesIn(t, map[string]string{"note.md": tc.note, "other.md": tc.other})
			hits, err := recallHits(root, tc.query, 5, History{})
			if err != nil || !reflect.DeepEqual(paths(hits), []string{"note.md"}) || !slices.Contains(hits[0].Matched, tc.matched) {
				t.Errorf("search: %+v, %v", hits, err)
			}
			b, err := Brief(root, "", tc.query, 5000, false)
			if err != nil || !strings.Contains(b.Text, "note.md:") || strings.Contains(b.Text, "other.md:") {
				t.Errorf("brief: %q, %v", b.Text, err)
			}
		})
	}
}

func TestAnAccentedTagIsFoundInEitherForm(t *testing.T) {
	root := notesIn(t, map[string]string{"a.md": norm.NFD.String("---\ntags: [Café]\n---\n# Lieux\n")})
	if hits, err := recallHits(root, norm.NFC.String("café"), 5, History{}); err != nil || len(hits) != 1 || !slices.Contains(hits[0].Where, inKeywords) {
		t.Errorf("%+v, %v", hits, err)
	}
}

// A long sentence is searched up to a limit, not left out.
func TestALongSentenceIsStillSearched(t *testing.T) {
	query := "ค้นหา" + strings.Repeat("ขฃคฅฆงจ", 20) + "ตลาด"
	root := notesIn(t, map[string]string{"a.md": "# A\n\nวิธีค้นหา\n", "b.md": "# B\n\nไปตลาด\n"})
	if hits, err := recallHits(root, query, 5, History{}); err != nil || !reflect.DeepEqual(paths(hits), []string{"a.md"}) {
		t.Errorf("%+v, %v", hits, err)
	}
}

func TestListFindsAccentsInEitherForm(t *testing.T) {
	root := notesIn(t, map[string]string{"a.md": norm.NFD.String("# Café\n"), "b.md": norm.NFC.String("# Café\n"), "c.md": "# Lait\n"})
	for _, query := range []string{norm.NFC.String("café"), norm.NFD.String("café")} {
		notes, err := List(root, query)
		if err != nil || len(notes) != 2 {
			t.Errorf("%+q: %d notes, %v", query, len(notes), err)
		}
	}
}

func TestExcerptShowsTheMatchAfterDecomposedText(t *testing.T) {
	root := notesIn(t, map[string]string{"a.md": "# A\n\n" + norm.NFD.String(strings.Repeat("é ", 600)) + "\n\nThe release is here.\n"})
	hits, err := recallHits(root, "release", 5, History{})
	if err != nil || len(hits) != 1 || !strings.Contains(hits[0].Excerpt, "release") || hits[0].Start != 1 || hits[0].End != 5 {
		t.Errorf("%+v, %v", hits, err)
	}
}

func TestQueriesAreCutAtPunctuationNotInsideNames(t *testing.T) {
	for query, want := range map[string][]string{
		"don’t repeat ‘this’":          {"don’t", "repeat", "this"},
		"\"go build\" --dry-run a.b:c": {"go", "build", "--dry-run", "a.b:c"},
		"部署：檢查（重要）":                    {"部署", "檢查", "重要"},
		"جستجو؛انتشار؟":                {"جستجو", "انتشار"},
		"खोज।":                         {"खोज"},
	} {
		if got := parseTask(query).terms; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q", query, got)
		}
	}
}

// A stretch must be long enough to say something, and keeps its marks.
func TestPartsOfAWordAreNotTooShort(t *testing.T) {
	root := notesIn(t, map[string]string{
		"ja.md": "# プロ\n\nプロの意見。\n", "ko.md": "# 배\n\n배 한 척.\n", "th.md": "# หา\n\nหา\n", "mark.md": "# ไทย\n\nกขคง\n", "one.md": "# 가\n\n가 나\n", "mark2.md": "# ไทย\n\nฉ้คงจ\n",
	})
	for _, query := range []string{"デプロイ", "배포를", "ค้นหาข้อมูล", "กขคง้าน", "ฝ้คงจ", "abcdef가"} {
		if hits, err := recallHits(root, query, 5, History{}); err != nil || len(hits) != 0 {
			t.Errorf("%s: %+v, %v", query, hits, err)
		}
	}
}

func TestSearchOrder(t *testing.T) {
	for name, tc := range map[string]struct {
		query string
		files map[string]string
		want  []string
	}{
		"a whole word first":                      {"go", map[string]string{"a.md": "# A\n\ngoogle\n", "b.md": "# B\n\nrun go test\n"}, []string{"b.md", "a.md"}},
		"a word that ends with it is another":     {"go", map[string]string{"a.md": "# A\n\ncargo\n", "b.md": "# B\n\nuse go\n"}, []string{"b.md", "a.md"}},
		"one whole word later in the text counts": {"go", map[string]string{"a.md": "# A\n\ngoogle\n", "b.md": "# B\n\ngoogle, then go\n"}, []string{"b.md", "a.md"}},
		"a letter of another alphabet joins too":  {"été", map[string]string{"a.md": "# A\n\nététés\n", "b.md": "# B\n\nun été\n"}, []string{"b.md", "a.md"}},
		"names keep their parts":                  {"config.yaml", map[string]string{"a.md": "# A\n\nmyconfig.yamls\n", "b.md": "# B\n\nsee ./config.yaml:3\n"}, []string{"b.md", "a.md"}},
		"a vowel sign joins too":                  {"काम", map[string]string{"a.md": "# A\n\nकामों\n", "b.md": "# B\n\nकाम है\n"}, []string{"b.md", "a.md"}},
		"a whole word in the heading above":       {"docker push", map[string]string{"a.md": "# Dockerize\n\n## X\n\npush\n", "b.md": "# Docker\n\n## X\n\npush\n"}, []string{"b.md", "a.md", "b.md", "a.md"}},
		"Han has no such border":                  {"部署", map[string]string{"a.md": "# A\n\n先部署再測試\n", "b.md": "# B\n\n部署\n"}, []string{"a.md", "b.md"}},
		"each note gives one first": {"deploy", map[string]string{
			"a.md": "# A\n\n## One\n\ndeploy\n\n## Two\n\ndeploy\n\n## Three\n\ndeploy\n", "b.md": "# B\n\n## One\n\ndeploy\n", "c.md": "# C\n\n## One\n\ndeploy\n",
		}, []string{"a.md", "b.md", "c.md", "a.md", "a.md"}},
		"but never before a better one": {"deploy", map[string]string{
			"a.md": "# A\n\n## deploy one\n\ndeploy\n\n## deploy two\n\ndeploy\n", "b.md": "# B\n\n## One\n\ndeploy\n",
		}, []string{"a.md", "a.md", "b.md"}},
	} {
		if hits, err := recallHits(notesIn(t, tc.files), tc.query, 10, History{}); err != nil || !reflect.DeepEqual(paths(hits), tc.want) {
			t.Errorf("%s: %q, %v", name, paths(hits), err)
		}
	}
}

func TestAHitSaysWhereAndWhatIsMissing(t *testing.T) {
	root := notesIn(t, map[string]string{"ops/deploy.md": "---\ntype: guide\ntags: [rollout]\nowner: platform\n---\n# Deploy\n\n> Keywords: ship\n\nRun it on Monday.\n"})
	for query, want := range map[string]struct{ where, missing []string }{
		"deploy":        {[]string{inHeading, inPath}, nil},
		"monday":        {[]string{inText}, nil},
		"ship":          {[]string{inKeywords}, nil},
		"rollout":       {[]string{inKeywords}, nil},
		"platform":      {[]string{inAbout}, nil},
		"monday friday": {[]string{inText}, []string{"friday"}},
	} {
		results, err := Recall(root, query, 5, History{})
		if err != nil || len(results.Hits) != 1 {
			t.Fatalf("%s: %+v, %v", query, results, err)
		}
		hit := results.Hits[0]
		if !reflect.DeepEqual(hit.Where, want.where) || !reflect.DeepEqual(hit.Missing, want.missing) || hit.Partial != (want.missing != nil) {
			t.Errorf("%s: in %q, missing %q", query, hit.Where, hit.Missing)
		}
		note, err := Read(root, hit.Path)
		if err != nil || hit.Version != note.Version || hit.Version == "" {
			t.Errorf("%s: version %q, %v", query, hit.Version, err)
		}
	}
	// A heading above completes a section that holds the rest.
	under := notesIn(t, map[string]string{"a.md": "# Docker\n\n## Release\n\npublish it\n"})
	if hits, err := recallHits(under, "docker publish", 5, History{}); err != nil || len(hits) == 0 || hits[0].Partial || !reflect.DeepEqual(hits[0].Where, []string{inText, inContext}) {
		t.Errorf("under a heading: %+v, %v", hits, err)
	}
	// A word found by a part of it is not missing, and the hit is still partial.
	root = notesIn(t, map[string]string{"a.md": "# A\n\n배포 전\n"})
	hits, err := recallHits(root, "배포를", 5, History{})
	if err != nil || len(hits) != 1 || hits[0].Missing != nil || !hits[0].Partial {
		t.Errorf("%+v, %v", hits, err)
	}
}

func TestAHitThroughAnOldNoteSaysSo(t *testing.T) {
	old := "---\nstatus: deprecated\nsuperseded_by: ./new.md\n---\n# Old\n\nUse jenkins to release.\n"
	root := notesIn(t, map[string]string{"old.md": old, "new.md": "# New\n\nUse actions to release.\n"})
	for query, via := range map[string]string{"jenkins": "old.md", "release": ""} {
		hits, err := recallHits(root, query, 5, History{})
		if err != nil || len(hits) != 1 || hits[0].Path != "new.md" || hits[0].Replaces != "old.md" || hits[0].Via != via {
			t.Errorf("%s: %+v, %v", query, hits, err)
		}
	}
	b, err := Brief(root, "", "jenkins", 5000, false)
	if current, readErr := Read(root, "new.md"); readErr != nil || len(b.Sections) == 0 || b.Sections[0].Version != current.Version {
		t.Errorf("%+v, %v", b.Sections, readErr)
	}
	if err != nil || !strings.Contains(b.Text, "Replaces: old.md (only that note matched)") {
		t.Errorf("%q, %v", b.Text, err)
	}
}

func TestSearchSaysWhyNothingWasFound(t *testing.T) {
	starter := t.TempDir()
	if err := Init(starter, false); err != nil {
		t.Fatal(err)
	}
	used := t.TempDir()
	if err := Init(used, false); err != nil {
		t.Fatal(err)
	}
	if note, err := Write(used, "deploy.md", "# Deploy\n", ""); err != nil {
		t.Fatal(err)
	} else if _, err := Delete(used, note.Path, note.Version); err != nil {
		t.Fatal(err)
	}
	const okf = "---\nokf_version: \"0.3\"\n---\n# Index\n\n## Notes\n\n- The port is 8191.\n"
	for name, tc := range map[string]struct {
		root    string
		query   string
		state   string
		leftOut map[string]int
	}{
		"no folder":               {filepath.Join(t.TempDir(), "gone"), "x", StateMissing, nil},
		"empty folder":            {t.TempDir(), "x", StateEmpty, nil},
		"only starters":           {starter, "deploy", StateEmpty, nil},
		"only starters and a log": {used, "monday", StateEmpty, nil},
		"only a broken file":      {notesIn(t, map[string]string{"a.md": "# \xff"}), "deploy", StateNoMatch, nil},
		"no match":                {notesIn(t, map[string]string{"a.md": "# A\n"}), "deploy", StateNoMatch, nil},
		"a match":                 {notesIn(t, map[string]string{"a.md": "# A\n"}), "a", "", nil},
		"left out": {notesIn(t, map[string]string{
			"index.md": okf, "a.md": archivedText("2026-01-02", "old", "# A\n\ndeploy now\n"), "b.md": "---\nstatus: draft\n---\n# B\n\nnow deploy\n",
			"c.md": "---\nstatus: draft\n---\n# C\n\ndeploy\n", "d.md": "---\nstatus: deprecated\nsuperseded_by: ./a.md\n---\n# D\n\ndeploy now\n\n## Then\n\nnow deploy\n",
			"e.md": "---\nstatus: deprecated\nsuperseded_by: ./a.md\n---\n# E\n\ndeploy\n",
		}), "deploy now", StateNoMatch, map[string]int{LeftArchived: 1, SkipDraft: 1, LeftSuperseded: 1}},
		"in the index only": {notesIn(t, map[string]string{"index.md": okf}), "8191", StateNoMatch, map[string]int{SkipIndex: 1}},
	} {
		results, err := Recall(tc.root, tc.query, 5, History{})
		if err != nil || results.State != tc.state || len(results.LeftOut) != len(tc.leftOut) {
			t.Errorf("%s: %+v, %v", name, results, err)
		}
		for reason, n := range tc.leftOut {
			if results.LeftOut[reason] != n {
				t.Errorf("%s: %v", name, results.LeftOut)
			}
		}
		b, err := Brief(tc.root, "", tc.query, 5000, false)
		if err != nil || b.State != tc.state || len(b.LeftOut) != len(tc.leftOut) {
			t.Errorf("%s, brief: %+v, %v", name, b, err)
		}
	}
}

func TestSearchNamesWhatItCouldNotRead(t *testing.T) {
	root := notesIn(t, map[string]string{"a.md": "# A\n\ndeploy\n", "bad.md": "# \xff\n", "shut/b.md": "# B\n\ndeploy\n"})
	want := []string{"bad.md"}
	if os.Getuid() != 0 && os.PathSeparator == '/' {
		shut := filepath.Join(root, "shut")
		if err := os.Chmod(shut, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(shut, 0755) })
		want = append(want, "shut/")
		only := notesIn(t, map[string]string{"shut/b.md": "# B\n"})
		if err := os.Chmod(filepath.Join(only, "shut"), 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(filepath.Join(only, "shut"), 0755) })
		if results, err := Recall(only, "x", 5, History{}); err != nil || results.State != StateNoMatch {
			t.Errorf("called empty: %+v, %v", results, err)
		}
		if _, err := Doctor(root, ""); err == nil {
			t.Error("the checks passed over a folder they could not read")
		}
	}
	results, err := Recall(root, "deploy", 5, History{})
	if err != nil || len(results.Hits) == 0 || !reflect.DeepEqual(results.Unreadable, want) {
		t.Errorf("%+v, %v", results, err)
	}
	if b, err := Brief(root, "", "deploy", 5000, false); err != nil || !reflect.DeepEqual(b.Unreadable, want) {
		t.Errorf("brief: %q, %v", b.Unreadable, err)
	}
}

// One parser serves every request, so what one note holds must not reach another.
func TestNotesReadAtOnceStayApart(t *testing.T) {
	texts := []string{
		"# A\n\n[ref]: x.md\n\n- one\n  - two\n\n## B\n\n> Keywords: k\n\n```\n# no\n",
		"[ref] and [other][ref]\n\nTitle\n=====\n\n<div>\n# no\n\n*a **b* c**\n",
		"> # quoted\n> text\n\n# C #\n\n`` ` `` [ref](y.md)\n\n***\n",
	}
	want := make([][]passage, len(texts))
	for i, text := range texts {
		want[i], _ = splitSections(text, 6, true)
	}
	var wait sync.WaitGroup
	for n := range 60 {
		wait.Go(func() {
			i := n % len(texts)
			if got, _ := splitSections(texts[i], 6, true); !reflect.DeepEqual(got, want[i]) {
				t.Errorf("%d: %+v", i, got)
			}
		})
	}
	wait.Wait()
}
