package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/rwrife/tree-warden/internal/git"
	"github.com/rwrife/tree-warden/internal/render"
	"github.com/rwrife/tree-warden/internal/tui"
)

var version = "dev"

func run(args []string, out, errOut io.Writer) int {
	return runWithTUI(args, out, errOut, tui.Run)
}

func runWithTUI(args []string, out, errOut io.Writer, runInteractive func(string, io.Writer) error) int {
	if len(args) > 0 && args[0] == "list" {
		if len(args) != 1 {
			fmt.Fprintf(errOut, "unexpected argument to list: %s\n", args[1])
			return 2
		}
		return runList(".", out, errOut)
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
	worktrees, err := git.WorktreeList(dir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	for i, wt := range worktrees {
		worktrees[i], err = git.Enrich(wt)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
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
