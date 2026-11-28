package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rwrife/tree-warden/internal/git"
	"github.com/rwrife/tree-warden/internal/model"
	"github.com/rwrife/tree-warden/internal/render"
	"github.com/rwrife/tree-warden/internal/tui"
)

var version = "dev"

func run(args []string, out, errOut io.Writer) int {
	return runWithTUI(args, out, errOut, tui.Run)
}

func runWithTUI(args []string, out, errOut io.Writer, runInteractive func(string, io.Writer) error) int {
	if len(args) > 0 && args[0] == "list" {
		return runListArgs(args[1:], ".", out, errOut)
	}
	flags := flag.NewFlagSet("tree-warden", flag.ContinueOnError)
	flags.SetOutput(errOut)
	showVersion := flags.Bool("version", false, "print version")
	flags.BoolVar(showVersion, "v", false, "print version")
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
	if err := runInteractive(".", out); err != nil {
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
	maxDays := int64((1<<63 - 1) / int64(24*time.Hour))
	if *idleDays <= 0 || *abandonDays <= *idleDays || int64(*abandonDays) > maxDays {
		fmt.Fprintf(errOut, "idle-days must be positive and less than abandon-days, which cannot exceed %d\n", maxDays)
		return 2
	}
	return runListWithThresholds(dir, *idleDays, *abandonDays, out, errOut)
}

func runListWithThresholds(dir string, idleDays, abandonDays int, out, errOut io.Writer) int {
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
	if err := render.Table(out, worktrees); err != nil {
		fmt.Fprintf(errOut, "write worktree list: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
