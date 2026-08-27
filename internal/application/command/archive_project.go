package command

import (
	"context"
	"errors"
	"fmt"

	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

type ArchiveProject struct {
	projects project.Repository
}

func NewArchiveProject(projects project.Repository) *ArchiveProject {
	return &ArchiveProject{
		projects: projects,
	}
}

type ArchiveProjectRequest struct {
	ProjectID string
}

type ArchiveProjectResult struct {
	ID       string
	Name     string
	Archived bool
}

func (a *ArchiveProject) Execute(ctx context.Context, request ArchiveProjectRequest) (ArchiveProjectResult, error) {
	if request.ProjectID == "" {
		return ArchiveProjectResult{}, fmt.Errorf("project ID is required")
	}

	p, err := a.projects.FindByID(ctx, project.ID(request.ProjectID))
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			return ArchiveProjectResult{}, err
		}
		return ArchiveProjectResult{}, fmt.Errorf("archive project: %w", err)
	}

	p.Archive()

	err = a.projects.Save(ctx, p)
	if err != nil {
		return ArchiveProjectResult{}, fmt.Errorf("archive project: %w", err)
	}

	return ArchiveProjectResult{
		ID:       string(p.ID()),
		Name:     p.Name(),
		Archived: p.IsArchived(),
	}, nil
}
