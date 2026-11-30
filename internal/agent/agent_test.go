package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFromBranch(t *testing.T) {
	for _, tc := range []struct{ branch, want string }{
		{"cursor/feature", "cursor"},
		{"claude/task", "claude"},
		{"codex/feature", "codex"},
		{"aider-work", "aider"},
		{"main", Unknown},
	} {
		if got := FromBranch(tc.branch); got != tc.want {
			t.Errorf("FromBranch(%q) = %q, want %q", tc.branch, got, tc.want)
		}
	}
}

func TestDetectMarkerOverridesBranchAndTrimsWhitespace(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".agent"), []byte("  local-agent  \n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Detect("cursor/feature", root)
	if err != nil || got != "local-agent" {
		t.Fatalf("Detect = %q, %v; want local-agent", got, err)
	}
}

func TestDetectRejectsEmptyOrMultilineMarker(t *testing.T) {
	for _, value := range []string{" \n", "first\nsecond", "agent\tname"} {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, ".agent"), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Detect("codex/work", root); err == nil {
			t.Errorf("Detect accepted marker %q", value)
		}
	}
}
