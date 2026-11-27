package export

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tahxin/keepcli/internal/storage"
)

// ExportAllCSV writes all notes from the repository to a CSV file.
// Columns: ID, Title, Content, Color, Pinned, Archived, Deleted, Labels, Checklist, CreatedAt, UpdatedAt, ReminderAt
func ExportAllCSV(repo *storage.NoteRepository, dst string) error {
	f, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("create csv file %s: %w", dst, err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	// Header row
	header := []string{"ID", "Title", "Content", "Color", "Pinned", "Archived", "Deleted", "Labels", "Checklist", "CreatedAt", "UpdatedAt", "ReminderAt"}
	if err := w.Write(header); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	notes, err := repo.List(context.Background())
	if err != nil {
		return fmt.Errorf("list notes: %w", err)
	}

	for _, n := range notes {
		// Serialize labels
		labels := ""
		if len(n.Labels) > 0 {
			labels = strings.Join(n.Labels, ";")
		}
		// Serialize checklist items
		checklistStr := ""
		if len(n.Checklist) > 0 {
			parts := make([]string, len(n.Checklist))
			for i, it := range n.Checklist {
				mark := " "
				if it.IsCompleted {
					mark = "✓"
				}
				parts[i] = fmt.Sprintf("[%s] %s", mark, it.Content)
			}
			checklistStr = strings.Join(parts, "; ")
		}
		// Reminder
		reminder := ""
		if n.ReminderAt != nil {
			reminder = n.ReminderAt.Format(time.RFC3339)
		}

		row := []string{
			strconv.FormatInt(n.ID, 10),
			n.Title,
			n.Content,
			n.Color,
			strconv.FormatBool(n.Pinned),
			strconv.FormatBool(n.Archived),
			strconv.FormatBool(n.Deleted),
			labels,
			checklistStr,
			n.CreatedAt.Format(time.RFC3339),
			n.UpdatedAt.Format(time.RFC3339),
			reminder,
		}
		if err := w.Write(row); err != nil {
			return fmt.Errorf("write row: %w", err)
		}
	}
	return nil
}
