# KeepCLI

> Your thoughts, organized in the terminal.

KeepCLI is a local-first, keyboard-driven TUI note-taking application inspired by Google Keep, built with Go and the Charm ecosystem.

## Screenshots

| Dashboard | Note Editor |
|---|---|
| ![KeepCLI Dashboard](docs/screenshots/dashboard.png) | ![KeepCLI Editor](docs/screenshots/editor.png) |

| Note Detail & Checklists | Label Manager |
|---|---|
| ![KeepCLI Detail](docs/screenshots/detail.png) | ![KeepCLI Label Manager](docs/screenshots/labels.png) |

## Current status

**Latest release: v1.0.0** — Complete local-first note manager with SQLite persistence, interactive TUI, labels, checklists, reminders, trash/restore, themes, config, and JSON/CSV/Markdown import/export.

Implemented:
- Interactive Bubble Tea dashboard (adapts to terminal size with single/multi-column cards)
- Note CRUD: create, edit, soft-delete to Trash, restore (`r`), and permanent delete (`D` with confirmation)
- **Export** (`keepcli export <json|csv|markdown> <dest>`): dump all notes to JSON, CSV, or Markdown files
- **Import** (`keepcli import <json|csv|markdown> <src> [--replace]`): load notes from JSON, CSV, or Markdown; `--replace` updates existing notes matched by title
- **CLI Search** (`keepcli search <pattern>`): fuzzy-match notes by title from the command line
- **Backup** (`keepcli --backup <path>`): snapshot the SQLite database to a file
- **Data Dir** (`keepcli --data-dir`): print the active data directory path
- Checklists: structured items in SQLite (`checklist_items` table), progress badge on cards (`☑ 2/5`), interactive toggle with `Space` in detail view
- Reminders: reminder timestamps, reminder badges (`⏰ Nov 28, 09:00`), quick toggle with `r`, and dedicated Reminders sidebar filter
- Pinning workflow (`p`): pin and unpin notes to top
- Archive workflow (`a`): archive notes and restore
- Note colors (`c`): customizable card color borders & editor color picker (9 terminal palette colors)
- Labels (`l`): interactive Label Manager modal to create, delete, and assign/unassign labels to notes
- Themes (`t`) & Config: `auto`, `dark`, `light`, and `terminal` themes persisted in `config.json`
- Autosave & Polish: configurable autosave on editor exit, `Tab` / `Shift+Tab` focus switching
- Fast fuzzy search (`/`): filter notes instantaneously using `sahilm/fuzzy`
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
│   ├── config/           # User configuration (config.json)
│   ├── export/           # JSON, CSV & Markdown exporters
│   ├── import/           # JSON, CSV & Markdown importers
│   ├── label/            # Label domain model/repository interface
│   ├── note/             # Note domain model/repository interface
│   ├── search/           # Fuzzy search utility
│   ├── storage/          # SQLite DB/migrations/repository
│   ├── ui/               # TUI rendering components/styles/themes
│   └── version/          # Build-time version value
├── docs/
│   ├── screenshots/      # TUI screenshots for README
│   └── superpowers/      # Specs and implementation plans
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

Or try the built-in demo with temporary sample data:

```bash
go run ./cmd/keepcli --demo
```

## Build

Build current version:

```bash
go build -o keepcli.exe ./cmd/keepcli
```

Build with version metadata:

```bash
go build -ldflags "-X github.com/tahxin/keepcli/internal/version.Value=v1.0.0" -o keepcli-v1.0.0.exe ./cmd/keepcli
```

Cross-platform build script (PowerShell):

```powershell
./scripts/build.ps1 -Version v1.0.0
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
keepcli export markdown ./notes-md

# Import notes (creates new notes; --replace updates by title match)
keepcli import json notes.json
keepcli import csv  notes.csv --replace
keepcli import markdown ./notes-md

# Search notes by title (fuzzy match)
keepcli search "grocery"

# Backup the database
keepcli --backup backup.db

# Use a custom database path
keepcli --config /path/to/my.db

# Print data directory path
keepcli --data-dir

# Print version
keepcli --version
```

## Keyboard and mouse shortcuts

| Key | Action |
|---|---|
| `↑` / `↓` | Move selection / checklist item |
| `←` / `→` | Switch focus between sidebar and notes |
| `Tab` / `Shift+Tab` | Switch focus (dashboard) / editor field (Title / Body / Color) |
| `Enter` | Open selected note (or toggle label in Label Manager) |
| `Space` | Toggle checklist item (in detail view) / label |
| `n` | New note (or new label in Label Manager) |
| `e` | Edit selected note (dashboard or detail view) |
| `p` | Toggle pin selected note |
| `a` | Toggle archive selected note |
| `r` | Set / clear reminder (or restore from Trash) |
| `d` | Move to Trash (in Trash: prompt permanent delete) |
| `D` | Permanently delete selected note in Trash (with confirmation) |
| `l` | Open Label Manager |
| `/` | Search notes (fuzzy) |
| `c` | Cycle note color |
| `t` | Cycle theme (`auto` / `dark` / `light` / `terminal`) |
| `Ctrl+S` | Save note (editor) |
| `Esc` | Back / cancel / close modal / clear search |
| `?` | Toggle help |
| Mouse | Click select/open, wheel scroll |
| `q` | Quit (dashboard) |
| `Ctrl+C` | Quit |

## Data storage

Notes are stored in a local SQLite database at:

- Windows: `%AppData%\keepcli\keepcli.db`
- macOS: `~/Library/Application Support/keepcli/keepcli.db`
- Linux: `$XDG_CONFIG_HOME/keepcli/keepcli.db` (or `~/.config/keepcli/keepcli.db`)

User preferences (`theme`, `default_color`, `autosave`) are stored alongside it in `config.json`.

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

Release milestones:
- `keepcli-v0.1.0.exe` — Interactive dashboard + in-memory notes
- `keepcli-v0.2.0.exe` — Note editor + SQLite persistence
- `keepcli-v0.3.0.exe` — Pinning, archive, trash, labels, colors
- `keepcli-v0.4.0.exe` — Search, checklists, reminders
- `keepcli-v0.5.0.exe` — Import, export (JSON/CSV), backups
- `keepcli-v0.6.0.exe` — Markdown export & import
- `keepcli-v0.7.0.exe` — Trash restore/permanent delete + Label Manager UI
- `keepcli-v0.8.0.exe` — Themes + config (`config.json`)
- `keepcli-v0.9.0.exe` — Polish + `Shift+Tab` + autosave + `--data-dir`
- `keepcli-v1.0.0.exe` — Final v1.0.0 release

Versioned binaries can also be built into `dist/` using `scripts/build.ps1`.

## License

MIT
