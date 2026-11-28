package picker

import (
	"slices"
	"testing"

	"github.com/ize-302/hop/internal/sessions"
)

func TestLines(t *testing.T) {
	got := Lines([]sessions.Entry{
		{Name: "work", Display: "work · 5m ago"},
		{Name: "a · b", Display: "★ a · b · (saved)"},
	})
	want := "work\twork · 5m ago\na · b\t★ a · b · (saved)\n"
	if got != want {
		t.Errorf("Lines = %q, want %q", got, want)
	}
}

func TestArgsQuoteThePath(t *testing.T) {
	args := Args("/opt/my apps/it's/hop")
	want := `ctrl-x:execute('/opt/my apps/it'\''s/hop' --kill {1})+reload('/opt/my apps/it'\''s/hop' --list)`
	if !slices.Contains(args, want) {
		t.Errorf("no binding %q in %q", want, args)
	}
}
