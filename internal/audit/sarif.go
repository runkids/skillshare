package audit

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/sourcewalk"
)

const (
	sarifVersion = "2.1.0"
	sarifSchema  = "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json"
	toolName     = "skillshare"
	toolInfoURI  = "https://skillshare.runkids.cc/"
)

// --- SARIF 2.1.0 structs (unexported except SARIFOptions) ---

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool        sarifTool         `json:"tool"`
	Invocations []sarifInvocation `json:"invocations,omitempty"`
	Results     []sarifResult     `json:"results"`
	Properties  map[string]any    `json:"properties,omitempty"`
}

// sarifInvocation tells a consumer that the scan failed, so that an empty
// result list is not taken for a clean one.
type sarifInvocation struct {
	ExecutionSuccessful        bool                `json:"executionSuccessful"`
	ToolExecutionNotifications []sarifNotification `json:"toolExecutionNotifications,omitempty"`
}

type sarifNotification struct {
	Level   string       `json:"level"`
	Message sarifMessage `json:"message"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string               `json:"name"`
	Version        string               `json:"version,omitempty"`
	InformationURI string               `json:"informationUri"`
	Rules          []sarifReportingDesc `json:"rules"`
}

type sarifReportingDesc struct {
	ID               string           `json:"id"`
	ShortDescription sarifMessage     `json:"shortDescription"`
	DefaultConfig    sarifDefaultConf `json:"defaultConfiguration"`
	Properties       sarifRuleProps   `json:"properties"`
}

type sarifDefaultConf struct {
	Level string `json:"level"`
}

type sarifRuleProps struct {
	SecuritySeverity float64 `json:"security-severity"`
}

type sarifResult struct {
	RuleID       string             `json:"ruleId"`
	RuleIndex    int                `json:"ruleIndex"`
	Level        string             `json:"level"`
	Message      sarifMessage       `json:"message"`
	Locations    []sarifLocation    `json:"locations"`
	Fingerprints map[string]string  `json:"fingerprints,omitempty"`
	Suppressions []sarifSuppression `json:"suppressions,omitempty"`
	Properties   map[string]any     `json:"properties,omitempty"`
}

// sarifSuppression records a finding accepted earlier.
type sarifSuppression struct {
	Kind          string `json:"kind"`
	Justification string `json:"justification,omitempty"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLoc `json:"physicalLocation"`
}

type sarifPhysicalLoc struct {
	ArtifactLocation sarifArtifactLoc `json:"artifactLocation"`
	Region           *sarifRegion     `json:"region,omitempty"`
}

type sarifArtifactLoc struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine int `json:"startLine"`
}

// --- Severity mapping ---

var severityToSARIF = map[string]struct {
	level  string
	secSev float64
}{
	SeverityCritical: {"error", 9.0},
	SeverityHigh:     {"error", 7.0},
	SeverityMedium:   {"warning", 4.0},
	SeverityLow:      {"note", 2.0},
	SeverityInfo:     {"note", 0.5},
}

// SARIFOptions controls optional fields in the SARIF output.
type SARIFOptions struct {
	ToolVersion string
	BaseURI     string
	// ScanFailures are the resources that could not be scanned.
	ScanFailures []ScanFailure
	// BuiltinRulesOff records that the built-in rules did not run.
	BuiltinRulesOff bool
	// RepoRoot is the top of the git repository the scan is in. Artifact URIs
	// are written relative to it, the form GitHub Code Scanning resolves from
	// the repository root. Empty outside a repository: URIs then stay relative
	// to the skill folder.
	RepoRoot string
}

// uriBase returns the folder a result's findings are named from, as a slash
// path from root: the result's own folder when it lies inside the repository,
// otherwise "" so the file stays relative to its skill folder. A single-file
// scan (an agent) uses the file's folder. root must already be canonical.
func uriBase(r *Result, root string) string {
	if root == "" || r == nil || r.ScanTarget == "" {
		return ""
	}
	dir := r.ScanTarget
	if info, err := os.Stat(dir); err == nil && !info.IsDir() {
		dir = filepath.Dir(dir)
	}
	rel, err := filepath.Rel(root, sourcewalk.Canonical(dir))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	if rel == "." {
		return ""
	}
	return filepath.ToSlash(rel)
}

// artifactURI is the SARIF artifactLocation.uri of a finding whose File is
// file, in the result whose folder inside the repository is base. The URI is
// the percent-encoded path from the repository root; "." is the folder itself.
// Without a base it is the path inside the skill folder.
func artifactURI(base, file string) string {
	p := filepath.ToSlash(file)
	if base != "" {
		if p == "." {
			p = base
		} else {
			p = base + "/" + p
		}
	}
	return (&url.URL{Path: p}).EscapedPath()
}

