// Package config reads the saved session templates from sessions.toml.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Session is one [[session]] entry in sessions.toml.
type Session struct {
	Name           string `toml:"name"`
	Path           string `toml:"path"`
	StartupCommand string `toml:"startup_command"`
}

// file is the shape of the whole TOML file.
type file struct {
	Sessions []Session `toml:"session"`
}

// Dir is where hop keeps its config: ~/.config/hop.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "hop"), nil
}

// DefaultPath is ~/.config/hop/sessions.toml.
func DefaultPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sessions.toml"), nil
}

// Load reads the saved sessions from path, in the order they appear in
// the file. A missing or empty file means no saved sessions, not an error.
// Entries without a name are skipped.
func Load(path string) ([]Session, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var f file
	if err := toml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	sessions := make([]Session, 0, len(f.Sessions))
	for _, s := range f.Sessions {
		if s.Name == "" {
			continue
		}
		sessions = append(sessions, s)
	}
	return sessions, nil
}

// Find returns the saved session called name, if there is one.
func Find(sessions []Session, name string) (Session, bool) {
	for _, s := range sessions {
		if s.Name == name {
			return s, true
		}
	}
	return Session{}, false
}

// ExpandHome turns a leading "~" or "~/" into the home directory.
func ExpandHome(path, home string) string {
	if path == "~" {
		return home
	}
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(home, rest)
	}
	return path
}
