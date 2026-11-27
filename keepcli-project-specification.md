# KeepCLI

## Product Requirements, Technical Specification, and Development Roadmap

**Project name:** KeepCLI\
**Working repository:** `keepcli`\
**Tagline:** Your thoughts, organized in the terminal.\
**Language:** Go\
**TUI framework:** Charmbracelet Bubble Tea\
**Storage:** SQLite\
**Product direction:** Local-first, keyboard-driven, Google
Keep-inspired terminal application\
**Initial release target:** `v0.1.0`

------------------------------------------------------------------------

## 1. Project overview

KeepCLI is a terminal user interface (TUI) note-taking application
inspired by Google Keep. It brings the familiar ideas of quick notes,
colorful cards, labels, pinning, archiving, checklists, reminders, and
search into a keyboard-driven terminal application.

The goal is not to reproduce Google Keep pixel-for-pixel. KeepCLI should
adapt its most useful interaction patterns to the terminal and feel like
a polished desktop application that happens to run in a terminal.

The project has two goals:

1.  **Learning:** Build practical Go skills, learn the Charm ecosystem,
    understand event-driven TUI architecture, work with SQLite, write
    tests, and practice software design.
2.  **Portfolio and open source:** Produce a genuinely useful,
    documented, cross-platform application that other developers can
    install, use, and contribute to.

### Product principles

-   **Local-first:** Notes are stored on the user's device.
-   **Offline by default:** Core functionality does not require an
    internet connection or account.
-   **Keyboard-first:** Every major action is accessible from the
    keyboard.
-   **Familiar navigation:** Use ordinary arrow keys, Enter, Tab, and
    Escape. Do not use Vim navigation or modes.
-   **Fast capture:** Creating a note should take very little effort.
-   **Reliable storage:** Changes should persist and data should be
    recoverable.
-   **Clear architecture:** UI code should not contain database or
    business logic.
-   **Progressive complexity:** Build a small working application first,
    then add advanced features.

------------------------------------------------------------------------

## 2. Target users and use cases

KeepCLI is intended for:

-   Developers who prefer working in the terminal.
-   Students collecting lecture notes, reading notes, and tasks.
-   Researchers organizing papers, ideas, and research questions.
-   Users who want a lightweight local note manager.
-   People who want quick notes without opening a browser or a large
    desktop application.

### Primary use cases

1.  Capture an idea quickly.
2.  Open and edit an existing note.
3.  Find a note by searching its title or content.
4.  Group notes using labels.
5.  Pin important notes.
6.  Archive notes that are no longer active.
7.  Create checklists and mark items complete.
8.  Set a reminder on a note.
9.  Export or back up notes.
10. Use the application without an internet connection.

------------------------------------------------------------------------

## 3. Interface and visual direction

### Main dashboard

The dashboard should have three main areas:

1.  **Header:** Application name, search field, and help shortcut.
2.  **Sidebar:** Notes, Pinned, Reminders, Labels, Archive, and Trash.
3.  **Main content:** A grid or list of note cards.

Illustrative layout:

``` text
┌──────────────────────────────────────────────────────────────────────┐
│  ◈ KEEPCLI                          Search notes...          [?] Help │
├──────────────┬───────────────────────────────────────────────────────┤
│              │                                                       │
│  ◉ Notes     │  MY NOTES                          [+] New note       │
│  📌 Pinned   │                                                       │
│  ⏰ Reminders│  ┌──────────────────┐  ┌──────────────────┐           │
│  🏷 Labels   │  │ Project Ideas    │  │ Research         │           │
│              │  │                  │  │                  │           │
│  LABELS      │  │ TUI project      │  │ Read papers on   │           │
│  ○ Personal  │  │ using Go Charm   │  │ computational    │           │
│  ○ University│  │ ecosystem...     │  │ linguistics...   │           │
│  ○ Projects  │  │                  │  │                  │           │
│              │  │ #programming     │  │ #research        │           │
│              │  └──────────────────┘  └──────────────────┘           │
│              │                                                       │
│              │  ┌──────────────────┐  ┌──────────────────┐           │
│              │  │ To Do            │  │ Book Notes       │           │
│              │  │                  │  │                  │           │
│              │  │ □ Finish CS50    │  │ Emerson          │           │
│              │  │ □ Learn Go       │  │ The American     │           │
│              │  │ □ Build KeepCLI  │  │ Scholar...       │           │
│              │  └──────────────────┘  └──────────────────┘           │
│              │                                                       │
├──────────────┴───────────────────────────────────────────────────────┤
│  ↑↓ Navigate   Enter Open   n New   / Search   p Pin   d Delete   q  │
└──────────────────────────────────────────────────────────────────────┘
```

