package model

import (
	"testing"
	"time"
)

func TestScore(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	thresholds := Thresholds{Idle: 7 * 24 * time.Hour, Abandon: 30 * 24 * time.Hour}
	for _, tc := range []struct {
		name string
		wt   Worktree
		want Verdict
	}{
		{"unknown status", Worktree{LastCommit: now}, Unknown},
		{"no commit", Worktree{StatusKnown: true}, Unknown},
		{"fresh boundary", Worktree{StatusKnown: true, LastCommit: now.Add(-thresholds.Idle + time.Second)}, Fresh},
		{"idle boundary", Worktree{StatusKnown: true, LastCommit: now.Add(-thresholds.Idle)}, Idling},
		{"abandon boundary", Worktree{StatusKnown: true, LastCommit: now.Add(-thresholds.Abandon)}, Abandoned},
		{"old dirty", Worktree{StatusKnown: true, LastCommit: now.Add(-thresholds.Abandon), Dirty: true}, Idling},
		{"old ahead", Worktree{StatusKnown: true, LastCommit: now.Add(-thresholds.Abandon), HasUpstream: true, Ahead: 1}, Idling},
		{"recent behind", Worktree{StatusKnown: true, LastCommit: now, HasUpstream: true, Behind: 1}, Idling},
		{"old behind", Worktree{StatusKnown: true, LastCommit: now.Add(-thresholds.Abandon), HasUpstream: true, Behind: 1}, Abandoned},
		{"future commit", Worktree{StatusKnown: true, LastCommit: now.Add(time.Hour)}, Fresh},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Score(tc.wt, now, thresholds)
			if err != nil || got != tc.want {
				t.Fatalf("Score() = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestScoreRejectsInvalidThresholds(t *testing.T) {
	for _, thresholds := range []Thresholds{{}, {Idle: time.Hour, Abandon: time.Hour}, {Idle: -time.Hour, Abandon: time.Hour}} {
		if _, err := Score(Worktree{}, time.Now(), thresholds); err == nil {
			t.Errorf("Score accepted thresholds %#v", thresholds)
		}
	}
}
