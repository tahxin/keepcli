package storage

import (
	"context"
	"testing"

	"github.com/tahxin/keepcli/internal/note"
)

func TestLabelRepositoryCRUDAndAssignment(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	labelRepo := NewLabelRepository(db)
	noteRepo := NewNoteRepository(db)

	l, err := labelRepo.Create(ctx, "Work", "blue")
	if err != nil {
		t.Fatalf("create label: %v", err)
	}

	labels, err := labelRepo.List(ctx)
	if err != nil || len(labels) != 1 || labels[0].Name != "Work" {
		t.Fatalf("list labels failed: %v, len=%d", err, len(labels))
	}

	n, err := noteRepo.Create(ctx, note.Note{Title: "Task 1", Content: "Do thing"})
	if err != nil {
		t.Fatalf("create note: %v", err)
	}

	if err := labelRepo.Assign(ctx, n.ID, l.ID); err != nil {
		t.Fatalf("assign label: %v", err)
	}

	noteLabels, err := labelRepo.GetForNote(ctx, n.ID)
	if err != nil || len(noteLabels) != 1 || noteLabels[0].Name != "Work" {
		t.Fatalf("get labels for note failed: %v, len=%d", err, len(noteLabels))
	}

	if err := labelRepo.Unassign(ctx, n.ID, l.ID); err != nil {
		t.Fatalf("unassign label: %v", err)
	}

	noteLabels, err = labelRepo.GetForNote(ctx, n.ID)
	if err != nil || len(noteLabels) != 0 {
		t.Fatalf("expected 0 labels after unassign, got %d", len(noteLabels))
	}

	if err := labelRepo.Delete(ctx, l.ID); err != nil {
		t.Fatalf("delete label: %v", err)
	}
}

