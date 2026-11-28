// Package names makes random session names like "brave-otter".
package names

import (
	_ "embed"
	"math/rand/v2"
	"strconv"
	"strings"
)

// The word lists are built into the binary, so hop needs no data folder.
var (
	//go:embed adjectives.txt
	adjectivesFile string
	//go:embed nouns.txt
	nounsFile string

	adjectives = words(adjectivesFile)
	nouns      = words(nounsFile)
)

// Random returns "adjective-noun".
func Random() string {
	return pick(adjectives) + "-" + pick(nouns)
}

// Unused returns a random name that taken says isn't in use yet. After
// a few clashes it adds a number, so it always returns.
func Unused(taken func(string) bool) string {
	for range 10 {
		if name := Random(); !taken(name) {
			return name
		}
	}
	base := Random()
	for i := 2; ; i++ {
		if name := base + "-" + strconv.Itoa(i); !taken(name) {
			return name
		}
	}
}

// IsDefault reports whether tmux picked this name itself. When you run
// plain `tmux` or `tmux new`, tmux names the session 0, 1, 2 and so on.
func IsDefault(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func pick(list []string) string {
	return list[rand.IntN(len(list))]
}

// words splits a file into its non-empty lines.
func words(file string) []string {
	return strings.Fields(file)
}
