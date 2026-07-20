package query

import (
	"context"
	"fmt"

	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

type GetProject struct {
	projects project.Repository
}

func NewGetProject(projects project.Repository) *GetProject {
	return &GetProject{
		projects: projects,
	}
}

type GetProjectRequest struct {
	ProjectID string
}

type GetProjectResult struct {
	ID       string
	Name     string
	Archived bool
}

func (q *GetProject) Execute(ctx context.Context, request GetProjectRequest) (GetProjectResult, error) {
	if request.ProjectID == "" {
		return GetProjectResult{}, fmt.Errorf("project ID is required")
	}

	p, err := q.projects.FindByID(ctx, project.ID(request.ProjectID))
	if err != nil {
		return GetProjectResult{}, fmt.Errorf("find project: %w", err)
	}

	return GetProjectResult{
		ID:       string(p.ID()),
		Name:     p.Name(),
		Archived: p.IsArchived(),
	}, nil
}
