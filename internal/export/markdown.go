package export

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tahxin/keepcli/internal/note"
	"github.com/tahxin/keepcli/internal/storage"
)

// ExportAllMarkdown writes each note as an individual .md file in destDir.
// The file name is a sanitized version of the note title (or note-ID fallback).
func ExportAllMarkdown(repo *storage.NoteRepository, destDir string) error {
	notes, err := repo.List(context.Background())
	if err != nil {
		return fmt.Errorf("list notes: %w", err)
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("create dest dir: %w", err)
	}
	for _, n := range notes {
		name := sanitizeFileName(n.Title)
		if name == "" {
			name = fmt.Sprintf("note-%d", n.ID)
		}
		path := filepath.Join(destDir, name+".md")
		md := renderMarkdown(n)
		if err := os.WriteFile(path, []byte(md), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}
	return nil
}

// ---------- helpers -------------------------------------------------

func sanitizeFileName(s string) string {
	// Replace spaces with underscores and keep alphanum.
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteRune('_')
		default:
			// skip other characters
		}
	}
	return b.String()
}

func renderMarkdown(n note.Note) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", n.Title))
	if n.ReminderAt != nil {
		sb.WriteString(fmt.Sprintf("**Reminder:** %s\n\n", n.ReminderAt.Format(time.RFC1123)))
	}
	if len(n.Labels) > 0 {
		sb.WriteString(fmt.Sprintf("**Labels:** %s\n\n", strings.Join(n.Labels, ", ")))
	}
	sb.WriteString(n.Content)
	sb.WriteString("\n\n")
	if len(n.Checklist) > 0 {
		sb.WriteString("## Checklist\n\n")
		for _, it := range n.Checklist {
			box := "[ ]"
			if it.IsCompleted {
				box = "[x]"
			}
			sb.WriteString(fmt.Sprintf("- %s %s\n", box, it.Content))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}
