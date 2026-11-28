// Package sessions builds the list hop shows: saved and running tmux
// sessions merged, ordered and coloured.
package sessions

import (
	"fmt"
	"slices"
	"time"

	"github.com/ize-302/hop/internal/config"
	"github.com/ize-302/hop/internal/tmux"
)

// ANSI colour codes, the same ones the bash version used.
const (
	green  = "\033[1;32m" // bold green: someone is attached
	gray   = "\033[37m"   // light gray: nobody is attached
	yellow = "\033[33m"   // the ★ for saved sessions
	dim    = "\033[90m"   // the "(saved)" note
	reset  = "\033[0m"
)

// Entry is one line of the picker.
type Entry struct {
	Name    string // the real session name
	Display string // the coloured text shown in fzf
}

// Build returns the picker lines in this order:
//
//  1. the session this client is in (or, outside tmux, the first
//     attached one), so it sits at the top
//  2. the other running sessions that aren't saved, newest first
//  3. the saved sessions, in sessions.toml order, running or not
func Build(saved []config.Session, running []tmux.Session, current string, now time.Time) []Entry {
	byName := make(map[string]tmux.Session, len(running))
	for _, s := range running {
		byName[s.Name] = s
	}

	pinned := current
	if pinned == "" {
		for _, s := range running {
			if s.Attached {
				pinned = s.Name
				break
			}
		}
	}

	savedNames := make(map[string]bool, len(saved))
	var savedEntries []Entry
	for _, s := range saved {
		savedNames[s.Name] = true
		if r, ok := byName[s.Name]; ok {
			savedEntries = append(savedEntries, Entry{s.Name, yellow + "★ " + reset + runningText(r, current, now)})
		} else {
			savedEntries = append(savedEntries, Entry{s.Name, yellow + "★ " + reset + gray + s.Name + " " + dim + "· (saved)" + reset})
		}
	}

	var others []tmux.Session
	for _, r := range running {
		if !savedNames[r.Name] {
			others = append(others, r)
		}
	}
	// Newest first. Stable, so sessions made in the same second keep tmux's order.
	slices.SortStableFunc(others, func(a, b tmux.Session) int {
		return b.Created.Compare(a.Created)
	})
	otherEntries := make([]Entry, 0, len(others))
	for _, r := range others {
		otherEntries = append(otherEntries, Entry{r.Name, runningText(r, current, now)})
	}

	var top, rest []Entry
	for _, e := range slices.Concat(otherEntries, savedEntries) {
		if e.Name == pinned && top == nil {
			top = []Entry{e}
		} else {
			rest = append(rest, e)
		}
	}
	return append(top, rest...)
}

// runningText is "name · 5m ago", green if attached, with " *" if it's
// the session this client is in.
func runningText(s tmux.Session, current string, now time.Time) string {
	color := gray
	if s.Attached {
		color = green
	}
	mark := ""
	if s.Name == current {
		mark = " *"
	}
	return color + s.Name + " · " + TimeAgo(s.Created, now) + mark + reset
}

// TimeAgo is "42s ago", "5m ago" or "2h 3m ago" within a day, and the
// full local date and time after that.
func TimeAgo(t, now time.Time) string {
	secs := int(now.Sub(t).Seconds())
	switch {
	case secs >= 24*60*60:
		return t.Local().Format("2006-01-02 15:04:05")
	case secs < 60:
		return fmt.Sprintf("%ds ago", secs)
	case secs < 60*60:
		return fmt.Sprintf("%dm ago", secs/60)
	default:
		return fmt.Sprintf("%dh %dm ago", secs/3600, secs%3600/60)
	}
}
