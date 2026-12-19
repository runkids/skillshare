package config

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"skillshare/internal/mcp"
	"skillshare/internal/utils"
)

type SharedChange struct {
	Copies        []SharedCopy
	Restores      []SharedCopy
	Warnings      []string
	Moved         []string // names of the extras published by this change
	MovedSources  []string
	SharedPath    string
	GitRoot       string
	local, shared *SaveCandidate
}

// Apply checks both snapshots before touching files, then publishes in order.
func (c *SharedChange) Apply(copyFiles, restore func() error) error {
	if c.shared != nil {
		if err := c.shared.Check(); err != nil {
			return err
		}
	}
	if err := c.local.Check(); err != nil {
		return err
	}
	if copyFiles != nil {
		if err := copyFiles(); err != nil {
			return err
		}
	}
	if c.shared != nil {
		if err := c.shared.Write(); err != nil {
			return err
		}
	}
	if restore != nil {
		if err := restore(); err != nil {
			return err
		}
	}
	return c.local.Write()
}

type sharedPayload struct {
	Version int           `yaml:"version"`
	Extras  []ExtraConfig `yaml:"extras,omitempty"`
}
type sharedEdit struct {
	localPath, sharedPath     string
	localOld, sharedOld       []byte
	localExists, sharedExists bool
	cfg                       *Config
	extras                    []ExtraConfig
	sharedDoc                 *sharedFileDocument
	copies, restores          []SharedCopy
	moved, sources            []string
}

