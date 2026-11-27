package label

import "context"

type Repository interface {
	List(ctx context.Context) ([]Label, error)
	Create(ctx context.Context, name, color string) (Label, error)
	Rename(ctx context.Context, id int64, newName string) error
	Delete(ctx context.Context, id int64) error
	Assign(ctx context.Context, noteID, labelID int64) error
	Unassign(ctx context.Context, noteID, labelID int64) error
	GetForNote(ctx context.Context, noteID int64) ([]Label, error)
}
