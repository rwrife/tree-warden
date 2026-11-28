package render

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/rwrife/tree-warden/internal/model"
)

func TestTable(t *testing.T) {
	var out bytes.Buffer
	worktrees := []model.Worktree{
		{Path: "/main repo", Branch: "main", Head: "abc", Main: true},
		{Path: "/line\nbreak", Detached: true, Locked: true, Prunable: true},
		{Path: "/bare", Bare: true},
	}
	if err := Table(&out, worktrees); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"PATH", "BRANCH", "HEAD", "FLAGS", `"/main repo"`, "main", "abc", `"/line\nbreak"`, "detached,locked,prunable", "bare"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("table missing %q: %s", want, &out)
		}
	}
	if lines := strings.Count(out.String(), "\n"); lines != 4 {
		t.Fatalf("table has %d lines, want 4: %s", lines, &out)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestTableReportsWriteFailure(t *testing.T) {
	if err := Table(failingWriter{}, nil); err == nil {
		t.Fatal("expected write error")
	}
}
