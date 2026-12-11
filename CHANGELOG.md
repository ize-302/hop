# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.0] - 2026-12-11

### Changed

- Spawned (running unsaved) sessions and saved sessions are now split into
  labeled sections (`spawned` first, then `saved`), with empty sections
  omitted.
- The current or attached session is now pinned to the top of its own
  section, so an attached saved session stays in the `saved` group below
  `spawned`.
- Section headers are automatically skipped during navigation and excluded
  from fuzzy search, so they cannot be highlighted or selected in `fzf`.

## [0.3.0] - 2026-11-28

### Added

- `hop --auto-name`: gives sessions that tmux numbered (`0`, `1`, ...) a
  random name. Turn it on with a tmux `session-created` hook; the README
  shows the line to add to your tmux config.

### Fixed

- Ctrl+N no longer suggests a random name that's already in use.

## [0.2.0] - 2026-11-28

### Breaking

- hop is now a Go program instead of a bash script. Building it needs
  Go 1.24+; `./install` builds it for you. Run `./install` again to
  upgrade: it also removes the old `/usr/local/share/hop` folder.
- `hop --list` prints `name<TAB>display` per line, so fzf gets the real
  session name back without parsing the coloured text.

### Removed

- python3, gum and shuf are no longer needed. The word lists for random
  session names are built into the binary.
- The cache in `~/.cache/hop`. The Go version is fast enough without it,
  so the list is never a few seconds out of date any more.

### Fixed

- Picking a session matches its exact name. Before, picking the saved
  session "work" could switch to a running "workshop".
- Session names containing ` · ` are handled correctly.
- Works on macOS: the bash version used Linux-only `date`, `stat` and
  `grep` options.
- CI downloaded the macOS build of fzf onto its Linux runner.

### Added

- `hop --version` and `hop --help`.
- Unit tests for the config, list ordering, time display and fzf
  bindings.

## [0.1.5] - 2026-10-25

### Changed

- Releases are made with `./release.sh` instead of a tag-triggered GitHub
  Actions workflow. The release notes come from this changelog, written by
  hand, instead of git-cliff.
- Releases no longer attach a `hop-X.Y.Z.tar.gz` archive. Install with
  `git clone` as the README shows.

## [0.1.4] - 2026-10-25

### Fixes 
- Record each session's real name next to its colored display line (saved_names, regular_names).
- Checks that used substring matching (_"$name"_) now compare names exactly.

### Added

- GitHub Actions CI/CD workflows for automated testing and releases
- Automatic changelog generation using git-cliff
- Version file for semantic versioning
- Placeholder text in search interface
- Comprehensive README with installation and usage instructions

### Performance

- Caching system for tmux session data and TOML parsing (7x startup improvement)
- Lazy loading for saved sessions
- Optimized string processing and function calls

### Features

- Smart prioritization: Current client's session appears first
- Enhanced color coding: All attached sessions show in green
- Improved session management with better visual indicators

### Documentation

- Detailed installation instructions (install script + manual)
- Keyboard shortcuts reference
- Configuration examples
- Development and release guidelines

## [0.1.0] - 2025-12-25

### Added

- Initial release of hop - fast tmux session manager
- Fuzzy search with fzf integration
- Saved session templates in TOML format
- Session creation, renaming, detaching, and killing
- Color-coded session status indicators
- Random session name generation
- Basic CLI interface with keyboard shortcuts

[Unreleased]: https://github.com/ize-302/hop/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/ize-302/hop/releases/tag/v0.4.0
[0.3.0]: https://github.com/ize-302/hop/releases/tag/v0.3.0
[0.2.0]: https://github.com/ize-302/hop/releases/tag/v0.2.0
[0.1.5]: https://github.com/ize-302/hop/releases/tag/v0.1.5
[0.1.4]: https://github.com/ize-302/hop/releases/tag/v0.1.4
[0.1.0]: https://github.com/ize-302/hop/releases/tag/v0.1.0
