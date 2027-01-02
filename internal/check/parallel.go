package check

import (
	"errors"
	"fmt"
	"sync"

	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
)

const maxWorkers = 8

// RepoCheckInput describes a tracked repo to check.
type RepoCheckInput struct {
	Name     string
	RepoPath string
	// SourceDir holds the repo's metadata, which records the branch it tracks.
	SourceDir string
	// Follow tells whether the repo is a linked checkout.
	Follow       *sourcewalk.Follow
	ParseOptions install.ParseOptions
}

// RepoCheckOutput holds the result of checking a single repo.
type RepoCheckOutput struct {
	Name    string
	Status  string // "up_to_date", "behind", "dirty", "local", "error"
	Behind  int
	Branch  string
	Message string
}

// URLCheckInput describes a remote URL to probe.
type URLCheckInput struct {
	RepoURL      string
	Branch       string
	ParseOptions install.ParseOptions
}

// URLCheckOutput holds the result of probing a remote URL.
type URLCheckOutput struct {
	RepoURL    string
	RemoteHash string
	Branch     string
	// DefaultBranch is the branch the remote HEAD points at, when Branch is empty.
	DefaultBranch string
	Err           error
}

// ParallelCheckRepos checks multiple repos concurrently using a bounded
// semaphore of maxWorkers goroutines. onDone (if non-nil) is called after
// each repo finishes, useful for progress updates.
func ParallelCheckRepos(repos []RepoCheckInput, onDone func()) []RepoCheckOutput {
	outputs := make([]RepoCheckOutput, len(repos))
	if len(repos) == 0 {
		return outputs
	}

	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup

	for i, repo := range repos {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, r RepoCheckInput) {
			defer wg.Done()
			defer func() { <-sem }()

			outputs[idx] = checkOneRepo(r)
			if onDone != nil {
				onDone()
			}
		}(i, repo)
	}
	wg.Wait()

	return outputs
}

func checkOneRepo(r RepoCheckInput) RepoCheckOutput {
	out := RepoCheckOutput{Name: r.Name}
	if branch, err := git.ComparisonBranch(r.RepoPath); err == nil {
		out.Branch = branch
	}
	_, linked := r.Follow.Resolve(r.RepoPath)
	// Update skips such a checkout, and the behind count would compare the
	// wrong branch.
	if branch, tracked, off := install.OffTrackedBranch(r.SourceDir, r.RepoPath); off {
		out.Status = "error"
		out.Message = install.OffBranchReason(branch, tracked)
		if linked {
			out.Status = "local"
			out.Message = "not checked: " + out.Message
		}
		return out
	}

	changes, _, err := git.ChangesForUpdate(r.RepoPath, false)
	if err != nil {
		out.Status = "error"
		out.Message = err.Error()
		return out
	}
	if len(changes) != 0 {
		out.Status = "dirty"
		out.Message = "has uncommitted changes"
		// Update accepts changes that already are upstream's files (#1350), so
		// say when there is something to update to. Offline, the changes alone.
		if behind, err := git.GetBehindCountWithAuth(r.RepoPath, r.ParseOptions); err == nil && behind > 0 {
			out.Behind = behind
			out.Message = fmt.Sprintf("has uncommitted changes; behind upstream by %d", behind)
		}
		return out
	}

	behind, err := git.GetBehindCountWithAuth(r.RepoPath, r.ParseOptions)
	if linked && errors.Is(err, git.ErrNoOriginBranch) {
		out.Status = "local"
		out.Message = "not checked: no matching origin branch for " + out.Branch
		return out
	}
	if err != nil {
		out.Status = "error"
		out.Message = err.Error()
		return out
	}

	if behind == 0 {
		out.Status = "up_to_date"
	} else {
		out.Status = "behind"
		out.Behind = behind
	}
	return out
}

// ParallelCheckURLs checks unique repo URLs concurrently with bounded workers.
// onDone is called after each URL completes (may be nil).
// Returns []URLCheckOutput aligned by index with the input slice.
func ParallelCheckURLs(urls []URLCheckInput, onDone func()) []URLCheckOutput {
	outputs := make([]URLCheckOutput, len(urls))
	if len(urls) == 0 {
		return outputs
	}

	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup

	for i, u := range urls {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, input URLCheckInput) {
			defer wg.Done()
			defer func() { <-sem }()

			hash, defaultBranch, err := (GitRemote{ParseOptions: input.ParseOptions}).Hash(input.RepoURL, input.Branch)
			outputs[idx] = URLCheckOutput{
				RepoURL:       input.RepoURL,
				RemoteHash:    hash,
				Branch:        input.Branch,
				DefaultBranch: defaultBranch,
				Err:           err,
			}
			if onDone != nil {
				onDone()
			}
		}(i, u)
	}
	wg.Wait()

	return outputs
}
