package audit

import (
	"fmt"
	"runtime"
	"sync"
	"time"

	"skillshare/internal/sourcewalk"
)

// workerCount returns a bounded worker count based on available CPUs.
// Floor: 2 (always some parallelism). Ceiling: 32 (avoid fd exhaustion).
func workerCount() int {
	n := runtime.NumCPU()
	if n < 2 {
		return 2
	}
	if n > 32 {
		return 32
	}
	return n
}

// SkillInput describes a skill to scan.
type SkillInput struct {
	Name   string
	Path   string
	IsFile bool // true for individual file scanning (agents)
}

// ScanOutput holds the result of scanning a single skill.
type ScanOutput struct {
	Result  *Result
	Err     error
	Elapsed time.Duration
}

// ParallelScan scans skills concurrently with bounded workers.
// projectRoot being empty means global mode; non-empty means project mode.
// onDone is called after each skill finishes (nil-safe); use it to drive a progress bar.
// Returns []ScanOutput aligned by index with the input slice.
func ParallelScan(skills []SkillInput, projectRoot string, onDone func(), registry *Registry, follow ...*sourcewalk.Follow) []ScanOutput {
	outputs := make([]ScanOutput, len(skills))
	if len(skills) == 0 {
		return outputs
	}

	stores := newMetaStores()
	sem := make(chan struct{}, workerCount())
	var wg sync.WaitGroup

	for i, sk := range skills {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, input SkillInput) {
			defer wg.Done()
			defer func() { <-sem }()
			start := time.Now()
			var res *Result
			var err error
			if input.IsFile {
				// Agent: scan individual file
				if projectRoot != "" {
					res, err = ScanFileForProject(input.Path, projectRoot)
				} else {
					res, err = ScanFile(input.Path)
				}
			} else if projectRoot != "" {
				var rules []rule
				if rules, err = RulesWithProject(projectRoot); err != nil {
					err = fmt.Errorf("load project rules: %w", err)
				} else {
					res, err = scanSkillInRun(stores, input.Path, nil, nil, rules, disabledIDsForProject(projectRoot), registry, follow...)
				}
			} else {
				res, err = scanSkillInRun(stores, input.Path, nil, nil, nil, disabledIDsGlobal(), registry, follow...)
			}
			outputs[idx] = ScanOutput{
				Result:  res,
				Err:     err,
				Elapsed: time.Since(start),
			}
			if onDone != nil {
				onDone()
			}
		}(i, sk)
	}
	wg.Wait()

	return outputs
}
