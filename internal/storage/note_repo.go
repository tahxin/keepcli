package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/tahxin/keepcli/internal/checklist"
	"github.com/tahxin/keepcli/internal/label"
	"github.com/tahxin/keepcli/internal/note"
)

type NoteRepository struct {
	db *sql.DB
}

func NewNoteRepository(db *sql.DB) *NoteRepository {
	return &NoteRepository{db: db}
}

func (r *NoteRepository) List(ctx context.Context) ([]note.Note, error) {
	return r.listWithQuery(ctx, `SELECT id, title, content, color, pinned, archived, deleted, created_at, updated_at, reminder_at FROM notes WHERE deleted = 0 ORDER BY pinned DESC, updated_at DESC, id DESC`)
}

func (r *NoteRepository) ListAll(ctx context.Context) ([]note.Note, error) {
	return r.listWithQuery(ctx, `SELECT id, title, content, color, pinned, archived, deleted, created_at, updated_at, reminder_at FROM notes ORDER BY pinned DESC, updated_at DESC, id DESC`)
}

func (r *NoteRepository) listWithQuery(ctx context.Context, query string) ([]note.Note, error) {
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	defer rows.Close()

	var notes []note.Note
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list notes rows: %w", err)
	}
	for i := range notes {
		lbls, err := r.GetNoteLabels(ctx, notes[i].ID)
		if err == nil && len(lbls) > 0 {
			notes[i].Labels = make([]string, 0, len(lbls))
			for _, l := range lbls {
				notes[i].Labels = append(notes[i].Labels, l.Name)
			}
		}
		items, err := r.GetChecklist(ctx, notes[i].ID)
		if err == nil && len(items) > 0 {
			notes[i].Checklist = items
		}
	}
	return notes, nil
}

func (r *NoteRepository) Create(ctx context.Context, n note.Note) (note.Note, error) {
	now := time.Now().UTC()
	if n.CreatedAt.IsZero() {
		n.CreatedAt = now
	}
	n.UpdatedAt = now
	if n.Color == "" {
		n.Color = "default"
	}
	res, err := r.db.ExecContext(ctx, `INSERT INTO notes(title, content, color, pinned, archived, deleted, created_at, updated_at, reminder_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`, n.Title, n.Content, n.Color, boolToInt(n.Pinned), boolToInt(n.Archived), boolToInt(n.Deleted), n.CreatedAt.Format(time.RFC3339Nano), n.UpdatedAt.Format(time.RFC3339Nano), timePtrToString(n.ReminderAt))
	if err != nil {
		return note.Note{}, fmt.Errorf("create note: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return note.Note{}, fmt.Errorf("create note id: %w", err)
	}
	n.ID = id
	return n, nil
}

func (r *NoteRepository) Update(ctx context.Context, n note.Note) (note.Note, error) {
	n.UpdatedAt = time.Now().UTC()
	if n.Color == "" {
		n.Color = "default"
	}
	_, err := r.db.ExecContext(ctx, `UPDATE notes SET title=?, content=?, color=?, pinned=?, archived=?, deleted=?, updated_at=?, reminder_at=? WHERE id=?`, n.Title, n.Content, n.Color, boolToInt(n.Pinned), boolToInt(n.Archived), boolToInt(n.Deleted), n.UpdatedAt.Format(time.RFC3339Nano), timePtrToString(n.ReminderAt), n.ID)
	if err != nil {
		return note.Note{}, fmt.Errorf("update note: %w", err)
	}
	return n, nil
}

func (r *NoteRepository) SoftDelete(ctx context.Context, id int64) error {
	nowStr := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := r.db.ExecContext(ctx, `UPDATE notes SET deleted = 1, pinned = 0, updated_at = ? WHERE id = ?`, nowStr, id)
	if err != nil {
		return fmt.Errorf("soft delete note: %w", err)
	}
	return nil
}

func (r *NoteRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM notes WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete note: %w", err)
	}
	return nil
}

func (r *NoteRepository) Pin(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notes SET pinned = 1 WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("pin note: %w", err)
	}
	return nil
}

func (r *NoteRepository) Unpin(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notes SET pinned = 0 WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("unpin note: %w", err)
	}
	return nil
}

func (r *NoteRepository) Archive(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notes SET archived = 1 WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("archive note: %w", err)
	}
	return nil
}

func (r *NoteRepository) Restore(ctx context.Context, id int64) error {
	nowStr := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := r.db.ExecContext(ctx, `UPDATE notes SET archived = 0, deleted = 0, updated_at = ? WHERE id = ?`, nowStr, id)
	if err != nil {
		return fmt.Errorf("restore note: %w", err)
	}
	return nil
}

func (r *NoteRepository) AssignLabel(ctx context.Context, noteID, labelID int64) error {
	_, err := r.db.ExecContext(ctx, `INSERT OR IGNORE INTO note_labels(note_id, label_id) VALUES(?, ?)`, noteID, labelID)
	if err != nil {
		return fmt.Errorf("assign label: %w", err)
	}
	return nil
}

