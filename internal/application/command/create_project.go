package command

import (
	"context"
	"errors"
	"fmt"

	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

type CreateProject struct {
	projects project.Repository
}

func NewCreateProject(projects project.Repository) *CreateProject {
	return &CreateProject{
		projects: projects,
	}
}

type CreateProjectRequest struct {
	ProjectID string
	Name      string
}

type CreateProjectResult struct {
	ID       string
	Name     string
	Archived bool
}

func (c *CreateProject) Execute(ctx context.Context, request CreateProjectRequest) (CreateProjectResult, error) {
	if request.ProjectID == "" {
		return CreateProjectResult{}, fmt.Errorf("project ID is required")
	}

	existing, err := c.projects.FindByID(ctx, project.ID(request.ProjectID))
	if err != nil && !errors.Is(err, project.ErrNotFound) {
		return CreateProjectResult{}, fmt.Errorf("create project: %w", err)
	}
	if existing != nil {
		return CreateProjectResult{}, project.ErrAlreadyExists
	}

	p, err := project.New(project.ID(request.ProjectID), request.Name)
	if err != nil {
		return CreateProjectResult{}, fmt.Errorf("create project: %w", err)
	}

	err = c.projects.Save(ctx, p)
	if err != nil {
		return CreateProjectResult{}, fmt.Errorf("create project: %w", err)
	}

	return CreateProjectResult{
		ID:       string(p.ID()),
		Name:     p.Name(),
		Archived: p.IsArchived(),
	}, nil
}
