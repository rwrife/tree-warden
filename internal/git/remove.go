package git

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// RemoveWorktree removes a discovered worktree after rechecking its safety.
// The main worktree is never removable, even with force enabled.
func RemoveWorktree(repoDir, path string, force bool) error {
	worktrees, err := WorktreeList(repoDir)
	if err != nil {
		return err
	}
	for _, listed := range worktrees {
		if !samePath(listed.Path, path) {
			continue
		}
		if listed.Main {
			return fmt.Errorf("refusing to remove main worktree %q", path)
		}
		wt, err := Enrich(listed)
		if err != nil {
			return err
		}
		if !wt.StatusKnown || wt.Prunable {
			return fmt.Errorf("refusing to remove worktree %q with unknown status", path)
		}
		if !force {
			switch {
			case wt.Dirty:
				return fmt.Errorf("refusing to remove dirty worktree %q without --force", path)
			case wt.HasUpstream && wt.Ahead > 0:
				return fmt.Errorf("refusing to remove worktree %q with unpushed commits without --force", path)
			case !wt.HasUpstream && !wt.Bare:
				return fmt.Errorf("refusing to remove worktree %q without an upstream to verify; use --force", path)
			case wt.Locked:
				return fmt.Errorf("refusing to remove locked worktree %q without --force", path)
			}
		}
		args := []string{"worktree", "remove"}
		if force {
			args = append(args, "--force")
		}
		args = append(args, "--", listed.Path)
		if _, err := gitOutput(repoDir, args...); err != nil {
			return fmt.Errorf("remove worktree %q: %w", path, err)
		}
		return nil
	}
	return fmt.Errorf("worktree %q is not registered in repository %q", path, repoDir)
}

// PruneMetadata removes stale worktree administrative records after removals.
func PruneMetadata(repoDir string) error {
	if _, err := gitOutput(repoDir, "worktree", "prune"); err != nil {
		return fmt.Errorf("prune stale worktree metadata: %w", err)
	}
	return nil
}

func samePath(a, b string) bool {
	a, errA := filepath.Abs(a)
	b, errB := filepath.Abs(b)
	if errA == nil {
		a = filepath.Clean(a)
	}
	if errB == nil {
		b = filepath.Clean(b)
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
