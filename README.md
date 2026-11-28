# 🐰hop

A fast, intuitive tmux session manager for the terminal.

Inspired by [sesh](https://github.com/joshmedeski/sesh) - Another excellent tmux session manager

## Why hop?

Managing tmux sessions can be tedious. You forget session names, lose track of what's running where, and constantly type out `tmux attach -t <session>`. 

**hop** solves this by providing:

- A visual, fuzzy-searchable list of all your tmux sessions
- Saved session templates that auto-create with the right directory and startup command
- Quick keyboard shortcuts for common actions (create, rename, kill, detach)
- Smart prioritization with clear visual distinction between attached and detached sessions
- Fast startup: a single Go binary

Instead of remembering session names and typing commands, just run `hop` and press Enter.

## Features

- **Fuzzy search** - Quickly find sessions by typing
- **Saved sessions** - Define session templates in TOML with name, path, and startup command
- **Smart prioritization** - Current client's session appears first, attached sessions highlighted
- **Single binary** - Written in Go, no scripts or data files to install
- **Keyboard-driven** - All actions accessible via shortcuts

## Requirements

- **tmux**
- **fzf** - Fuzzy finder for the session list
- **Go 1.24+** - Only to build hop

### Installing dependencies

**Arch Linux:**
```bash
sudo pacman -S tmux fzf go
```

**macOS (Homebrew):**
```bash
brew install tmux fzf go
```

**Ubuntu/Debian:**
```bash
sudo apt install tmux fzf golang
# If your release's golang is older than 1.24, get Go from https://go.dev/dl/
```

## Installation

### Option 1: Using the install script (recommended)

1. Clone or download this repository:
   ```bash
   git clone https://github.com/ize-302/hop.git
   cd hop
   ```

2. Run the install script:
   ```bash
   ./install
   ```

   This builds hop, installs it to `/usr/local/bin`, and creates a default `sessions.toml` configuration file in `~/.config/hop/` if it doesn't exist.

3. Run it:
   ```bash
   hop
   ```

### Option 2: go install

```bash
go install github.com/ize-302/hop@latest
```

This puts `hop` in `$(go env GOPATH)/bin` (usually `~/go/bin`), which needs to be in your `PATH`. Copy [config/sessions-template.toml](config/sessions-template.toml) to `~/.config/hop/sessions.toml` to get started.

### Uninstalling

To uninstall hop installed via the install script:
```bash
./install --uninstall
```

## Configuration

hop looks for saved sessions in `~/.config/hop/sessions.toml`.

### Example configuration

```toml
[[session]]
name = "File manager"
path = "/home/user"
startup_command = "yazi"

[[session]]
name = "Work"
path = "~/work/"
startup_command = "nvim"

[[session]]
name = "Personal"
path = "~/personal/"
startup_command = "nvim"
```

### Session options

| Field | Description |
|-------|-------------|
| `name` | Display name for the session (supports emojis) |
| `path` | Working directory (supports `~` expansion) |
| `startup_command` | Command to run when the session is created |

### Random names for every new session

When you run plain `tmux` or `tmux new`, tmux names the session `0`, `1`, `2` and so on. To get a random name like `brave-otter` instead, add this line to your tmux config (`~/.tmux.conf` or `~/.config/tmux/tmux.conf`):

```tmux
set-hook -g session-created 'run-shell "hop --auto-name #{q:session_name}"'
```

Then reload the config with `tmux source-file <your config file>`. From then on, tmux runs hop each time a session is created, and hop renames it if its name is only digits.

> **Gotcha:** hop can't tell a number tmux picked from one you typed, so `tmux new -s 42` gets a random name too.

> **Heads up:** the rename happens just after tmux creates the session, so a `tmux ls` run straight away may still show the number for a moment.

## Usage

Run `hop` to open the session picker:

```bash
hop
```

### Keyboard shortcuts

| Key | Action |
|-----|--------|
| `Enter` | Switch to selected session (creates if saved & doesn't exist) |
| `Ctrl+N` | Create a new session |
| `Ctrl+R` | Rename selected session |
| `Ctrl+D` | Detach selected session |
| `Ctrl+X` | Kill selected session |
| `Tab` | Move down |
| `Shift+Tab` | Move up |
| `Esc` | Quit |
| Type | Filter sessions by name |

### Display

```
★ Personal · 2h 5m ago *     # Current client session (top priority)
main · 5m ago                # Other client attached session (green)
★ Notes · 1h 0m ago          # Saved session, detached (gray)
work · 45m ago               # Regular session, detached (gray)
★ File manager · (saved)     # Saved session, not yet created
```

- `★` - Saved session (defined in sessions.toml)
- `*` - Attached to current tmux client
- `(saved)` - Session doesn't exist yet, will be created on selection
- **Green text** - Session attached to any tmux client
- **Gray text** - Detached session
- **Top priority** - Current client's session appears first

## Development

### Versioning

hop uses [Semantic Versioning](https://semver.org/). Version information is stored in the `VERSION` file.

### Building and testing

```bash
go build -o hop .   # build ./hop
go test ./...       # run the tests
go vet ./...        # catch common mistakes
```

| Folder | What's in it |
|--------|--------------|
| `main.go` | Command-line flags, and switching to a session |
| `internal/config` | Reads `sessions.toml` |
| `internal/tmux` | The tmux commands hop runs |
| `internal/sessions` | Builds, orders and colours the list |
| `internal/picker` | Shows the list in fzf |
| `internal/prompt` | Yes/no and text prompts |
| `internal/names` | Random `adjective-noun` session names |

### CI/CD

GitHub Actions checks formatting, vets, tests and builds hop on every push and pull request.

### Releasing

Add entries under `## [Unreleased]` in `CHANGELOG.md` as you go. To release, run on `main`, up to date with origin, with nothing uncommitted:

```bash
./release.sh patch            # or minor, major, or an exact x.y.z
./release.sh minor --dry-run  # check and preview, change nothing
```

It bumps `VERSION`, dates the changelog, commits, tags, pushes `main` and the tag together, and creates the GitHub release with the `[Unreleased]` entries as notes. It needs `gh` logged in.

## License

MIT
