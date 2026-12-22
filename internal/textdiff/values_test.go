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

func TestValues_MasksCredentialsInsideLongerNames(t *testing.T) {
	got := Values(nil, map[string]any{
		"args":    []any{"run", "-e", "GITHUB_PERSONAL_ACCESS_TOKEN=ghpsecret", "image"},
		"command": "SLACK_TOKEN=xoxbsecret ./notify.sh",
	})
	got += Scrubbed("", "const KEY = \"sk-scriptsecret\"\nheaders: {\"X-Custom-Auth\": \"authsecret\"}\n")
	for _, secret := range []string{"ghpsecret", "xoxbsecret", "scriptsecret", "authsecret"} {
		if strings.Contains(got, secret) {
			t.Errorf("diff shows %q:\n%s", secret, got)
		}
	}
	if !strings.Contains(got, "./notify.sh") || !strings.Contains(got, "image") {
		t.Errorf("diff hides more than the credential:\n%s", got)
	}
}

func TestScrubbed_HidesSchemesCookiesAndURLPaths(t *testing.T) {
	got := Scrubbed("", strings.Join([]string{
		`curl -H "Authorization: token ghptokensecret" https://api.github.com`,
		`curl -H "Authorization: Basic basicsecret123"`,
		`curl -H "Cookie: a=1; sid=cookiesecret"`,
		`curl -X POST https://hooks.slack.com/services/T0AAAA/B0BBBB/slackwebhooksecret0123`,
		`curl -u admin:userpasssecret https://x`,
	}, "\n")+"\n")
	got += Values(nil, map[string]any{"url": "https://mcp.example.com/s/pathkeysecret0123456789/mcp"})
	for _, secret := range []string{"ghptokensecret", "basicsecret123", "cookiesecret", "slackwebhooksecret0123", "userpasssecret", "pathkeysecret0123456789"} {
		if strings.Contains(got, secret) {
			t.Errorf("diff shows %q:\n%s", secret, got)
		}
	}
	for _, shown := range []string{"hooks.slack.com/services", "mcp.example.com/s/", "/mcp"} {
		if !strings.Contains(got, shown) {
			t.Errorf("diff hides %q:\n%s", shown, got)
		}
	}
}

func TestScrubbed_RotatedSecretStillChanges(t *testing.T) {
	got := Scrubbed("#!/bin/sh\nexport API_TOKEN=oldsecret\n", "#!/bin/sh\nexport API_TOKEN=newsecret\n")
	if !strings.Contains(got, "+") || strings.Contains(got, "oldsecret") || strings.Contains(got, "newsecret") {
		t.Fatalf("want a hidden change, got:\n%s", got)
	}
}

func TestScrubbed_SecretTakingAnotherLinesValueStillChanges(t *testing.T) {
	for name, tc := range map[string][2]string{
		"reused value": {"if x; then\n  export API_TOKEN=aaa\nelse\n  export API_TOKEN=bbb\nfi\n", "if x; then\n  export API_TOKEN=bbb\nelse\n  export API_TOKEN=bbb\nfi\n"},
		"swapped":      {"A_TOKEN=one\nA_TOKEN=two\n", "A_TOKEN=two\nA_TOKEN=one\n"},
	} {
		if got := Scrubbed(tc[0], tc[1]); !strings.Contains(got, "+ ") {
			t.Errorf("%s: want a hidden change, got:\n%s", name, got)
		}
	}
}

func TestScrub_HidesCurlUserPasswordInEveryForm(t *testing.T) {
	got := Scrubbed("", strings.Join([]string{
		`curl -u admin:pwplain https://x`,
		`curl -u 'admin:pwsingle' https://x`,
		`curl --user "admin:pwdouble" https://x`,
		`curl --user=admin:pwequals https://x`,
	}, "\n")+"\n")
	got += Values(nil, map[string]any{"args": []any{"-u", "admin:pwarg"}})
	for _, secret := range []string{"pwplain", "pwsingle", "pwdouble", "pwequals", "pwarg"} {
		if strings.Contains(got, secret) {
			t.Errorf("diff shows %q:\n%s", secret, got)
		}
	}
	if !strings.Contains(got, "admin") {
		t.Errorf("diff hides the user name:\n%s", got)
	}
}

func TestScrubbed_DoesNotMarkAddedNonSecretDuplicateLines(t *testing.T) {
	before := "#!/bin/sh\nif [ -f a ]; then\n  echo a\nfi\n\necho done\n"
	after := "#!/bin/sh\nif [ -f a ]; then\n  echo a\nfi\n\nif [ -f b ]; then\n  echo b\nfi\n\necho done\n"
	got := Scrubbed(before, after)
	if strings.Contains(got, changedMark) {
		t.Fatalf("non-secret duplicate lines must not be marked with %q:\n%s", changedMark, got)
	}
	if !strings.Contains(got, "+ fi\n") {
		t.Fatalf("want plain added fi line, got:\n%s", got)
	}
}
