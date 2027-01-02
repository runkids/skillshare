package hub

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/utils"
)

// Index is the private hub index document format (schema v1).
type Index struct {
	SchemaVersion int          `json:"schemaVersion"`
	GeneratedAt   string       `json:"generatedAt"`
	SourcePath    string       `json:"sourcePath,omitempty"`
	Skills        []SkillEntry `json:"skills"`
}

// SkillEntry is one skill item in a hub index.
// In minimal mode only Name, Description, Source are emitted.
// In full mode all metadata fields are included (with omitempty).
type SkillEntry struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Source      string   `json:"source,omitempty"`
	Skill       string   `json:"skill,omitempty"`
	Tags        []string `json:"tags,omitempty"`

	// Metadata fields — only emitted with --full.
	FlatName    string `json:"flatName,omitempty"`
	RelPath     string `json:"relPath,omitempty"`
	Type        string `json:"type,omitempty"`
	RepoURL     string `json:"repoUrl,omitempty"`
	Version     string `json:"version,omitempty"`
	InstalledAt string `json:"installedAt,omitempty"`
	IsInRepo    *bool  `json:"isInRepo,omitempty"`

	// Audit fields — only emitted with --audit.
	RiskScore *int   `json:"riskScore,omitempty"`
	RiskLabel string `json:"riskLabel,omitempty"`
	AuditedAt string `json:"auditedAt,omitempty"`
}

// BuildIndex scans the source directory and returns a hub index.
// If full is true, metadata fields are included; otherwise only
// name, description, source are populated.
// If auditSkills is true, each skill is scanned with audit.ScanSkill
// and risk fields are populated.
func BuildIndex(sourcePath string, full bool, auditSkills bool, walk ...sourcewalk.Options) (*Index, error) {
	// Fail fast if source directory does not exist.
	if _, err := os.Stat(sourcePath); err != nil {
		return nil, fmt.Errorf("source directory: %w", err)
	}

	discovered, err := ssync.DiscoverSourceSkills(sourcePath, walk...)
	if err != nil {
		return nil, err
	}

	// Load centralized metadata store once for all skills.
	store := install.LoadMetadataOrNew(sourcePath)

	entries := make([]SkillEntry, len(discovered))
	for i, d := range discovered {
		item := SkillEntry{
			Name: filepath.Base(d.SourcePath),
		}

		// Determine source: prefer entry.Source (remote origin or absolute local
		// path), fallback to the skill's own path, which readers resolve against
		// sourcePath.
		source := localSource(d.RelPath)
		if entry := store.GetByPath(d.RelPath); entry != nil {
			if entry.Source != "" {
				recorded := install.DeclaredSource(install.RecordedSourceString(entry, install.ParseOptions{}))
				if !isRelativeLocalSource(recorded) {
					source = recorded
				}
			}
			if full {
				item.Type = entry.Type
				item.RepoURL = install.DeclaredSource(entry.RepoURL)
				item.Version = entry.Version
				if !entry.InstalledAt.IsZero() {
					item.InstalledAt = entry.InstalledAt.UTC().Format(time.RFC3339)
				}
			}
		}
		item.Source = source

		if desc, _ := readSkillDescription(d.SourcePath); desc != "" {
			item.Description = desc
		}
		if tags := readSkillTags(d.SourcePath); len(tags) > 0 {
			item.Tags = tags
		}

		if full {
			// Only emit flatName when different from name.
			if d.FlatName != item.Name {
				item.FlatName = d.FlatName
			}
			// Only emit relPath when different from source.
			if d.RelPath != source {
				item.RelPath = d.RelPath
			}
			// Only emit isInRepo when true (omitempty on *bool skips nil/false).
			if d.IsInRepo {
				v := true
				item.IsInRepo = &v
			}
		}

		entries[i] = item
	}

	// Parallel audit enrichment: scan skills concurrently with bounded workers.
	if auditSkills {
		const maxWorkers = 8
		sem := make(chan struct{}, maxWorkers)
		var wg sync.WaitGroup
		for i, d := range discovered {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int, sourcePath string) {
				defer wg.Done()
				defer func() { <-sem }()
				if res, err := audit.ScanSkill(sourcePath); err == nil {
					score := res.RiskScore
					entries[idx].RiskScore = &score
					entries[idx].RiskLabel = res.RiskLabel
					entries[idx].AuditedAt = time.Now().UTC().Format(time.RFC3339)
				}
			}(i, d.SourcePath)
		}
		wg.Wait()
	}

	// Deterministic output: sort by name ascending.
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name < entries[j].Name
	})

	return &Index{
		SchemaVersion: 1,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		SourcePath:    sourcePath,
		Skills:        entries,
	}, nil
}

