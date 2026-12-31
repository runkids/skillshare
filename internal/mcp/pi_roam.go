package mcp

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

func validateRoamServer(s Server) error {
	if len(s.Headers) > 0 || s.BearerToken != nil || len(s.Options["pi-roam"]) > 0 || !s.Tools.IsZero() {
		return fmt.Errorf("Pi Roam accepts plain stdio or HTTP entries only; manage credentials and permissions in Roam")
	}
	if u, err := url.Parse(s.URL); err != nil || u.User != nil {
		return fmt.Errorf("Pi Roam refuses credentials in the URL")
	}
	for _, word := range append([]string{s.Command, s.URL}, s.Args...) {
		if strings.Contains(word, "${") {
			return fmt.Errorf("Pi Roam does not expand variables in commands, arguments or URLs")
		}
	}
	for k, v := range s.Env {
		if strings.HasPrefix(v.Literal, "!") || strings.Contains(v.Literal, "$env:") {
			return fmt.Errorf("Pi CLI also reads .pi/mcp.json; use fromEnv instead of executable or interpolated values")
		}
		if v.FromEnv != "" && v.FromEnv != k || strings.Contains(v.Literal, "${") {
			return fmt.Errorf("Pi Roam can only inherit an environment variable by its own name")
		}
	}
	return nil
}

// Pi reads the same project file with different rules. Two plans would
// independently own, prune and back up the same entries.
func roamOverlap(files map[fileKey]map[string]map[string]any, key fileKey) error {
	for other := range files {
		if other.path == key.path && other.target != key.target && (key.target == "pi-roam" || other.target == "pi-roam") {
			return fmt.Errorf("%s and %s share %s; select one MCP writer for this file", key.target, other.target, key.path)
		}
	}
	return nil
}

var roamSeparator = regexp.MustCompile("[^a-zA-Z0-9]+")

func (s *Service) checkRoamFile(file *filePlan, plans []*filePlan, desired map[string]map[string]any) error {
	parse := func(data []byte) (map[string]map[string]any, error) {
		if len(data) > 0 && !json.Valid(data) {
			return nil, fmt.Errorf("Pi Roam requires strict JSON")
		}
		n, err := ParseNative("pi-roam", data)
		if err != nil {
			return nil, err
		}
		return n.Entries, nil
	}
	entries, err := parse(file.after)
	if err != nil {
		return fmt.Errorf("%s: %w", file.path, err)
	}
	global := *s
	global.ProjectRoot = ""
	path, err := global.nativePath("pi-roam")
	if err != nil {
		return err
	}
	machine := map[string]map[string]any{}
	if path != file.path {
		data, _, _, err := safeRead(path)
		if err != nil {
			return err
		}
		for _, other := range plans {
			if other.path == path {
				data = other.after
				break
			}
		}
		machine, err = parse(data)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	names := map[string]string{}
	for _, entries := range []map[string]map[string]any{machine, entries} {
		for _, name := range sortedKeys(entries) {
			id := roamSeparator.ReplaceAllString(name, "_")
			if other, ok := names[id]; ok && other != name {
				return fmt.Errorf("Pi Roam would give %s and %s the same tool names", name, other)
			}
			names[id] = name
		}
	}
	for name, want := range desired {
		if want == nil {
			continue
		}
		if (machine[name] != nil) != (want["enabled"] == false) {
			return fmt.Errorf("Pi Roam project MCP %s can only switch an existing machine server on or off; choose a separate name for a new connection", name)
		}
		for _, field := range []string{"auth", "oauth", "headers", "runOn", "shared", "type", "transport"} {
			if _, exists := entries[name][field]; exists {
				return fmt.Errorf("Pi Roam cannot safely update %s with native field %s; review %s", name, field, file.path)
			}
		}
	}
	return nil
}
