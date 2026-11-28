package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"default", nil, 0, "warden reporting for duty"},
		{"version", []string{"--version"}, 0, "tree-warden " + version},
		{"short version", []string{"-v"}, 0, "tree-warden " + version},
		{"bad flag", []string{"--unknown"}, 2, ""},
		{"bad argument", []string{"unknown"}, 2, ""},
		{"bad list argument", []string{"list", "--unknown"}, 2, ""},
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
	out.Reset()
	errOut.Reset()
	if code := runList(t.TempDir(), &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("non-repository: exit %d, error %q", code, errOut.String())
	}
}
