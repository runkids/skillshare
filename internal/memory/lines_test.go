package memory

import "testing"

func TestLineRangePreservesSurroundings(t *testing.T) {
	n := Note{Content: "\ufefffirst\r\nmiddle\r\nlast"}
	for _, tc := range []struct {
		r              LineRange
		from, to, want string
	}{
		{LineRange{1, 1}, "\ufefffirst\r\n", "new\n", "\ufeffnew\r\nmiddle\r\nlast"},
		{LineRange{2, 3}, "middle\r\nlast", "two\nthree\n", "\ufefffirst\r\ntwo\r\nthree"},
	} {
		got, err := tc.r.Slice(n)
		if err != nil || got != tc.from {
			t.Fatal(got, err)
		}
		got, err = tc.r.Replace(n, tc.to)
		if err != nil || got != tc.want {
			t.Fatal(got, err)
		}
	}
}
func TestLineRangeRejectsUnsafeEdits(t *testing.T) {
	for _, raw := range []string{"", "0:1", "1", "3:1", "1:2:3"} {
		if _, err := ParseLineRange(raw); err == nil {
			t.Error(raw)
		}
	}
	for _, tc := range []struct {
		input string
		line  int
		body  string
	}{
		{"text\n", 2, "missing"},
		{"text\n", 1, "\ufeff \n"},
		{"text\n", 1, "---\nstatus: deprecated\n---\n"},
		{declared + "text\n", 2, "status: deprecated"},
	} {
		if _, err := (LineRange{tc.line, tc.line}).Replace(Note{Content: tc.input}, tc.body); err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
}

func TestLineEditBetweenMarkdownRules(t *testing.T) {
	n := Note{Content: "---\nJust text between two rules.\n---\n"}
	r := LineRange{2, 2}
	if got, err := r.Replace(n, "Other text."); err != nil || got != "---\nOther text.\n---\n" {
		t.Errorf("%q %v", got, err)
	}
	if _, err := r.Replace(n, "status: deprecated"); err == nil {
		t.Error("turned ordinary text into metadata")
	}
}