This is a conceptual layout. The final UI must adapt to terminal
dimensions. On narrow terminals, use a single-column list or
hide/collapse the sidebar.

### Main views

-   **Notes:** All active, non-archived, non-deleted notes.
-   **Pinned:** Pinned active notes.
-   **Reminders:** Notes with upcoming reminders.
-   **Label view:** Notes associated with a selected label.
-   **Archive:** Archived notes.
-   **Trash:** Soft-deleted notes that can be restored or permanently
    deleted.
-   **Search results:** Notes matching the current search query.
-   **Note editor:** Form for creating or editing a note.
-   **Note detail:** Full note content and available actions.
-   **Help:** Keyboard shortcut reference.

### Note card design

Each card can show:

-   Note title.
-   A short preview of the content.
-   Note color.
-   Pin indicator.
-   Up to a few labels.
-   Checklist progress, when applicable.
-   Reminder date, when applicable.
-   Last updated time.

Do not overcrowd cards. Long content should be truncated in the
dashboard and shown in full in the detail/editor view.

------------------------------------------------------------------------

## 4. Keyboard navigation and shortcuts

KeepCLI must use standard navigation. **Do not implement Vim-style
navigation, modes, or command sequences.**

### Navigation rules

-   Arrow keys move the selection.
-   Enter opens or activates the selected item.
-   Tab moves to the next interactive section or control.
-   Shift+Tab moves to the previous section or control.
-   Escape closes the current dialog or returns to the previous view.
-   The application should visibly indicate which item or control is
    focused.
-   Keyboard shortcuts should not interfere with typing inside text
    inputs or the note editor.
-   When an editor or text input has focus, ordinary characters must be
    entered as text rather than interpreted as global shortcuts.

### Proposed shortcuts

  -----------------------------------------------------------------------
  Key                     Action                  Context
  ----------------------- ----------------------- -----------------------
  Up / Down               Move selection          Lists and note grids

  Left / Right            Move between columns or Dashboard
                          sidebar and content     

  Enter                   Open or activate        General
                          selected item           

  Tab                     Move to next control or Forms and dashboard
                          section                 

  Shift+Tab               Move to previous        Forms and dashboard
                          control or section      

  `n`                     Create a new note       Dashboard

  `e`                     Edit selected note      Dashboard/detail

  `Space`                 Toggle checklist item   Checklist/list
                          or select item          

  `p`                     Pin or unpin selected   Dashboard/detail
                          note                    

  `a`                     Archive selected note   Dashboard/detail

  `d`                     Move selected note to   Dashboard/detail
                          Trash                   

  `/`                     Focus search            Dashboard

  `l`                     Open label management   Dashboard

  `c`                     Open color selection    Dashboard/editor

  `?`                     Show keyboard help      General

  `Esc`                   Cancel, close dialog,   General
                          or go back              

  `q`                     Quit application        Main view
  -----------------------------------------------------------------------

Shortcuts should be contextual. For example, `q` should not quit
unexpectedly while the user is editing a note. If there are unsaved
changes, ask for confirmation or save automatically.

------------------------------------------------------------------------

## 5. Functional requirements

### 5.1 Notes

Each note supports:

-   A title.
-   Text content.
-   A color.
-   Creation timestamp.
-   Last-updated timestamp.
-   Pinned status.
-   Archived status.
-   Deleted status.
-   Optional reminder.
-   Zero or more labels.

Required operations:

-   Create.
-   Read.
-   Update.
-   Soft-delete.
-   Restore from Trash.
-   Permanently delete.
-   Pin and unpin.
-   Archive and unarchive.
-   Change color.

A note may have an empty title. The UI can display a fallback label such
as `Untitled note`.

### 5.2 Search

Search should initially match:

-   Note title.
-   Note body.
-   Label name, if practical.

Search should support:

-   Case-insensitive matching.
-   Partial words.
-   Empty-query reset.
-   Clear search.
-   Keyboard navigation through results.

For the first version, a simple SQLite query is sufficient. SQLite FTS5
can be introduced as an improvement for fast full-text search.

### 5.3 Labels

Users can:

-   Create labels.
-   Rename labels.
-   Delete labels.
-   Assign multiple labels to a note.
-   Remove labels from a note.
-   Filter notes by label.

Deleting a label should not delete the associated notes.

### 5.4 Colors and themes

Notes should support a small, consistent palette. Example names:

-   Default
-   Red
-   Orange
-   Yellow
-   Green
-   Teal
-   Blue
-   Dark blue
-   Purple
-   Pink

The terminal may not support every color. Use Lip Gloss color profiles
and graceful fallbacks. Keep note color distinct from the application's
overall theme.

Application themes can be added later:

-   Dark.
-   Light.
-   Terminal default.
-   Custom theme.

### 5.5 Checklists

A checklist note contains a list of items. Users should be able to:

-   Add an item.
-   Edit an item.
-   Mark an item complete or incomplete.
-   Reorder items, if practical.
-   Delete an item.
-   See completed and total item counts.

Checklist items should be stored separately from the note body rather
than relying only on text symbols.

### 5.6 Archive

Archiving removes a note from the main Notes view without deleting it.
Users can open the Archive view and restore a note.

### 5.7 Trash

Deleting a note should initially be a soft delete. The note moves to
Trash and can be restored. Permanent deletion should require
confirmation.

### 5.8 Reminders

A note can optionally have a reminder date and time.

Initial reminder scope:

-   Store reminder timestamps.
-   Show upcoming and overdue reminders in the Reminders view.
-   Display reminder information in note details.

A terminal application cannot guarantee a notification will appear while
it is closed. Background notifications or operating-system integration
should be treated as a later feature, not promised in the initial
version.

### 5.9 Import and export

Planned formats:

-   Markdown export.
-   Plain-text export.
-   JSON export.
-   JSON import.

Import should validate data and avoid silently overwriting existing
notes. Backups should be easy to create and restore.

### 5.10 Autosave

Autosave is desirable, but it must be implemented carefully:

-   Save after a short pause in typing or when leaving the editor.
-   Show a visible saving/saved/error status.
-   Do not lose content when switching views.
-   Handle database errors without crashing.
-   Consider a recovery strategy for unexpected termination.

For the first editor implementation, explicit save and cancel actions
are acceptable. Autosave can be added after the basic persistence layer
is reliable.

------------------------------------------------------------------------

## 6. Technology stack

### Language

**Go**

Go is a good fit for this project because it has a simple build
workflow, strong standard library, good concurrency support, and a
mature ecosystem for terminal applications.

### Charm ecosystem

  --------------------------------------------------------------------------------------------
  Library                 Role                    Repository
  ----------------------- ----------------------- --------------------------------------------
  Bubble Tea              TUI framework and event https://github.com/charmbracelet/bubbletea
                          loop                    

  Lip Gloss               Styling, borders,       https://github.com/charmbracelet/lipgloss
                          layout, colors          

  Bubbles                 Reusable text inputs,   https://github.com/charmbracelet/bubbles
                          text areas, lists,      
                          viewports               

  Huh                     Interactive forms       https://github.com/charmbracelet/huh

  Glamour                 Markdown rendering      https://github.com/charmbracelet/glamour
  --------------------------------------------------------------------------------------------

Official Charm website: https://charm.sh/

### Storage

Use SQLite for local persistence.

Possible Go SQLite drivers:

-   `modernc.org/sqlite`: pure Go implementation; useful when avoiding
    CGO simplifies cross-platform builds.
-   `github.com/mattn/go-sqlite3`: widely used SQLite driver that uses
    CGO.

Choose one driver and document the reason. Do not add both without a
specific need.

### Other useful packages

-   Go standard library `time`: timestamps and reminders.
-   Go standard library `context`: cancellation and lifecycle.
-   Go standard library `encoding/json`: import/export and
    configuration.
-   Go standard library `os` and `path/filepath`: files and directories.
-   Go standard library `testing`: unit tests.
-   Optional migration library, or simple versioned SQL migrations
    maintained in the project.

