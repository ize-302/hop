package picker

import (
	"slices"
	"testing"

	"github.com/ize-302/hop/internal/sessions"
)

func TestLines(t *testing.T) {
	got := Lines([]sessions.Entry{
		{Name: "", Display: "── spawned ──"},
		{Name: "work", Display: "work · 5m ago"},
		{Name: "a · b", Display: "★ a · b · (saved)"},
	})
	want := "\x1f\x1f── spawned ──\nwork\x1fwork · 5m ago\x1f\na · b\x1f★ a · b · (saved)\x1f\n"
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
	if !slices.Contains(args, skipHeader) {
		t.Errorf("missing skipHeader binding in %q", args)
	}
}
