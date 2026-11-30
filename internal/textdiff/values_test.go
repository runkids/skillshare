package textdiff

import (
	"strings"
	"testing"
)

func TestValues_MasksSecretsOnBothSides(t *testing.T) {
	before := map[string]any{"command": "npx", "env": map[string]any{"REGION": "old-region-value"}}
	after := map[string]any{
		"command": "npx",
		"args":    []any{"--api-key", "argsecret1", "--token=argsecret2", "serve"},
		"env":     map[string]any{"REGION": "new-region-value", "GITHUB": "${GITHUB_TOKEN}"},
		"headers": map[string]any{"X-Trace": "headersecret"},
		"url":     "https://user:urlpass@example.com/mcp?key=querysecret",
		"cmd":     "curl -H 'Authorization: Bearer inlinesecret' https://x",
	}
	got := Values(before, after)
	for _, secret := range []string{"old-region-value", "new-region-value", "argsecret1", "argsecret2", "headersecret", "urlpass", "querysecret", "inlinesecret"} {
		if strings.Contains(got, secret) {
			t.Errorf("diff shows %q:\n%s", secret, got)
		}
	}
	for _, shown := range []string{"${GITHUB_TOKEN}", "serve", "example.com/mcp"} {
		if !strings.Contains(got, shown) {
			t.Errorf("diff hides %q:\n%s", shown, got)
		}
	}
}

func TestValues_RotatedSecretStillChanges(t *testing.T) {
	got := Values(map[string]any{"env": map[string]any{"KEY": "one"}}, map[string]any{"env": map[string]any{"KEY": "two"}})
	if !strings.Contains(got, "\n+ ") && !strings.HasPrefix(got, "+ ") {
		t.Fatalf("a changed secret must show as a change:\n%s", got)
	}
}

func TestValues_NilSideIsEmpty(t *testing.T) {
	if got := Values(nil, map[string]any{"command": "npx"}); strings.Contains(got, "null") || !strings.Contains(got, "+ ") {
		t.Fatalf("an added entry should be all additions:\n%s", got)
	}
}

func TestScrubbed_HidesInlineCredentials(t *testing.T) {
	got := Scrubbed("", "curl -H 'Authorization: Bearer inlinesecret' https://x\nexport API_KEY=envsecret\n")
	if strings.Contains(got, "inlinesecret") || strings.Contains(got, "envsecret") || !strings.Contains(got, "curl") {
		t.Fatalf("got:\n%s", got)
	}
}
