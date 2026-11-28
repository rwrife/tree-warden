package forest

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/rwrife/tree-warden/internal/discovery"
	"github.com/rwrife/tree-warden/internal/git"
	"github.com/rwrife/tree-warden/internal/model"
)

const maxScanWorkers = 8

type Snapshot struct {
	Repositories []string
	Worktrees    []model.Worktree
	Counts       map[model.Verdict]int
}

// Scan discovers repositories and collects their worktree status concurrently.
func Scan(root string, now time.Time, thresholds model.Thresholds) (Snapshot, error) {
	repositories, err := discovery.Repositories(root)
	if err != nil {
		return Snapshot{}, fmt.Errorf("discover repositories: %w", err)
	}
	if len(repositories) == 0 {
		return Snapshot{}, fmt.Errorf("no Git repositories found under %q", root)
	}

	type result struct {
		worktrees []model.Worktree
		err       error
	}
	results := make([]result, len(repositories))
	workers := min(len(repositories), min(maxScanWorkers, runtime.GOMAXPROCS(0)))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				results[index].worktrees, results[index].err = scanRepository(repositories[index], now, thresholds)
			}
		}()
	}
	for index := range repositories {
		jobs <- index
	}
	close(jobs)
	wg.Wait()

	var errs []error
	for index, result := range results {
		if result.err != nil {
			errs = append(errs, fmt.Errorf("scan repository %q: %w", repositories[index], result.err))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return Snapshot{}, err
	}

	snapshot := Snapshot{
		Repositories: repositories,
		Counts:       make(map[model.Verdict]int),
	}
	for _, result := range results {
		for _, wt := range result.worktrees {
			snapshot.Worktrees = append(snapshot.Worktrees, wt)
			snapshot.Counts[wt.Verdict]++
		}
	}
	return snapshot, nil
}

func scanRepository(repository string, now time.Time, thresholds model.Thresholds) ([]model.Worktree, error) {
	worktrees, err := git.WorktreeList(repository)
	if err != nil {
		return nil, err
	}
	for i, wt := range worktrees {
		wt.Repository = repository
		worktrees[i], err = git.Enrich(wt)
		if err != nil {
			return nil, err
		}
		worktrees[i].Verdict, err = model.Score(worktrees[i], now, thresholds)
		if err != nil {
			return nil, err
		}
	}
	return worktrees, nil
}
