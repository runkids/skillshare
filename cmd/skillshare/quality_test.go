package main

import (
	"testing"

	ssync "skillshare/internal/sync"
)

func TestParseQualityArgs(t *testing.T) {
	opts, help, err := parseQualityArgs([]string{"demo", "--json", "--fail-under=80"})
	if err != nil || help {
		t.Fatalf("parseQualityArgs returned opts=%+v help=%v err=%v", opts, help, err)
	}
	if !opts.json || opts.failUnder == nil || *opts.failUnder != 80 || opts.skill != "demo" {
		t.Fatalf("unexpected options: %+v", opts)
	}
	if _, _, err := parseQualityArgs([]string{"demo", "--fail-under", "101"}); err == nil {
		t.Fatal("expected invalid threshold error")
	}
}

func TestSelectQualitySkillMatchesRelAndFlatPath(t *testing.T) {
	skills := []ssync.DiscoveredSkill{
		{RelPath: "team__demo", FlatName: "team__demo"},
		{RelPath: "team/demo", FlatName: "team__demo"},
	}
	if got, ok := selectQualitySkill(skills, "team__demo"); !ok || got.RelPath != "team__demo" {
		t.Fatalf("flat alias should prefer exact path, got=%+v ok=%v", got, ok)
	}
	for _, query := range []string{"team/demo", "team__demo"} {
		if _, ok := selectQualitySkill(skills, query); !ok {
			t.Errorf("selectQualitySkill(%q) did not match", query)
		}
	}
}
