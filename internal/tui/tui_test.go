package tui

import (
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
	for _, want := range []string{"fresh", "Just the old growth remains", "New growth is thriving", "enter copy cd command", `C:\\repo`} {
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
