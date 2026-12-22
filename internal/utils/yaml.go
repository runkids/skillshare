package utils

import (
	"bytes"
	"strings"

	"gopkg.in/yaml.v3"
)

// MarshalYAML marshals v with 2-space indentation (Go yaml default is 4).
// Every YAML file skillshare writes goes through it, so edits never reindent a user's file.
func MarshalYAML(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// MarshalConfigYAML is MarshalYAML for a config file: sections are separated by a blank
// line, which yaml.v3 drops when it parses the file.
func MarshalConfigYAML(v any) ([]byte, error) {
	data, err := MarshalYAML(v)
	if err != nil {
		return nil, err
	}
	return spaceSections(data), nil
}

// spaceSections inserts a blank line before each top-level key, or before the
// comment block that heads it.
func spaceSections(data []byte) []byte {
	lines := bytes.SplitAfter(data, []byte("\n"))
	var out bytes.Buffer
	for i, line := range lines {
		if i > 0 && lines[i-1][0] != '\n' && lines[i-1][0] != '#' && startsSection(lines[i:]) {
			out.WriteByte('\n')
		}
		out.Write(line)
	}
	return out.Bytes()
}

// startsSection reports whether lines begin with a top-level key or the comments right
// above one. Comments followed by a blank line belong to the section before them: with a
// blank line on both sides, the next save would move them to the section after. Nested
// content is always indented, except sequence items and the end of a flow collection.
func startsSection(lines [][]byte) bool {
	for _, line := range lines {
		if len(line) == 0 {
			return false
		}
		if line[0] != '#' {
			return strings.IndexByte(" \n-]}", line[0]) < 0
		}
	}
	return false
}
