# KeepCLI

> Your thoughts, organized in the terminal.

KeepCLI is a local-first, keyboard-driven TUI note-taking application inspired by Google Keep, built with Go and the Charm ecosystem.

## Current status

**v0.2.0 slice (Phase 2 + Phase 3 + basic mouse)**

Implemented:
- Interactive Bubble Tea dashboard
- In-memory/editor note CRUD: create, edit, delete
- Note editor with title/body, save/cancel, dirty-change confirmation
- SQLite persistence (`modernc.org/sqlite`, CGO-free)
- Basic mouse support: click select/open, wheel scroll
- Standard keyboard navigation (no Vim modes)

Not implemented yet (planned): labels/colors/search persistence, checklists, reminders, import/export, full pin/archive/trash workflows.

See [`keepcli-project-specification.md`](keepcli-project-specification.md) for the full product spec and roadmap.

## Prerequisites

- Go 1.27+ (developed with Go 1.27.4)

## Run

```bash
go run ./cmd/keepcli
```

## Build

```bash
go build -o keepcli ./cmd/keepcli
```

## Test

```bash
go fmt ./...
go vet ./...
go test ./...
```

## Keyboard and mouse shortcuts

| Key | Action |
|---|---|
| `↑` / `↓` | Move selection |
| `←` / `→` | Switch focus between sidebar and notes |
| `Enter` | Open selected note |
| `n` | New note |
| `e` | Edit selected note |
| `d` | Delete selected note |
| `Tab` | Switch editor field |
| `Ctrl+S` | Save note (editor) |
| `Esc` | Back / cancel / close help |
| `?` | Toggle help |
| Mouse | Click select/open, wheel scroll |
| `q` | Quit (dashboard) |
| `Ctrl+C` | Quit |

## Data storage

Notes are stored in a local SQLite database at:

- Windows: `%AppData%\keepcli\keepcli.db` (via `os.UserConfigDir()`)
- macOS: `~/Library/Application Support/keepcli/keepcli.db`
- Linux: `$XDG_CONFIG_HOME/keepcli/keepcli.db` (or `~/.config/keepcli/keepcli.db`)

## Project docs

- Spec: [`keepcli-project-specification.md`](keepcli-project-specification.md)
- v0.2.0 design: [`docs/superpowers/specs/2026-05-17-v0.2.0-editor-sqlite-mouse-design.md`](docs/superpowers/specs/2026-05-17-v0.2.0-editor-sqlite-mouse-design.md)
- v0.2.0 plan: [`docs/superpowers/plans/2026-05-17-v0.2.0-editor-sqlite-mouse.md`](docs/superpowers/plans/2026-05-17-v0.2.0-editor-sqlite-mouse.md)

## License

TBD
