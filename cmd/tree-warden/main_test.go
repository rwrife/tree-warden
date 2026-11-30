package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rwrife/tree-warden/internal/persona"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"version", []string{"--version"}, 0, "tree-warden " + version},
		{"short version", []string{"-v"}, 0, "tree-warden " + version},
		{"bad flag", []string{"--unknown"}, 2, ""},
		{"bad argument", []string{"unknown"}, 2, ""},
		{"bad list argument", []string{"list", "--unknown"}, 2, ""},
		{"bad prune argument", []string{"prune", "--unknown"}, 2, ""},
		{"archive dir requires archive", []string{"prune", "--archive-dir", "archives"}, 2, ""},
		{"bad scoring thresholds", []string{"list", "--idle-days", "30", "--abandon-days", "7"}, 2, ""},
		{"overflow scoring threshold", []string{"list", "--idle-days", "7", "--abandon-days", "106752"}, 2, ""},
		{"unknown list persona", []string{"list", "--persona", "unknown"}, 2, ""},
		{"unknown TUI persona", []string{"--persona", "unknown"}, 2, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(tc.args, &out, &errOut); code != tc.code {
				t.Fatalf("exit code = %d, want %d; stderr: %s", code, tc.code, &errOut)
			}
			if !strings.Contains(out.String(), tc.out) {
				t.Fatalf("output = %q, want %q", out.String(), tc.out)
			}
			if tc.code != 0 && errOut.Len() == 0 {
				t.Fatal("expected an error message")
			}
		})
	}
}

func TestRunPruneDryRunAndRemove(t *testing.T) {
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
	old := time.Now().Add(-40 * 24 * time.Hour).UTC().Format(time.RFC3339)
	commit := exec.Command("git", "-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "initial")
	commit.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+old, "GIT_COMMITTER_DATE="+old)
	if out, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v: %s", err, out)
	}
	linked := filepath.Join(t.TempDir(), "stale")
	gitRun(repo, "worktree", "add", "-qb", "stale", linked)
	gitRun(repo, "branch", "--set-upstream-to=main", "stale")
	var out, errOut bytes.Buffer
	if code := runPruneArgs([]string{"--dry-run"}, repo, &out, &errOut); code != 0 {
		t.Fatalf("dry run exited %d: %s", code, &errOut)
	}
	if !strings.Contains(out.String(), "Would remove") || !strings.Contains(out.String(), filepath.Base(linked)) {
		t.Fatalf("dry run omitted candidate: %s", &out)
	}
	if _, err := os.Stat(linked); err != nil {
		t.Fatalf("dry run removed worktree: %v", err)
	}
	out.Reset()
	errOut.Reset()
	if code := runPruneArgs(nil, repo, &out, &errOut); code != 0 {
		t.Fatalf("prune exited %d: %s", code, &errOut)
	}
	if _, err := os.Stat(linked); !os.IsNotExist(err) {
		t.Fatalf("prune left worktree in place: %v", err)
	}
	if !strings.Contains(out.String(), "Removing") {
		t.Fatalf("prune did not report removal: %s", &out)
	}
}

func TestRunPruneArchivesBeforeRemoval(t *testing.T) {
	repo, linked := setupOldWorktreeForArchive(t)
	archiveDir := filepath.Join(t.TempDir(), "recoveries")
	var out, errOut bytes.Buffer
	if code := runPruneArgs([]string{"--archive", "--archive-dir", archiveDir, "--force"}, repo, &out, &errOut); code != 0 {
		t.Fatalf("prune exited %d: %s", code, &errOut)
	}
	if !strings.Contains(out.String(), "Archived \"feature/archive\"") || !strings.Contains(out.String(), "Restore with:") || !strings.Contains(out.String(), "Removing") {
		t.Fatalf("prune omitted archive or restore output: %s", &out)
	}
	archives, err := filepath.Glob(filepath.Join(archiveDir, "*.bundle"))
	if err != nil || len(archives) != 1 {
		t.Fatalf("archive files = %q, %v; want one bundle", archives, err)
	}
	if output, err := exec.Command("git", "-C", repo, "bundle", "verify", archives[0]).CombinedOutput(); err != nil {
		t.Fatalf("bundle verification failed: %v: %s", err, output)
	}
	if _, err := os.Stat(linked); !os.IsNotExist(err) {
		t.Fatalf("prune left archived worktree in place: %v", err)
	}
}

