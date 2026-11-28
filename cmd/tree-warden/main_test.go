package main

import (
	"bytes"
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
