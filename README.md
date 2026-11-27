# KeepCLI

> Your thoughts, organized in the terminal.

KeepCLI is a local-first, keyboard-driven TUI note-taking application inspired by Google Keep, built with Go and the Charm ecosystem.

## Current status

**Latest on `main`: v0.5.0** (import/export JSON & CSV + CLI search + backups + checklists + reminders + pin/archive/trash + note colors + labels + fuzzy search + SQLite persistence)

Implemented:
- Interactive Bubble Tea dashboard (adapts to terminal size with single/multi-column cards)
- Note CRUD: create, edit, delete
- **Export** (`keepcli export <json|csv> <dest>`): dump all notes to JSON or CSV
- **Import** (`keepcli import <json|csv> <src> [--replace]`): load notes from JSON or CSV; `--replace` updates existing notes matched by title
- **CLI Search** (`keepcli search <pattern>`): fuzzy-match notes by title from the command line
- **Backup** (`keepcli --backup <path>`): snapshot the SQLite database to a file
- Checklists: structured items in SQLite (`checklist_items` table), progress badge on cards (`☑ 2/5`), interactive toggle with `Space` in detail view
- Reminders: reminder timestamps, reminder badges (`⏰ Nov 28, 09:00`), quick toggle with `r`, and dedicated Reminders sidebar filter
- Pinning workflow (`p`): pin and unpin notes to top
- Archive workflow (`a`): archive notes and restore
- Note colors (`c`): customizable card color borders & editor color picker (9 terminal palette colors)
- Labels: domain model, SQLite persistence, and note-label associations
- Fast fuzzy search (`/`): filter notes instantaneously using `sahilm/fuzzy`
- Note editor with title, body, and color cycling with dirty-change confirmation
- SQLite persistence (`modernc.org/sqlite`, CGO-free)
- Mouse support: click select/open, wheel scroll
- Standard keyboard navigation (no Vim modes)

See [`keepcli-project-specification.md`](keepcli-project-specification.md) for the full product spec and roadmap.

## Project structure

```text
.
├── cmd/keepcli/          # CLI/TUI entrypoint
├── internal/
│   ├── app/              # Bubble Tea model/update/view
│   ├── backup/           # Database backup utility
│   ├── checklist/        # Checklist item domain model
│   ├── export/           # JSON & CSV exporters
│   ├── import/           # JSON & CSV importers
│   ├── note/             # Note domain model/repository interface
│   ├── label/            # Label domain model/repository interface
│   ├── search/           # Fuzzy search utility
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
go build -ldflags "-X github.com/tahxin/keepcli/internal/version.Value=v0.5.0" -o keepcli-v0.5.0.exe ./cmd/keepcli
```

Cross-platform build script (PowerShell):

```powershell
./scripts/build.ps1 -Version v0.5.0
```

## Test

```bash
go fmt ./cmd/... ./internal/...
go vet ./cmd/... ./internal/...
go test ./...
```

## CLI commands

```bash
# Export all notes
keepcli export json notes.json
keepcli export csv  notes.csv

# Import notes (creates new notes; --replace updates by title match)
keepcli import json notes.json
keepcli import csv  notes.csv --replace

# Search notes by title (fuzzy match)
keepcli search "grocery"

# Backup the database
keepcli --backup backup.db

# Use a custom database path
keepcli --config /path/to/my.db

# Print version
keepcli --version
```

## Keyboard and mouse shortcuts

| Key | Action |
|---|---|
| `↑` / `↓` | Move selection / checklist item |
| `←` / `→` | Switch focus between sidebar and notes |
| `Enter` | Open selected note |
| `Space` | Toggle checklist item (in detail view) |
| `n` | New note |
| `e` | Edit selected note |
| `p` | Toggle pin selected note |
| `a` | Toggle archive selected note |
| `r` | Set / clear reminder (Tomorrow 9:00 AM) |
| `d` | Delete selected note |
| `/` | Search notes (fuzzy) |
| `c` | Cycle note color |
| `Tab` | Switch editor field (Title / Body / Color) |
| `Ctrl+S` | Save note (editor) |
| `Esc` | Back / cancel / close help / clear search |
| `?` | Toggle help |
| Mouse | Click select/open, wheel scroll |
| `q` | Quit (dashboard) |
| `Ctrl+C` | Quit |

## Data storage

Notes are stored in a local SQLite database at:

- Windows: `%AppData%\keepcli\keepcli.db`
- macOS: `~/Library/Application Support/keepcli/keepcli.db`
- Linux: `$XDG_CONFIG_HOME/keepcli/keepcli.db` (or `~/.config/keepcli/keepcli.db`)

## CSV format

The CSV export produces one row per note with these columns:

| Column | Description |
|---|---|
| ID | SQLite row ID |
| Title | Note title |
| Content | Note body text |
| Color | Color name (`default`, `red`, `blue`, …) |
| Pinned | `true` / `false` |
| Archived | `true` / `false` |
| Deleted | `true` / `false` |
| Labels | Semicolon-separated label names |
| Checklist | Semicolon-separated `[✓] item` / `[ ] item` |
| CreatedAt | RFC 3339 timestamp |
| UpdatedAt | RFC 3339 timestamp |
| ReminderAt | RFC 3339 timestamp (empty if none) |

The CSV importer reads this exact format.

## Versioned executables

Major release tags: `v0.1.0`, `v0.2.0`, `v0.3.0`, `v0.4.0`, `v0.5.0`.  
Versioned binaries can be built into `dist/` (gitignored) using `scripts/build.ps1`.

## License

TBD
