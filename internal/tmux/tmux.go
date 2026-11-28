// Package tmux runs the tmux commands hop needs.
//
// Every target uses "=name", which tells tmux to match the session name
// exactly. A plain "-t work" would also match a session called "workshop".
package tmux

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Session is one running tmux session.
type Session struct {
	Name     string
	Created  time.Time
	Attached bool // at least one client is attached
}

// listFormat asks tmux for exactly the fields hop needs, tab-separated.
const listFormat = "#{session_name}\t#{session_created}\t#{session_attached}"

// List returns the running sessions in the order tmux reports them.
// No tmux server running means no sessions, not an error.
func List() ([]Session, error) {
	out, err := exec.Command("tmux", "list-sessions", "-F", listFormat).Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			// tmux exits 1 when no server is running
			return nil, nil
		}
		return nil, fmt.Errorf("running tmux: %w", err)
	}
	return parseList(string(out)), nil
}

// parseList reads the output of `tmux list-sessions -F listFormat`.
func parseList(out string) []Session {
	var sessions []Session
	for line := range strings.SplitSeq(out, "\n") {
		if line == "" {
			continue
		}
		// Split from the right, so a tab in a session name can't shift the fields
		attachedAt := strings.LastIndex(line, "\t")
		if attachedAt < 0 {
			continue
		}
		createdAt := strings.LastIndex(line[:attachedAt], "\t")
		if createdAt < 0 {
			continue
		}
		created, err := strconv.ParseInt(line[createdAt+1:attachedAt], 10, 64)
		if err != nil {
			continue
		}
		clients, _ := strconv.Atoi(line[attachedAt+1:])
		sessions = append(sessions, Session{
			Name:     line[:createdAt],
			Created:  time.Unix(created, 0),
			Attached: clients > 0,
		})
	}
	return sessions
}

// InsideTmux reports whether hop is running inside a tmux client.
func InsideTmux() bool {
	return os.Getenv("TMUX") != ""
}

// Current returns the session of the client hop is running in, or "".
func Current() string {
	if !InsideTmux() {
		return ""
	}
	out, err := exec.Command("tmux", "display-message", "-p", "#S").Output()
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(out), "\n")
}

// Exists reports whether a session called exactly name is running.
func Exists(name string) bool {
	return exec.Command("tmux", "has-session", "-t", exact(name)).Run() == nil
}

// New starts a detached session. An empty dir uses tmux's default.
func New(name, dir string) error {
	args := []string{"new-session", "-d", "-s", name}
	if dir != "" {
		args = append(args, "-c", dir)
	}
	return run(args...)
}

// SendKeys types keys into the session's active pane and presses Enter.
func SendKeys(name, keys string) error {
	// A pane target needs the trailing ":", or "=name" isn't understood
	return run("send-keys", "-t", exact(name)+":", keys, "Enter")
}

// Rename renames a session.
func Rename(oldName, newName string) error {
	return run("rename-session", "-t", exact(oldName), newName)
}

// Kill ends a session.
func Kill(name string) error {
	return run("kill-session", "-t", exact(name))
}

// Detach detaches every client attached to the session.
func Detach(name string) error {
	return run("detach-client", "-s", exact(name))
}

// SwitchTo moves this client to the session. Outside tmux it attaches
// to it in this terminal, and returns when you detach.
func SwitchTo(name string) error {
	if InsideTmux() {
		return run("switch-client", "-t", exact(name))
	}
	cmd := exec.Command("tmux", "attach-session", "-t", exact(name))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func exact(name string) string {
	return "=" + name
}

// run runs tmux and puts tmux's own message in the error if it fails.
func run(args ...string) error {
	out, err := exec.Command("tmux", args...).CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("tmux %s: %s", args[0], msg)
		}
		return fmt.Errorf("tmux %s: %w", args[0], err)
	}
	return nil
}
