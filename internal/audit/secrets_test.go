package audit

import (
	"slices"
	"strings"
	"sync"
	"testing"
)

// fakeSecrets are made here, so no value in this file looks like a real one.
func fakeSecrets() map[string]string {
	r := strings.Repeat
	return map[string]string{
		"hardcoded-secret-0": "AI" + "za" + r("aB3-_", 7),
		"hardcoded-secret-1": "AK" + "IA" + r("A1B2", 4),
		"hardcoded-secret-2": "gh" + "p_" + r("a1B2", 9),
		"hardcoded-secret-3": "github" + "_pat_" + r("a1", 11),
		"hardcoded-secret-4": "xo" + "xb-" + r("1a", 6),
		"hardcoded-secret-5": "s" + "k-" + r("a", 20) + "T3Blbk" + "FJ" + r("b", 20),
		"hardcoded-secret-6": "sk" + "-ant-" + r("a1", 40),
		"hardcoded-secret-7": "sk" + "_live_" + r("a1", 10),
		"hardcoded-secret-8": "-----BEGIN RSA " + "PRIVATE KEY-----",
		"hardcoded-secret-9": "pass" + `word: "` + r("a1", 10) + `"`,
	}
}

func TestAddsSecretKnowsEveryBuiltinCredentialRule(t *testing.T) {
	rules, err := secretRules()
	if err != nil {
		t.Fatal(err)
	}
	fakes := fakeSecrets()
	if len(rules) != len(fakes) {
		t.Fatalf("%d rules, %d values", len(rules), len(fakes))
	}
	for _, r := range rules {
		if !r.Regex.MatchString(fakes[r.ID]) {
			t.Errorf("%s does not match its value", r.ID)
		}
		if !AddsSecret("", "x\n"+fakes[r.ID]+"\ny") {
			t.Errorf("%s is let through", r.ID)
		}
	}
}

// What a user turned off for scans does not open the door here.
func TestSecretRulesIgnoreTheUsersAuditSettings(t *testing.T) {
	t.Setenv("SKILLSHARE_CONFIG", t.TempDir()+"/config.yaml")
	if _, err := SetBuiltinRulesFor("", false); err != nil {
		t.Fatal(err)
	}
	globalOnce = sync.Once{}
	t.Cleanup(func() { globalOnce = sync.Once{} })
	scans, err := Rules()
	if err != nil || slices.ContainsFunc(scans, func(r rule) bool { return strings.HasPrefix(r.ID, secretRulePrefix) }) {
		t.Fatalf("scans still use the rules, %v", err)
	}
	if rules, err := loadSecretRules(); err != nil || len(rules) != len(fakeSecrets()) {
		t.Errorf("%d rules, %v", len(rules), err)
	}
}

