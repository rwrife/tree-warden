package persona

import (
	"testing"

	"github.com/rwrife/tree-warden/internal/model"
)

func TestParse(t *testing.T) {
	if got, err := Parse(""); err != nil || got != Warden {
		t.Fatalf("default persona = %q, %v", got, err)
	}
	for _, want := range Names() {
		if got, err := Parse(string(want)); err != nil || got != want {
			t.Errorf("Parse(%q) = %q, %v", want, got, err)
		}
	}
	if _, err := Parse("unknown"); err == nil {
		t.Fatal("Parse accepted an unknown persona")
	}
}

func TestEveryPersonaHasDistinctDisplayStrings(t *testing.T) {
	for _, verdict := range []model.Verdict{model.Fresh, model.Idling, model.Abandoned, model.Unknown} {
		seen := make(map[string]bool)
		for _, voice := range Names() {
			line := voice.ForVerdict(verdict)
			if line == "" || seen[line] {
				t.Errorf("persona %q has missing or repeated %q line for %q", voice, line, verdict)
			}
			seen[line] = true
		}
	}
	for _, voice := range Names() {
		if voice.Empty() == "" {
			t.Errorf("persona %q has no empty-state line", voice)
		}
	}
}
