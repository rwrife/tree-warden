package prune

import (
	"testing"
	"time"

	"github.com/rwrife/tree-warden/internal/model"
)

func TestPlan(t *testing.T) {
	now := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	old := now.Add(-31 * 24 * time.Hour)
	worktrees := []model.Worktree{
		{Path: "main", Main: true, StatusKnown: true, LastCommit: old},
		{Path: "fresh", StatusKnown: true, LastCommit: now},
		{Path: "clean", StatusKnown: true, HasUpstream: true, LastCommit: old},
		{Path: "dirty", StatusKnown: true, HasUpstream: true, LastCommit: old, Dirty: true},
		{Path: "ahead", StatusKnown: true, HasUpstream: true, LastCommit: old, Ahead: 1},
		{Path: "behind", StatusKnown: true, HasUpstream: true, LastCommit: old, Behind: 1},
		{Path: "untracked", StatusKnown: true, LastCommit: old},
		{Path: "locked", StatusKnown: true, HasUpstream: true, LastCommit: old, Locked: true},
		{Path: "unknown"},
	}
	candidates, skipped := Plan(worktrees, now, 30*24*time.Hour, false)
	if len(candidates) != 1 || candidates[0].Path != "clean" || len(skipped) != 7 {
		t.Fatalf("Plan = candidates %#v, skipped %#v", candidates, skipped)
	}
	candidates, skipped = Plan(worktrees, now, 30*24*time.Hour, true)
	if len(candidates) != 5 || len(skipped) != 3 {
		t.Fatalf("forced Plan = candidates %#v, skipped %#v", candidates, skipped)
	}
	for _, candidate := range candidates {
		if candidate.Path == "main" || candidate.Path == "behind" {
			t.Fatalf("force must not select %q", candidate.Path)
		}
	}
}
