package main

import (
	"reflect"
	"testing"
)

func TestSyncFailedRetryHint(t *testing.T) {
	block := func(n string) []string {
		return []string{"skillshare install x --track --kind skill --name " + n + " --force -g", "install " + n + " despite the audit, then push"}
	}
	tests := []struct {
		name    string
		restore []string
		want    []string
	}{
		{"no failed restore retries the sync", nil, []string{"skillshare sync --global", "retry"}},
		{"a failed restore retries with pull", []string{"skillshare pull", "retry the failed tracked repos"}, []string{"skillshare pull", "retry the failed tracked repos"}},
		{"only audit blocks still lead with pull", block("_a"), append([]string{"skillshare pull", "sync again"}, block("_a")...)},
		{"three audit blocks stay within three commands", append(append(block("_a"), block("_b")...), block("_c")...), append(append([]string{"skillshare pull", "sync again"}, block("_a")...), block("_b")...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := syncFailedRetryHint(tt.restore, "skills"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("syncFailedRetryHint() = %q, want %q", got, tt.want)
			}
		})
	}
}
