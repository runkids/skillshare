package install

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func TestMergeMetadata_DeletesOnlyUntouchedEntries(t *testing.T) {
	base := []byte(`{"version":1,"entries":{"uninstalled-here":{"source":"a"},"deleted-remotely":{"source":"b"}}}`)
	ours := []byte(`{"version":1,"entries":{"deleted-remotely":{"source":"b2"}}}`)
	theirs := []byte(`{"version":1,"entries":{"uninstalled-here":{"source":"a"}}}`)

	out, err := MergeMetadata(base, ours, theirs)
	if err != nil {
		t.Fatal(err)
	}
	var got MetadataStore
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got.Entries["uninstalled-here"]; ok {
		t.Error("expected a local uninstall of an entry the remote left alone to stick")
	}
	if e := got.Entries["deleted-remotely"]; e == nil || e.Source != "b2" {
		t.Errorf("expected the local edit to beat the remote delete, got %+v", e)
	}
}

func TestMergeMetadata_BaselinesKeepEverySkillEitherSideAbsorbed(t *testing.T) {
	base := []byte(`{"version":1,"entries":{}}`)
	ours := []byte(`{"version":1,"entries":{},"source_baselines":[{"repo_url":"https://github.com/o/r.git","skills":["a","b","c"]},{"repo_url":"https://github.com/o/local.git","skills":["x"]}]}`)
	theirs := []byte(`{"version":1,"entries":{},"source_baselines":[{"repo_url":"https://github.com/o/r.git","skills":["a","d"]}]}`)

	out, err := MergeMetadata(base, ours, theirs)
	if err != nil {
		t.Fatal(err)
	}
	var got MetadataStore
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if b := got.Baseline("https://github.com/o/r.git", ""); b == nil || !slices.Equal(b.Skills, []string{"a", "b", "c", "d"}) {
		t.Errorf("baseline of the shared source = %+v, want a b c d", b)
	}
	if b := got.Baseline("https://github.com/o/local.git", ""); b == nil || !slices.Equal(b.Skills, []string{"x"}) {
		t.Errorf("baseline only here = %+v, want x", b)
	}
}

// Regression for #1931: the merge started from the remote file and dropped the
// audit findings accepted and the targets chosen on this machine.
func TestMergeMetadata_KeepsAcceptedFindingsAndTargetChoices(t *testing.T) {
	base := []byte(`{"version":1,"entries":{},"audit_accepted":{"same":["x"],"both":["a"],"removed-here":["r"]},"target_overrides":{"both":["claude"],"removed-here":["claude"]}}`)
	ours := []byte(`{"version":1,"entries":{},"audit_accepted":{"same":["x"],"both":["a","b"],"_team":["k"]},"target_overrides":{"both":["cursor"],"_team/one":[]}}`)
	theirs := []byte(`{"version":1,"entries":{},"audit_accepted":{"same":["x"],"both":["a","c"],"removed-here":["r"],"remote":["y"]},"target_overrides":{"both":["codex"],"removed-here":["claude"],"remote":["claude"]}}`)

	out, err := MergeMetadata(base, ours, theirs)
	if err != nil {
		t.Fatal(err)
	}
	var got MetadataStore
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	wantAccepted := map[string][]string{"same": {"x"}, "both": {"a", "b", "c"}, "_team": {"k"}, "remote": {"y"}}
	if !reflect.DeepEqual(got.AuditAccepted, wantAccepted) {
		t.Errorf("audit_accepted = %v, want %v", got.AuditAccepted, wantAccepted)
	}
	wantTargets := map[string][]string{"both": {"codex"}, "_team/one": {}, "remote": {"claude"}}
	if !reflect.DeepEqual(got.TargetOverrides, wantTargets) {
		t.Errorf("target_overrides = %v, want %v", got.TargetOverrides, wantTargets)
	}
}