func (r *NoteRepository) RemoveLabel(ctx context.Context, noteID, labelID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM note_labels WHERE note_id = ? AND label_id = ?`, noteID, labelID)
	if err != nil {
		return fmt.Errorf("remove label: %w", err)
	}
	return nil
}

func (r *NoteRepository) GetNoteLabels(ctx context.Context, noteID int64) ([]label.Label, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT l.id, l.name, l.color, l.created_at
		FROM labels l
		JOIN note_labels nl ON l.id = nl.label_id
		WHERE nl.note_id = ?
		ORDER BY l.name ASC
	`, noteID)
	if err != nil {
		return nil, fmt.Errorf("get note labels: %w", err)
	}
	defer rows.Close()

	var labels []label.Label
	for rows.Next() {
		var l label.Label
		var createdAt string
		if err := rows.Scan(&l.ID, &l.Name, &l.Color, &createdAt); err != nil {
			return nil, fmt.Errorf("scan note label: %w", err)
		}
		t, err := time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse label created_at: %w", err)
		}
		l.CreatedAt = t
		labels = append(labels, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get note labels rows: %w", err)
	}
	return labels, nil
}

func (r *NoteRepository) GetChecklist(ctx context.Context, noteID int64) ([]checklist.ChecklistItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, note_id, content, is_completed, position, created_at, updated_at
		FROM checklist_items
		WHERE note_id = ?
		ORDER BY position ASC, id ASC
	`, noteID)
	if err != nil {
		return nil, fmt.Errorf("get checklist items: %w", err)
	}
	defer rows.Close()

	var items []checklist.ChecklistItem
	for rows.Next() {
		var it checklist.ChecklistItem
		var isComp int
		var createdAt, updatedAt string
		if err := rows.Scan(&it.ID, &it.NoteID, &it.Content, &isComp, &it.Position, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan checklist item: %w", err)
		}
		it.IsCompleted = isComp == 1
		var err error
		it.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse created_at: %w", err)
		}
		it.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt)
		if err != nil {
			return nil, fmt.Errorf("parse updated_at: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get checklist items rows: %w", err)
	}
	return items, nil
}

func (r *NoteRepository) AddChecklistItem(ctx context.Context, noteID int64, content string) (checklist.ChecklistItem, error) {
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339Nano)
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO checklist_items(note_id, content, is_completed, position, created_at, updated_at)
		VALUES(?, ?, 0, (SELECT COALESCE(MAX(position), 0) + 1 FROM checklist_items WHERE note_id = ?), ?, ?)
	`, noteID, content, noteID, nowStr, nowStr)
	if err != nil {
		return checklist.ChecklistItem{}, fmt.Errorf("add checklist item: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return checklist.ChecklistItem{}, fmt.Errorf("checklist item last id: %w", err)
	}
	return checklist.ChecklistItem{
		ID:          id,
		NoteID:      noteID,
		Content:     content,
		IsCompleted: false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (r *NoteRepository) ToggleChecklistItem(ctx context.Context, itemID int64) error {
	nowStr := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := r.db.ExecContext(ctx, `
		UPDATE checklist_items
		SET is_completed = CASE WHEN is_completed = 1 THEN 0 ELSE 1 END,
		    updated_at = ?
		WHERE id = ?
	`, nowStr, itemID)
	if err != nil {
		return fmt.Errorf("toggle checklist item: %w", err)
	}
	return nil
}

func (r *NoteRepository) DeleteChecklistItem(ctx context.Context, itemID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM checklist_items WHERE id = ?`, itemID)
	if err != nil {
		return fmt.Errorf("delete checklist item: %w", err)
	}
	return nil
}

func (r *NoteRepository) SetReminder(ctx context.Context, noteID int64, reminderAt *time.Time) error {
	nowStr := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := r.db.ExecContext(ctx, `
		UPDATE notes
		SET reminder_at = ?, updated_at = ?
		WHERE id = ?
	`, timePtrToString(reminderAt), nowStr, noteID)
	if err != nil {
		return fmt.Errorf("set reminder: %w", err)
	}
	return nil
}

func scanNote(s scanner) (note.Note, error) {
	var n note.Note
	var pinned, archived, deleted int
	var createdAt, updatedAt string
	var reminderAt sql.NullString
	if err := s.Scan(&n.ID, &n.Title, &n.Content, &n.Color, &pinned, &archived, &deleted, &createdAt, &updatedAt, &reminderAt); err != nil {
		return note.Note{}, fmt.Errorf("scan note: %w", err)
	}
	n.Pinned = pinned == 1
	n.Archived = archived == 1
	n.Deleted = deleted == 1
	var err error
	n.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return note.Note{}, fmt.Errorf("parse created_at: %w", err)
	}
	n.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		return note.Note{}, fmt.Errorf("parse updated_at: %w", err)
	}
	if reminderAt.Valid {
		t, err := time.Parse(time.RFC3339Nano, reminderAt.String)
		if err != nil {
			return note.Note{}, fmt.Errorf("parse reminder_at: %w", err)
		}
		n.ReminderAt = &t
	}
	return n, nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func timePtrToString(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(time.RFC3339Nano)
}

type scanner interface {
	Scan(dest ...any) error
}
