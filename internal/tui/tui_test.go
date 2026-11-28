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
	repo := t.TempDir()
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
	worktrees, err := scan(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(worktrees) != 2 {
		t.Fatalf("scan returned %d worktrees", len(worktrees))
	}
	m := modelState{dir: repo, worktrees: worktrees, selected: 1}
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
}
