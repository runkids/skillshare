package install

import "testing"

func TestLockCommitFor(t *testing.T) {
	const sha = "8f14e45fceea167a5a36dedd4bea2543ce848564"
	lock := &Lock{Skills: map[string]LockEntry{
		"ok":     {Source: "src", Commit: sha},
		"moved":  {Source: "old-src", Commit: sha},
		"short":  {Source: "src", Commit: sha[:12]},
		"option": {Source: "src", Commit: "--upload-pack=touch /tmp/pwned"},
	}}
	want := map[string]string{"ok": sha, "moved": "", "short": "", "option": "", "absent": ""}
	for name, commit := range want {
		if got := lock.CommitFor(name, "src"); got != commit {
			t.Errorf("CommitFor(%q) = %q, want %q", name, got, commit)
		}
	}
	if got := (*Lock)(nil).CommitFor("ok", "src"); got != "" {
		t.Errorf("nil lock returned %q", got)
	}
}

func TestLockMovePin(t *testing.T) {
	lock := &Lock{Skills: map[string]LockEntry{"demo": {Source: "src", Commit: "abc"}}}

	if !lock.MovePin("demo", "grp/demo") {
		t.Fatal("MovePin reported no pin for a pinned skill")
	}
	if _, ok := lock.Skills["demo"]; ok {
		t.Error("pin stayed at the old name")
	}
	if got := lock.Skills["grp/demo"]; got.Commit != "abc" || got.Source != "src" {
		t.Errorf("pin at the new name = %+v, want it carried unchanged", got)
	}
	if lock.MovePin("absent", "grp/absent") {
		t.Error("MovePin reported a pin for a skill that has none")
	}
}

func TestMoveLockPins_SwapAndChain(t *testing.T) {
	const shaA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const shaB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

	t.Run("swap", func(t *testing.T) {
		dir := t.TempDir()
		orig := &Lock{Skills: map[string]LockEntry{
			"a": {Source: "src-a", Commit: shaA},
			"b": {Source: "src-b", Commit: shaB},
		}}
		if err := orig.Save(dir); err != nil {
			t.Fatal(err)
		}
		if err := MoveLockPins(dir, map[string]string{"a": "b", "b": "a"}); err != nil {
			t.Fatal(err)
		}
		got, err := LoadLock(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got.Skills["a"].Commit != shaB || got.Skills["b"].Commit != shaA {
			t.Fatalf("after swap: a=%+v b=%+v, want a=%s b=%s", got.Skills["a"], got.Skills["b"], shaB, shaA)
		}
	})

	t.Run("chain", func(t *testing.T) {
		for range 50 {
			dir := t.TempDir()
			orig := &Lock{Skills: map[string]LockEntry{
				"a": {Source: "src-a", Commit: shaA},
				"b": {Source: "src-b", Commit: shaB},
			}}
			if err := orig.Save(dir); err != nil {
				t.Fatal(err)
			}
			if err := MoveLockPins(dir, map[string]string{"a": "b", "b": "c"}); err != nil {
				t.Fatal(err)
			}
			got, err := LoadLock(dir)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := got.Skills["a"]; ok {
				t.Fatal("stale pin remained at a")
			}
			if got.Skills["b"].Commit != shaA || got.Skills["c"].Commit != shaB {
				t.Fatalf("after chain: b=%+v c=%+v, want b=%s c=%s", got.Skills["b"], got.Skills["c"], shaA, shaB)
			}
		}
	})
}
