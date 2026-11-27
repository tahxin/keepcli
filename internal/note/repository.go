package note

import (
	"context"
	"time"

	"github.com/tahxin/keepcli/internal/checklist"
	"github.com/tahxin/keepcli/internal/label"
)

type Repository interface {
	List(ctx context.Context) ([]Note, error)
	ListAll(ctx context.Context) ([]Note, error)
	Create(ctx context.Context, n Note) (Note, error)
	Update(ctx context.Context, n Note) (Note, error)
	SoftDelete(ctx context.Context, id int64) error
	Delete(ctx context.Context, id int64) error

	// Pin and unpin
	Pin(ctx context.Context, id int64) error
	Unpin(ctx context.Context, id int64) error

	// Archive and restore
	Archive(ctx context.Context, id int64) error
	Restore(ctx context.Context, id int64) error

	// Labels
	AssignLabel(ctx context.Context, noteID, labelID int64) error
	RemoveLabel(ctx context.Context, noteID, labelID int64) error
	GetNoteLabels(ctx context.Context, noteID int64) ([]label.Label, error)

	// Checklists
	GetChecklist(ctx context.Context, noteID int64) ([]checklist.ChecklistItem, error)
	AddChecklistItem(ctx context.Context, noteID int64, content string) (checklist.ChecklistItem, error)
	ToggleChecklistItem(ctx context.Context, itemID int64) error
	DeleteChecklistItem(ctx context.Context, itemID int64) error

	// Reminders
	SetReminder(ctx context.Context, noteID int64, reminderAt *time.Time) error
}
