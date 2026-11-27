package search_test

import (
	"testing"

	"github.com/tahxin/keepcli/internal/note"
	"github.com/tahxin/keepcli/internal/search"
)

func TestFuzzyMatchNotes(t *testing.T) {
	notes := []note.Note{
		{Title: "Project Ideas", Content: "TUI Go app"},
		{Title: "Shopping List", Content: "Apples, Milk"},
	}
	results := search.FuzzyMatchNotes(notes, "prjct")
	if len(results) != 1 || results[0].Title != "Project Ideas" {
		t.Fatalf("expected 1 result 'Project Ideas', got %v", results)
	}
}
