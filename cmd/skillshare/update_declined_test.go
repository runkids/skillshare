package main

import (
	"testing"

	"skillshare/internal/install"
)

func TestRecordDeclined_RemembersOnlyANo(t *testing.T) {
	uc := &updateContext{}
	if uc.recordDeclined(nil) != nil {
		t.Fatal("no confirmation (no terminal) must stay nil so the audit only blocks")
	}
	answer := false
	confirm := uc.recordDeclined(func(*install.AuditGateResult) (bool, error) { return answer, nil })

	confirm(&install.AuditGateResult{Name: "notes-helper"})
	answer = true
	confirm(&install.AuditGateResult{Name: "deploy-helper"})

	if !uc.wasDeclined("notes-helper") || uc.wasDeclined("deploy-helper") {
		t.Errorf("declined = %v, want only notes-helper", uc.declined)
	}
}

func TestSplitDeclined_KeepsOnlyBlocksNobodyWasAskedAbout(t *testing.T) {
	uc := &updateContext{}
	uc.markDeclined("notes-helper")

	blocked, declined := uc.splitDeclined([]batchBlockedEntry{{name: "notes-helper"}, {name: "_team"}})

	if declined != 1 || len(blocked) != 1 || blocked[0].name != "_team" {
		t.Errorf("blocked = %v, declined = %d; want [_team], 1", blocked, declined)
	}
}
