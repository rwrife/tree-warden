package discovery

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRepositoriesFindsOutermostGitWorkingDirectories(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first")
	nested := filepath.Join(first, "nested")
	second := filepath.Join(root, "second")
	for _, path := range []string{first, nested, second} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, marker := range []string{filepath.Join(first, ".git"), filepath.Join(nested, ".git"), filepath.Join(second, ".git")} {
		if err := os.Mkdir(marker, 0755); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Repositories(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{first, second}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Repositories = %q, want %q", got, want)
	}
}

func TestRepositoriesAcceptsGitFileAndRepositoryRoot(t *testing.T) {
	root := t.TempDir()
	marker := filepath.Join(root, ".git")
	if err := os.WriteFile(marker, []byte("gitdir: ../.git/worktrees/repo"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Repositories(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{root}) {
		t.Fatalf("Repositories = %q, want [%q]", got, root)
	}
}

func TestRepositoriesReportsMissingRoot(t *testing.T) {
	if _, err := Repositories(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected an error for a missing root")
	}
}
