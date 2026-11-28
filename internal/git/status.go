package git

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/rwrife/tree-warden/internal/agent"
	"github.com/rwrife/tree-warden/internal/model"
)

// Enrich adds live status to a discovered worktree. Bare and prunable entries
// cannot be inspected as working directories and retain unknown status.
func Enrich(wt model.Worktree) (model.Worktree, error) {
	wt.StatusKnown = false
	wt.Dirty = false
	wt.HasUpstream = false
	wt.Ahead, wt.Behind = 0, 0
	wt.LastCommit = time.Time{}
	if wt.Bare || wt.Prunable {
		wt.Agent = agent.FromBranch(wt.Branch)
		return wt, nil
	}
	label, err := agent.Detect(wt.Branch, wt.Path)
	if err != nil {
		return wt, err
	}
	wt.Agent = label
	status, err := gitOutput(wt.Path, "status", "--porcelain=v1", "-z", "--untracked-files=normal")
	if err != nil {
		return wt, err
	}
	wt.Dirty = len(status) != 0
	hasCommit := wt.Head != "" && strings.Trim(wt.Head, "0") != ""
	if hasCommit {
		stamp, err := gitOutput(wt.Path, "log", "-1", "--format=%ct", "HEAD")
		if err != nil {
			return wt, err
		}
		seconds, err := strconv.ParseInt(strings.TrimSpace(string(stamp)), 10, 64)
		if err != nil {
			return wt, fmt.Errorf("invalid last commit timestamp for %q: %w", wt.Path, err)
		}
		wt.LastCommit = time.Unix(seconds, 0).UTC()
	}
	if hasCommit && !wt.Detached && wt.Branch != "" {
		ref := "refs/heads/" + wt.Branch
		info, err := gitOutput(wt.Path, "for-each-ref", "--format=%(refname)%00%(upstream)", "--", ref)
		if err != nil {
			return wt, err
		}
		found, upstream, ok := strings.Cut(strings.TrimSuffix(string(info), "\n"), "\x00")
		if !ok || found != ref {
			return wt, fmt.Errorf("branch %q no longer exists in %q", wt.Branch, wt.Path)
		}
		if upstream != "" {
			counts, err := gitOutput(wt.Path, "rev-list", "--left-right", "--count", "HEAD..."+upstream)
			if err != nil {
				return wt, err
			}
			fields := strings.Fields(string(counts))
			if len(fields) != 2 {
				return wt, fmt.Errorf("invalid upstream counts for %q: %q", wt.Path, counts)
			}
			wt.Ahead, err = strconv.Atoi(fields[0])
			if err != nil || wt.Ahead < 0 {
				return wt, fmt.Errorf("invalid ahead count for %q: %q", wt.Path, fields[0])
			}
			wt.Behind, err = strconv.Atoi(fields[1])
			if err != nil || wt.Behind < 0 {
				return wt, fmt.Errorf("invalid behind count for %q: %q", wt.Path, fields[1])
			}
			wt.HasUpstream = true
		}
	}
	wt.StatusKnown = true
	return wt, nil
}

func gitOutput(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("git %s in %q: %w: %s", args[0], dir, err, strings.TrimSpace(string(e.Stderr)))
		}
		return nil, fmt.Errorf("git %s in %q: %w", args[0], dir, err)
	}
	return out, nil
}
