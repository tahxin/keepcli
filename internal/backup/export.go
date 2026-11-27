package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/tahxin/keepcli/internal/label"
	"github.com/tahxin/keepcli/internal/note"
)

func ExportJSON(ctx context.Context, noteRepo note.Repository, labelRepo label.Repository, w io.Writer) error {
	notes, err := noteRepo.List(ctx)
	if err != nil {
		return fmt.Errorf("list notes for export: %w", err)
	}

	payload := ExportPayload{
		Version:    "v0.5.0",
		ExportedAt: time.Now().UTC(),
		Notes:      make([]NoteData, 0, len(notes)),
	}

	if labelRepo != nil {
		labels, err := labelRepo.List(ctx)
		if err == nil {
			for _, l := range labels {
				payload.Labels = append(payload.Labels, LabelData{
					Name:  l.Name,
					Color: l.Color,
				})
			}
		}
	}

	for _, n := range notes {
		nd := NoteData{
			Title:      n.Title,
			Content:    n.Content,
			Color:      n.Color,
			Pinned:     n.Pinned,
			Archived:   n.Archived,
			Labels:     n.Labels,
			ReminderAt: n.ReminderAt,
			CreatedAt:  n.CreatedAt,
			UpdatedAt:  n.UpdatedAt,
		}
		if len(n.Checklist) > 0 {
			nd.Checklist = make([]ChecklistData, 0, len(n.Checklist))
			for _, it := range n.Checklist {
				nd.Checklist = append(nd.Checklist, ChecklistData{
					Content:     it.Content,
					IsCompleted: it.IsCompleted,
					Position:    it.Position,
				})
			}
		}
		payload.Notes = append(payload.Notes, nd)
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload); err != nil {
		return fmt.Errorf("encode export json: %w", err)
	}
	return nil
}

func ExportMarkdown(ctx context.Context, noteRepo note.Repository, targetDir string) error {
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return fmt.Errorf("create markdown export dir: %w", err)
	}

	notes, err := noteRepo.List(ctx)
	if err != nil {
		return fmt.Errorf("list notes for markdown export: %w", err)
	}

	for i, n := range notes {
		title := strings.TrimSpace(n.Title)
		if title == "" {
			title = "Untitled"
		}
		safeName := sanitizeFilename(title)
		fileName := fmt.Sprintf("%03d_%s.md", i+1, safeName)
		filePath := filepath.Join(targetDir, fileName)

		var sb strings.Builder
		sb.WriteString("# ")
		sb.WriteString(title)
		sb.WriteString("\n\n")

		var meta []string
		if n.Color != "" && n.Color != "default" {
			meta = append(meta, "Color: "+n.Color)
		}
		if n.Pinned {
			meta = append(meta, "Pinned: true")
		}
		if n.Archived {
			meta = append(meta, "Archived: true")
		}
		if len(n.Labels) > 0 {
			meta = append(meta, "Labels: "+strings.Join(n.Labels, " "))
		}
		if n.ReminderAt != nil {
			meta = append(meta, "Reminder: "+n.ReminderAt.Local().Format(time.RFC3339))
		}
		if len(meta) > 0 {
			sb.WriteString("> ")
			sb.WriteString(strings.Join(meta, " | "))
			sb.WriteString("\n\n")
		}

		if strings.TrimSpace(n.Content) != "" {
			sb.WriteString(n.Content)
			sb.WriteString("\n\n")
		}

		if len(n.Checklist) > 0 {
			sb.WriteString("## Checklist\n\n")
			for _, it := range n.Checklist {
				box := "[ ] "
				if it.IsCompleted {
					box = "[x] "
				}
				sb.WriteString("- ")
				sb.WriteString(box)
				sb.WriteString(it.Content)
				sb.WriteString("\n")
			}
			sb.WriteString("\n")
		}

		if err := os.WriteFile(filePath, []byte(sb.String()), 0o644); err != nil {
			return fmt.Errorf("write markdown note %s: %w", fileName, err)
		}
	}

	return nil
}

var invalidFilenameChars = regexp.MustCompile(`[^a-zA-Z0-9_\-]+`)

func sanitizeFilename(name string) string {
	clean := invalidFilenameChars.ReplaceAllString(name, "_")
	clean = strings.Trim(clean, "_")
	if len(clean) > 40 {
		clean = clean[:40]
	}
	if clean == "" {
		clean = "note"
	}
	return clean
}