// localSource names a skill by its path in the source folder. In team.one/skill
// the first folder reads as a host unless the path starts with "./".
func localSource(relPath string) string {
	if first, _, nested := strings.Cut(relPath, "/"); nested && strings.Contains(first, ".") {
		return "./" + relPath
	}
	return relPath
}

// isRelativeLocalSource reports whether an install recorded a path relative to
// the folder it ran in, such as ./vendor/guide. Only that folder can resolve it.
func isRelativeLocalSource(recorded string) bool {
	if recorded == "." || recorded == ".." {
		return true
	}
	for _, prefix := range []string{"./", "../", `.\`, `..\`} {
		if strings.HasPrefix(recorded, prefix) {
			return true
		}
	}
	return false
}

// WriteIndex writes the index JSON to a file with stable pretty formatting.
func WriteIndex(path string, idx *Index) error {
	if idx == nil {
		return fmt.Errorf("index is nil")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0644)
}

func frontmatterFieldFold(fm map[string]any, key string) (any, bool) {
	if val, ok := fm[key]; ok {
		return val, true
	}
	for k, v := range fm {
		if strings.EqualFold(k, key) {
			return v, true
		}
	}
	return nil, false
}

func splitCommaTags(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	tags := make([]string, 0, len(parts))
	for _, p := range parts {
		t := strings.Trim(strings.TrimSpace(p), `"'`)
		if t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}

// readSkillTags extracts the root tags from SKILL.md frontmatter, for the index
// and for drafts. It accepts comma-separated values (tags: git, workflow) and a
// YAML list. Tags under metadata are custom data and are not read.
func readSkillTags(skillPath string) []string {
	data, err := os.ReadFile(filepath.Join(skillPath, "SKILL.md"))
	if err != nil {
		return nil
	}
	// Decode valid YAML frontmatter first so inline comments, quotes, and YAML
	// lists are parsed accurately. Malformed frontmatter falls back to the line
	// scan below.
	if fm, err := utils.ParseFrontmatterMap(data); err == nil {
		raw, ok := frontmatterFieldFold(fm, "tags")
		if !ok || raw == nil {
			return nil
		}
		switch v := raw.(type) {
		case []any:
			var tags []string
			for _, item := range v {
				if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
					tags = append(tags, strings.TrimSpace(s))
				}
			}
			return tags
		case string:
			return splitCommaTags(v)
		}
		// Anything else, such as the number 1.10, is read as written below.
	}
	lines := strings.Split(utils.TrimBOM(string(data)), "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return nil
	}
	indent := -1
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "---" {
			break
		}
		if !utils.IsRootFrontmatterLine(lines[i], &indent) {
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "tags:") {
			raw := strings.TrimSpace(line[len("tags:"):])
			raw = strings.Trim(raw, `"'`)
			// A one-line list reaches the scan when YAML rejects another line.
			if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
				raw = raw[1 : len(raw)-1]
			}
			return splitCommaTags(raw)
		}
	}
	return nil
}

// readSkillDescription extracts the description from SKILL.md frontmatter.
func readSkillDescription(skillPath string) (string, error) {
	data, err := os.ReadFile(filepath.Join(skillPath, "SKILL.md"))
	if err != nil {
		return "", err
	}
	// Decode valid YAML frontmatter first so block scalars (|, |-, >, >-) and
	// inline comments are handled according to YAML rules.
	if fm, err := utils.ParseFrontmatterMap(data); err == nil {
		raw, ok := frontmatterFieldFold(fm, "description")
		if !ok || raw == nil {
			return "", nil
		}
		if s, ok := raw.(string); ok {
			// One line, as the search results show it.
			return strings.Join(strings.Fields(s), " "), nil
		}
		// Anything else, such as the number 1.10, is read as written below.
	}
	lines := strings.Split(utils.TrimBOM(string(data)), "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return "", nil
	}
	indent := -1
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "---" {
			break
		}
		if !utils.IsRootFrontmatterLine(lines[i], &indent) {
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "description:") {
			desc := strings.TrimSpace(line[len("description:"):])
			desc = strings.Trim(desc, `"'`)
			if desc == "|" || desc == ">" || desc == "|+" || desc == "|-" || desc == ">+" || desc == ">-" {
				return utils.ParseFrontmatterField(filepath.Join(skillPath, "SKILL.md"), "description"), nil
			}
			return desc, nil
		}
	}
	return "", nil
}
