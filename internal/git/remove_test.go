package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemoveWorktreeSafety(t *testing.T) {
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
	gitRun(repo, "branch", "--set-upstream-to=main", "feature")
	if err := RemoveWorktree(repo, repo, true); err == nil {
		t.Fatal("force removed main worktree")
	}
	if err := os.WriteFile(filepath.Join(linked, "dirty"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := RemoveWorktree(repo, linked, false); err == nil || !strings.Contains(err.Error(), "dirty") {
		t.Fatalf("dirty worktree removal error = %v", err)
	}
	if err := RemoveWorktree(repo, linked, true); err != nil {
		t.Fatalf("forced dirty removal: %v", err)
	}
	if _, err := os.Stat(linked); !os.IsNotExist(err) {
		t.Fatalf("worktree still exists: %v", err)
	}
	if err := PruneMetadata(repo); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveWorktreeRefusesUnpushedAndUnknownUpstream(t *testing.T) {
	repo := t.TempDir()
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	run(repo, "-c", "init.defaultBranch=main", "init", "-q")
	run(repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "initial")
	linked := filepath.Join(t.TempDir(), "linked")
	run(repo, "worktree", "add", "-qb", "feature", linked)
	run(repo, "branch", "--set-upstream-to=main", "feature")
	run(linked, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "local")
	if err := RemoveWorktree(repo, linked, false); err == nil || !strings.Contains(err.Error(), "unpushed") {
		t.Fatalf("ahead worktree removal error = %v", err)
	}
	noUpstream := filepath.Join(t.TempDir(), "no upstream")
	run(repo, "worktree", "add", "-qb", "local-only", noUpstream)
	if err := RemoveWorktree(repo, noUpstream, false); err == nil || !strings.Contains(err.Error(), "without an upstream") {
		t.Fatalf("untracked branch removal error = %v", err)
	}
}
