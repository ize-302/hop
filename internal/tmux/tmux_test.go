package tmux

import (
	"testing"
	"time"
)

func TestParseList(t *testing.T) {
	out := "work\t1700000000\t1\n🏡 home\t1700000100\t0\n\nbroken line\nodd\tname\t1700000200\t2\n"
	got := parseList(out)
	want := []Session{
		{Name: "work", Created: time.Unix(1700000000, 0), Attached: true},
		{Name: "🏡 home", Created: time.Unix(1700000100, 0), Attached: false},
		{Name: "odd\tname", Created: time.Unix(1700000200, 0), Attached: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d sessions, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Name != want[i].Name || !got[i].Created.Equal(want[i].Created) || got[i].Attached != want[i].Attached {
			t.Errorf("session %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
