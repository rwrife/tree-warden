package model

import (
	"fmt"
	"time"
)

type Verdict string

const (
	Unknown   Verdict = "unknown"
	Fresh     Verdict = "fresh"
	Idling    Verdict = "idling"
	Abandoned Verdict = "abandoned"
)

type Thresholds struct {
	Idle    time.Duration
	Abandon time.Duration
}

// Score classifies activity without making any deletion-safety guarantees.
// Old worktrees with local changes or unpushed commits are at most idling;
// a worktree behind its upstream is at least idling.
func Score(wt Worktree, now time.Time, thresholds Thresholds) (Verdict, error) {
	if thresholds.Idle <= 0 || thresholds.Abandon <= thresholds.Idle {
		return Unknown, fmt.Errorf("idle threshold must be positive and less than abandon threshold")
	}
	if !wt.StatusKnown || wt.LastCommit.IsZero() {
		return Unknown, nil
	}
	age := now.Sub(wt.LastCommit)
	if age >= thresholds.Abandon && !wt.Dirty && (!wt.HasUpstream || (wt.Ahead == 0 && wt.Behind == 0)) {
		return Abandoned, nil
	}
	if age >= thresholds.Idle || (wt.HasUpstream && wt.Behind > 0) {
		return Idling, nil
	}
	return Fresh, nil
}
