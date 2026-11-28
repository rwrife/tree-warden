package forest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rwrife/tree-warden/internal/model"
)

func TestScanCollectsManyRepositoriesAndCountsVerdicts(t *testing.T) {
	root := t.TempDir()
	const repositoryCount = 20
	for i := 0; i < repositoryCount; i++ {
		initRepository(t, filepath.Join(root, fmt.Sprintf("repo-%02d", i)))
	}
	snapshot, err := Scan(root, time.Now(), model.Thresholds{Idle: 7 * 24 * time.Hour, Abandon: 30 * 24 * time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Repositories) != repositoryCount || len(snapshot.Worktrees) != repositoryCount {
		t.Fatalf("Scan found %d repositories and %d worktrees, want %d", len(snapshot.Repositories), len(snapshot.Worktrees), repositoryCount)
	}
	if snapshot.Counts[model.Fresh] != repositoryCount {
		t.Fatalf("fresh count = %d, want %d", snapshot.Counts[model.Fresh], repositoryCount)
	}
	for _, wt := range snapshot.Worktrees {
		if wt.Repository == "" || !strings.HasPrefix(filepath.Clean(wt.Path), filepath.Clean(wt.Repository)) {
			t.Errorf("worktree lacks its owning repository: %#v", wt)
		}
	}
}

func TestScanReturnsRepositoryErrorsInsteadOfPartialSnapshot(t *testing.T) {
	root := t.TempDir()
	badRepository := filepath.Join(root, "broken")
	if err := os.MkdirAll(filepath.Join(badRepository, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if snapshot, err := Scan(root, time.Now(), model.Thresholds{Idle: time.Hour, Abandon: 2 * time.Hour}); err == nil || snapshot.Worktrees != nil {
		t.Fatalf("Scan = %#v, %v; want an error and no partial snapshot", snapshot, err)
	}
}

func TestScanRejectsRootWithoutRepositories(t *testing.T) {
	if _, err := Scan(t.TempDir(), time.Now(), model.Thresholds{Idle: time.Hour, Abandon: 2 * time.Hour}); err == nil {
		t.Fatal("expected error for root without repositories")
	}
}

func initRepository(t *testing.T, path string) {
	t.Helper()
	if err := exec.Command("git", "init", "-q", path).Run(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "-C", path, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "initial")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit in %q: %v: %s", path, err, out)
	}
}
