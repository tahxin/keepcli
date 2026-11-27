package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/tahxin/keepcli/internal/note"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestCreateAndListNotes(t *testing.T) {
	db := openTestDB(t)
	repo := NewNoteRepository(db)
	ctx := context.Background()
	_, err := repo.Create(ctx, note.Note{Title: "T", Content: "C"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	notes, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(notes) != 1 || notes[0].Title != "T" {
		t.Fatalf("unexpected notes: %+v", notes)
	}
}

func TestUpdateNote(t *testing.T) {
	db := openTestDB(t)
	repo := NewNoteRepository(db)
	ctx := context.Background()
	created, err := repo.Create(ctx, note.Note{Title: "Old", Content: "C"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	created.Title = "New"
	_, err = repo.Update(ctx, created)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	notes, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(notes) != 1 || notes[0].Title != "New" {
		t.Fatalf("unexpected notes: %+v", notes)
	}
}

func TestDeleteNote(t *testing.T) {
	db := openTestDB(t)
	repo := NewNoteRepository(db)
	ctx := context.Background()
	created, err := repo.Create(ctx, note.Note{Title: "T", Content: "C"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	notes, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(notes) != 0 {
		t.Fatalf("expected 0 notes, got %+v", notes)
	}
}


