package utils

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestMarshalYAML_TwoSpaceIndent(t *testing.T) {
	got, err := MarshalYAML(map[string]any{"a": map[string]any{"b": []string{"c"}}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "a:\n  b:\n    - c\n"; string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Commands load and save a config many times, so each layout must also survive a second save.
func TestMarshalConfigYAML_SpacesSections(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"sections":                    {"a:\n  - x\nb: |\n  one\n\n  two\nc: 1\n", "a:\n  - x\n\nb: |\n  one\n\n  two\n\nc: 1\n"},
		"comment above a key":         {"a: 1\n# b\n# more\nb: 2\n", "a: 1\n\n# b\n# more\nb: 2\n"},
		"comment that ends a section": {"a:\n  - x\n# - y\n\nb: 2\n", "a:\n  - x\n# - y\n\nb: 2\n"},
		"schema and file comment":     {"# schema\n\n# mine\na: 1\nb: 2\n", "# schema\n\n# mine\na: 1\n\nb: 2\n"},
		"flow list over lines":        {"a: [\n  # x\n  x, # y\n]\nb: 2\n", "a: [\n  # x\n  x, # y\n]\n\nb: 2\n"},
	} {
		t.Run(name, func(t *testing.T) {
			in := tc.in
			for range 2 {
				var doc yaml.Node
				if err := yaml.Unmarshal([]byte(in), &doc); err != nil {
					t.Fatal(err)
				}
				got, err := MarshalConfigYAML(&doc)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != tc.want {
					t.Fatalf("got:\n%s\nwant:\n%s", got, tc.want)
				}
				in = string(got)
			}
		})
	}
}
