package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rwrife/tree-warden/internal/archive"
	"github.com/rwrife/tree-warden/internal/forest"
	"github.com/rwrife/tree-warden/internal/git"
	"github.com/rwrife/tree-warden/internal/model"
	"github.com/rwrife/tree-warden/internal/persona"
	"github.com/rwrife/tree-warden/internal/prune"
	"github.com/rwrife/tree-warden/internal/render"
	"github.com/rwrife/tree-warden/internal/tui"
)

var version = "dev"

func run(args []string, out, errOut io.Writer) int {
	return runWithTUI(args, out, errOut, tui.Run)
}

func runWithTUI(args []string, out, errOut io.Writer, runInteractive func(string, io.Writer, persona.Voice, bool) error) int {
	if len(args) > 0 && args[0] == "list" {
		return runListArgs(args[1:], ".", out, errOut)
	}
	if len(args) > 0 && args[0] == "prune" {
		return runPruneArgs(args[1:], ".", out, errOut)
	}
	flags := flag.NewFlagSet("tree-warden", flag.ContinueOnError)
	flags.SetOutput(errOut)
	showVersion := flags.Bool("version", false, "print version")
	flags.BoolVar(showVersion, "v", false, "print version")
	personaName := flags.String("persona", string(persona.Warden), "commentary voice: warden, drill-sergeant, park-ranger, or film-noir")
	force := flags.Bool("force", false, "allow removal of dirty, unpushed, untracked, or locked worktrees in the TUI")
	root := flags.String("root", "", "directory containing Git repositories to patrol")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(errOut, "unexpected argument: %s\n", flags.Arg(0))
		return 2
	}
	if *showVersion {
		fmt.Fprintf(out, "tree-warden %s\n", version)
		return 0
	}
	voice, err := persona.Parse(*personaName)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	if err := runInteractive(*root, out, voice, *force); err != nil {
		fmt.Fprintf(errOut, "run worktree patrol: %v\n", err)
		return 1
	}
	return 0
}

func runList(dir string, out, errOut io.Writer) int {
	return runListWithThresholds(dir, 7, 30, out, errOut)
}

func runListArgs(args []string, dir string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("tree-warden list", flag.ContinueOnError)
	flags.SetOutput(errOut)
	idleDays := flags.Int("idle-days", 7, "days before a worktree is considered idling")
	abandonDays := flags.Int("abandon-days", 30, "days before a clean, synchronized worktree is considered abandoned")
	personaName := flags.String("persona", string(persona.Warden), "commentary voice: warden, drill-sergeant, park-ranger, or film-noir")
	root := flags.String("root", "", "directory containing Git repositories to patrol")
	groupByAgent := flags.Bool("group-by-agent", false, "group worktrees by inferred agent")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(errOut, "unexpected argument to list: %s\n", flags.Arg(0))
		return 2
	}
	if !validDays(*idleDays) || *abandonDays <= *idleDays {
		fmt.Fprintf(errOut, "idle-days must be positive and less than abandon-days, which cannot exceed %d\n", maxDays())
		return 2
	}
	voice, err := persona.Parse(*personaName)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	if *root == "" {
		return runListWithOptions(dir, *idleDays, *abandonDays, *groupByAgent, voice, out, errOut)
	}
	return runListRoot(*root, *idleDays, *abandonDays, *groupByAgent, voice, out, errOut)
}

func runListWithThresholds(dir string, idleDays, abandonDays int, out, errOut io.Writer) int {
	return runListWithOptions(dir, idleDays, abandonDays, false, persona.Warden, out, errOut)
}

