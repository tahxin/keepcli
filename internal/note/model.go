package note

import "time"

type Note struct {
	ID         int64
	Title      string
	Content    string
	Color      string
	Pinned     bool
	Archived   bool
	Deleted    bool
	Labels     []string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ReminderAt *time.Time
}
