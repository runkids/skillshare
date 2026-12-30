package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"

	"skillshare/internal/config"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/ui"
)

// checkHermesProjectSkills warns when Hermes will not load the skills a project
// syncs to .hermes/skills although the sync succeeded (#1962). Hermes reads a
// project's skills only from the folder that holds .git, and only once that
// folder is in skills.trusted_project_dirs of its config.yaml
// (find_project_root and is_project_root_trusted in agent/skill_utils.py,
// NousResearch/hermes-agent v1.1.2).
//
// It is silent for a target path Hermes does not read and a project in the
// home folder, which Hermes never takes as a project root. A project folder
// without .git always warns. The trust and discovery warnings need Hermes's
// config, and are silent where that cannot be known: a Hermes profile or
// data-folder suffix, the Windows default home, a machine without Hermes, a
// config that cannot be read and a relative trusted path.
func checkHermesProjectSkills(cfg *config.Config, projectRoot string, result *doctorResult) {
	target, ok := cfg.Targets["hermes"]
	if !ok || !target.WritesSkills() {
		return
	}
	root := sourcewalk.Canonical(projectRoot)
	// The folder itself is a link to the source in symlink mode: compare its place.
	path := target.SkillsConfig().Path
	if filepath.Join(sourcewalk.Canonical(filepath.Dir(path)), filepath.Base(path)) != filepath.Join(root, ".hermes", "skills") {
		return
	}
	if home, err := os.UserHomeDir(); err != nil || sourcewalk.Canonical(home) == root {
		return
	}
	warn := func(message, suggestion string) {
		ui.Warning("hermes: %s", message)
		ui.Note("suggestion: " + suggestion)
		result.addWarning()
		result.addCheckWithSuggestions("hermes_project_skills", checkWarning, "hermes: "+message, nil, []string{suggestion})
	}
	if _, err := os.Lstat(filepath.Join(projectRoot, ".git")); err != nil {
		warn("Hermes loads project skills only from the folder that holds .git, and this project folder does not",
			"Move this skillshare project to the repository root, or sync Hermes skills globally and remove this project's hermes target.")
		return
	}

	// Without HERMES_HOME, Hermes's home is ~/.hermes plus HERMES_DATA_DIR_SUFFIX,
	// and %LOCALAPPDATA%\hermes on Windows.
	if strings.TrimSpace(os.Getenv("HERMES_HOME")) == "" &&
		(os.Getenv("HERMES_DATA_DIR_SUFFIX") != "" || runtime.GOOS == "windows") {
		return
	}
	global := config.DefaultTargets()["hermes"]
	home := filepath.Dir(global.SkillsConfig().Path)
	if profile, _ := os.ReadFile(filepath.Join(home, "active_profile")); len(profile) > 0 {
		if name := strings.TrimSpace(string(profile)); name != "" && name != "default" {
			return
		}
	}
	hermesConfig := filepath.Join(home, "config.yaml")
	data, err := os.ReadFile(hermesConfig)
	if err != nil {
		if _, homeErr := os.Stat(home); homeErr != nil || !os.IsNotExist(err) {
			return // Hermes is not set up on this machine, or its config cannot be read.
		}
		data = nil // Hermes runs with defaults: nothing is trusted yet.
	}
	var hermes struct {
		Skills struct {
			ProjectDiscovery yaml.Node `yaml:"project_discovery"`
			Trusted          yaml.Node `yaml:"trusted_project_dirs"`
		} `yaml:"skills"`
	}
	if err := yaml.Unmarshal(data, &hermes); err != nil {
		return
	}
	// Hermes turns discovery off only for a YAML false; 0 and "false" keep it on.
	if d := hermes.Skills.ProjectDiscovery; d.Kind == yaml.ScalarNode && d.Style == 0 && yamlFalse(d.Value) {
		warn(fmt.Sprintf("skills.project_discovery is off in %s, so Hermes loads no project skills", shortenPath(hermesConfig)),
			"Remove that setting to let Hermes read this project's skills.")
		return
	}
	// Hermes takes one path or a list; any other shape trusts nothing.
	var trusted []string
	if t := hermes.Skills.Trusted; t.Kind == yaml.ScalarNode {
		trusted = []string{t.Value}
	} else {
		_ = t.Decode(&trusted)
	}
	for _, dir := range trusted {
		// Hermes keeps a $NAME or ${NAME} that is not set, as a folder name may
		// hold one, so the entry as written counts too.
		expanded := config.ExpandPath(os.ExpandEnv(dir))
		if !filepath.IsAbs(expanded) {
			return // Hermes reads it against the folder it was started in.
		}
		if sourcewalk.Canonical(expanded) == root || sourcewalk.Canonical(dir) == root {
			return
		}
	}
	warn(fmt.Sprintf("this project is not in skills.trusted_project_dirs of %s, so Hermes does not load its skills", shortenPath(hermesConfig)),
		"Run `hermes skills trust` in this project (Hermes 0.20.3 or later; earlier releases read no project skills).")
}

// yamlFalse reports whether a plain YAML scalar is one Hermes's parser reads as false.
func yamlFalse(value string) bool {
	switch strings.ToLower(value) {
	case "false", "no", "off":
		return true
	}
	return false
}