func TestAddsSecretComparesWithWhatWasThere(t *testing.T) {
	fakes := fakeSecrets()
	a, b := fakes["hardcoded-secret-2"], fakes["hardcoded-secret-7"]
	for name, tc := range map[string]struct {
		before, after string
		want          bool
	}{
		"text beside it":      {a, a + "\nmore", false},
		"taken out":           {a, "[removed]", false},
		"one of two out":      {a + " " + b, b, false},
		"put in":              {"", a, true},
		"another one":         {a, a + " " + b, true},
		"swapped":             {a, b, true},
		"written twice":       {a, a + " " + a, true},
		"a variable":          {"", `password = "$DEPLOY_TOKEN_FOR_STAGING"`, false},
		"a braced variable":   {"", `api_key: "${DEPLOY_TOKEN_FOR_STAGING}"`, false},
		"read from the env":   {"", `password = os.environ["DEPLOY_TOKEN_FOR_STAGING"]`, false},
		"read in JavaScript":  {"", "access_token: process.env.DEPLOY_TOKEN_FOR_STAGING", false},
		"words about secrets": {"", "The password is kept in the team vault; rotate the API key yearly.", false},
	} {
		if got := AddsSecret(tc.before, tc.after); got != tc.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestAddsSecretKnowsPlainForms(t *testing.T) {
	value := strings.Repeat("a1B2c3D", 6)
	uuid := "3f2a" + "91bc-77de-4a10-9c55-" + "0b1c2d3e4f5a"
	for text, want := range map[string]bool{
		"API_KEY=" + value:                                  true,
		"export DEPLOY_API_KEY=" + value + "\nnext":         true,
		"password: " + value:                                true,
		"- **Password**: `" + value + "`":                   true,
		`{"client_secret": "` + value + `"}`:                true,
		"password: " + strings.Repeat("abCDeFg", 6):         true,
		"token := " + uuid:                                  true,
		"密碼 password：" + value:                              true,
		"Authorization: Bearer " + value:                    true,
		"curl -H 'authorization: token " + value + "'":      true,
		"Bearer " + strings.Repeat("eyJ0eXAiOiJKV1Qi.", 3):  true,
		"https://test:" + value + "@example.invalid/path":   true,
		"postgres://app:" + "s3cr3tPw" + "@db.invalid/main": true,
		"https://" + value + "@git.invalid/x.git":           true,

		"API_KEY=$DEPLOY_TOKEN_FOR_STAGING_2":                           false,
		"API_KEY=${DEPLOY_TOKEN_FOR_STAGING_2}":                         false,
		"API_KEY={{ secrets.DEPLOY_TOKEN_2026 }}":                       false,
		"API_KEY=<your-api-key-goes-here-123456>":                       false,
		"API_KEY=your_api_key_goes_here_1234567890":                     false,
		"password: xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx":            false,
		"password: ****************************************":            false,
		"password: [hidden]":                                            false,
		"token = process.env.DEPLOY_TOKEN_FOR_STAGING_2":                false,
		"token = readTokenFromOauth2KeychainService(account)":           false,
		"token: oauth2AccessTokenProviderName":                          false,
		"password: docs/how-to/reset-a-password-2026.md":                false,
		"secret: kept-in-the-team-vault-since-2026-12-31":               false,
		"password: see-page-x12y-of-the-team-handbook":                  false,
		"password: https://docs.invalid/reset-2fa":                      false,
		"token: 20261231-12345678-20261231":                             false,
		"max_tokens: 40960000000000000000000000":                        false,
		"Basic authentication-and-authorization-overview applies":       false,
		"Authorization: Bearer $DEPLOY_TOKEN_FOR_STAGING_2":             false,
		"Authorization: Bearer <token>":                                 false,
		"https://user:password@example.invalid/path":                    false,
		"https://user:$DEPLOY_TOKEN_2026@example.invalid/path":          false,
		"https://someone2026@git.invalid/team/repo.git":                 false,
		"postgres://postgres:postgres@localhost:5432/db":                false,
		"git@github.com:runkids/skillshare.git at 5351b7cea2171":        false,
		"The commit 534ba39510f0c1d2e3f4a5b6c7d8e9f0a1b2c3d4 fixed it.": false,
	} {
		if got := AddsSecret("", text); got != want {
			t.Errorf("%q: %v", text, got)
		}
	}
	// Scans keep to the rules in rules.yaml.
	if found := ScanContent([]byte("API_KEY="+value+"\n"), "SKILL.md"); len(found) != 0 {
		t.Errorf("a scan reports %d", len(found))
	}
}

func TestAddsSecretLooksInsideAKey(t *testing.T) {
	line := func(c string) string { return strings.Repeat(c+"1b", 21) }
	key := func(sep string, lines ...string) string {
		all := append([]string{"-----BEGIN " + "PRIVATE KEY-----"}, lines...)
		return strings.Join(append(all, "-----END "+"PRIVATE KEY-----"), sep)
	}
	saved := "# Deploy\n\n" + key("\n", line("A"), line("B")) + "\n"
	open, _, _ := strings.Cut(saved, "-----END")
	for name, tc := range map[string]struct {
		before, after string
		want          bool
	}{
		"text beside it":          {saved, saved + "\nThe AuthenticationProviderName changed.\n", false},
		"moved in the note":       {saved, "# Deploy\n\nNew.\n\n" + key("\n", line("A"), line("B")), false},
		"an open key moved up":    {key("\n", line("B")) + "\n" + open, open + key("\n", line("B")), false},
		"taken out whole":         {saved, "# Deploy\n", false},
		"its lines taken out":     {saved, "# Deploy\n\n" + key("\n", "[removed]") + "\n", false},
		"another key":             {saved, strings.ReplaceAll(saved, line("A"), line("C")), true},
		"only its last line":      {saved, strings.ReplaceAll(saved, line("B"), line("C")), true},
		"another, in a string":    {key("\\n", line("A")), key("\\n", line("C")), true},
		"another, quoted":         {key("\n> ", line("A")), key("\n> ", line("C")), true},
		"another, without end":    {open, strings.ReplaceAll(open, line("A"), line("C")), true},
		"the second of two":       {saved + saved, saved + strings.ReplaceAll(saved, line("A"), line("C")), true},
		"filled in after its end": {saved, strings.Replace(saved, line("A"), line("A")+"\n"+line("D"), 1), true},
	} {
		if got := AddsSecret(tc.before, tc.after); got != tc.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestAddsSecretKnowsAnExampleAssignment(t *testing.T) {
	random := strings.Repeat("a1B2", 5)
	for value, want := range map[string]bool{
		"your_password_goes_here":       false,
		"YOUR-API-KEY-GOES-HERE":        false,
		"replace_me_with_your_password": false,
		"xxxxxxxxxxxxxxxxxxxxxxxx":      false,
		"example-secret-placeholder":    false,

		"your_password_" + random:      true,
		"example" + random:             true,
		"your-horse-battery-staple":    true,
		"correct-horse-battery-staple": true,
		"password-password-password":   true,
		"your_password_goes_here_2026": true,
		"yourpasswordgoesherenow":      true,
	} {
		if got := AddsSecret("", "password: \""+value+"\""); got != want {
			t.Errorf("%q: %v", value, got)
		}
	}
	// Scans keep to their rule.
	if len(ScanContent([]byte("password: \"your_password_goes_here\"\n"), "SKILL.md")) == 0 {
		t.Error("a scan no longer reports it")
	}
}

func TestCredentialPrefilterMatchesFullScan(t *testing.T) {
	rules, err := secretRules()
	if err != nil {
		t.Fatal(err)
	}
	examples := []string{
		"a://:a1B2c3D4@",
		"Bearer " + strings.Repeat("a1", 10),
		"password：" + strings.Repeat("a1", 10),
		"-----BEGIN PRIVATE KEY-----",
		"Check the project status. 測試筆記。",
	}
	for _, secret := range fakeSecrets() {
		examples = append(examples, secret)
	}
	for _, value := range examples {
		for _, text := range []string{value, "[(" + value + ")]", "see\n" + value + "\nend"} {
			want := len(credentials(rules, text)) > 0
			if AddsSecret("", text) != want {
				t.Fatal("credential fast path disagrees with full scan")
			}
		}
	}
	if possibleCredential("Check the project status. 測試筆記。") {
		t.Error("plain prose still triggers a full scan")
	}
}
