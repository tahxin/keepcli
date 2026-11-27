package export

import (
    "context"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"

    "github.com/tahxin/keepcli/internal/storage"
)

// ExportAll writes all notes from the repository to the given destination file in JSON format.
// The JSON format is a slice of note.Note objects, preserving all fields including checklists and reminders.
func ExportAll(repo *storage.NoteRepository, dstPath string) error {
    // Retrieve all notes using a background context.
    notes, err := repo.List(context.Background())
    if err != nil {
        return fmt.Errorf("list notes: %w", err)
    }

    // Marshal to JSON with indentation for readability.
    data, err := json.MarshalIndent(notes, "", "  ")
    if err != nil {
        return fmt.Errorf("marshal json: %w", err)
    }

    // Ensure destination directory exists.
    if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
        return fmt.Errorf("create destination directory: %w", err)
    }

    // Write file.
    if err := os.WriteFile(dstPath, data, 0644); err != nil {
        return fmt.Errorf("write file %s: %w", dstPath, err)
    }
    return nil
}
