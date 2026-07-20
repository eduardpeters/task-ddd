package project

import "context"

type Repository interface {
	FindByID(ctx context.Context, id ID) (*Project, error)
}
