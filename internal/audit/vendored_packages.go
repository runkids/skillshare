package audit

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const ruleVendoredNodeModules = "vendored-node-modules"

// checkVendoredNodeModules reports each outermost node_modules folder once.
// Packages that come with a skill were not fetched from a registry, so their
// names prove nothing about the code inside.
func checkVendoredNodeModules(files map[string]bool) []Finding {
	packages := map[string]map[string]bool{}
	for file := range files {
		parts := strings.Split(file, "/")
		i := slices.Index(parts, "node_modules")
		if i < 0 || i+1 >= len(parts) {
			continue
		}
		name := parts[i+1]
		// A package can be one JavaScript file.
		if i+2 == len(parts) && !jsSourceFile(name) {
			continue
		}
		if strings.HasPrefix(name, "@") && i+3 < len(parts) {
			name += "/" + parts[i+2]
		}
		dir := strings.Join(parts[:i+1], "/")
		if packages[dir] == nil {
			packages[dir] = map[string]bool{}
		}
		packages[dir][name] = true
	}
	var findings []Finding
	for _, dir := range slices.Sorted(maps.Keys(packages)) {
		names := strings.Join(slices.Sorted(maps.Keys(packages[dir])), ", ")
		findings = append(findings, Finding{
			Severity: SeverityMedium, Pattern: ruleVendoredNodeModules, RuleID: ruleVendoredNodeModules,
			Message: fmt.Sprintf("Skill folder contains node_modules (packages: %d); if it came with the skill, a package name does not prove what the code is", len(packages[dir])),
			File:    dir, Snippet: truncate(names, 120), acceptanceContext: names,
			Analyzer: AnalyzerStructure, Category: CategoryStructure, Confidence: 1,
		})
	}
	return findings
}
