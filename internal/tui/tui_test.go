package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rwrife/tree-warden/internal/model"
	"github.com/rwrife/tree-warden/internal/persona"
)

func TestNavigationAndQuit(t *testing.T) {
	m := modelState{worktrees: []model.Worktree{{Path: "one"}, {Path: "two"}}}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(modelState)
	if m.selected != 1 {
		t.Fatalf("down selected %d, want 1", m.selected)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = updated.(modelState)
	if m.selected != 0 {
		t.Fatalf("up selected %d, want 0", m.selected)
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}); cmd == nil || cmd() == nil {
		t.Fatal("q should quit the program")
	}
}

func TestViewShowsVerdictAndEmptyForestQuip(t *testing.T) {
	m := modelState{worktrees: []model.Worktree{{Path: `C:\repo`, Branch: "main", Main: true, StatusKnown: true, LastCommit: time.Now()}}, voice: persona.Ranger}
	view := m.View()
	for _, want := range []string{"fresh", "Just the old growth remains", "New growth is thriving", "enter copy cd command", "d remove", `C:\\repo`} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q: %s", want, view)
		}
	}
}

func TestViewEmptyWorktreeList(t *testing.T) {
	if view := (modelState{}).View(); !strings.Contains(view, "No worktrees found") {
		t.Fatalf("view = %q", view)
	}
}

func TestDeleteConfirmationAndForce(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0755); err != nil {
		t.Fatal(err)
	}
	gitRun := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	gitRun(repo, "-c", "init.defaultBranch=main", "init", "-q")
	gitRun(repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "initial")
	linked := filepath.Join(t.TempDir(), "linked")
	gitRun(repo, "worktree", "add", "-qb", "feature", linked)
	snapshot, err := scanForest(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Worktrees) != 2 {
		t.Fatalf("scan returned %d worktrees", len(snapshot.Worktrees))
	}
	selected := -1
	for i, worktree := range snapshot.Worktrees {
		if filepath.Clean(worktree.Path) == filepath.Clean(linked) {
			selected = i
		}
	}
	if selected < 0 {
		t.Fatalf("linked worktree %q missing from scan (repositories %q, worktrees %+v)", linked, snapshot.Repositories, snapshot.Worktrees)
	}
	m := modelState{dir: root, repositories: snapshot.Repositories, worktrees: snapshot.Worktrees, sourceTrees: append([]model.Worktree(nil), snapshot.Worktrees...), selected: selected, multiRepo: true}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(modelState)
	if !m.confirmDelete || !strings.Contains(m.View(), "Remove") {
		t.Fatalf("delete did not open confirmation: %+v", m)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = updated.(modelState)
	if m.confirmDelete {
		t.Fatal("cancel left confirmation open")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(modelState)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	m = updated.(modelState)
	if !strings.Contains(m.message, "without an upstream") {
		t.Fatalf("unsafe removal not refused: %q", m.message)
	}
	if _, err := os.Stat(linked); err != nil {
		t.Fatalf("unsafe removal deleted the worktree: %v", err)
	}
	m.force = true
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(modelState)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	m = updated.(modelState)
	if m.confirmDelete || len(m.worktrees) != 1 || m.message != "Worktree removed" {
		t.Fatalf("forced removal result: modal %t, count %d, message %q", m.confirmDelete, len(m.worktrees), m.message)
	}
	if _, err := os.Stat(linked); !os.IsNotExist(err) {
		t.Fatalf("forced removal left worktree in place: %v", err)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	if got := len(updated.(modelState).worktrees); got != 1 {
		t.Fatalf("grouping after removal restored a stale worktree: %d", got)
	}
}

func TestViewGroupsRepositoriesAndShowsAggregateCounts(t *testing.T) {
	one, two := `C:\repos\one`, `C:\repos\two`
	m := modelState{
		multiRepo:    true,
		repositories: []string{one, two},
		worktrees: []model.Worktree{
			{Repository: one, Path: `C:\repos\one`, Branch: "main", Main: true, Verdict: model.Abandoned},
			{Repository: two, Path: `C:\repos\two`, Branch: "main", Main: true, Verdict: model.Fresh},
		},
	}
	view := m.View()
	for _, want := range []string{`Repository: "C:\\repos\\one"`, `Repository: "C:\\repos\\two"`, "Repositories: 2  Worktrees: 2  Abandoned: 1"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q: %s", want, view)
		}
	}
}

func TestGroupByAgentToggleAndOrdering(t *testing.T) {
	worktrees := []model.Worktree{
		{Path: "unknown", Agent: "unknown"},
		{Path: "cursor", Agent: "cursor"},
	}
	m := modelState{worktrees: worktrees, sourceTrees: append([]model.Worktree(nil), worktrees...)}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m = updated.(modelState)
	if !m.groupByAgent {
		t.Fatal("g did not enable agent grouping")
	}
	if m.worktrees[m.selected].Path != "unknown" {
		t.Fatalf("grouping moved selection to %q", m.worktrees[m.selected].Path)
	}
	view := m.View()
	if strings.Index(view, "Agent: cursor") > strings.Index(view, "Agent: unknown") {
		t.Fatalf("agent groups are not sorted: %s", view)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	if updated.(modelState).groupByAgent || updated.(modelState).worktrees[updated.(modelState).selected].Path != "unknown" {
		t.Fatal("g did not disable agent grouping")
	}
}
