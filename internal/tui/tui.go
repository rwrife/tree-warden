package tui

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rwrife/tree-warden/internal/agent"
	"github.com/rwrife/tree-warden/internal/forest"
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
	dir           string
	repositories  []string
	worktrees     []model.Worktree
	sourceTrees   []model.Worktree
	selected      int
	width         int
	height        int
	message       string
	copyFallback  string
	voice         persona.Voice
	force         bool
	confirmDelete bool
	multiRepo     bool
	groupByAgent  bool
}

func Run(root string, out io.Writer, voice persona.Voice, force bool) error {
	initial := modelState{voice: voice, force: force}
	if root == "" {
		initial.dir = "."
		worktrees, err := scan(initial.dir)
		if err != nil {
			return err
		}
		initial.worktrees = worktrees
	} else {
		snapshot, err := scanForest(root)
		if err != nil {
			return err
		}
		initial.dir = root
		initial.repositories = snapshot.Repositories
		initial.worktrees = snapshot.Worktrees
		initial.multiRepo = true
	}
	initial.sourceTrees = append([]model.Worktree(nil), initial.worktrees...)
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

func scanForest(root string) (forest.Snapshot, error) {
	return forest.Scan(root, time.Now(), model.Thresholds{
		Idle:    idleDays * 24 * time.Hour,
		Abandon: abandonDays * 24 * time.Hour,
	})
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
		if m.confirmDelete {
			switch msg.String() {
			case "n", "esc", "q", "ctrl+c":
				m.confirmDelete = false
				m.message = "Removal cancelled"
			case "y", "enter":
				m.confirmDelete = false
				wt := m.worktrees[m.selected]
				repository := wt.Repository
				if repository == "" {
					repository = m.dir
				}
				if err := git.RemoveWorktree(repository, wt.Path, m.force); err != nil {
					m.message = err.Error()
					break
				}
				if err := git.PruneMetadata(repository); err != nil {
					m.message = err.Error()
				}
				if m.multiRepo {
					snapshot, err := scanForest(m.dir)
					if err != nil {
						m.message = "Refresh after removal failed: " + err.Error()
						break
					}
					m.worktrees = snapshot.Worktrees
					m.repositories = snapshot.Repositories
				} else {
					worktrees, err := scan(m.dir)
					if err != nil {
						m.message = "Refresh after removal failed: " + err.Error()
						break
					}
					m.worktrees = worktrees
				}
				m.sourceTrees = append([]model.Worktree(nil), m.worktrees...)
				m.worktrees = orderWorktrees(m.sourceTrees, m.groupByAgent)
				if m.selected >= len(m.worktrees) {
					m.selected = max(0, len(m.worktrees)-1)
				}
				if m.message == "" {
					m.message = "Worktree removed"
				}
			}
			return m, nil
		}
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
			var worktrees []model.Worktree
			var err error
			if m.multiRepo {
				var snapshot forest.Snapshot
				snapshot, err = scanForest(m.dir)
				if err == nil {
					worktrees = snapshot.Worktrees
					m.repositories = snapshot.Repositories
				}
			} else {
				worktrees, err = scan(m.dir)
			}
			if err != nil {
				m.message = "Refresh failed: " + err.Error()
			} else {
				m.sourceTrees = append([]model.Worktree(nil), worktrees...)
				m.worktrees = orderWorktrees(worktrees, m.groupByAgent)
				if m.selected >= len(m.worktrees) {
					m.selected = max(0, len(m.worktrees)-1)
				}
				m.message = "Refreshed"
			}
		case "g":
			selectedPath := ""
			if m.selected < len(m.worktrees) {
				selectedPath = m.worktrees[m.selected].Path
			}
			m.groupByAgent = !m.groupByAgent
			m.worktrees = orderWorktrees(m.sourceTrees, m.groupByAgent)
			for i, wt := range m.worktrees {
				if wt.Path == selectedPath {
					m.selected = i
					break
				}
			}
			if m.groupByAgent {
				m.message = "Grouped by agent"
			} else {
				m.message = "Grouping by path"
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
		case "d":
			if len(m.worktrees) > 0 && m.selected < len(m.worktrees) {
				if m.worktrees[m.selected].Main {
					m.message = "The main worktree cannot be removed"
				} else {
					m.confirmDelete = true
					m.message = ""
				}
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
	lastRepository := ""
	lastAgent := ""
	for i := start; i < end; i++ {
		wt := m.worktrees[i]
		if m.multiRepo && wt.Repository != lastRepository {
			b.WriteString("\nRepository: " + strconv.Quote(wt.Repository) + "\n")
			lastRepository = wt.Repository
			lastAgent = ""
		}
		if m.groupByAgent {
			label := agentLabel(wt)
			if label != lastAgent {
				b.WriteString("\nAgent: " + label + "\n")
				lastAgent = label
			}
		}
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
	if m.multiRepo {
		abandoned := 0
		for _, wt := range m.worktrees {
			if wt.Verdict == model.Abandoned {
				abandoned++
			}
		}
		b.WriteString(fmt.Sprintf("\nRepositories: %d  Worktrees: %d  Abandoned: %d\n", len(m.repositories), len(m.worktrees), abandoned))
	}
	if m.message != "" {
		b.WriteString("\n" + m.message + "\n")
	}
	if m.confirmDelete && m.selected < len(m.worktrees) {
		wt := m.worktrees[m.selected]
		b.WriteString("\nRemove " + strconv.Quote(wt.Path) + "? [y]es / [n]o")
		if m.force {
			b.WriteString(" (--force may discard local work)")
		}
		b.WriteByte('\n')
	}
	b.WriteString("\n↑/↓ navigate · enter copy cd command · d remove · g group by agent · r refresh · q quit")
	return b.String()
}

func agentLabel(wt model.Worktree) string {
	if wt.Agent == "" {
		return agent.Unknown
	}
	return wt.Agent
}

func orderWorktrees(worktrees []model.Worktree, groupByAgent bool) []model.Worktree {
	ordered := append([]model.Worktree(nil), worktrees...)
	if groupByAgent {
		sort.SliceStable(ordered, func(i, j int) bool {
			if ordered[i].Repository != ordered[j].Repository {
				return ordered[i].Repository < ordered[j].Repository
			}
			if agentLabel(ordered[i]) == agentLabel(ordered[j]) {
				return ordered[i].Path < ordered[j].Path
			}
			return agentLabel(ordered[i]) < agentLabel(ordered[j])
		})
	}
	return ordered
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
