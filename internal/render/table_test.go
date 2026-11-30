package render

import (
	"bytes"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rwrife/tree-warden/internal/forest"
	"github.com/rwrife/tree-warden/internal/model"
	"github.com/rwrife/tree-warden/internal/persona"
)

func TestTable(t *testing.T) {
	var out bytes.Buffer
	worktrees := []model.Worktree{
		{Path: "/main repo", Branch: "main", Head: "abc", Main: true, StatusKnown: true, Dirty: true, HasUpstream: true, Ahead: 2, Behind: 3, Verdict: model.Idling},
		{Path: "/line\nbreak", Detached: true, Locked: true, Prunable: true},
		{Path: "/bare", Bare: true},
	}
	if err := Table(&out, worktrees); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"PATH", "BRANCH", "AGENT", "HEAD", "STATUS", "VERDICT", "AHEAD", "BEHIND", "LAST COMMIT", "COMMENTARY", "FLAGS", `"/main repo"`, "main", "abc", "dirty", "idling", "quiet here", "unknown", "Can't judge", "2", "3", `"/line\nbreak"`, "detached,locked,prunable", "bare"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("table missing %q: %s", want, &out)
		}

	}
	if lines := strings.Count(out.String(), "\n"); lines != 4 {
		t.Fatalf("table has %d lines, want 4: %s", lines, &out)
	}
}

func TestTableUsesSelectedPersonaForDisplayOnly(t *testing.T) {
	var out bytes.Buffer
	wt := model.Worktree{Path: "/old", StatusKnown: true, LastCommit: time.Now(), Verdict: model.Abandoned}
	if err := TableWithPersona(&out, []model.Worktree{wt}, persona.FilmNoir); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "skipped town") || !strings.Contains(out.String(), "abandoned") {
		t.Fatalf("alternate commentary changed or hid verdict: %s", &out)
	}
}

func TestForestTableGroupsRepositoriesAndPrintsAggregateCounts(t *testing.T) {
	one, two := filepath.Join(t.TempDir(), "one"), filepath.Join(t.TempDir(), "two")
	snapshot := forest.Snapshot{
		Repositories: []string{one, two},
		Worktrees: []model.Worktree{
			{Repository: one, Path: filepath.Join(one, "main"), Main: true, Verdict: model.Abandoned},
			{Repository: two, Path: filepath.Join(two, "main"), Main: true, Verdict: model.Fresh},
		},
		Counts: map[model.Verdict]int{model.Abandoned: 1, model.Fresh: 1},
	}
	var out bytes.Buffer
	if err := ForestTable(&out, snapshot); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Repository: " + strconv.Quote(one), "Repository: " + strconv.Quote(two), "Repositories: 2  Worktrees: 2  Abandoned: 1"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("forest table missing %q: %s", want, &out)
		}
	}
}

func TestAgentTableGroupsKnownAndUnknownAgents(t *testing.T) {
	var out bytes.Buffer
	worktrees := []model.Worktree{{Path: "/codex", Agent: "codex"}, {Path: "/unknown", Agent: "unknown"}}
	if err := AgentTable(&out, worktrees); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Agent: codex", "Agent: unknown", `"/codex"`, `"/unknown"`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("agent table missing %q: %s", want, &out)
		}
	}
}

func TestForestTableUsesSelectedPersonaForDisplayOnly(t *testing.T) {
	worktree := model.Worktree{Repository: "/repo", Path: "/repo/main", Verdict: model.Abandoned}
	snapshot := forest.Snapshot{Repositories: []string{"/repo"}, Worktrees: []model.Worktree{worktree}}
	var out bytes.Buffer
	if err := ForestTableWithPersona(&out, snapshot, persona.FilmNoir); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "skipped town") || !strings.Contains(out.String(), "abandoned") {
		t.Fatalf("alternate commentary changed or hid verdict: %s", &out)
	}
}

func TestAge(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		commit time.Time
		want   string
	}{
		{time.Time{}, "-"},
		{now.Add(time.Hour), "<1m"},
		{now.Add(-time.Minute), "1m"},
		{now.Add(-time.Hour), "1h"},
		{now.Add(-48 * time.Hour), "2d"},
	} {
		if got := age(tc.commit, now); got != tc.want {
			t.Errorf("age(%s) = %q; want %q", tc.commit, got, tc.want)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestTableReportsWriteFailure(t *testing.T) {
	if err := Table(failingWriter{}, nil); err == nil {
		t.Fatal("expected write error")
	}
}
