package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sessions.toml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadKeepsFileOrder(t *testing.T) {
	path := writeFile(t, `
[[session]]
name = "🏡 home"
path = "/home"
startup_command = "ls -la"

[[session]]
name = "work"
path = "~/work"

[[session]]
path = "/no/name/so/skipped"
`)
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []Session{
		{Name: "🏡 home", Path: "/home", StartupCommand: "ls -la"},
		{Name: "work", Path: "~/work"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d sessions, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("session %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	got, err := Load(filepath.Join(t.TempDir(), "nope.toml"))
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v; want no sessions and no error", got, err)
	}
}

func TestLoadEmptyFile(t *testing.T) {
	got, err := Load(writeFile(t, ""))
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v; want no sessions and no error", got, err)
	}
}

func TestLoadBadTOML(t *testing.T) {
	if _, err := Load(writeFile(t, "[[session]\nname = ")); err == nil {
		t.Fatal("want an error for broken TOML")
	}
}

func TestFind(t *testing.T) {
	sessions := []Session{{Name: "work"}, {Name: "workshop"}}
	if s, ok := Find(sessions, "work"); !ok || s.Name != "work" {
		t.Errorf("Find(work) = %+v, %v", s, ok)
	}
	if _, ok := Find(sessions, "wor"); ok {
		t.Error("Find must match the whole name, not a prefix")
	}
}

func TestExpandHome(t *testing.T) {
	tests := map[string]string{
		"~":           "/home/me",
		"~/work":      "/home/me/work",
		"/abs/path":   "/abs/path",
		"~other/path": "~other/path",
		"":            "",
	}
	for in, want := range tests {
		if got := ExpandHome(in, "/home/me"); got != want {
			t.Errorf("ExpandHome(%q) = %q, want %q", in, got, want)
		}
	}
}
