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
		{"single assignment", "version: 1\n" + assignment + "'" + token + "'", Privacy},
		{"double assignment", "version: 1\n" + assignment + "\"" + token + "\"", Privacy},
		{"URL", "version: 1\n# " + fixtureURL, Privacy},
		{"version", "version: 2", UnsupportedVersion},
		{"newer", "version: 1\nmcp: {}", NewerSection},
		{"machine", "version: 1\nsources: {}", MachineKey},
		{"unknown", "version: 1\ncolour: blue", UnknownKey},
		{"nested", "version: 1\nextras: [{name: rules, remote: somewhere}]", UnknownKey},
		{"combined key", "version: 1\nextras: [{name: rules, name source: ignored}]", UnknownKey},
		{"target key", "version: 1\nextras: [{name: rules, targets: [{path: rules, colour: blue}]}]", UnknownKey},
		{"list", "[one, two]", Parse},
		{"empty", "", Parse},
		{"two documents", "version: 1\n---\nversion: 1", Parse},
		{"alias", "version: 1\nextras: &x []\ncolour: *x", Parse},
		{"duplicate", "version: 1\nversion: 1", Parse},
		{"nested privacy wins", "version: 2\nextras: [{name: rules, " + assignmentKey + ": " + token + "}]", Privacy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := CheckSharedFile("team.yaml", []byte(tc.text))
			if doc != nil || err == nil || err.Reason != tc.reason {
				t.Fatalf("doc=%v error=%v want=%s", doc, err, tc.reason)
			}
			rendered := fmt.Sprint(err, err.Findings)
			for i := 0; i+4 <= len(token); i++ {
				if strings.Contains(rendered, token[i:i+4]) {
					t.Fatal("diagnostic leaked value")
				}
			}
		})
	}
	for _, text := range []string{"version: 1\nextras: []\n", "\ufeffversion: 1\r\nextras: []\r\n"} {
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

func TestSharedFileRejectsNonSequenceTargets(t *testing.T) {
	_, unavailable := CheckSharedFile("team.yaml", []byte("version: 1\nextras: [{name: rules, targets: wrong}]\n"))
	if unavailable == nil || unavailable.Reason != Entry || unavailable.Findings[0].Key != "targets" {
		t.Fatalf("unexpected finding: %+v", unavailable)
	}
}
