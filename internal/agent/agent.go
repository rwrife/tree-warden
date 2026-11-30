package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const Unknown = "unknown"

// Detect uses a worktree marker when present, then falls back to branch naming.
func Detect(branch, worktreePath string) (string, error) {
	if worktreePath != "" {
		data, err := os.ReadFile(filepath.Join(worktreePath, ".agent"))
		if err == nil {
			label := strings.TrimSpace(string(data))
			if label == "" || strings.ContainsAny(label, "\r\n") || strings.IndexFunc(label, unicode.IsControl) >= 0 {
				return "", fmt.Errorf("invalid .agent marker in %q", worktreePath)
			}
			return label, nil
		}
		if !os.IsNotExist(err) {
			return "", fmt.Errorf("read .agent marker in %q: %w", worktreePath, err)
		}
	}
	return FromBranch(branch), nil
}

func FromBranch(branch string) string {
	branch = strings.ToLower(branch)
	switch {
	case strings.HasPrefix(branch, "cursor/"):
		return "cursor"
	case strings.HasPrefix(branch, "claude/"):
		return "claude"
	case strings.HasPrefix(branch, "codex/"):
		return "codex"
	case strings.HasPrefix(branch, "aider-"):
		return "aider"
	default:
		return Unknown
	}
}
