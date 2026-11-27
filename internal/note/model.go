package note

import (
	"time"

	"github.com/tahxin/keepcli/internal/checklist"
)

type Note struct {
	ID         int64
	Title      string
	Content    string
	Color      string
	Pinned     bool
	Archived   bool
	Deleted    bool
	Labels     []string
	Checklist  []checklist.ChecklistItem
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ReminderAt *time.Time
}
