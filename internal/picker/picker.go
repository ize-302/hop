// Package picker shows the session list in fzf.
package picker

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/ize-302/hop/internal/sessions"
)

const header = "[enter: switch, C-n: new, C-r: rename, C-d: detach, C-x: kill]"

// Lines turns entries into fzf input. Each line is "name<TAB>display".
// fzf only shows the display part (--with-nth 2..), but passes the real
// name back as {1}, so hop never has to pick the name out of the
// coloured text.
func Lines(entries []sessions.Entry) string {
	var b strings.Builder
	for _, e := range entries {
		b.WriteString(e.Name)
		b.WriteByte('\t')
		b.WriteString(e.Display)
		b.WriteByte('\n')
	}
	return b.String()
}

// Args are the fzf flags. self is the path to the hop binary: the key
// bindings run it again as `hop --kill <name>` and so on, then reload
// the list with `hop --list`.
func Args(self string) []string {
	hop := shellQuote(self)
	reload := "+reload(" + hop + " --list)"
	return []string{
		"--ansi",
		"--delimiter", "\t",
		"--with-nth", "2..",
		"--header", header,
		"--bind", "ctrl-d:execute(" + hop + " --detach {1})" + reload,
		"--bind", "ctrl-n:execute(" + hop + " --new)" + reload,
		"--bind", "ctrl-r:execute(" + hop + " --rename {1})" + reload,
		"--bind", "ctrl-x:execute(" + hop + " --kill {1})" + reload,
		"--bind", "enter:accept",
		"--bind", "tab:down",
		"--bind", "shift-tab:up",
		"--cycle",
		"--reverse",
	}
}

// Pick shows the entries in fzf and returns the chosen session's name,
// or "" if you quit with Esc.
func Pick(self string, entries []sessions.Entry) (string, error) {
	cmd := exec.Command("fzf", Args(self)...)
	cmd.Stdin = strings.NewReader(Lines(entries))
	cmd.Stderr = os.Stderr // fzf draws its screen on stderr
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		// 1: nothing matched, 130: Esc or Ctrl+C
		if errors.As(err, &exitErr) && (exitErr.ExitCode() == 1 || exitErr.ExitCode() == 130) {
			return "", nil
		}
		return "", fmt.Errorf("running fzf: %w", err)
	}

	line := strings.TrimRight(out.String(), "\n")
	name, _, _ := strings.Cut(line, "\t")
	return name, nil
}

// shellQuote wraps s in single quotes for the shell fzf runs bindings in.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