func runListWithOptions(dir string, idleDays, abandonDays int, groupByAgent bool, voice persona.Voice, out, errOut io.Writer) int {
	worktrees, err := git.WorktreeList(dir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	now := time.Now()
	for i, wt := range worktrees {
		worktrees[i], err = git.Enrich(wt)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		worktrees[i].Verdict, err = model.Score(worktrees[i], now, model.Thresholds{
			Idle:    time.Duration(idleDays) * 24 * time.Hour,
			Abandon: time.Duration(abandonDays) * 24 * time.Hour,
		})
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
	}
	var renderErr error
	if groupByAgent {
		renderErr = render.AgentTableWithPersona(out, worktrees, voice)
	} else {
		renderErr = render.TableWithPersona(out, worktrees, voice)
	}
	if renderErr != nil {
		fmt.Fprintf(errOut, "write worktree list: %v\n", renderErr)
		return 1
	}
	return 0
}

func runListRoot(root string, idleDays, abandonDays int, groupByAgent bool, voice persona.Voice, out, errOut io.Writer) int {
	snapshot, err := forest.Scan(root, time.Now(), model.Thresholds{
		Idle:    time.Duration(idleDays) * 24 * time.Hour,
		Abandon: time.Duration(abandonDays) * 24 * time.Hour,
	})
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	err = render.ForestTableWithOptions(out, snapshot, voice, groupByAgent)
	if err != nil {
		fmt.Fprintf(errOut, "write worktree list: %v\n", err)
		return 1
	}
	return 0
}

func runPruneArgs(args []string, dir string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("tree-warden prune", flag.ContinueOnError)
	flags.SetOutput(errOut)
	dryRun := flags.Bool("dry-run", false, "show what would be removed without deleting anything")
	force := flags.Bool("force", false, "allow removal of dirty, unpushed, untracked, or locked worktrees")
	archiveWorktrees := flags.Bool("archive", false, "bundle each unmerged branch before removing its worktree")
	archiveDir := flags.String("archive-dir", "", "directory for branch bundles (default .treewarden-archives in the repository)")
	abandonDays := flags.Int("abandon-days", 30, "minimum days since the last commit")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(errOut, "unexpected argument to prune: %s\n", flags.Arg(0))
		return 2
	}
	if !validDays(*abandonDays) {
		fmt.Fprintf(errOut, "abandon-days must be positive and cannot exceed %d\n", maxDays())
		return 2
	}
	if *archiveDir != "" && !*archiveWorktrees {
		fmt.Fprintln(errOut, "--archive-dir requires --archive")
		return 2
	}
	return runPrune(dir, *abandonDays, *force, *dryRun, *archiveWorktrees, *archiveDir, out, errOut)
}

func runPrune(dir string, abandonDays int, force, dryRun, archiveWorktrees bool, archiveDir string, out, errOut io.Writer) int {
	worktrees, err := git.WorktreeList(dir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	mainPath, mainHead := "", ""
	for _, wt := range worktrees {
		if wt.Main {
			mainPath, mainHead = wt.Path, wt.Head
			break
		}
	}
	for i, wt := range worktrees {
		worktrees[i], err = git.Enrich(wt)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
	candidates, skipped := prune.Plan(worktrees, time.Now(), time.Duration(abandonDays)*24*time.Hour, force)
	for _, candidate := range candidates {
		action := "Removing"
		if dryRun {
			action = "Would remove"
		}
		if _, err := fmt.Fprintf(out, "%s %q\n", action, candidate.Path); err != nil {
			fmt.Fprintf(errOut, "write prune plan: %v\n", err)
			return 1
		}
	}
	for _, item := range skipped {
		if _, err := fmt.Fprintf(out, "Skipping %q: %s\n", item.Worktree.Path, item.Reason); err != nil {
			fmt.Fprintf(errOut, "write prune plan: %v\n", err)
			return 1
		}
	}
	if len(candidates) == 0 {
		if _, err := fmt.Fprintln(out, "No abandoned worktrees to remove."); err != nil {
			fmt.Fprintf(errOut, "write prune result: %v\n", err)
			return 1
		}
	}
	if dryRun || len(candidates) == 0 {
		return 0
	}
	var failed bool
	for _, candidate := range candidates {
		if archiveWorktrees {
			result, err := archive.Create(mainPath, candidate.Branch, mainHead, archiveDir, time.Now())
			if err != nil {
				fmt.Fprintf(errOut, "archive %q before removal: %v\n", candidate.Path, err)
				failed = true
				continue
			}
			if result.Skipped {
				fmt.Fprintf(out, "Skipping archive for %q: branch is already merged into the main worktree.\n", candidate.Branch)
			} else {
				fmt.Fprintf(out, "Archived %q to %q. Restore with: git fetch %q %q, then git branch %q FETCH_HEAD.\n", candidate.Branch, result.Path, result.Path, "refs/heads/"+candidate.Branch, candidate.Branch)
			}
		}
		if err := git.RemoveWorktree(dir, candidate.Path, force); err != nil {
			fmt.Fprintf(errOut, "%v\n", err)
			failed = true
		}
	}
	if err := git.PruneMetadata(dir); err != nil {
		fmt.Fprintln(errOut, err)
		failed = true
	}
	if failed {
		return 1
	}
	return 0
}

func validDays(days int) bool { return days > 0 && int64(days) <= maxDays() }

func maxDays() int64 { return int64((1<<63 - 1) / int64(24*time.Hour)) }

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
