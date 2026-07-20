package memory

import (
	"context"
	"sync"

	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

type ProjectRepository struct {
	mu       sync.RWMutex
	projects map[project.ID]*project.Project
}

func NewProjectRepository() *ProjectRepository {
	return &ProjectRepository{
		projects: make(map[project.ID]*project.Project),
	}
}

func (r *ProjectRepository) FindByID(ctx context.Context, id project.ID) (*project.Project, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.projects[id]
	if !ok {
		return nil, project.ErrNotFound
	}

	return p, nil
}

func (r *ProjectRepository) Save(
	ctx context.Context, p *project.Project,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.projects[p.ID()] = p
	return nil
}
