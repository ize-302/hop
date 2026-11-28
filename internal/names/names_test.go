package names

import (
	"regexp"
	"testing"
)

func TestWordListsLoaded(t *testing.T) {
	if len(adjectives) < 100 || len(nouns) < 100 {
		t.Fatalf("word lists look empty: %d adjectives, %d nouns", len(adjectives), len(nouns))
	}
}

func TestIsDefault(t *testing.T) {
	tests := map[string]bool{
		"0":           true,
		"12":          true,
		"":            false,
		"work":        false,
		"2a":          false,
		"brave-otter": false,
		"-1":          false,
		"١٢":          false, // Arabic-Indic digits: tmux never makes these
	}
	for name, want := range tests {
		if got := IsDefault(name); got != want {
			t.Errorf("IsDefault(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestUnusedSkipsTakenNames(t *testing.T) {
	seen := map[string]bool{}
	name := Unused(func(n string) bool {
		if len(seen) < 3 {
			seen[n] = true
			return true
		}
		return seen[n]
	})
	if seen[name] {
		t.Errorf("Unused returned %q, which was taken", name)
	}
}

func TestUnusedWhenEveryRandomNameIsTaken(t *testing.T) {
	// Only names with a number on the end are free
	name := Unused(func(n string) bool {
		return !regexp.MustCompile(`-\d+$`).MatchString(n)
	})
	if !regexp.MustCompile(`^[^\s-]+-[^\s-]+-2$`).MatchString(name) {
		t.Errorf("Unused = %q, want adjective-noun-2", name)
	}
}

func TestRandomShape(t *testing.T) {
	shape := regexp.MustCompile(`^[^\s-]+-[^\s-]+$`)
	for range 50 {
		if name := Random(); !shape.MatchString(name) {
			t.Fatalf("Random() = %q, want adjective-noun", name)
		}
	}
}
