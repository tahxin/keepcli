package importjson

import (
    "context"
    "encoding/json"
    "fmt"
    "io/ioutil"

    "github.com/tahxin/keepcli/internal/note"
    "github.com/tahxin/keepcli/internal/storage"
)

// ImportAll reads a JSON file containing a slice of note.Note and inserts them into the repository.
// If replace is true, existing notes with the same title are updated; otherwise new notes are created.
func ImportAll(srcPath string, repo *storage.NoteRepository, replace bool) error {
    data, err := ioutil.ReadFile(srcPath)
    if err != nil {
        return fmt.Errorf("read file %s: %w", srcPath, err)
    }
    var notes []note.Note
    if err := json.Unmarshal(data, &notes); err != nil {
        return fmt.Errorf("unmarshal json: %w", err)
    }

    // Simple import: create each note. If replace is true we try to update by title match.
    for _, n := range notes {
        if replace {
            // Find an existing note with same title.
            // This is a naive linear search – good enough for the demo.
            existing, err := findByTitle(repo, n.Title)
            if err != nil {
                return err
            }
            if existing != nil {
                n.ID = existing.ID // keep the same ID for update
                if _, err := repo.Update(context.Background(), n); err != nil {
                    return fmt.Errorf("update note %s: %w", n.Title, err)
                }
                continue
            }
        }
        // Create a new note (ID will be assigned by SQLite).
        if _, err := repo.Create(context.Background(), n); err != nil {
            return fmt.Errorf("create note %s: %w", n.Title, err)
        }
    }
    return nil
}

// findByTitle searches the repository for a note with the given title.
func findByTitle(repo *storage.NoteRepository, title string) (*note.Note, error) {
    notes, err := repo.List(context.Background())
    if err != nil {
        return nil, err
    }
    for _, n := range notes {
        if n.Title == title {
            // Return a copy to avoid mutating the slice element.
            copy := n
            return &copy, nil
        }
    }
    return nil, nil
}
