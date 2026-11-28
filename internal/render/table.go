package render

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/rwrife/tree-warden/internal/model"
)

// Table writes discovered worktrees as a plain, aligned table.
func Table(out io.Writer, worktrees []model.Worktree) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "PATH\tBRANCH\tHEAD\tFLAGS"); err != nil {
		return err
	}
	for _, wt := range worktrees {
		branch := wt.Branch
		if branch == "" {
			branch = "-"
		}
		head := wt.Head
		if head == "" {
			head = "-"
		}
		var flags []string
		if wt.Main {
			flags = append(flags, "main")
		}
		if wt.Bare {
			flags = append(flags, "bare")
		}
		if wt.Detached {
			flags = append(flags, "detached")
		}
		if wt.Locked {
			flags = append(flags, "locked")
		}
		if wt.Prunable {
			flags = append(flags, "prunable")
		}
		if len(flags) == 0 {
			flags = append(flags, "-")
		}
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", strconv.Quote(wt.Path), branch, head, strings.Join(flags, ",")); err != nil {
			return err
		}
	}
	return w.Flush()
}
