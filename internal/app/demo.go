package app

import (
    "context"
    "fmt"
    "os"
    "path/filepath"

    "github.com/charmbracelet/bubbletea"
    "github.com/tahxin/keepcli/internal/checklist"
    "github.com/tahxin/keepcli/internal/note"
    "github.com/tahxin/keepcli/internal/storage"
)

// RunDemo starts KeepCLI with a temporary in‑memory database filled with sample data.
// It is intended for quick demos and does not touch the user's real configuration.
func RunDemo() error {
    // 1. Create a temporary directory that will be cleaned up automatically.
    tmpDir, err := os.MkdirTemp("", "keepcli-demo-")
    if err != nil {
        return fmt.Errorf("create temp dir: %w", err)
    }
    // Ensure the directory (and the DB inside it) are removed when the demo exits.
    defer os.RemoveAll(tmpDir)

    // 2. Path to the temporary SQLite file.
    dbPath := filepath.Join(tmpDir, "keepcli.db")

    // 3. Open (and migrate) the database.
    db, err := storage.Open(dbPath)
    if err != nil {
        return fmt.Errorf("open demo db: %w", err)
    }
    defer db.Close()

    // 4. Repository to interact with notes.
    repo := storage.NewNoteRepository(db)

    // Helper to insert a note and ignore the returned note ID (demo purposes).
    addNote := func(n note.Note) {
        if _, err := repo.Create(context.Background(), n); err != nil {
            // In a demo we just print the error; continue with other notes.
            fmt.Fprintf(os.Stderr, "demo: failed to insert note %s: %v\n", n.Title, err)
        }
    }

    // 5. Populate a few representative notes.
    addNote(note.Note{Title: "Meeting notes", Content: "Discuss Q4 goals\nReview budget", Color: "yellow", Pinned: true})
    addNote(note.Note{Title: "Shopping list", Content: "Milk\nEggs\nBread", Color: "default"})
    addNote(note.Note{Title: "Project roadmap", Content: "Milestone 1\nMilestone 2", Color: "blue", Pinned: true})
    addNote(note.Note{Title: "Travel itinerary", Content: "Flight at 09:00\nHotel check‑in", Color: "green"})
    // Sample note with a checklist.
    addNote(note.Note{
        Title:   "Todo",
        Content: "Tasks for the week",
        Color:   "default",
        Checklist: []checklist.ChecklistItem{{ID: 1, Content: "Finish CS50", IsCompleted: true}, {ID: 2, Content: "Learn Go", IsCompleted: true}, {ID: 3, Content: "Build KeepCLI", IsCompleted: false}},
    })

    // 6. Launch the full‑screen UI using the demo repository.
    p := tea.NewProgram(NewWithRepo(repo), tea.WithMouseCellMotion())
    if _, err := p.Run(); err != nil {
        return fmt.Errorf("run UI: %w", err)
    }
    return nil
}
