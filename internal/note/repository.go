package note

import "context"

type Repository interface {
	List(ctx context.Context) ([]Note, error)
	Create(ctx context.Context, n Note) (Note, error)
	Update(ctx context.Context, n Note) (Note, error)
	Delete(ctx context.Context, id int64) error
}