------------------------------------------------------------------------

## 7. Application architecture

Keep the UI, business logic, and persistence separate.

### Proposed directory structure

``` text
keepcli/
│
├── cmd/
│   └── keepcli/
│       └── main.go
│
├── internal/
│   ├── app/
│   │   ├── app.go
│   │   ├── update.go
│   │   ├── view.go
│   │   ├── messages.go
│   │   └── keys.go
│   │
│   ├── ui/
│   │   ├── dashboard.go
│   │   ├── sidebar.go
│   │   ├── note_card.go
│   │   ├── editor.go
│   │   ├── detail.go
│   │   ├── help.go
│   │   └── styles.go
│   │
│   ├── note/
│   │   ├── model.go
│   │   ├── service.go
│   │   └── repository.go
│   │
│   ├── label/
│   │   ├── model.go
│   │   └── service.go
│   │
│   ├── storage/
│   │   ├── sqlite.go
│   │   ├── migrations.go
│   │   └── queries.go
│   │
│   ├── search/
│   │   └── search.go
│   │
│   └── config/
│       └── config.go
│
├── migrations/
│   ├── 001_create_notes.sql
│   ├── 002_create_labels.sql
│   └── 003_create_checklist_items.sql
│
├── testdata/
├── go.mod
├── go.sum
├── README.md
├── LICENSE
└── .gitignore
```

This is a proposed structure, not a requirement to create every file
immediately. Start small and introduce packages when they provide a
clear boundary.

### Architectural responsibilities

**`cmd/keepcli`** - Application entry point. - Load configuration. -
Open the database. - Initialize dependencies. - Start Bubble Tea.

**`internal/app`** - Root Bubble Tea model. - Current view and
navigation state. - Keyboard event handling. - Messages and commands. -
Coordination between UI and services.

**`internal/ui`** - Rendering components. - Note cards. - Sidebar. -
Editor and detail views. - Help screen and styles.

**`internal/note`** - Note domain model. - Note operations. - Repository
interface. - Business rules.

**`internal/storage`** - SQLite connection. - Schema migrations. - SQL
queries. - Database implementation of repository interfaces.

**`internal/search`** - Search query handling. - Search-specific logic.

**`internal/config`** - Application configuration. - Theme and user
preferences. - Data directory settings.

### Important design rule

Bubble Tea should manage the interactive UI, not own all application
logic. The note service should be usable independently of the TUI. This
makes the application easier to test and leaves room for a future web
interface or another CLI.

------------------------------------------------------------------------

## 8. Bubble Tea architecture

Bubble Tea uses a Model-Update-View architecture.

-   **Model:** Stores application state.
-   **Update:** Receives messages and returns the next model and
    commands.
-   **View:** Renders the current model as a string.

Conceptual flow:

``` text
User input
    |
    v
Bubble Tea event loop
    |
    v
Update(model, message)
    |
    +----> Update navigation or editor state
    |
    +----> Run command for database operation
    |
    v
New model and messages
    |
    v
View(model)
    |
    v
Terminal display
```

Database operations should not block the UI event loop. Use Bubble Tea
commands for operations that may take time, then return results as
messages.

For example:

1.  User selects a note.
2.  Update returns a command to load the note.
3.  The command queries the repository.
4.  The command returns a note-loaded message.
5.  Update stores the result.
6.  View renders the note.

Use this pattern for database reads, writes, imports, exports, and other
potentially slow operations.

------------------------------------------------------------------------

## 9. Database design

Start with a small relational schema.

### 9.1 Notes table

  Column        Suggested type        Purpose
  ------------- --------------------- --------------------------------
  id            INTEGER PRIMARY KEY   Unique note ID
  title         TEXT                  Note title
  content       TEXT                  Plain-text or Markdown content
  color         TEXT                  Note color identifier
  is_pinned     INTEGER               Boolean-like status
  is_archived   INTEGER               Boolean-like status
  is_deleted    INTEGER               Boolean-like status
  created_at    TEXT                  Creation timestamp
  updated_at    TEXT                  Last update timestamp
  reminder_at   TEXT, nullable        Optional reminder time

Use consistent UTC timestamps in storage and convert to local time for
display.

