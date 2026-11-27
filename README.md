# KeepCLI

> Your thoughts, organized in the terminal.

KeepCLI is a local-first, keyboard-driven TUI note-taking application inspired by Google Keep, built with Go and the Charm ecosystem.

## Current status

**v0.1.0 dashboard slice (Phase 0 + Phase 1 prototype)**

Implemented in this slice:
- Interactive Bubble Tea dashboard
- Header, sidebar, and sample note cards
- Standard keyboard navigation (no Vim modes)
- Note detail view and help screen
- Hardcoded in-memory sample notes

Not implemented yet (planned in later phases): note editor CRUD, SQLite persistence, labels/colors/search persistence, checklists, reminders, import/export.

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

## Keyboard shortcuts

| Key | Action |
|---|---|
| `↑` / `↓` | Move selection |
| `←` / `→` | Switch focus between sidebar and notes |
| `Enter` | Open selected note |
| `Esc` | Back / close help/detail |
| `?` | Toggle help |
| `q` | Quit (dashboard) |
| `Ctrl+C` | Quit |

## Project docs

- Spec: [`keepcli-project-specification.md`](keepcli-project-specification.md)
- v0.1.0 design: [`docs/superpowers/specs/2026-05-17-v0.1.0-dashboard-design.md`](docs/superpowers/specs/2026-05-17-v0.1.0-dashboard-design.md)
- v0.1.0 plan: [`docs/superpowers/plans/2026-05-17-v0.1.0-dashboard.md`](docs/superpowers/plans/2026-05-17-v0.1.0-dashboard.md)

## License

TBD