func snapshot(path string) ([]byte, bool, error) {
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return nil, false, nil
	}
	return b, e == nil, e
}
func unchanged(path string, old []byte, exists bool) error {
	now, ok, e := snapshot(path)
	if e != nil || ok != exists || !bytes.Equal(now, old) {
		return fmt.Errorf("file changed since it was read: %s", path)
	}
	return nil
}
func newSharedEdit(local string) (*sharedEdit, error) {
	b, ok, err := snapshot(local)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("config not found: run 'skillshare init' first")
	}
	cfg, err := decodeConfig(local, b, false)
	if err != nil {
		return nil, err
	}
	return &sharedEdit{localPath: local, localOld: b, localExists: true, cfg: cfg}, nil
}
func (e *sharedEdit) readShared(path string) error {
	e.sharedPath = path
	b, ok, err := snapshot(path)
	if err != nil {
		return err
	}
	e.sharedOld, e.sharedExists = b, ok
	if ok {
		doc, problem := CheckSharedFile(path, b)
		if problem != nil {
			return problem
		}
		e.sharedDoc, e.extras = doc, slices.Clone(doc.extras)
	}
	return nil
}
func (e *sharedEdit) useShared() error {
	if e.cfg.Shared == nil || e.cfg.Shared.Path == "" {
		return fmt.Errorf("shared.path is not set")
	}
	p, err := mcp.ExternalPath(e.localPath, e.cfg.Shared.Path)
	if err != nil {
		return err
	}
	if err = e.readShared(p); err != nil {
		return err
	}
	if !e.sharedExists {
		return fmt.Errorf("shared file not found: %s", p)
	}
	return nil
}
func (e *sharedEdit) finish(writeShared bool) (*SharedChange, error) {
	local, err := PrepareSave(e.localPath, e.cfg)
	if err != nil {
		return nil, err
	}
	change := &SharedChange{local: local, Copies: e.copies, Restores: e.restores, Moved: e.moved, MovedSources: e.sources, SharedPath: e.sharedPath, GitRoot: e.cfg.EffectiveGitRoot()}
	// Refuse a changed shared snapshot even when the shared bytes are unchanged.
	local.check = func() error {
		if err := unchanged(e.localPath, e.localOld, e.localExists); err != nil || e.sharedPath == "" || change.shared != nil {
			return err
		}
		return unchanged(e.sharedPath, e.sharedOld, e.sharedExists)
	}
	if change.SharedPath == "" && e.cfg.Shared != nil {
		change.SharedPath, _ = mcp.ExternalPath(e.localPath, e.cfg.Shared.Path)
	}
	if !writeShared {
		return change, nil
	}
	data, err := marshalConfig(sharedPayload{sharedFileVersion, e.extras}, []byte("# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/shared.schema.json\n"), e.sharedOld)
	if err != nil {
		return nil, err
	}
	if e.sharedExists && reflect.DeepEqual(e.sharedDoc.extras, e.extras) {
		data = e.sharedOld
	}
	if !e.sharedExists || !bytes.Equal(data, e.sharedOld) {
		if _, problem := CheckSharedFile(e.sharedPath, data); problem != nil {
			return nil, problem
		}
		change.shared = &SaveCandidate{path: e.sharedPath, Bytes: data, check: func() error {
			if err := unchanged(e.localPath, e.localOld, e.localExists); err != nil {
				return err
			}
			return unchanged(e.sharedPath, e.sharedOld, e.sharedExists)
		}}
	}
	for _, extra := range e.extras {
		_, warnings, err := resolveSharedExtra(e.sharedPath, extra)
		if err != nil {
			return nil, err
		}
		change.Warnings = append(change.Warnings, warnings...)
	}
	return change, nil
}
func (e *sharedEdit) publish(extra ExtraConfig) error {
	data, err := marshalConfig(sharedPayload{sharedFileVersion, []ExtraConfig{extra}}, nil, nil)
	if err != nil {
		return err
	}
	if _, problem := CheckSharedFile(e.localPath, data); problem != nil {
		for i := range problem.Findings {
			problem.Findings[i].Line = 0
			problem.Findings[i].Column = 0
		}
		return fmt.Errorf("cannot publish extras from %s: %s; repair the entry in config.yaml", e.localPath, problem.problem())
	}
	moved, copies, err := toShared(extra, filepath.Dir(e.sharedPath))
	if err != nil {
		return err
	}
	e.moved = append(e.moved, extra.Name)
	if !isContainedRelative(extra.Source) {
		src, _ := localPath(ResolveExtrasSourceDir(extra, e.cfg.EffectiveExtrasSource(), e.cfg.EffectiveSkillsSource()))
		e.sources = append(e.sources, src)
	}
	e.recordMove(extra, moved, copies, false)
	for _, existing := range e.extras {
		if strings.EqualFold(existing.Name, moved.Name) {
			if !reflect.DeepEqual(existing, moved) {
				return fmt.Errorf("shared extra %q already exists; remove the local override or edit the shared file", moved.Name)
			}
			return nil
		}
	}
	e.extras = append(e.extras, moved)
	return nil
}
func PrepareSharedInit(local, shared string, move bool) (*SharedChange, error) {
	e, err := newSharedEdit(local)
	if err != nil {
		return nil, err
	}
	var repairWarning string
	if e.cfg.Shared != nil && e.cfg.Shared.Path != "" {
		if e.cfg.SharedFileErr() == nil {
			return nil, fmt.Errorf("shared.path is already set")
		}
		repairWarning = e.cfg.SharedFileErr().Error()
	}
	if shared == "" {
		shared = filepath.Join(e.cfg.EffectiveGitRoot(), "config.shared.yaml")
	}
	shared, err = filepath.Abs(shared)
	if err != nil {
		return nil, err
	}
	if err = e.readShared(shared); err != nil {
		if repairWarning != "" {
			return nil, fmt.Errorf("%s; %w", repairWarning, err)
		}
		return nil, err
	}
	if e.cfg.Shared == nil {
		e.cfg.Shared = &SharedFileConfig{}
	}
	home, _ := os.UserHomeDir()
	if filepath.Dir(local) == filepath.Dir(shared) {
		e.cfg.Shared.Path = "./" + filepath.Base(shared)
	} else {
		e.cfg.Shared.Path = utils.FoldHomePathWith(shared, home)
	}
	if move {
		for _, extra := range e.cfg.Extras {
			if err = e.publish(extra); err != nil {
				return nil, err
			}
		}
		e.cfg.Extras = nil
	}
	change, err := e.finish(true)
	if err == nil && repairWarning != "" {
		change.Warnings = append(change.Warnings, repairWarning)
	}
	if err == nil {
		change.MovedSources = nil
		for _, extra := range e.extras {
			resolved, _, resolveErr := resolveSharedExtra(e.sharedPath, extra)
			if resolveErr != nil {
				return nil, resolveErr
			}
			src, resolveErr := localPath(ResolveExtrasSourceDir(resolved, e.cfg.EffectiveExtrasSource(), e.cfg.EffectiveSkillsSource()))
			if resolveErr != nil {
				return nil, resolveErr
			}
			change.MovedSources = append(change.MovedSources, src)
		}
	}
	return change, err
}
func PrepareSharedAdd(local, name string) (*SharedChange, error) {
	e, err := newSharedEdit(local)
	if err != nil {
		return nil, err
	}
	if err = e.useShared(); err != nil {
		return nil, err
	}
	for i, extra := range e.cfg.Extras {
		if strings.EqualFold(extra.Name, name) {
			if skippedBy(e.cfg.Shared.Skip.Extras, extra.Name) {
				return nil, fmt.Errorf("shared extra %q is skipped; unskip it first", extra.Name)
			}
			if err = e.publish(extra); err != nil {
				return nil, err
			}
			e.cfg.Extras = slices.Delete(e.cfg.Extras, i, i+1)
			return e.finish(true)
		}
	}
	return nil, fmt.Errorf("local extra %q not found", name)
}
func PrepareSharedLocalize(local, name string) (*SharedChange, error) {
	e, err := newSharedEdit(local)
	if err != nil {
		return nil, err
	}
	if err = e.useShared(); err != nil {
		return nil, err
	}
	for _, x := range e.cfg.Extras {
		if strings.EqualFold(x.Name, name) {
			return nil, fmt.Errorf("local extra %q already exists", name)
		}
	}
	for _, x := range e.extras {
		if strings.EqualFold(x.Name, name) {
			localExtra, copies, err := toLocal(x, e.sharedPath, local)
			if err != nil {
				return nil, err
			}
			e.recordMove(x, localExtra, copies, true)
			e.cfg.Extras = append(e.cfg.Extras, localExtra)
			return e.finish(false)
		}
	}
	return nil, fmt.Errorf("shared extra %q not found", name)
}
func PrepareSharedSkip(local, pattern string, remove bool) (*SharedChange, error) {
	e, err := newSharedEdit(local)
	if err != nil {
		return nil, err
	}
	if e.cfg.Shared == nil || e.cfg.Shared.Path == "" {
		return nil, fmt.Errorf("shared.path is not set")
	}
	if _, err = path.Match(pattern, ""); err != nil {
		return nil, fmt.Errorf("invalid skip pattern %q: %w", pattern, err)
	}
	list := e.cfg.Shared.Skip.Extras
	i := slices.IndexFunc(list, func(s string) bool { return strings.EqualFold(s, pattern) })
	if remove {
		if i < 0 {
			return nil, fmt.Errorf("skip pattern %q is not listed", pattern)
		}
		list = slices.Delete(list, i, i+1)
	} else {
		if i >= 0 {
			return nil, fmt.Errorf("skip pattern %q is already listed", pattern)
		}
		list = append(list, pattern)
	}
	e.cfg.Shared.Skip.Extras = list
	change, err := e.finish(false)
	if err != nil {
		return nil, err
	}
	if !remove && !slices.ContainsFunc(e.cfg.SharedEntries(), func(entry SharedEntry) bool {
		return skippedBy([]string{pattern}, entry.Name)
	}) {
		change.Warnings = append(change.Warnings, fmt.Sprintf("skip pattern %q matches no extras", pattern))
	}
	return change, nil
}

