package tui

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rwrife/tree-warden/internal/git"
	"github.com/rwrife/tree-warden/internal/model"
	"github.com/rwrife/tree-warden/internal/persona"
)

var (
	headerStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	selectedStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	freshStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	idlingStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("220"))
	abandonedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

const (
	idleDays    = 7
	abandonDays = 30
)

type modelState struct {
	dir          string
	worktrees    []model.Worktree
	selected     int
	width        int
	height       int
	message      string
	copyFallback string
	voice        persona.Voice
}

func Run(dir string, out io.Writer, voice persona.Voice) error {
	worktrees, err := scan(dir)
	if err != nil {
		return err
	}
	initial := modelState{dir: dir, worktrees: worktrees, voice: voice}
	program := tea.NewProgram(initial, tea.WithOutput(out))
	final, err := program.Run()
	if err != nil {
		return err
	}
	if state, ok := final.(modelState); ok && state.copyFallback != "" {
		_, err := fmt.Fprintln(out, state.copyFallback)
		if err != nil {
			return fmt.Errorf("print worktree path: %w", err)
		}
	}
	return nil
}

func scan(dir string) ([]model.Worktree, error) {
	worktrees, err := git.WorktreeList(dir)
	if err != nil {
		return nil, err
	}
	for i, wt := range worktrees {
		worktrees[i], err = git.Enrich(wt)
		if err != nil {
			return nil, err
		}
	}
	return worktrees, nil
}

func (m modelState) Init() tea.Cmd { return nil }

func (m modelState) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}
		case "down", "j":
			if m.selected < len(m.worktrees)-1 {
				m.selected++
			}
		case "r":
			worktrees, err := scan(m.dir)
			if err != nil {
				m.message = "Refresh failed: " + err.Error()
			} else {
				m.worktrees = worktrees
				if m.selected >= len(worktrees) {
					m.selected = max(0, len(worktrees)-1)
				}
				m.message = "Refreshed"
			}
		case "enter":
			if len(m.worktrees) > 0 && m.selected < len(m.worktrees) {
				path := m.worktrees[m.selected].Path
				command := "cd " + strconv.Quote(path)
				if err := clipboard.WriteAll(command); err != nil {
					m.copyFallback = command
					m.message = "Clipboard unavailable; printing the command on exit"
					return m, tea.Quit
				}
				m.message = "Copied " + command
			}
		}
	}
	return m, nil
}

func (m modelState) View() string {
	var b strings.Builder
	b.WriteString(headerStyle.Render("tree-warden — forest patrol"))
	b.WriteString("\n\nPATH\tBRANCH\tVERDICT\tSTATUS\tCOMMENTARY\n")
	maxRows := m.height - 5
	if maxRows < 1 {
		maxRows = len(m.worktrees)
	}
	start := 0
	if m.selected >= maxRows {
		start = m.selected - maxRows + 1
	}
	end := min(len(m.worktrees), start+maxRows)
	for i := start; i < end; i++ {
		wt := m.worktrees[i]
		branch := wt.Branch
		if branch == "" {
			branch = "-"
		}
		status := "unknown"
		if wt.StatusKnown {
			status = "clean"
			if wt.Dirty {
				status = "dirty"
			}
		}
		verdict := model.Unknown
		if scored, err := model.Score(wt, time.Now(), model.Thresholds{Idle: idleDays * 24 * time.Hour, Abandon: abandonDays * 24 * time.Hour}); err == nil {
			verdict = scored
		}
		row := fmt.Sprintf("%s\t%s\t%s\t%s\t%s", strconv.Quote(wt.Path), branch, verdict, status, m.voice.ForVerdict(verdict))
		if i == m.selected {
			row = selectedStyle.Render(row)
		} else {
			row = colorVerdict(string(verdict), row)
		}
		if m.width > 0 {
			row = lipgloss.NewStyle().MaxWidth(m.width).Render(row)
		}
		b.WriteString(row)
		b.WriteByte('\n')
	}
	if len(m.worktrees) == 1 && m.worktrees[0].Main {
		b.WriteString("\n" + m.voice.Empty() + "\n")
	} else if len(m.worktrees) == 0 {
		b.WriteString("\nNo worktrees found. A forest with no trees — check your bearings.\n")
	}
	if m.message != "" {
		b.WriteString("\n" + m.message + "\n")
	}
	b.WriteString("\n↑/↓ navigate · enter copy cd command · r refresh · q quit")
	return b.String()
}

func colorVerdict(verdict string, row string) string {
	switch verdict {
	case string(model.Fresh):
		return freshStyle.Render(row)
	case string(model.Idling):
		return idlingStyle.Render(row)
	case string(model.Abandoned):
		return abandonedStyle.Render(row)
	default:
		return row
	}
}
