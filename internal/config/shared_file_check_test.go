package config

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSharedFileCheckReasons(t *testing.T) {
	token := strings.Repeat("aB7", 8)
	// These credential-like values are synthetic test fixtures.
	assignmentKey := strings.Join([]string{"pass", "word"}, "")
	assignment := assignmentKey + ": "
	fixtureURL := strings.Join([]string{"https", "://", "alice", ":", "pw", "@", "example.com"}, "")
	cases := []struct {
		name, text string
		reason     Reason
	}{
		{"comment", "version: 1\n# " + "gh" + "p_" + strings.Repeat("a", 36), Privacy},
		{"plain assignment", "version: 1\n" + assignment + token, Privacy},
		{"single-quoted assignment", "version: 1\n" + assignment + "'" + token + "'", Privacy},
		{"double-quoted assignment", "version: 1\n" + assignment + `"` + token + `"`, Privacy},
		{"escaped URL", "version: 1\nextras:\n  - name: rules\n    source: \"https://" + strings.Replace("user"+":"+"pass"+"@"+"host", "@", `\x40`, 1) + "/rules\"\n", Privacy},
		{"URL", "version: 1\n# " + fixtureURL, Privacy},
		{"version", "version: 2", UnsupportedVersion},
		{"newer", "version: 1\nmcp: {}", NewerSection},
		{"machine", "version: 1\nsources: {}", MachineKey},
		{"unknown", "version: 1\ncolour: blue", UnknownKey},
		{"nested", "version: 1\nextras: [{name: rules, remote: somewhere}]", UnknownKey},
		{"combined key", "version: 1\nextras: [{name: rules, name source: ignored}]", UnknownKey},
		{"target key", "version: 1\nextras: [{name: rules, targets: [{path: rules, colour: blue}]}]", UnknownKey},
		{"non-sequence targets", "version: 1\nextras: [{name: rules, targets: wrong}]", Entry},
		{"empty extra name", "version: 1\nextras: [{name: \"\"}]", Entry},
		{"list", "[one, two]", Parse},
		{"empty", "", Parse},
		{"two documents", "version: 1\n---\nversion: 1", Parse},
		{"alias", "version: 1\nextras: &x []\ncolour: *x", Parse},
		{"nested privacy wins", "version: 2\nextras: [{name: rules, " + assignmentKey + ": " + token + "}]", Privacy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := CheckSharedFile("team.yaml", []byte(tc.text))
			if doc != nil || err == nil || err.Reason != tc.reason {
				t.Fatalf("doc=%v error=%v want=%s", doc, err, tc.reason)
			}
			if tc.name == "non-sequence targets" && (len(err.Findings) == 0 || err.Findings[0].Key != "targets") {
				t.Fatalf("unexpected finding: %+v", err)
			}
			rendered := fmt.Sprint(err, err.Findings)
			for i := 0; i+4 <= len(token); i++ {
				if strings.Contains(rendered, token[i:i+4]) {
					t.Fatal("diagnostic leaked value")
				}
			}
		})
	}
	for _, text := range []string{"version: 1\nextras: []\n", "\ufeffversion: 1\r\nextras: []\r\n", "version: 1\nextras:\n", "version: 1\nextras:\n  - name: rules\n    targets:\n"} {
		doc, err := CheckSharedFile("team.yaml", []byte(text))
		if err != nil || doc.section("extras") == nil {
			t.Fatalf("valid document: %v", err)
		}
	}
}

func TestSharedFileParseDiagnosticsDropParserText(t *testing.T) {
	value := "fixture" + strings.Repeat("Q", 25)
	_, err := CheckSharedFile("team.yaml", []byte("version: 1\nextras: [\n  "+value+": : broken"))
	if err == nil || err.Reason != Parse {
		t.Fatalf("error=%v", err)
	}
	text := fmt.Sprint(err, err.Findings)
	for i := 0; i+4 <= len(value); i++ {
		if strings.Contains(text, value[i:i+4]) {
			t.Fatal("parser value leaked")
		}
	}
}

func TestSharedFileFieldAllowlistsTrackYAMLTags(t *testing.T) {
	for _, tc := range []struct {
		value  any
		fields string
	}{{ExtraConfig{}, sharedExtraFields}, {ExtraTargetConfig{}, sharedTargetFields}} {
		typ := reflect.TypeOf(tc.value)
		allowed := strings.Fields(tc.fields)
		for i := 0; i < typ.NumField(); i++ {
			tag := strings.Split(typ.Field(i).Tag.Get("yaml"), ",")[0]
			if tag != "" && tag != "-" && !slices.Contains(allowed, tag) {
				t.Errorf("%s.%s yaml tag %q missing from shared allowlist", typ.Name(), typ.Field(i).Name, tag)
			}
		}
	}
}

func TestCheckSharedFilePrivacyIgnoresStructureAndFindsSecrets(t *testing.T) {
	if err := CheckSharedFilePrivacy("old.yaml", []byte("ordinary: yaml\n")); err != nil {
		t.Fatalf("ordinary YAML: %v", err)
	}
	for _, quote := range []string{"", "'", "\""} {
		value := strings.Repeat("aB7", 8)
		data := []byte(strings.Join([]string{"pass", "word"}, "") + ": " + quote + value + quote + "\n")
		err := CheckSharedFilePrivacy("old.yaml", data)
		if err == nil || err.Reason != Privacy || strings.Contains(err.Error(), value) {
			t.Fatalf("quote %q: %v", quote, err)
		}
	}
}