### 9.2 Labels table

  Column       Suggested type        Purpose
  ------------ --------------------- ----------------------
  id           INTEGER PRIMARY KEY   Unique label ID
  name         TEXT UNIQUE           Label name
  color        TEXT                  Optional label color
  created_at   TEXT                  Creation timestamp

### 9.3 Note-label join table

  Column     Suggested type   Purpose
  ---------- ---------------- ------------------
  note_id    INTEGER          Associated note
  label_id   INTEGER          Associated label

Use a composite primary key on `(note_id, label_id)` and foreign keys
with appropriate deletion behavior.

### 9.4 Checklist items table

  Column         Suggested type        Purpose
  -------------- --------------------- -----------------------
  id             INTEGER PRIMARY KEY   Unique item ID
  note_id        INTEGER               Parent note
  content        TEXT                  Checklist item text
  is_completed   INTEGER               Completion status
  position       INTEGER               Display order
  created_at     TEXT                  Creation timestamp
  updated_at     TEXT                  Last update timestamp

### Database requirements

-   Enable foreign-key enforcement.
-   Use parameterized queries.
-   Use transactions when an operation changes multiple related rows.
-   Add indexes for common filters and sort operations.
-   Use migrations so future releases can update existing databases.
-   Test database behavior, including restoration and deletion.
-   Avoid deleting user data as a side effect of an unrelated operation.

### Full-text search

SQLite FTS5 is a possible later enhancement. Begin with a simple indexed
or `LIKE`-based search. Introduce FTS5 when the basic application is
working and the search behavior is well tested.

------------------------------------------------------------------------

## 10. Configuration and local data

KeepCLI should store its database and configuration in the operating
system's user-specific application data directory.

Use Go's `os.UserConfigDir()` and `os.UserHomeDir()` where appropriate.
Do not hardcode a Windows, Linux, or macOS path.

Possible configuration:

``` toml
[app]
theme = "dark"
default_view = "grid"
autosave = true

[editor]
markdown_preview = true

[notes]
default_color = "default"
```

The exact configuration format can be decided during implementation.
TOML is an option, but a configuration file is not necessary for the
first milestone.

The application should explain where its database is stored and provide
a command or help entry to locate the data directory.

------------------------------------------------------------------------

## 11. Command-line interface

Although the main experience is interactive, a few command-line
arguments can improve usability.

Potential commands:

``` bash
keepcli
keepcli --help
keepcli --version
keepcli --data-dir
keepcli export --format json
keepcli export --format markdown
keepcli import backup.json
```

Do not build a large command system before the interactive dashboard
works. The first version can launch directly into the TUI.

A CLI argument parser such as Cobra or Kong may be considered later. The
Go standard library's `flag` package is sufficient for simple initial
flags.

------------------------------------------------------------------------

## 12. Testing strategy

A portfolio-quality project should include tests from the beginning.

### Unit tests

Test:

-   Note validation and defaults.
-   Pin and archive rules.
-   Label assignment behavior.
-   Search filtering.
-   Checklist completion calculations.
-   Configuration defaults.

### Repository tests

Test:

-   Create and retrieve a note.
-   Update a note.
-   Soft-delete and restore.
-   Permanently delete.
-   Pin and archive.
-   Create and delete labels.
-   Assign multiple labels.
-   Checklist item operations.
-   Database migration behavior.

### UI tests

Test state transitions and message handling where practical:

-   Moving the selected note.
-   Switching sidebar views.
-   Opening and closing the editor.
-   Handling Escape.
-   Preventing global shortcuts from interfering with text entry.
-   Confirming destructive actions.

### Manual testing

Test in multiple terminal environments and sizes. Verify arrow keys,
Tab, Shift+Tab, Unicode, color fallbacks, and narrow-terminal behavior.

------------------------------------------------------------------------

## 13. Accessibility and usability

-   Always show the focused item.
-   Keep shortcut hints visible in the footer.
-   Provide a help screen.
-   Avoid relying on color alone to communicate status.
-   Use readable contrast.
-   Provide text labels for icons where space allows.
-   Support terminals without true color.
-   Handle small terminal dimensions gracefully.
-   Ensure dialogs can be cancelled with Escape.
-   Confirm permanent deletion.
-   Preserve text when an operation fails.

------------------------------------------------------------------------

