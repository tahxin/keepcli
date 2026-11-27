package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/tahxin/keepcli/internal/note"
)

type NoteRepository struct {
	db *sql.DB
}

func NewNoteRepository(db *sql.DB) *NoteRepository {
	return &NoteRepository{db: db}
}

func (r *NoteRepository) List(ctx context.Context) ([]note.Note, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, title, content, color, pinned, archived, deleted, created_at, updated_at, reminder_at FROM notes WHERE deleted = 0 ORDER BY pinned DESC, updated_at DESC, id DESC`)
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
	res, err := r.db.ExecContext(ctx, `INSERT INTO notes(title, content, color, pinned, archived, deleted, created_at, updated_at, reminder_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		n.Title, n.Content, n.Color, boolToInt(n.Pinned), boolToInt(n.Archived), boolToInt(n.Deleted), n.CreatedAt.Format(time.RFC3339Nano), n.UpdatedAt.Format(time.RFC3339Nano), timePtrToString(n.ReminderAt))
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
	_, err := r.db.ExecContext(ctx, `UPDATE notes SET title=?, content=?, color=?, pinned=?, archived=?, deleted=?, updated_at=?, reminder_at=? WHERE id=?`,
		n.Title, n.Content, n.Color, boolToInt(n.Pinned), boolToInt(n.Archived), boolToInt(n.Deleted), n.UpdatedAt.Format(time.RFC3339Nano), timePtrToString(n.ReminderAt), n.ID)
	if err != nil {
		return note.Note{}, fmt.Errorf("update note: %w", err)
	}
	return n, nil
}

func (r *NoteRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM notes WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete note: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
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
