package git

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/rwrife/tree-warden/internal/model"
)

// WorktreeList returns the worktrees belonging to the repository at dir.
func WorktreeList(dir string) ([]model.Worktree, error) {
	cmd := exec.Command("git", "-C", dir, "worktree", "list", "--porcelain", "-z")
	out, err := cmd.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("list worktrees: %w: %s", err, strings.TrimSpace(string(e.Stderr)))
		}
		return nil, fmt.Errorf("list worktrees: %w", err)
	}
	return parseWorktrees(string(out))
}

func parseWorktrees(output string) ([]model.Worktree, error) {
	if output == "" {
		return nil, nil
	}
	if !strings.HasSuffix(output, "\x00\x00") {
		return nil, fmt.Errorf("invalid worktree list: incomplete record")
	}
	var result []model.Worktree
	for _, record := range strings.Split(strings.TrimSuffix(output, "\x00\x00"), "\x00\x00") {
		var wt model.Worktree
		for _, field := range strings.Split(record, "\x00") {
			key, value, _ := strings.Cut(field, " ")
			switch key {
			case "worktree":
				wt.Path = value
			case "HEAD":
				wt.Head = value
			case "branch":
				wt.Branch = strings.TrimPrefix(value, "refs/heads/")
			case "bare":
				wt.Bare = true
			case "detached":
				wt.Detached = true
			case "locked":
				wt.Locked, wt.LockReason = true, value
			case "prunable":
				wt.Prunable, wt.PrunableReason = true, value
			}
		}
		if wt.Path == "" {
			return nil, fmt.Errorf("invalid worktree list: missing worktree path")
		}
		wt.Main = len(result) == 0
		result = append(result, wt)
	}
	return result, nil
}
