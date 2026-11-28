package git

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rwrife/tree-warden/internal/model"
)

func TestParseWorktrees(t *testing.T) {
	input := "worktree /repo\x00HEAD abc\x00branch refs/heads/main\x00\x00" +
		"worktree /space and\nnewline\x00HEAD def\x00detached\x00locked reason with spaces\x00prunable missing directory\x00\x00" +
		"worktree /bare\x00bare\x00locked\x00\x00"
	want := []model.Worktree{
		{Path: "/repo", Head: "abc", Branch: "main", Main: true},
		{Path: "/space and\nnewline", Head: "def", Detached: true, Locked: true, LockReason: "reason with spaces", Prunable: true, PrunableReason: "missing directory"},
		{Path: "/bare", Bare: true, Locked: true},
	}
	got, err := parseWorktrees(input)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("parseWorktrees = %#v, %v; want %#v", got, err, want)
	}
}

func TestParseWorktreesRejectsMalformedOutput(t *testing.T) {
	for _, input := range []string{"worktree /repo\x00", "HEAD abc\x00\x00", "worktree /repo\x00\x00\x00\x00"} {
		if _, err := parseWorktrees(input); err == nil {
			t.Errorf("parseWorktrees(%q) succeeded", input)
		}
	}
}

func TestWorktreeList(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
		}
	}
	run("init", "-q")
	run("-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "initial")
	linked := filepath.Join(t.TempDir(), "linked worktree")
	run("worktree", "add", "-qb", "feature/test", linked)
	run("worktree", "lock", "--reason", "in use", linked)
	got, err := WorktreeList(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !got[0].Main || got[1].Main || got[1].Branch != "feature/test" || !got[1].Locked || got[1].LockReason != "in use" {
		t.Fatalf("unexpected worktrees: %#v", got)
	}
	if filepath.Clean(filepath.FromSlash(got[1].Path)) != filepath.Clean(linked) {
		t.Fatalf("linked worktree path = %q; want %q", got[1].Path, linked)
	}
}

func TestWorktreeListRejectsNonRepository(t *testing.T) {
	if _, err := WorktreeList(t.TempDir()); err == nil {
		t.Fatal("expected an error for a non-repository")
	}
}
