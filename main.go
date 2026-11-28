// hop is a tmux session picker. Run it with no arguments to open the
// list. The other flags are what fzf's key bindings call back into.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ize-302/hop/internal/config"
	"github.com/ize-302/hop/internal/names"
	"github.com/ize-302/hop/internal/picker"
	"github.com/ize-302/hop/internal/prompt"
	"github.com/ize-302/hop/internal/sessions"
	"github.com/ize-302/hop/internal/tmux"
)

//go:embed VERSION
var version string

const usage = `hop - a tmux session picker

Usage:
  hop                  open the session list
  hop --version        print the version

Used by the list's key bindings:
  hop --list           print the list as fzf reads it
  hop --new            make a new session and switch to it
  hop --rename NAME    rename a session
  hop --kill NAME      kill a session
  hop --detach NAME    detach the clients of a session

Used by a tmux hook (see the README):
  hop --auto-name NAME give a session tmux numbered (0, 1, ...) a random name
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "hop:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return pick()
	}
	// fzf passes the name as one argument, but joining keeps `hop --kill my session` working too
	name := strings.Join(args[1:], " ")

	switch args[0] {
	case "--list":
		entries, _, err := list()
		if err != nil {
			return err
		}
		fmt.Print(picker.Lines(entries))
		return nil
	case "--new":
		return create()
	case "--rename":
		return rename(name)
	case "--kill":
		return kill(name)
	case "--detach":
		return detach(name)
	case "--auto-name":
		return autoName(name)
	case "--version", "-v":
		fmt.Println("hop", strings.TrimSpace(version))
		return nil
	case "--help", "-h":
		fmt.Print(usage)
		return nil
	default:
		return fmt.Errorf("unknown option %q (see hop --help)", args[0])
	}
}

// list builds the picker lines from sessions.toml and tmux.
func list() ([]sessions.Entry, []config.Session, error) {
	path, err := config.DefaultPath()
	if err != nil {
		return nil, nil, err
	}
	saved, err := config.Load(path)
	if err != nil {
		return nil, nil, err
	}
	running, err := tmux.List()
	if err != nil {
		return nil, nil, err
	}
	return sessions.Build(saved, running, tmux.Current(), time.Now()), saved, nil
}

func pick() error {
	entries, saved, err := list()
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	name, err := picker.Pick(self, entries)
	if err != nil || name == "" {
		return err
	}
	return switchTo(name, saved)
}

// switchTo goes to the session, first creating it if it's a saved one
// that isn't running yet.
func switchTo(name string, saved []config.Session) error {
	if !tmux.Exists(name) {
		s, ok := config.Find(saved, name)
		if !ok {
			return fmt.Errorf("no session called %q", name)
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		if err := tmux.New(name, config.ExpandHome(s.Path, home)); err != nil {
			return err
		}
		if s.StartupCommand != "" {
			if err := tmux.SendKeys(name, s.StartupCommand); err != nil {
				return err
			}
		}
	}
	return tmux.SwitchTo(name)
}

func create() error {
	name, err := prompt.Input("Session name", names.Unused(tmux.Exists))
	if err != nil || name == "" {
		return err
	}
	if err := tmux.New(name, ""); err != nil {
		return err
	}
	return tmux.SwitchTo(name)
}

// autoName renames a session tmux named with a number to a random name.
// Sessions you named yourself are left alone. tmux's session-created
// hook calls it for every new session.
func autoName(name string) error {
	if !names.IsDefault(name) {
		return nil
	}
	return tmux.Rename(name, names.Unused(tmux.Exists))
}

func rename(name string) error {
	if name == "" {
		return errors.New("--rename needs a session name")
	}
	newName, err := prompt.Input("New name", name)
	if err != nil || newName == "" || newName == name {
		return err
	}
	return tmux.Rename(name, newName)
}

func kill(name string) error {
	if name == "" {
		return errors.New("--kill needs a session name")
	}
	ok, err := prompt.Confirm(fmt.Sprintf("Kill session '%s'?", name))
	if err != nil || !ok {
		return err
	}
	return tmux.Kill(name)
}

func detach(name string) error {
	if name == "" {
		return errors.New("--detach needs a session name")
	}
	ok, err := prompt.Confirm(fmt.Sprintf("Detach session '%s'?", name))
	if err != nil || !ok {
		return err
	}
	return tmux.Detach(name)
}
