package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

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

func TestChecklistOperationsAndReminders(t *testing.T) {
	db := openTestDB(t)
	repo := NewNoteRepository(db)
	ctx := context.Background()

	n, err := repo.Create(ctx, note.Note{Title: "Groceries", Content: "Buy food"})
	if err != nil {
		t.Fatalf("create note: %v", err)
	}

	it1, err := repo.AddChecklistItem(ctx, n.ID, "Apples")
	if err != nil {
		t.Fatalf("add checklist item 1: %v", err)
	}
	if it1.IsCompleted {
		t.Fatal("expected item to start incomplete")
	}

	it2, err := repo.AddChecklistItem(ctx, n.ID, "Milk")
	if err != nil {
		t.Fatalf("add checklist item 2: %v", err)
	}

	items, err := repo.GetChecklist(ctx, n.ID)
	if err != nil || len(items) != 2 {
		t.Fatalf("expected 2 items, got %d (err: %v)", len(items), err)
	}

	// Toggle item 1
	if err := repo.ToggleChecklistItem(ctx, it1.ID); err != nil {
		t.Fatalf("toggle item: %v", err)
	}

	items, err = repo.GetChecklist(ctx, n.ID)
	if err != nil || !items[0].IsCompleted {
		t.Fatalf("expected item 0 to be completed after toggle")
	}

	// Set reminder
	now := time.Now().UTC()
	if err := repo.SetReminder(ctx, n.ID, &now); err != nil {
		t.Fatalf("set reminder: %v", err)
	}

	notes, err := repo.List(ctx)
	if err != nil || len(notes) != 1 {
		t.Fatalf("list notes failed: %v", err)
	}
	if notes[0].ReminderAt == nil {
		t.Fatal("expected note to have reminder timestamp")
	}
	if len(notes[0].Checklist) != 2 {
		t.Fatalf("expected note to include 2 checklist items in List, got %d", len(notes[0].Checklist))
	}

	// Delete item 2
	if err := repo.DeleteChecklistItem(ctx, it2.ID); err != nil {
		t.Fatalf("delete item: %v", err)
	}
	items, err = repo.GetChecklist(ctx, n.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("expected 1 item after delete, got %d", len(items))
	}
}

func TestSoftDeleteAndRestore(t *testing.T) {
	db := openTestDB(t)
	repo := NewNoteRepository(db)
	ctx := context.Background()

	created, err := repo.Create(ctx, note.Note{Title: "Trash Me", Content: "Body"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := repo.SoftDelete(ctx, created.ID); err != nil {
		t.Fatalf("soft delete: %v", err)
	}

	active, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("expected 0 active notes after soft delete, got %d", len(active))
	}

	all, err := repo.ListAll(ctx)
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(all) != 1 || !all[0].Deleted {
		t.Fatalf("expected 1 deleted note in ListAll, got %+v", all)
	}

	if err := repo.Restore(ctx, created.ID); err != nil {
		t.Fatalf("restore: %v", err)
	}

	active, err = repo.List(ctx)
	if err != nil {
		t.Fatalf("list after restore: %v", err)
	}
	if len(active) != 1 || active[0].Deleted {
		t.Fatalf("expected 1 active note after restore, got %+v", active)
	}
}
