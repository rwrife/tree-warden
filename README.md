# tree-warden 🌲🎖️

[![CI](https://github.com/rwrife/tree-warden/actions/workflows/ci.yml/badge.svg)](https://github.com/rwrife/tree-warden/actions/workflows/ci.yml)

> A grumpy game-warden for the forest of git worktrees your AI agents keep planting.

Run three coding agents in parallel and your repo becomes a haunted forest of `git worktree`s nobody remembers. **tree-warden** patrols that forest: every worktree with its dirty / ahead-behind / staleness status, orphan and lock warnings, and one-key safe cleanup — delivered with a warden's disapproving commentary.

## Why

`git worktree list` gives you paths and nothing else. Which of these six checkouts is dirty? Which branch hasn't moved in two weeks? Which one is safe to delete? tree-warden answers that at a glance.

## Status

🚧 Early days — see [PLAN.md](./PLAN.md) and the [milestone issues](https://github.com/rwrife/tree-warden/issues).

## Usage

Run `tree-warden` inside a Git repository for the interactive patrol, or `tree-warden list` to show its worktrees, branches,
HEADs, dirty state, upstream counts, last-commit age and flags. A `?` status means
the worktree could not be inspected (for example, a bare or prunable entry); `-`
in the upstream columns means there is no upstream. Paths are quoted so whitespace
and control characters are visible.
With `--root`, repositories are scanned concurrently and the table is grouped by
repository with aggregate worktree and abandoned counts.
The table includes an agent label inferred from the branch name or an optional
`.agent` marker file in each worktree; unknown origins are labeled `unknown`.
The non-interactive cleanup command is available; TUI confirmation is planned:

```bash
# TUI: patrol the forest
tree-warden

# Non-interactive worktree table
tree-warden list

# Patrol repositories beneath a directory
tree-warden list --root C:\Users\you\repos

# Interactive multi-repository patrol
tree-warden --root C:\Users\you\repos
# Group by inferred creating agent
tree-warden list --group-by-agent

# Custom staleness thresholds
tree-warden list --idle-days 7 --abandon-days 30

# Choose a display voice (also works with the TUI command)
tree-warden list --persona film-noir
tree-warden --persona park-ranger

# Dry-run cleanup of abandoned worktrees
tree-warden prune --dry-run

# Remove old, clean, synchronized worktrees
tree-warden prune

# Archive branch bundles before removal (default: .treewarden-archives)
tree-warden prune --archive

# Choose an archive directory
tree-warden prune --archive --archive-dir C:\Users\you\worktree-archives

# Explicitly allow removal of dirty, unpushed, untracked, or locked worktrees
tree-warden prune --force
```

In the interactive patrol, use ↑/↓ (or `j`/`k`) to navigate, `r` to refresh,
`enter` to copy a quoted `cd` command, `d` then `y` to confirm removal of the
selected worktree, and `q` to quit. Pass `--force` to allow removal of dirty,
unpushed, untracked, or locked worktrees; the main worktree is never removable.
If the clipboard is unavailable, the command is printed when the patrol exits.
Press `g` to toggle grouping by the inferred agent.

Verdicts: fresh · idling · abandoned; unknown means status or commit time is unavailable.
Dirty, ahead, or behind worktrees are not marked abandoned. Thresholds default to
7 idle days and 30 abandon days.

Personas change commentary only, not status or scoring. Available voices are
`warden` (default), `drill-sergeant`, `park-ranger`, and `film-noir`.

Pruning never removes the main worktree. It skips dirty, ahead-of-upstream, locked,
and no-upstream worktrees unless `--force` is provided; worktrees behind upstream
are always skipped. Use `--dry-run` to review the plan first.
With `--archive`, unmerged branches are bundled before removal and a restore hint is
printed. Branches already merged into the main worktree are removed without an
archive. If archive creation fails, that worktree is kept. The default bundle folder
is `.treewarden-archives` in the repository; `--archive-dir` selects another path.

## Install

```bash
go install github.com/rwrife/tree-warden/cmd/tree-warden@latest
```

## Non-goals

Not a full git client, not a branch manager, no cloud, no telemetry. It reads git locally and minds one thing: worktree hygiene.

## License

MIT
