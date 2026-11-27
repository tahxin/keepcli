# KeepCLI

> Your thoughts, organized in the terminal.

KeepCLI is a local-first, keyboard-driven TUI note-taking application inspired by Google Keep, built with Go and the Charm ecosystem.

## Current status

**Latest on `main`: v0.2.0** (editor/CRUD + SQLite persistence + basic mouse)

Implemented:
- Interactive Bubble Tea dashboard
- In-memory/editor note CRUD: create, edit, delete
- Note editor with title/body, save/cancel, dirty-change confirmation
- SQLite persistence (`modernc.org/sqlite`, CGO-free)
- Basic mouse support: click select/open, wheel scroll
- Standard keyboard navigation (no Vim modes)

Planned next (v0.3.0): pin/archive/trash workflows, labels, colors, search.

See [`keepcli-project-specification.md`](keepcli-project-specification.md) for the full product spec and roadmap.

## Project structure

```text
.
├── cmd/keepcli/          # CLI/TUI entrypoint
├── internal/
│   ├── app/              # Bubble Tea model/update/view
│   ├── note/             # Note domain model/repository interface
│   ├── storage/          # SQLite DB/migrations/repository
│   ├── ui/               # TUI rendering components/styles
│   └── version/          # Build-time version value
├── docs/superpowers/     # Specs and implementation plans
├── scripts/              # Build scripts
├── dist/                 # Versioned build artifacts (gitignored)
├── main.go               # Convenience root entrypoint (`go run .`)
└── keepcli-project-specification.md
```

## Run

From repo root:

```bash
go run .
```

Or:

```bash
go run ./cmd/keepcli
```

## Build

Build current version:

```bash
go build -o keepcli.exe ./cmd/keepcli
```

Build with version metadata:

```bash
go build -ldflags "-X github.com/tahxin/keepcli/internal/version.Value=v0.2.0" -o dist/keepcli-v0.2.0-windows-amd64.exe ./cmd/keepcli
```

Cross-platform build script (PowerShell):

```powershell
./scripts/build.ps1 -Version v0.2.0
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

- Windows: `%AppData%\keepcli\keepcli.db`
- macOS: `~/Library/Application Support/keepcli/keepcli.db`
- Linux: `$XDG_CONFIG_HOME/keepcli/keepcli.db` (or `~/.config/keepcli/keepcli.db`)

## Versioned executables

Major release tags: `v0.1.0`, `v0.2.0`.  
Versioned binaries can be built into `dist/` (gitignored) using `scripts/build.ps1`.

## License

TBD
