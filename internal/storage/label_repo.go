package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/tahxin/keepcli/internal/label"
)

type LabelRepository struct {
	db *sql.DB
}

func NewLabelRepository(db *sql.DB) *LabelRepository {
	return &LabelRepository{db: db}
}

func (r *LabelRepository) List(ctx context.Context) ([]label.Label, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, color, created_at FROM labels ORDER BY name ASC`)
	if err != nil {
		return nil, fmt.Errorf("list labels: %w", err)
	}
	defer rows.Close()

	var labels []label.Label
	for rows.Next() {
		var l label.Label
		var createdAt string
		if err := rows.Scan(&l.ID, &l.Name, &l.Color, &createdAt); err != nil {
			return nil, fmt.Errorf("scan label: %w", err)
		}
		t, err := time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse label created_at: %w", err)
		}
		l.CreatedAt = t
		labels = append(labels, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list labels rows: %w", err)
	}
	return labels, nil
}

func (r *LabelRepository) Create(ctx context.Context, name, color string) (label.Label, error) {
	now := time.Now().UTC()
	if color == "" {
		color = "default"
	}
	res, err := r.db.ExecContext(ctx, `INSERT INTO labels(name, color, created_at) VALUES(?, ?, ?)`, name, color, now.Format(time.RFC3339Nano))
	if err != nil {
		return label.Label{}, fmt.Errorf("create label: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return label.Label{}, fmt.Errorf("label last insert id: %w", err)
	}
	return label.Label{ID: id, Name: name, Color: color, CreatedAt: now}, nil
}

func (r *LabelRepository) Rename(ctx context.Context, id int64, newName string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE labels SET name = ? WHERE id = ?`, newName, id)
	if err != nil {
		return fmt.Errorf("rename label: %w", err)
	}
	return nil
}

func (r *LabelRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM labels WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete label: %w", err)
	}
	return nil
}

func (r *LabelRepository) Assign(ctx context.Context, noteID, labelID int64) error {
	_, err := r.db.ExecContext(ctx, `INSERT OR IGNORE INTO note_labels(note_id, label_id) VALUES(?, ?)`, noteID, labelID)
	if err != nil {
		return fmt.Errorf("assign label: %w", err)
	}
	return nil
}

func (r *LabelRepository) Unassign(ctx context.Context, noteID, labelID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM note_labels WHERE note_id = ? AND label_id = ?`, noteID, labelID)
	if err != nil {
		return fmt.Errorf("unassign label: %w", err)
	}
	return nil
}

func (r *LabelRepository) GetForNote(ctx context.Context, noteID int64) ([]label.Label, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT l.id, l.name, l.color, l.created_at
		FROM labels l
		JOIN note_labels nl ON l.id = nl.label_id
		WHERE nl.note_id = ?
		ORDER BY l.name ASC
	`, noteID)
	if err != nil {
		return nil, fmt.Errorf("get labels for note: %w", err)
	}
	defer rows.Close()

	var labels []label.Label
	for rows.Next() {
		var l label.Label
		var createdAt string
		if err := rows.Scan(&l.ID, &l.Name, &l.Color, &createdAt); err != nil {
			return nil, fmt.Errorf("scan label for note: %w", err)
		}
		t, err := time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse label created_at: %w", err)
		}
		l.CreatedAt = t
		labels = append(labels, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get labels for note rows: %w", err)
	}
	return labels, nil
}
