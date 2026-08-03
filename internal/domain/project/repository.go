package project

import "context"

type Repository interface {
	FindByID(ctx context.Context, id ID) (*Project, error)
	Save(ctx context.Context, p *Project) error
}