// ToSARIF converts audit results into a SARIF 2.1.0 log.
// It deduplicates rules by ID, records their maximum severity, and maps each
// Finding to a sarifResult with the correct ruleIndex.
func ToSARIF(results []*Result, opts SARIFOptions) *sarifLog {
	ruleIndex := map[string]int{} // ruleID → index in rules slice
	var rules []sarifReportingDesc
	var sarifResults []sarifResult
	var coverage []map[string]any

	root := ""
	if opts.RepoRoot != "" {
		root = sourcewalk.Canonical(opts.RepoRoot)
	}
	for _, r := range results {
		coverage = append(coverage, map[string]any{"resource": r.SkillName, "binaryFiles": r.BinaryFiles, "skippedFiles": r.SkippedFiles, "oversizedFiles": r.OversizedFiles})
		base := uriBase(r, root)
		for _, f := range r.Findings {
			// Use RuleID when available, fall back to Pattern.
			ruleID := f.RuleID
			if ruleID == "" {
				ruleID = f.Pattern
			}

			mapping := severityToSARIF[f.Severity]
			// Deduplicate rules by ruleID
			idx, exists := ruleIndex[ruleID]
			if !exists {
				idx = len(rules)
				ruleIndex[ruleID] = idx

				description := f.Message
				switch ruleID {
				case "executable-artifact":
					description = "Executable artifact detected; runtime behavior has not been analyzed"
				case "disguised-executable":
					description = "Executable artifact detected in a disguised location; runtime behavior has not been analyzed"
				case "python-bytecode":
					description = "Python bytecode detected; runtime behavior has not been analyzed"
				case "archive-artifact":
					description = "Archive signature detected; contents have not been inspected"
				case "uncertain-header":
					description = "Uncertain executable or bytecode header detected"
				}
				rules = append(rules, sarifReportingDesc{
					ID:               ruleID,
					ShortDescription: sarifMessage{Text: description},
					DefaultConfig:    sarifDefaultConf{Level: mapping.level},
					Properties:       sarifRuleProps{SecuritySeverity: mapping.secSev},
				})
			} else if mapping.secSev > rules[idx].Properties.SecuritySeverity {
				rules[idx].DefaultConfig.Level = mapping.level
				rules[idx].Properties.SecuritySeverity = mapping.secSev
			}

			sr := sarifResult{
				RuleID:    ruleID,
				RuleIndex: idx,
				Level:     mapping.level,
				Message:   sarifMessage{Text: f.Message},
				Locations: []sarifLocation{}, // non-nil for clean JSON
			}

			if f.Fingerprint != "" {
				sr.Fingerprints = map[string]string{"skillshare/v1": f.Fingerprint}
			}
			if f.Acknowledged {
				sr.Suppressions = []sarifSuppression{{Kind: "external", Justification: "accepted earlier"}}
			}

			props := map[string]any{}
			if f.Analyzer != "" {
				props["analyzer"] = f.Analyzer
			}
			if f.Category != "" {
				props["category"] = f.Category
			}
			if f.Confidence > 0 {
				props["confidence"] = f.Confidence
			}
			if f.SeverityContext != "" {
				props["severityContext"] = f.SeverityContext
			}
			if len(props) > 0 {
				sr.Properties = props
			}

			if f.File != "" {
				loc := sarifPhysicalLoc{
					ArtifactLocation: sarifArtifactLoc{URI: artifactURI(base, f.File)},
				}
				if f.Line > 0 {
					loc.Region = &sarifRegion{StartLine: f.Line}
				}
				sr.Locations = []sarifLocation{{PhysicalLocation: loc}}
			}

			sarifResults = append(sarifResults, sr)
		}
	}

	// Ensure non-nil slices for clean JSON output
	if sarifResults == nil {
		sarifResults = []sarifResult{}
	}
	if rules == nil {
		rules = []sarifReportingDesc{}
	}

	var invocations []sarifInvocation
	if len(opts.ScanFailures) > 0 {
		failed := sarifInvocation{}
		for _, f := range opts.ScanFailures {
			failed.ToolExecutionNotifications = append(failed.ToolExecutionNotifications,
				sarifNotification{Level: "error", Message: sarifMessage{Text: f.Name + " was not scanned: " + f.Error}})
		}
		invocations = append(invocations, failed)
	}

	properties := map[string]any{"skillshareCoverage": coverage}
	if opts.BuiltinRulesOff {
		properties["skillshareBuiltinRulesOff"] = true
	}

	return &sarifLog{
		Schema:  sarifSchema,
		Version: sarifVersion,
		Runs: []sarifRun{
			{
				Tool: sarifTool{
					Driver: sarifDriver{
						Name:           toolName,
						Version:        opts.ToolVersion,
						InformationURI: toolInfoURI,
						Rules:          rules,
					},
				},
				Invocations: invocations,
				Results:     sarifResults,
				Properties:  properties,
			},
		},
	}
}