func TestRunPruneKeepsWorktreeWhenArchiveFails(t *testing.T) {
	repo, linked := setupOldWorktreeForArchive(t)
	archivePath := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(archivePath, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	args := []string{"--archive", "--archive-dir", archivePath, "--force"}
	if code := runPruneArgs(args, repo, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "archive") {
		t.Fatalf("prune exited %d, error %q; want archive failure", code, errOut.String())
	}
	if _, err := os.Stat(linked); err != nil {
		t.Fatalf("archive failure removed the worktree: %v", err)
	}
}

func setupOldWorktreeForArchive(t *testing.T) (string, string) {
	t.Helper()
	repo := t.TempDir()
	init := exec.Command("git", "-c", "init.defaultBranch=main", "init", "-q", repo)
	if output, err := init.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
	old := time.Now().Add(-40 * 24 * time.Hour).UTC().Format(time.RFC3339)
	commit := exec.Command("git", "-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "initial")
	commit.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+old, "GIT_COMMITTER_DATE="+old)
	if output, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v: %s", err, output)
	}
	linked := filepath.Join(t.TempDir(), "linked")
	add := exec.Command("git", "-C", repo, "worktree", "add", "-qb", "feature/archive", linked)
	if output, err := add.CombinedOutput(); err != nil {
		t.Fatalf("git worktree add: %v: %s", err, output)
	}
	commit = exec.Command("git", "-C", linked, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "feature")
	commit.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+old, "GIT_COMMITTER_DATE="+old)
	if output, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("git feature commit: %v: %s", err, output)
	}
	return repo, linked
}

func TestRunPruneSkipsBundleForMergedBranch(t *testing.T) {
	repo, linked := setupOldWorktreeForArchive(t)
	merge := exec.Command("git", "-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "merge", "--no-ff", "feature/archive", "-m", "merge feature")
	if output, err := merge.CombinedOutput(); err != nil {
		t.Fatalf("git merge: %v: %s", err, output)
	}
	archiveDir := filepath.Join(t.TempDir(), "archives")
	var out, errOut bytes.Buffer
	args := []string{"--archive", "--archive-dir", archiveDir, "--force"}
	if code := runPruneArgs(args, repo, &out, &errOut); code != 0 {
		t.Fatalf("prune exited %d: %s", code, &errOut)
	}
	if !strings.Contains(out.String(), "Skipping archive") || !strings.Contains(out.String(), "Removing") {
		t.Fatalf("merged branch handling missing: %s", &out)
	}
	if _, err := os.Stat(archiveDir); !os.IsNotExist(err) {
		t.Fatalf("merged branch created an archive directory: %v", err)
	}
	if _, err := os.Stat(linked); !os.IsNotExist(err) {
		t.Fatalf("merged worktree was not removed: %v", err)
	}
}

func TestRunPruneArchiveDryRunHasNoSideEffects(t *testing.T) {
	repo, linked := setupOldWorktreeForArchive(t)
	archiveDir := filepath.Join(t.TempDir(), "archives")
	var out, errOut bytes.Buffer
	args := []string{"--archive", "--archive-dir", archiveDir, "--dry-run", "--force"}
	if code := runPruneArgs(args, repo, &out, &errOut); code != 0 {
		t.Fatalf("prune dry run exited %d: %s", code, &errOut)
	}
	if _, err := os.Stat(archiveDir); !os.IsNotExist(err) {
		t.Fatalf("dry run created an archive directory: %v", err)
	}
	if _, err := os.Stat(linked); err != nil {
		t.Fatalf("dry run removed worktree: %v", err)
	}
}

func TestRunLaunchesTUIWithoutArguments(t *testing.T) {
	called := false
	var out, errOut bytes.Buffer
	code := runWithTUI(nil, &out, &errOut, func(dir string, writer io.Writer, voice persona.Voice, force bool) error {
		called = dir == "" && voice == persona.Warden && !force
		_, err := io.WriteString(writer, "interactive patrol")
		return err
	})
	if code != 0 || !called || out.String() != "interactive patrol" || errOut.Len() != 0 {
		t.Fatalf("runWithTUI = %d, called %t, stdout %q, stderr %q", code, called, out.String(), errOut.String())
	}
}

func TestRunPassesSelectedPersonaToTUI(t *testing.T) {
	var out, errOut bytes.Buffer
	code := runWithTUI([]string{"--persona", "park-ranger"}, &out, &errOut, func(_ string, _ io.Writer, voice persona.Voice, _ bool) error {
		if voice != persona.Ranger {
			t.Errorf("TUI persona = %q, want %q", voice, persona.Ranger)
		}
		return nil
	})
	if code != 0 {
		t.Fatalf("runWithTUI exited %d: %s", code, &errOut)
	}
}

func TestRunPassesForceToTUI(t *testing.T) {
	called := false
	var out, errOut bytes.Buffer
	code := runWithTUI([]string{"--force"}, &out, &errOut, func(_ string, _ io.Writer, _ persona.Voice, force bool) error {
		called = force
		return nil
	})
	if code != 0 || !called {
		t.Fatalf("runWithTUI = %d, force passed = %t, error %q", code, called, errOut.String())
	}
}

func TestRunPassesRootToTUI(t *testing.T) {
	var out, errOut bytes.Buffer
	root := t.TempDir()
	called := false
	code := runWithTUI([]string{"--root", root}, &out, &errOut, func(dir string, _ io.Writer, voice persona.Voice, force bool) error {
		called = dir == root && voice == persona.Warden && !force
		return nil
	})
	if code != 0 || !called {
		t.Fatalf("runWithTUI = %d, root passed = %t, error %q", code, called, errOut.String())
	}
}

func TestRunReportsTUIError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := runWithTUI(nil, &out, &errOut, func(string, io.Writer, persona.Voice, bool) error { return errors.New("terminal unavailable") })
	if code != 1 || !strings.Contains(errOut.String(), "terminal unavailable") {
		t.Fatalf("runWithTUI = %d, error %q", code, errOut.String())
	}
}

