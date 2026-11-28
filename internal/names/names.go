// Package names makes random session names like "brave-otter".
package names

import (
	_ "embed"
	"math/rand/v2"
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

func pick(list []string) string {
	return list[rand.IntN(len(list))]
}

// words splits a file into its non-empty lines.
func words(file string) []string {
	return strings.Fields(file)
}
