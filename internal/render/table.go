package render

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/rwrife/tree-warden/internal/agent"
	"github.com/rwrife/tree-warden/internal/forest"
	"github.com/rwrife/tree-warden/internal/model"
	"github.com/rwrife/tree-warden/internal/persona"
)

// Table writes discovered worktrees as a plain, aligned table.
func Table(out io.Writer, worktrees []model.Worktree) error {
	return TableWithPersona(out, worktrees, persona.Warden)
}

func TableWithPersona(out io.Writer, worktrees []model.Worktree, voice persona.Voice) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "PATH\tBRANCH\tAGENT\tHEAD\tSTATUS\tVERDICT\tAHEAD\tBEHIND\tLAST COMMIT\tCOMMENTARY\tFLAGS"); err != nil {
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
		agentLabel := wt.Agent
		if agentLabel == "" {
			agentLabel = agent.Unknown
		}
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", strconv.Quote(wt.Path), branch, agentLabel, head, status, verdict, ahead, behind, age(wt.LastCommit, now), voice.ForVerdict(wt.Verdict), strings.Join(flags, ",")); err != nil {
			return err
		}

	}
	return w.Flush()
}

// AgentTable groups worktrees by inferred agent.
func AgentTable(out io.Writer, worktrees []model.Worktree) error {
	return AgentTableWithPersona(out, worktrees, persona.Warden)
}

func AgentTableWithPersona(out io.Writer, worktrees []model.Worktree, voice persona.Voice) error {
	groups := make(map[string][]model.Worktree)
	for _, wt := range worktrees {
		label := wt.Agent
		if label == "" {
			label = agent.Unknown
		}
		groups[label] = append(groups[label], wt)
	}
	agents := make([]string, 0, len(groups))
	for label := range groups {
		agents = append(agents, label)
	}
	sort.Strings(agents)
	for _, label := range agents {
		if _, err := fmt.Fprintf(out, "Agent: %s\n", label); err != nil {
			return err
		}
		if err := TableWithPersona(out, groups[label], voice); err != nil {
			return err
		}
	}
	return nil
}

// ForestTable writes grouped worktrees and aggregate verdict counts.
func ForestTable(out io.Writer, snapshot forest.Snapshot) error {
	return ForestTableWithPersona(out, snapshot, persona.Warden)
}

func ForestTableWithPersona(out io.Writer, snapshot forest.Snapshot, voice persona.Voice) error {
	return ForestTableWithOptions(out, snapshot, voice, false)
}

func ForestTableWithOptions(out io.Writer, snapshot forest.Snapshot, voice persona.Voice, groupByAgent bool) error {
	grouped := make(map[string][]model.Worktree, len(snapshot.Repositories))
	for _, wt := range snapshot.Worktrees {
		grouped[wt.Repository] = append(grouped[wt.Repository], wt)
	}
	for _, repository := range snapshot.Repositories {
		if _, err := fmt.Fprintf(out, "Repository: %s\n", strconv.Quote(repository)); err != nil {
			return err
		}
		var err error
		if groupByAgent {
			err = AgentTableWithPersona(out, grouped[repository], voice)
		} else {
			err = TableWithPersona(out, grouped[repository], voice)
		}
		if err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(out, "Repositories: %d  Worktrees: %d  Abandoned: %d\n", len(snapshot.Repositories), len(snapshot.Worktrees), snapshot.Counts[model.Abandoned])
	return err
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
