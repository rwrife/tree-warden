package model

// Worktree describes an entry reported by git worktree list.
type Worktree struct {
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
}
