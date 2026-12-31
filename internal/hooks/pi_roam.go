package hooks

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// roamWorker is the file of a Pi Roam plugin that runs beside a session's agents,
// the only one that can hold hooks.
const roamWorker = "worker.ts"

var (
	// roamPlain matches the entry names a Pi Roam plugin name can hold as they are.
	roamPlain = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	roamOther = regexp.MustCompile(`[^a-z0-9]+`)
	// roamHooks finds the calls a worker file registers hooks with.
	roamHooks = regexp.MustCompile(`\bhook\s*\(|\bhooks\s*[:,}\]]`)
)

var errRoamProject = errors.New("Pi Roam loads plugins for the whole machine and has none per project; bind pi-roam in the global hooks")

// roamPluginName is the plugin name of one entry. Pi Roam refuses every plugin whose
// name another one also claims, so two entries never get the same name: one that has to
// be rewritten ends in a part of its own, which no plain name has.
func roamPluginName(entry string) string {
	if len(entry) <= 100 && roamPlain.MatchString(entry) {
		return "skillshare." + entry
	}
	slug := strings.Trim(roamOther.ReplaceAllString(strings.ToLower(entry), "-"), "-")
	if slug == "" || slug[0] < 'a' {
		slug = strings.TrimSuffix("hook-"+slug, "-")
	}
	if len(slug) > 80 {
		slug = strings.TrimRight(slug[:80], "-")
	}
	return "skillshare." + slug + ".x" + digest([]byte(entry))[:12]
}

// roamAdvice words a conflict for a plugin folder, which import never reads.
func roamAdvice(agent, reason string) string {
	if agent != "pi-roam" {
		return reason
	}
	return strings.Replace(reason, "import it or explicitly replace it", "move the folder away or explicitly replace it", 1)
}

// roamFiles is the plugin folder of one entry: the code as it was written, and beside it
// the two files that give the plugin its own name. Two plugins that register under one
// name keep the second from loading, so code should take its name from plugin.ts.
func roamFiles(entry, code string) (map[string]string, error) {
	name := roamPluginName(entry)
	manifest, err := json.MarshalIndent(struct {
		Schema      string `json:"$schema"`
		Name        string `json:"name"`
		Version     string `json:"version"`
		Title       string `json:"title"`
		Description string `json:"description"`
	}{"https://pi.dev/schemas/pi-roam-plugin.schema.json", name, "1.0.0", entry, "A hook Skillshare wrote. Change it in Skillshare, not here."}, "", "  ")
	if err != nil {
		return nil, err
	}
	return map[string]string{
		"plugin.json": string(manifest) + "\n",
		"plugin.ts":   "import { plugin } from \"@earendil-works/pi-roam/v1\";\n\nexport const hookPlugin = plugin(\"" + name + "\");\n",
		roamWorker:    code,
	}, nil
}

func (s *Service) renderRoam(root, target, name string, b Binding, addFile func(wantFile) error) error {
	dir, err := s.nativePath("pi-roam")
	if err != nil {
		return err
	}
	files, err := roamFiles(name, b.Code)
	if err != nil {
		return err
	}
	for _, file := range sortedKeys(files) {
		if err := addFile(wantFile{target: target, path: filepath.Join(dir, "skillshare-"+name, file), root: root, entry: name, content: []byte(files[file]), mode: 0644}); err != nil {
			return err
		}
	}
	return nil
}

// roamWorkerPath is the worker file of a plugin folder that registers hooks, or "".
func roamWorkerPath(folder string) string {
	for _, file := range []string{roamWorker, "worker.tsx", "src/" + roamWorker, "src/worker.tsx"} {
		path := filepath.Join(folder, filepath.FromSlash(file))
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
			continue
		}
		if data, err := os.ReadFile(path); err == nil && roamHooks.Match(data) {
			return path
		}
	}
	return ""
}
