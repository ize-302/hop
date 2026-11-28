// Package prompt asks yes/no questions and for text, in the terminal.
// It replaces the gum command the bash version used.
package prompt

import (
	"errors"

	"github.com/charmbracelet/huh"
)

// Confirm asks a yes/no question. "Yes" is picked to start with, as
// gum did. Pressing Esc or Ctrl+C counts as no.
func Confirm(question string) (bool, error) {
	yes := true
	err := huh.NewConfirm().Title(question).Value(&yes).Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return false, nil
	}
	return yes, err
}

// Input asks for a line of text, starting with value filled in.
// Pressing Esc or Ctrl+C returns "".
func Input(placeholder, value string) (string, error) {
	text := value
	err := huh.NewInput().Placeholder(placeholder).Value(&text).Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return "", nil
	}
	return text, err
}
