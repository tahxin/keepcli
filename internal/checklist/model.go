package checklist

import "time"

type ChecklistItem struct {
	ID          int64
	NoteID      int64
	Content     string
	IsCompleted bool
	Position    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
