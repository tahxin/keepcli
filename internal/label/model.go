package label

import "time"

type Label struct {
	ID        int64
	Name      string
	Color     string
	CreatedAt time.Time
}
