package importjson

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tahxin/keepcli/internal/checklist"
	"github.com/tahxin/keepcli/internal/note"
	"github.com/tahxin/keepcli/internal/storage"
)

// ImportAllCSV reads a CSV file produced by ExportAllCSV and inserts the notes
// into the repository. If replace is true, notes with the same title are
// updated instead of creating duplicates.
func ImportAllCSV(repo *storage.NoteRepository, srcPath string, replace bool) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open csv file %s: %w", srcPath, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	// Read and discard header
	if _, err = r.Read(); err != nil {
		return fmt.Errorf("read header: %w", err)
	}

	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read record: %w", err)
		}
		if len(record) < 12 {
			return fmt.Errorf("record column mismatch: got %d columns, want 12", len(record))
		}

		title := record[1]
		content := record[2]
		color := record[3]
		pinned, _ := strconv.ParseBool(record[4])
		archived, _ := strconv.ParseBool(record[5])
		deleted, _ := strconv.ParseBool(record[6])

		var labels []string
		if record[7] != "" {
			labels = strings.Split(record[7], ";")
		}

		var checklistItems []checklist.ChecklistItem
		if record[8] != "" {
			parts := strings.Split(record[8], "; ")
			for _, p := range parts {
				if len(p) < 4 {
					continue
				}
				checked := strings.HasPrefix(p, "[✓]")
				txt := strings.TrimSpace(p[len("[✓]"):])
				if !checked {
					txt = strings.TrimSpace(p[len("[ ]"):])
				}
				checklistItems = append(checklistItems, checklist.ChecklistItem{
					Content:     txt,
					IsCompleted: checked,
				})
			}
		}

		createdAt, _ := time.Parse(time.RFC3339, record[9])
		updatedAt, _ := time.Parse(time.RFC3339, record[10])
		var reminderAt *time.Time
		if record[11] != "" {
			t, err := time.Parse(time.RFC3339, record[11])
			if err == nil {
				reminderAt = &t
			}
		}

		n := note.Note{
			Title:      title,
			Content:    content,
			Color:      color,
			Pinned:     pinned,
			Archived:   archived,
			Deleted:    deleted,
			Labels:     labels,
			Checklist:  checklistItems,
			CreatedAt:  createdAt,
			UpdatedAt:  updatedAt,
			ReminderAt: reminderAt,
		}

		if replace {
			existing, err := findByTitle(repo, title)
			if err != nil {
				return err
			}
			if existing != nil {
				n.ID = existing.ID
				if _, err := repo.Update(context.Background(), n); err != nil {
					return fmt.Errorf("update note %s: %w", title, err)
				}
				continue
			}
		}
		if _, err := repo.Create(context.Background(), n); err != nil {
			return fmt.Errorf("create note %s: %w", title, err)
		}
	}
	return nil
}
