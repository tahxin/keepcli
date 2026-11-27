package backup

import "time"

type ExportPayload struct {
	Version    string       `json:"version"`
	ExportedAt time.Time    `json:"exported_at"`
	Labels     []LabelData  `json:"labels,omitempty"`
	Notes      []NoteData   `json:"notes"`
}

type LabelData struct {
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

type ChecklistData struct {
	Content     string `json:"content"`
	IsCompleted bool   `json:"is_completed"`
	Position    int    `json:"position,omitempty"`
}

type NoteData struct {
	Title      string          `json:"title"`
	Content    string          `json:"content"`
	Color      string          `json:"color,omitempty"`
	Pinned     bool            `json:"pinned,omitempty"`
	Archived   bool            `json:"archived,omitempty"`
	Labels     []string        `json:"labels,omitempty"`
	Checklist  []ChecklistData `json:"checklist,omitempty"`
	ReminderAt *time.Time      `json:"reminder_at,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type ImportResult struct {
	NotesImported          int
	LabelsImported         int
	ChecklistItemsImported int
}
