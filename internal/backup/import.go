package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/tahxin/keepcli/internal/label"
	"github.com/tahxin/keepcli/internal/note"
)

func ImportJSON(ctx context.Context, noteRepo note.Repository, labelRepo label.Repository, r io.Reader) (*ImportResult, error) {
	var payload ExportPayload
	dec := json.NewDecoder(r)
	if err := dec.Decode(&payload); err != nil {
		return nil, fmt.Errorf("invalid json format: %w", err)
	}

	if payload.Notes == nil {
		return nil, fmt.Errorf("invalid backup: notes array is missing")
	}

	result := &ImportResult{}

	// Map existing labels to avoid duplicates
	labelIDMap := make(map[string]int64)
	if labelRepo != nil {
		existingLabels, err := labelRepo.List(ctx)
		if err == nil {
			for _, l := range existingLabels {
				labelIDMap[strings.ToLower(l.Name)] = l.ID
			}
		}

		for _, l := range payload.Labels {
			name := strings.TrimSpace(l.Name)
			if name == "" {
				continue
			}
			if _, exists := labelIDMap[strings.ToLower(name)]; !exists {
				created, err := labelRepo.Create(ctx, name, l.Color)
				if err == nil {
					labelIDMap[strings.ToLower(name)] = created.ID
					result.LabelsImported++
				}
			}
		}
	}

	for _, nd := range payload.Notes {
		n := note.Note{
			Title:      nd.Title,
			Content:    nd.Content,
			Color:      nd.Color,
			Pinned:     nd.Pinned,
			Archived:   nd.Archived,
			ReminderAt: nd.ReminderAt,
			CreatedAt:  nd.CreatedAt,
			UpdatedAt:  nd.UpdatedAt,
		}
		created, err := noteRepo.Create(ctx, n)
		if err != nil {
			return result, fmt.Errorf("create imported note: %w", err)
		}
		result.NotesImported++

		// Attach labels
		if labelRepo != nil {
			for _, lblName := range nd.Labels {
				cleanName := strings.TrimSpace(lblName)
				if cleanName == "" {
					continue
				}
				lblID, ok := labelIDMap[strings.ToLower(cleanName)]
				if !ok {
					newLbl, err := labelRepo.Create(ctx, cleanName, "default")
					if err == nil {
						lblID = newLbl.ID
						labelIDMap[strings.ToLower(cleanName)] = lblID
						result.LabelsImported++
					}
				}
				if lblID > 0 {
					_ = noteRepo.AssignLabel(ctx, created.ID, lblID)
				}
			}
		}

		// Attach checklist items
		for _, it := range nd.Checklist {
			if strings.TrimSpace(it.Content) == "" {
				continue
			}
			chkItem, err := noteRepo.AddChecklistItem(ctx, created.ID, it.Content)
			if err == nil {
				result.ChecklistItemsImported++
				if it.IsCompleted {
					_ = noteRepo.ToggleChecklistItem(ctx, chkItem.ID)
				}
			}
		}

		// Attach reminder
		if nd.ReminderAt != nil {
			_ = noteRepo.SetReminder(ctx, created.ID, nd.ReminderAt)
		}
	}

	return result, nil
}