## 14. Development roadmap

Build the application in small, verifiable milestones. Avoid adding
every feature before the first usable release.

### Phase 0: Project setup

Tasks:

-   Install Go.
-   Create the GitHub repository.
-   Initialize the Go module.
-   Add Bubble Tea and Lip Gloss.
-   Create a minimal `main.go`.
-   Run the application.
-   Add a basic README and license.

**Acceptance criteria:** - `go run .` launches the application. - The
application displays a welcome screen. - Pressing `q` exits cleanly.

### Phase 1: Dashboard prototype

Tasks:

-   Build the root Bubble Tea model.
-   Add a header.
-   Add a sidebar.
-   Add a main content area.
-   Display four sample notes.
-   Implement arrow-key navigation.
-   Implement Enter to open a note.
-   Implement Escape to return.
-   Implement `?` help and `q` quit.

**Acceptance criteria:** - The dashboard is interactive. - The selected
note is visibly highlighted. - Sidebar and note selection work. - The
layout adapts to terminal dimensions. - No Vim navigation is used.

### Phase 2: Note creation and editing

Tasks:

-   Create a note editor.
-   Add title and body fields.
-   Add save and cancel actions.
-   Implement note creation.
-   Implement note editing.
-   Implement note deletion in application state.
-   Add empty-state UI.

**Acceptance criteria:** - Users can create, open, edit, and delete
notes during a session. - Escape cancels or returns appropriately. -
Text input is not intercepted by global shortcuts.

### Phase 3: SQLite persistence

Tasks:

-   Add the chosen SQLite driver.
-   Create database initialization.
-   Add schema migrations.
-   Implement the note repository.
-   Load notes at startup.
-   Persist note changes.
-   Handle database errors.

**Acceptance criteria:** - Notes survive application restarts. -
Database failures are shown clearly. - Repository operations are covered
by tests.

### Phase 4: Keep functionality

Tasks:

-   Pin and unpin.
-   Archive and restore.
-   Trash and restore.
-   Labels.
-   Colors.
-   Search.
-   Sorting.

**Acceptance criteria:** - All note states persist. - Filters produce
correct results. - Labels can be assigned to multiple notes. - Deleting
a label does not delete notes.

### Phase 5: Checklists and reminders

Tasks:

-   Add checklist note type or checklist mode.
-   Add, edit, complete, reorder, and delete items.
-   Add reminder timestamps.
-   Create Reminders view.
-   Display overdue and upcoming reminders.

**Acceptance criteria:** - Checklist state persists. - Reminder data
survives restarts. - The application does not claim to send background
notifications when it cannot.

### Phase 6: Import, export, and reliability

Tasks:

-   Markdown export.
-   JSON export.
-   JSON import.
-   Backup and restore.
-   Input validation.
-   Recovery and error handling.
-   Database migration tests.

**Acceptance criteria:** - Exported data can be read independently. -
Import validates data before changing the database. - Backups can be
restored. - Failed operations do not silently destroy data.

### Phase 7: Release polish

Tasks:

-   Add themes.
-   Improve responsive layout.
-   Add Markdown preview.
-   Add unit and integration tests.
-   Add GitHub Actions.
-   Build cross-platform binaries.
-   Write documentation.
-   Record a demo GIF.
-   Publish a tagged release.

**Acceptance criteria:** - CI passes. - README explains installation and
usage. - A new user can install and use the application without reading
the source code. - Release binaries are available for supported
platforms.

------------------------------------------------------------------------

## 15. Initial setup commands

On Windows, macOS, or Linux with Go installed:

``` bash
mkdir keepcli
cd keepcli

go mod init github.com/YOUR_USERNAME/keepcli

go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/lipgloss
go get github.com/charmbracelet/bubbles
```

Create an initial structure:

``` text
keepcli/
├── main.go
├── go.mod
└── go.sum
```

Run:

``` bash
go run .
```

Add more dependencies only when a milestone needs them. For example,
introduce SQLite when the dashboard and in-memory note operations are
working.

------------------------------------------------------------------------

## 16. GitHub repository quality

The repository should look and behave like a real open-source project.

### Recommended README sections

