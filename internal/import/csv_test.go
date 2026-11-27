package importjson_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tahxin/keepcli/internal/export"
	importjson "github.com/tahxin/keepcli/internal/import"
	"github.com/tahxin/keepcli/internal/note"
	"github.com/tahxin/keepcli/internal/storage"
)

func TestCSVImportExportRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	repo := storage.NewNoteRepository(db)

	// Create sample notes directly via repo
	n1 := note.Note{Title: "Title1", Content: "Content1", Color: "default"}
	n2 := note.Note{Title: "Title2", Content: "Content2", Color: "blue"}
	if _, err := repo.Create(context.Background(), n1); err != nil {
		t.Fatalf("create n1: %v", err)
	}
	if _, err := repo.Create(context.Background(), n2); err != nil {
		t.Fatalf("create n2: %v", err)
	}

	// Export to CSV
	csvPath := filepath.Join(dir, "notes.csv")
	if err := export.ExportAllCSV(repo, csvPath); err != nil {
		t.Fatalf("export csv: %v", err)
	}

	// Open fresh DB
	db.Close()
	os.Remove(dbPath)
	db2, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen db: %v", err)
	}
	defer db2.Close()
	repo2 := storage.NewNoteRepository(db2)

	// Import without replace
	if err := importjson.ImportAllCSV(repo2, csvPath, false); err != nil {
		t.Fatalf("import csv: %v", err)
	}
	notes, err := repo2.List(context.Background())
	if err != nil {
		t.Fatalf("list notes: %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("expected 2 notes after import, got %d", len(notes))
	}

	// Verify field content
	found := false
	for _, n := range notes {
		if n.Title == "Title1" && n.Content == "Content1" {
			found = true
		}
	}
	if !found {
		t.Fatal("Title1 note not found with correct content")
	}
}

func TestCSVImportReplace(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	repo := storage.NewNoteRepository(db)

	// Create a note
	n1 := note.Note{Title: "Replace Me", Content: "Original", Color: "default"}
	created, err := repo.Create(context.Background(), n1)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Export
	csvPath := filepath.Join(dir, "notes.csv")
	if err := export.ExportAllCSV(repo, csvPath); err != nil {
		t.Fatalf("export csv: %v", err)
	}

	// Modify the note in the DB
	created.Content = "Modified"
	if _, err := repo.Update(context.Background(), created); err != nil {
		t.Fatalf("update: %v", err)
	}

	// Import with replace — should restore "Original"
	if err := importjson.ImportAllCSV(repo, csvPath, true); err != nil {
		t.Fatalf("import csv replace: %v", err)
	}

	notes, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, n := range notes {
		if n.Title == "Replace Me" && n.Content != "Original" {
			t.Fatalf("replace did not restore content, got %q", n.Content)
		}
	}
}
