package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rwrife/tree-warden/internal/model"
)

func TestEnrich(t *testing.T) {
	dir := t.TempDir()
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	run(dir, "-c", "init.defaultBranch=main", "init", "-q")
	run(dir, "config", "user.name", "Test")
	run(dir, "config", "user.email", "test@example.com")
	read := func() model.Worktree {
		t.Helper()
		list, err := WorktreeList(dir)
		if err != nil || len(list) == 0 {
			t.Fatalf("WorktreeList: %v, %#v", err, list)
		}
		return list[0]
	}
	check := func(wt model.Worktree) model.Worktree {
		t.Helper()
		got, err := Enrich(wt)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	got := check(read())
	if !got.StatusKnown || got.Dirty || got.HasUpstream || !got.LastCommit.IsZero() {
		t.Fatalf("unborn worktree: %#v", got)
	}
	run(dir, "commit", "--allow-empty", "-qm", "initial")
	got = check(read())
	if !got.StatusKnown || got.Dirty || got.HasUpstream || got.LastCommit.IsZero() {
		t.Fatalf("clean worktree: %#v", got)
	}
	if err := os.WriteFile(filepath.Join(dir, ".agent"), []byte("test-agent\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got = check(read()); got.Agent != "test-agent" {
		t.Fatalf("marker agent = %q, want test-agent", got.Agent)
	}
	if err := os.Remove(filepath.Join(dir, ".agent")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if got = check(read()); !got.Dirty {
		t.Fatalf("untracked file not detected: %#v", got)
	}
	if err := os.Remove(filepath.Join(dir, "untracked")); err != nil {
		t.Fatal(err)
	}
	run(dir, "branch", "upstream")
	run(dir, "branch", "--set-upstream-to=upstream", "main")
	other := filepath.Join(t.TempDir(), "other")
	run(dir, "worktree", "add", "-q", other, "upstream")
	run(dir, "commit", "--allow-empty", "-qm", "local")
	run(other, "commit", "--allow-empty", "-qm", "upstream")
	got = check(read())
	if !got.HasUpstream || got.Ahead != 1 || got.Behind != 1 {
		t.Fatalf("divergent worktree: %#v", got)
	}
	run(dir, "checkout", "-q", "--detach")
	got = check(read())
	if !got.Detached || got.HasUpstream || got.LastCommit.IsZero() {
		t.Fatalf("detached worktree: %#v", got)
	}
	run(dir, "checkout", "-q", "main")
	run(dir, "update-ref", "-d", "refs/heads/upstream")
	if _, err := Enrich(read()); err == nil {
		t.Fatal("expected an error for a missing configured upstream")
	}
}

func TestEnrichUnavailableWorktrees(t *testing.T) {
	for _, wt := range []model.Worktree{{Path: "missing", Bare: true, Dirty: true, StatusKnown: true}, {Path: "missing", Prunable: true}} {
		got, err := Enrich(wt)
		if err != nil || got.StatusKnown || got.Dirty {
			t.Fatalf("Enrich(%#v) = %#v, %v", wt, got, err)
		}
	}
	if _, err := Enrich(model.Worktree{Path: filepath.Join(t.TempDir(), "missing")}); err == nil {
		t.Fatal("expected an error for an inaccessible worktree")
	}
}