1.  Project name and tagline.
2.  Screenshot or demo GIF.
3.  Project overview.
4.  Features.
5.  Installation.
6.  Quick start.
7.  Keyboard shortcuts.
8.  Configuration.
9.  Data storage and backups.
10. Architecture overview.
11. Development setup.
12. Testing.
13. Roadmap.
14. Contributing.
15. License.

### Repository practices

-   Use meaningful commit messages.
-   Keep pull requests focused.
-   Create GitHub issues for planned features and bugs.
-   Use milestones for releases.
-   Add GitHub Actions for formatting, tests, and builds.
-   Tag releases semantically.
-   Document breaking changes.
-   Keep dependencies purposeful.
-   Add screenshots and a short demo to the README.

### Suggested labels for GitHub issues

-   `good first issue`
-   `bug`
-   `enhancement`
-   `documentation`
-   `ui`
-   `storage`
-   `testing`
-   `help wanted`

### Suggested release progression

-   `v0.1.0`: Interactive dashboard and in-memory notes.
-   `v0.2.0`: Note editor and SQLite persistence.
-   `v0.3.0`: Pinning, archive, trash, labels, colors.
-   `v0.4.0`: Search, checklists, and reminders.
-   `v0.5.0`: Import, export, and backups.
-   `v1.0.0`: Tested, documented, polished stable release.

These are planning targets, not commitments to release on a particular
schedule.

------------------------------------------------------------------------

## 17. Scope boundaries

To keep the project achievable, separate the first release from future
possibilities.

### Build first

-   Interactive dashboard.
-   Notes CRUD.
-   SQLite persistence.
-   Pinning.
-   Archive and Trash.
-   Labels.
-   Colors.
-   Search.
-   Standard keyboard navigation.

### Build after the core is stable

-   Checklists.
-   Reminders.
-   Markdown preview.
-   Import and export.
-   Themes.
-   Backup and restore.
-   FTS5 search.

### Future possibilities

-   Optional synchronization service.
-   Conflict resolution.
-   Multiple device support.
-   SSH-hosted TUI through Charm's Wish ecosystem.
-   Optional AI-assisted note search or summarization.
-   Attachments and richer note types.

Do not make cloud sync, AI, or attachments prerequisites for the
local-first product.

------------------------------------------------------------------------

## 18. Definition of done for v1.0

KeepCLI v1.0 is ready when:

-   [ ] Users can create, read, edit, and delete notes.
-   [ ] Notes persist in SQLite.
-   [ ] Users can pin and archive notes.
-   [ ] Deleted notes can be restored from Trash.
-   [ ] Users can create and assign labels.
-   [ ] Users can change note colors.
-   [ ] Search works across titles and content.
-   [ ] Checklist notes work reliably.
-   [ ] Reminders can be stored and viewed.
-   [ ] Import and export are documented and tested.
-   [ ] Keyboard navigation is consistent and documented.
-   [ ] No Vim-style navigation is included.
-   [ ] The UI works at different terminal sizes.
-   [ ] Errors are handled without unexpected data loss.
-   [ ] Tests and CI pass.
-   [ ] Installation instructions are complete.
-   [ ] A release and demo are published.

------------------------------------------------------------------------

## 19. Recommended first task

Do not start by implementing the entire architecture or database.

Start with a small Bubble Tea application that displays:

1.  A header showing `KEEPCLI`.
2.  A sidebar with Notes, Pinned, Reminders, Labels, Archive, and Trash.
3.  Four hardcoded sample note cards.
4.  Arrow-key navigation.
5.  Enter to open a note.
6.  Escape to return to the dashboard.
7.  `?` to display help.
8.  `q` to quit.

Use sample data initially. Once this works, implement note creation and
editing, then introduce SQLite.

The aim is to understand each layer and make deliberate engineering
decisions rather than copying a large generated codebase.

------------------------------------------------------------------------

## 20. Final product statement

**KeepCLI is a local-first, keyboard-driven note-taking application for
the terminal, inspired by Google Keep and built with Go and the Charm
ecosystem.**

It combines quick note capture, organization, search, checklists,
labels, colors, pinning, archiving, and reminders in a responsive
terminal interface.

The project is intended to be both a practical daily-use tool and a
substantial open-source learning project demonstrating Go, event-driven
UI design, SQLite, testing, cross-platform builds, and maintainable
software architecture.
