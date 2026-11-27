# Changelog

All notable changes to **KeepCLI** are documented in this file.

## [v1.0.0] - 2026-11-28
**Executable:** `keepcli-v1.0.0.exe`

### Added
- Comprehensive unit and integration tests for config, Markdown round-trip, soft-delete/restore, Trash UI, Label Manager, theme cycling, and `Tab`/`Shift+Tab` focus.
- Complete v1.0.0 documentation in `README.md` covering CLI commands, shortcuts, storage, CSV format, and version history.

## [v0.9.0] - 2026-11-28
**Executable:** `keepcli-v0.9.0.exe`

### Added
- `Tab` / `Shift+Tab` focus switching between sidebar and notes in the dashboard.
- Configurable editor autosave on `Esc` when dirty (`autosave` in `config.json`).
- `default_color` config support for new notes.
- `--data-dir` CLI flag to print the active data directory path.

## [v0.8.0] - 2026-11-28
**Executable:** `keepcli-v0.8.0.exe`

### Added
- Configuration system (`internal/config`) persisted in `config.json` (`theme`, `default_color`, `autosave`).
- Theme switching (`auto`, `dark`, `light`, `terminal`) via the `t` shortcut on the dashboard.

## [v0.7.0] - 2026-11-28
**Executable:** `keepcli-v0.7.0.exe`

### Added
- Soft-delete (`SoftDelete`) moving notes to Trash instead of hard-deleting immediately.
- `ListAll` repository method so Trash notes load properly in the Trash sidebar view.
- Trash restore (`r`) and permanent delete (`d` / `D` with confirmation prompt).
- Interactive Label Manager modal (`l`) to create, delete, and toggle labels on the selected note.

## [v0.6.0] - 2026-11-27
**Executable:** `keepcli-v0.6.0.exe`

### Added
- Markdown export (`keepcli export markdown <dir>`) and Markdown import (`keepcli import markdown <dir> [--replace]`).
- Release polish across export, import, backup, and demo flows.

## [v0.5.0] - 2026-11-27
**Executable:** `keepcli-v0.5.0.exe`

### Added
- JSON and CSV export (`keepcli export json|csv <dest>`).
- JSON and CSV import (`keepcli import json|csv <src> [--replace]`).
- CLI search (`keepcli search <pattern>`).
- Database backup utility (`keepcli --backup <path>`).
- Custom database path flag (`--config <path>`).

## [v0.4.0] - 2026-11-27
**Executable:** `keepcli-v0.4.0.exe`

### Added
- Fuzzy search (`/`) in the TUI powered by `sahilm/fuzzy`.
- Structured checklists in SQLite with progress badges (`☑ 2/5`) and `Space` toggle in detail view.
- Reminders with badges and dedicated Reminders sidebar filter.

## [v0.3.0] - 2026-11-27
**Executable:** `keepcli-v0.3.0.exe`

### Added
- Pinning (`p`), archiving (`a`), and Trash sidebar filtering.
- Note colors (`c`) with 9-color palette.
- Label domain model and SQLite persistence (`labels`, `note_labels`).

## [v0.2.0] - 2026-11-27
**Executable:** `keepcli-v0.2.0.exe`

### Added
- Interactive note editor (`n` new, `e` edit) with Title/Body fields and dirty-change confirmation.
- SQLite persistence (`modernc.org/sqlite`) with schema migrations.

## [v0.1.0] - 2026-11-27
**Executable:** `keepcli-v0.1.0.exe`

### Added
- Initial Bubble Tea TUI dashboard with sidebar, responsive note cards, detail view, help modal (`?`), and mouse support.
