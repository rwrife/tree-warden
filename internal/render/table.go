package render

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/rwrife/tree-warden/internal/model"
	"github.com/rwrife/tree-warden/internal/persona"
)

// Table writes discovered worktrees as a plain, aligned table.
func Table(out io.Writer, worktrees []model.Worktree) error {
	return TableWithPersona(out, worktrees, persona.Warden)
}

func TableWithPersona(out io.Writer, worktrees []model.Worktree, voice persona.Voice) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "PATH\tBRANCH\tHEAD\tSTATUS\tVERDICT\tAHEAD\tBEHIND\tLAST COMMIT\tCOMMENTARY\tFLAGS"); err != nil {
		return err
	}
	now := time.Now()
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
		status, ahead, behind := "?", "-", "-"
		if wt.StatusKnown {
			status = "clean"
			if wt.Dirty {
				status = "dirty"
			}
			if wt.HasUpstream {
				ahead, behind = strconv.Itoa(wt.Ahead), strconv.Itoa(wt.Behind)
			}
		}
		verdict := string(model.Unknown)
		if wt.Verdict != "" {
			verdict = string(wt.Verdict)
		}
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", strconv.Quote(wt.Path), branch, head, status, verdict, ahead, behind, age(wt.LastCommit, now), voice.ForVerdict(wt.Verdict), strings.Join(flags, ",")); err != nil {
			return err
		}
	}
	return w.Flush()
}

func age(commit, now time.Time) string {
	if commit.IsZero() {
		return "-"
	}
	d := now.Sub(commit)
	if d < time.Minute {
		return "<1m"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int64(d/time.Minute))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int64(d/time.Hour))
	}
	return fmt.Sprintf("%dd", int64(d/(24*time.Hour)))
}
