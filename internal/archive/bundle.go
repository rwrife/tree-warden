package archive

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Result struct {
	Path    string
	Skipped bool
}

// Create bundles a branch unless its tip is already reachable from mainHead.
func Create(repository, branch, mainHead, directory string, now time.Time) (Result, error) {
	if branch == "" {
		return Result{}, fmt.Errorf("cannot archive a worktree without a branch")
	}
	branchRef := "refs/heads/" + branch
	if mainHead != "" {
		cmd := exec.Command("git", "-C", repository, "merge-base", "--is-ancestor", branchRef, mainHead)
		if err := cmd.Run(); err == nil {
			return Result{Skipped: true}, nil
		} else if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 1 {
			return Result{}, fmt.Errorf("check whether %q is merged: %w", branch, err)
		}
	}
	if directory == "" {
		directory = ".treewarden-archives"
	}
	if !filepath.IsAbs(directory) {
		directory = filepath.Join(repository, directory)
	}
	directory, err := filepath.Abs(directory)
	if err != nil {
		return Result{}, fmt.Errorf("resolve archive directory: %w", err)
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return Result{}, fmt.Errorf("create archive directory: %w", err)
	}
	name := safeName(filepath.Base(filepath.Clean(repository))) + "-" + safeName(branch) + "-" + now.UTC().Format("20060102T150405Z") + ".bundle"
	path := filepath.Join(directory, name)
	if _, err := os.Stat(path); err == nil {
		return Result{}, fmt.Errorf("archive already exists: %q", path)
	} else if !os.IsNotExist(err) {
		return Result{}, fmt.Errorf("check archive path %q: %w", path, err)
	}
	cmd := exec.Command("git", "-C", repository, "bundle", "create", path, branchRef)
	if output, err := cmd.CombinedOutput(); err != nil {
		if cleanupErr := os.Remove(path); cleanupErr != nil && !os.IsNotExist(cleanupErr) {
			err = errors.Join(err, fmt.Errorf("remove incomplete bundle %q: %w", path, cleanupErr))
		}
		return Result{}, fmt.Errorf("create bundle for %q: %w: %s", branch, err, strings.TrimSpace(string(output)))
	}
	return Result{Path: path}, nil
}

func safeName(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-.")
}
