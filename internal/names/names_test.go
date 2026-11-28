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

func TestRandomShape(t *testing.T) {
	shape := regexp.MustCompile(`^[^\s-]+-[^\s-]+$`)
	for range 50 {
		if name := Random(); !shape.MatchString(name) {
			t.Fatalf("Random() = %q, want adjective-noun", name)
		}
	}
}
