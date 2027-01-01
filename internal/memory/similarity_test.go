package memory

import "testing"

func TestFactMatches(t *testing.T) {
	if got := len(fingerprint("一二三四五六七八九十甲乙", PassageLocation{}).grams); got != 10 {
		t.Errorf("got %d trigrams", got)
	}
	for _, tc := range []struct{ a, b, want string }{
		{"Café   build", "Cafe\u0301 build", "same_text"},
		{"Check the release notes before deploying.", "check the release notes before deploying.", "similar"},
		{"Always publish the release.", "Never publish the release.", "possible_conflict"},
		{"發版之前要先驗證簽名", "發版之前不要先驗證簽名", "possible_conflict"},
		{"請在發版之前再次確認所有測試的報告以及備份檔案。", "請在發版之前再次檢查所有測試的報告以及備份檔案。", "similar"},
		{"Deploy now", "Deploy later", ""},
	} {
		idx := newFactIndex()
		idx.add(fingerprint(tc.a, PassageLocation{Path: "a.md"}))
		_, got := idx.match(fingerprint(tc.b, PassageLocation{}))
		if got != tc.want {
			t.Errorf("%s / %s: %q", tc.a, tc.b, got)
		}
	}
}
