package archive

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCreateBundleAndRestoreReference(t *testing.T) {
	repository := initRepository(t)
	runGit(t, repository, "branch", "cursor/feature")
	runGit(t, repository, "checkout", "-q", "cursor/feature")
	runGit(t, repository, "commit", "--allow-empty", "-qm", "feature")
	runGit(t, repository, "checkout", "-q", "main")
	archiveDir := filepath.Join(t.TempDir(), "archives")
	now := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	result, err := Create(repository, "cursor/feature", "HEAD", archiveDir, now)
	if err != nil {
		t.Fatal(err)
	}
	if result.Skipped || !strings.Contains(filepath.Base(result.Path), "cursor-feature-20260203T040506Z.bundle") {
		t.Fatalf("unexpected archive result: %#v", result)
	}
	runGit(t, repository, "bundle", "verify", result.Path)
	output, err := exec.Command("git", "-C", repository, "bundle", "list-heads", result.Path).CombinedOutput()
	if err != nil || !strings.Contains(string(output), "refs/heads/cursor/feature") {
		t.Fatalf("bundle heads = %q, %v", output, err)
	}
}

func TestCreateSkipsBranchAlreadyMergedIntoMain(t *testing.T) {
	repository := initRepository(t)
	runGit(t, repository, "branch", "finished")
	runGit(t, repository, "merge", "--no-ff", "finished", "-m", "merge finished")
	result, err := Create(repository, "finished", "HEAD", t.TempDir(), time.Now())
	if err != nil || !result.Skipped || result.Path != "" {
		t.Fatalf("merged branch result = %#v, %v; want skipped", result, err)
	}
}

func TestCreateRejectsMissingBranch(t *testing.T) {
	repository := initRepository(t)
	if _, err := Create(repository, "missing", "HEAD", t.TempDir(), time.Now()); err == nil {
		t.Fatal("expected missing branch to fail")
	}
}

func initRepository(t *testing.T) string {
	t.Helper()
	repository := t.TempDir()
	runGit(t, repository, "init", "-q", "-b", "main")
	runGit(t, repository, "config", "user.name", "Test")
	runGit(t, repository, "config", "user.email", "test@example.com")
	runGit(t, repository, "commit", "--allow-empty", "-qm", "initial")
	return repository
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, output)
	}
}
