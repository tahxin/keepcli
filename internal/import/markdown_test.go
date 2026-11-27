package importjson_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/tahxin/keepcli/internal/export"
	importjson "github.com/tahxin/keepcli/internal/import"
	"github.com/tahxin/keepcli/internal/note"
	"github.com/tahxin/keepcli/internal/storage"
)

func TestMarkdownImportExportRoundTrip(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	db1, err := storage.Open(filepath.Join(tmpDir, "src.db"))
	if err != nil {
		t.Fatalf("open src db: %v", err)
	}
	defer db1.Close()

	repo1 := storage.NewNoteRepository(db1)
	if _, err := repo1.Create(ctx, note.Note{
		Title:   "Markdown Note",
		Content: "Hello markdown world",
	}); err != nil {
		t.Fatalf("create note: %v", err)
	}

	mdDir := filepath.Join(tmpDir, "md")
	if err := export.ExportAllMarkdown(repo1, mdDir); err != nil {
		t.Fatalf("export markdown: %v", err)
	}

	db2, err := storage.Open(filepath.Join(tmpDir, "dst.db"))
	if err != nil {
		t.Fatalf("open dst db: %v", err)
	}
	defer db2.Close()

	repo2 := storage.NewNoteRepository(db2)
	if err := importjson.ImportAllMarkdown(repo2, mdDir, false); err != nil {
		t.Fatalf("import markdown: %v", err)
	}

	notes, err := repo2.List(ctx)
	if err != nil {
		t.Fatalf("list dst notes: %v", err)
	}
	if len(notes) != 1 || notes[0].Title != "Markdown Note" {
		t.Fatalf("unexpected imported notes: %+v", notes)
	}
}
