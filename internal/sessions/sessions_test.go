package sessions

import (
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/ize-302/hop/internal/config"
	"github.com/ize-302/hop/internal/tmux"
)

var now = time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)

func ago(d time.Duration) time.Time { return now.Add(-d) }

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string { return ansi.ReplaceAllString(s, "") }

func names(entries []Entry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Name)
	}
	return out
}

func TestBuildOrder(t *testing.T) {
	saved := []config.Session{{Name: "notes"}, {Name: "files"}, {Name: "personal"}}
	running := []tmux.Session{
		{Name: "old", Created: ago(3 * time.Hour)},
		{Name: "personal", Created: ago(2 * time.Hour)},
		{Name: "new", Created: ago(5 * time.Minute)},
		{Name: "notes", Created: ago(time.Hour)},
	}

	got := names(Build(saved, running, "personal", now))
	// spawned header + unsaved running newest first, then saved header + saved with current pinned inside saved
	want := []string{"", "new", "old", "", "personal", "notes", "files"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestBuildPinsFirstAttachedOutsideTmux(t *testing.T) {
	running := []tmux.Session{
		{Name: "a", Created: ago(time.Minute)},
		{Name: "b", Created: ago(time.Hour), Attached: true},
		{Name: "c", Created: ago(2 * time.Hour), Attached: true},
	}
	got := names(Build(nil, running, "", now))
	want := []string{"", "b", "a", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestBuildNothingPinned(t *testing.T) {
	running := []tmux.Session{
		{Name: "older", Created: ago(time.Hour)},
		{Name: "newer", Created: ago(time.Minute)},
	}
	got := names(Build(nil, running, "", now))
	want := []string{"", "newer", "older"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestBuildSavedOnlyOmitsSpawnedHeader(t *testing.T) {
	saved := []config.Session{{Name: "notes"}, {Name: "files"}}
	got := names(Build(saved, nil, "", now))
	want := []string{"", "notes", "files"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestBuildDisplayText(t *testing.T) {
	saved := []config.Session{{Name: "notes"}, {Name: "files"}}
	running := []tmux.Session{
		{Name: "main", Created: ago(5 * time.Minute), Attached: true},
		{Name: "notes", Created: ago(time.Hour)},
		{Name: "work", Created: ago(45 * time.Minute)},
	}
	entries := Build(saved, running, "main", now)

	want := []struct {
		name    string
		display string
	}{
		{"", "── spawned ──────────────────────"},
		{"main", "main · 5m ago *"},
		{"work", "work · 45m ago"},
		{"", "── saved ────────────────────────"},
		{"notes", "★ notes · 1h 0m ago"},
		{"files", "★ files · (saved)"},
	}
	if len(entries) != len(want) {
		t.Fatalf("len(entries) = %d, want %d", len(entries), len(want))
	}
	for i, e := range entries {
		if e.Name != want[i].name {
			t.Errorf("entry[%d].Name = %q, want %q", i, e.Name, want[i].name)
		}
		if got := plain(e.Display); got != want[i].display {
			t.Errorf("entry[%d].Display = %q, want %q", i, got, want[i].display)
		}
	}

	colors := map[string]string{"main": green, "work": gray}
	for _, e := range entries {
		if c, ok := colors[e.Name]; ok && e.Display[:len(c)] != c {
			t.Errorf("%s should start with colour %q: %q", e.Name, c, e.Display)
		}
	}
}

func TestTimeAgo(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "0s ago"},
		{42 * time.Second, "42s ago"},
		{60 * time.Second, "1m ago"},
		{59 * time.Minute, "59m ago"},
		{2*time.Hour + 3*time.Minute, "2h 3m ago"},
		{24*time.Hour - time.Second, "23h 59m ago"},
	}
	for _, tt := range tests {
		if got := TimeAgo(ago(tt.d), now); got != tt.want {
			t.Errorf("TimeAgo(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}

	old := ago(48 * time.Hour)
	if got, want := TimeAgo(old, now), old.Local().Format("2006-01-02 15:04:05"); got != want {
		t.Errorf("TimeAgo(48h) = %q, want %q", got, want)
	}
}