// recordMove records deliveries independently of physical copies: path spelling
// is part of the ownership marker for single-file extras.
func (e *sharedEdit) recordMove(old, moved ExtraConfig, copies []SharedCopy, localize bool) {
	e.copies = append(e.copies, copies...)
	e.restores = append(e.restores, copies...)
	if old.File == "" {
		return
	}
	for _, c := range copies {
		if c.Extra.Name != "" {
			return
		}
	}
	oldSource := ResolveExtrasSourceDir(old, e.cfg.EffectiveExtrasSource(), e.cfg.EffectiveSkillsSource())
	newSource := ResolveExtrasSourceDir(moved, e.cfg.EffectiveExtrasSource(), e.cfg.EffectiveSkillsSource())
	if localize {
		resolved, _, err := resolveSharedExtra(e.sharedPath, old)
		if err != nil {
			return
		}
		old = resolved
		oldSource = ResolveExtrasSourceDir(resolved, e.cfg.EffectiveExtrasSource(), e.cfg.EffectiveSkillsSource())
	} else {
		resolved, _, err := resolveSharedExtra(e.sharedPath, moved)
		if err != nil {
			return
		}
		newSource = ResolveExtrasSourceDir(resolved, e.cfg.EffectiveExtrasSource(), e.cfg.EffectiveSkillsSource())
	}
	from, err := localPath(oldSource)
	if err != nil {
		return
	}
	to, err := localPath(newSource)
	if err != nil || from == to {
		return
	}
	e.restores = append(e.restores, SharedCopy{Extra: old, From: from})
}
