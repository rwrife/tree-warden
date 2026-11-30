package model

import "time"

// Worktree describes an entry reported by git worktree list.
type Worktree struct {
	Repository     string
	Agent          string
	Path           string
	Head           string
	Branch         string
	Main           bool
	Bare           bool
	Detached       bool
	Locked         bool
	LockReason     string
	Prunable       bool
	PrunableReason string
	StatusKnown    bool
	Dirty          bool
	HasUpstream    bool
	Ahead          int
	Behind         int
	LastCommit     time.Time
	Verdict        Verdict
}
