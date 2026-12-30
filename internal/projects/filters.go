package projects

import (
	"fmt"

	"skillshare/internal/config"
)

// EditSkills changes the skills settings of several declared projects in one
// write, each in the layer that declares it. roots are exact declared keys, and
// edit gets a copy it may change. Nothing is written unless every project is
// declared, has skills settings and still validates.
func (s *Service) EditSkills(roots []string, edit func(*config.ResourceTargetConfig)) (Result, error) {
	cfg, err := s.load()
	if err != nil {
		return Result{}, err
	}
	entries := cloneProjects(cfg.Projects)
	for _, root := range roots {
		entry, ok := entries[root]
		if !ok {
			return Result{}, fmt.Errorf("%w: %s", ErrNotFound, root)
		}
		if entry.Skills == nil {
			return Result{}, fmt.Errorf("%s has skills off", root)
		}
		edit(entry.Skills)
	}
	c, err := PrepareLayers(s.path, cfg, func(l *config.ProjectLayers) error {
		for _, root := range roots {
			if origin, _ := cfg.ProjectOrigin(root); origin == OriginLocal {
				l.SetLocal(root, entries[root])
			} else {
				l.SetShared(root, entries[root])
			}
		}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	result := Result{Affected: c.Affected, Expanded: cfg, Registration: "kept"}
	if err := c.Save.Check(); err != nil {
		return result, err
	}
	if err := commit(c, false, &result, "updated"); err != nil {
		return result, err
	}
	result.Expanded = c.Save.Expanded
	return result, nil
}
