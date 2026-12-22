package main

import (
	"errors"
	"io"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/targetsummary"
	"skillshare/internal/theme"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// targetTUIItem wraps a target entry for the bubbles/list widget.
type targetTUIItem struct {
	name        string
	target      config.TargetConfig
	displayPath string
	skillSync   string
	// skillSyncText is skillSync as the plain list prints it.
	skillSyncText string
	agentConfig   config.ResourceTargetConfig
	agentSummary  *targetsummary.AgentSummary
	// configErr is why sync will fail for this target (its naming and mode, or
	// filters that keep nothing), with the fix.
	configErr error
	// defaultMode is the config's mode, for skills without a mode of their own.
	defaultMode string
}

// skillsMode is the mode sync uses for the target's skills.
func (i targetTUIItem) skillsMode() string {
	return getTargetMode(i.target.SkillsConfig().Mode, i.defaultMode)
}

func (i targetTUIItem) FilterValue() string { return i.name }
func (i targetTUIItem) Title() string       { return i.name }
func (i targetTUIItem) Description() string { return "" }

// targetListDelegate renders each target row in the list.
type targetListDelegate struct{}

func (targetListDelegate) Height() int                             { return 1 }
func (targetListDelegate) Spacing() int                            { return 0 }
func (targetListDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (targetListDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	ti, ok := item.(targetTUIItem)
	if !ok {
		return
	}
	mode := ti.skillsMode()
	if !ti.target.SkillsConfig().IsEnabled() {
		mode = "skills off"
	}
	modeStyle := theme.Dim()
	if ti.configErr != nil {
		modeStyle, mode = theme.Warning(), "! "+mode
	}
	renderPrefixRow(w, alignRow(ti.name, modeStyle.Render(mode), m.Width()-rowIndent), m.Width(), index == m.Index())
}

// targetConfigError is why sync will fail for target, nil when it will not.
// defaultMode is the mode a target without its own inherits.
func targetConfigError(target config.TargetConfig, defaultMode string) error {
	var problems []string
	for _, err := range []error{target.NamingModeConfigError(defaultMode), target.FilterConfigError()} {
		if err != nil {
			problems = append(problems, err.Error())
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return errors.New(strings.Join(problems, "; "))
}
