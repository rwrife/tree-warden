# tree-warden 🌲🎖️

> A grumpy game-warden for the forest of git worktrees your AI agents keep planting.

## 1. Pitch

In 2026 everyone runs three coding agents at once, each in its own `git worktree`, and within a week your repo is a haunted forest of half-finished branches nobody remembers. **tree-warden** is a fast TUI that patrols that forest: it lists every worktree with dirty/ahead-behind/staleness status, flags orphans and forgotten branches, and lets you jump to, prune, or archive them safely — with a warden's disapproving commentary.

## 2. Trend inspiration

- **The 2026 Windows/desktop-utility crop is all about *one focused annoyance*** — EarTrumpet (per-app volume), TinyTask (record/replay), Folder Painter (colorize folders). Small, sharp tools that fix a specific papercut beat bloated suites. (xda-developers.com/lesser-known-windows-tools, neowin.net "Top 10 cool apps for Windows 11 in 2026")
- **Product Hunt & CLI charts are saturated with AI coding agents** — Claude Code, Cursor, Aider, Codex, Windsurf — all emphasizing *repo-aware edits* and *parallel/automated workflows*. (producthunt.com/categories/ai-coding-agents, developersdigest.tech "10 CLI Tools Reshaping AI Development in 2026")
- **The emergent side effect nobody tools for:** running N agents in parallel means N `git worktree`s. The Git docs themselves warn worktrees rot (stale `prune`-able entries, locked dirs, orphaned branches). There's an EarTrumpet-shaped gap here: a tiny, focused dashboard for *worktree hygiene* in the age of agent swarms.

## 3. Why it's different

- **Not `git worktree` itself.** That's plumbing with zero visibility — no status, no staleness, no "which of these 6 is safe to delete?" tree-warden is the missing dashboard on top.
- **Not `stash-stash` (our repo).** That babysits the *stash* graveyard. tree-warden babysits the *worktree* forest — a different, newer graveyard created by agent parallelism.
- **Not `scratchpatch` (our repo).** That reaps throwaway *files*. tree-warden reaps throwaway *checkouts*.
- **Not `yak-tracker` (our repo).** That narrates your coding *day* as a yak-shaving tree. tree-warden manages *literal git worktrees* — same word, opposite meaning.
- **Not lazygit/gitui.** Those are full git TUIs where worktrees are a buried submenu. tree-warden does *one thing*: worktree situational awareness + safe cleanup, with personality. Single-purpose by design.

## 4. MVP scope (v0.1)

- `tree-warden` with no args → TUI list of all worktrees for the current repo.
- Each row shows: path, branch, **dirty?** (uncommitted changes), **ahead/behind** vs upstream, **last-commit age**, and a **staleness verdict** (🟢 fresh / 🟡 idling / 🔴 abandoned).
- Detect and badge: the main worktree, `prune`-able/missing worktrees, and locked worktrees.
- Keys: `↑/↓` navigate, `enter` copy the `cd` path to clipboard (or print it), `d` propose-delete (guarded: refuses if dirty unless `--force`), `r` refresh, `q` quit.
- `tree-warden list` → non-interactive table for scripts/CI.
- Config-free zero-setup: reads everything from `git worktree list --porcelain` + a couple of plumbing calls.

## 5. Tech stack

- **Go** — single static cross-platform binary (Linux/macOS/Windows), fast startup, trivial `go install`. Matches the "boring + fast" mandate and the desktop-utility vibe.
- **Bubble Tea + Lip Gloss (charmbracelet)** — the de-facto Go TUI stack; handles the list UI and styling with minimal code.
- **`os/exec` over git plumbing** — no libgit2/CGo headaches; call `git worktree list --porcelain`, `git status --porcelain`, `git rev-list --count`, `git log -1`. Portable and dependency-light.
- **`atotto/clipboard`** — tiny cross-platform clipboard for the "jump to" copy action.
- **stdlib `testing`** — parse-layer unit tests; no framework.

## 6. Architecture

```
cmd/tree-warden/main.go     # entrypoint, flag routing (TUI vs `list`)
internal/git/               # thin git wrappers: WorktreeList(), Status(), AheadBehind(), LastCommit()
internal/model/             # Worktree struct + staleness scoring (pure, testable)
internal/tui/               # Bubble Tea model/update/view + keymap
internal/render/            # non-interactive table renderer for `list`
```
Data flow: `git.Scan()` → `[]model.Worktree` (enriched + scored) → either `render.Table()` or `tui.Run()`. All git access is isolated behind `internal/git` so scoring/rendering stay pure and unit-testable.

## 7. Milestones (each shippable)

1. **M1 — scaffold + hello-world.** Go module, `cmd/tree-warden` prints version + "warden reporting for duty", CI (`go build`/`go vet`/`go test`) green, README badge.
2. **M2 — worktree discovery.** Parse `git worktree list --porcelain` into `[]model.Worktree` (path, branch, HEAD, bare/detached/locked). `tree-warden list` prints a plain table. Unit tests on the porcelain parser.
3. **M3 — status enrichment.** Per-worktree dirty flag, ahead/behind counts, last-commit timestamp/age. Populate the table columns.
4. **M4 — staleness scoring + badges.** Pure scoring function → 🟢/🟡/🔴 verdict from commit age + dirty + ahead/behind. Badge main/prunable/locked. Thresholds configurable via flags.
5. **M5 — interactive TUI.** Bubble Tea list with navigation, colorized rows, live refresh (`r`), and `enter` = copy/print `cd` path. Empty-state warden quip.
6. **M6 — safe pruning.** `d` proposes deletion with a confirm modal; refuses dirty/ahead worktrees unless `--force`; wraps `git worktree remove` (+ optional `--prune`). Non-interactive `tree-warden prune --dry-run`.

## 8. Backlog / future features (v0.2+)

1. **Warden personas** — swappable commentary voices (drill-sergeant, park-ranger, film-noir detective) for the staleness verdicts.
2. **Multi-repo patrol** — scan several repos at once; a global forest view across projects.
3. **Agent tagging** — infer which AI agent/tool created a worktree (branch-name heuristics, `.agent` marker files) and group by agent.
4. **`age` config file** — per-repo `.treewarden.toml` for staleness thresholds and ignore globs.
5. **Auto-archive** — bundle an abandoned worktree's branch into a tag/patch before removal so nothing is truly lost.
6. **Disk-usage column** — show how much space each worktree hogs; sort by size to reclaim the most.
7. **`git` alias install** — `git warden` subcommand shim for people who live in git.
8. **Watch mode** — a tray/daemon that nags when a worktree crosses into 🔴 abandoned.
9. **JSON output** — `list --json` for piping into other tools / CI gates.
10. **Fuzzy jump** — type-to-filter worktrees and `cd` via shell integration (zsh/bash/fish/pwsh hooks).
11. **PR linkage** — show the open PR (if any) per branch via `gh`, so you know a worktree is "in review."
12. **"Warden's report" export** — a shareable markdown summary of the repo's worktree health.

## 9. Out of scope

- Being a full git client / replacing lazygit or gitui.
- Managing branches that have **no** worktree (that's normal branch hygiene, not our forest).
- Rewriting history, rebasing, or resolving merge conflicts.
- Any cloud sync, telemetry, or account. 100% local, reads git only.
- Windows-tray GUI in v0.x (watch-mode daemon is backlog, not core).
