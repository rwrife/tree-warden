package prune

import (
	"time"

	"github.com/rwrife/tree-warden/internal/model"
)

type Skip struct {
	Worktree model.Worktree
	Reason   string
}

// Plan selects old worktrees that are safe to remove, retaining uncertain or
// valuable work unless the caller explicitly opts into --force.
func Plan(worktrees []model.Worktree, now time.Time, abandon time.Duration, force bool) ([]model.Worktree, []Skip) {
	var candidates []model.Worktree
	var skipped []Skip
	for _, wt := range worktrees {
		switch {
		case wt.Main:
			continue
		case !wt.StatusKnown || wt.LastCommit.IsZero():
			skipped = append(skipped, Skip{wt, "status or commit age is unknown"})
			continue
		case now.Sub(wt.LastCommit) < abandon:
			skipped = append(skipped, Skip{wt, "not old enough"})
			continue
		case wt.HasUpstream && wt.Behind > 0:
			skipped = append(skipped, Skip{wt, "behind its upstream"})
			continue
		case !force && wt.Dirty:
			skipped = append(skipped, Skip{wt, "has uncommitted changes (use --force to override)"})
			continue
		case !force && wt.HasUpstream && wt.Ahead > 0:
			skipped = append(skipped, Skip{wt, "has unpushed commits (use --force to override)"})
			continue
		case !force && !wt.HasUpstream:
			skipped = append(skipped, Skip{wt, "has no upstream to verify (use --force to override)"})
			continue
		case !force && wt.Locked:
			skipped = append(skipped, Skip{wt, "is locked (use --force to override)"})
			continue
		default:
			candidates = append(candidates, wt)
		}
	}
	return candidates, skipped
}