func TestRunListRootGroupsRepositories(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"first", "second"} {
		repo := filepath.Join(root, name)
		if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v: %s", err, out)
		}
		cmd := exec.Command("git", "-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "initial")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git commit: %v: %s", err, out)
		}
	}
	var out, errOut bytes.Buffer
	if code := runListArgs([]string{"--root", root, "--persona", "film-noir"}, ".", &out, &errOut); code != 0 {
		t.Fatalf("list exited %d: %s", code, &errOut)
	}
	if !strings.Contains(out.String(), "Repository:") || !strings.Contains(out.String(), "Repositories: 2  Worktrees: 2  Abandoned: 0") || !strings.Contains(out.String(), "Fresh tracks. The case is still alive.") {
		t.Fatalf("unexpected grouped list: %s", &out)
	}
}

func TestRunList(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("git", "-c", "init.defaultBranch=main", "init", "-q", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	var out, errOut bytes.Buffer
	if code := runList(dir, &out, &errOut); code != 0 {
		t.Fatalf("list exited %d: %s", code, &errOut)
	}
	if !strings.Contains(out.String(), "PATH") || !strings.Contains(out.String(), "main") || !strings.Contains(out.String(), "BRANCH") {
		t.Fatalf("unexpected table: %s", &out)
	}
	cmd = exec.Command("git", "-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "initial")
	old := time.Now().Add(-40 * 24 * time.Hour).UTC().Format(time.RFC3339)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+old, "GIT_COMMITTER_DATE="+old)
	if result, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v: %s", err, result)
	}
	out.Reset()
	errOut.Reset()
	if code := runList(dir, &out, &errOut); code != 0 || !strings.Contains(out.String(), "abandoned") {
		t.Fatalf("old clean worktree: exit %d, output %q, error %q", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runListArgs([]string{"--group-by-agent"}, dir, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Agent: unknown") {
		t.Fatalf("unknown agent grouping: exit %d, output %q, error %q", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runListArgs([]string{"--root", dir, "--group-by-agent", "--persona", "film-noir"}, dir, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Agent: unknown") || !strings.Contains(out.String(), "skipped town") || !strings.Contains(out.String(), "Repositories: 1") {
		t.Fatalf("root agent grouping with persona: exit %d, output %q, error %q", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runListArgs([]string{"--idle-days", "1", "--abandon-days", "60"}, dir, &out, &errOut); code != 0 || !strings.Contains(out.String(), "idling") {
		t.Fatalf("custom scoring thresholds: exit %d, output %q, error %q", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runListArgs([]string{"--persona", "film-noir"}, dir, &out, &errOut); code != 0 || !strings.Contains(out.String(), "skipped town") {
		t.Fatalf("film-noir commentary: exit %d, output %q, error %q", code, out.String(), errOut.String())
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := runList(dir, &out, &errOut); code != 0 || !strings.Contains(out.String(), "dirty") {
		t.Fatalf("dirty list: exit %d, output %q, error %q", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runList(t.TempDir(), &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("non-repository: exit %d, error %q", code, errOut.String())
	}
}
