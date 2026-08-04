package query_test

import (
	"errors"
	"testing"

	"github.com/eduardpeters/task-ddd/internal/adapters/persistence/memory"
	"github.com/eduardpeters/task-ddd/internal/application/command"
	"github.com/eduardpeters/task-ddd/internal/application/query"
	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

func TestGetMissingProject(t *testing.T) {
	repository := memory.NewProjectRepository()
	q := query.NewGetProject(repository)
	request := query.GetProjectRequest{"p-123"}
	_, err := q.Execute(t.Context(), request)
	if err == nil {
		t.Fatalf("expected error on missing, got %v", err)
	}
	if !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("expected %v, got %v", project.ErrNotFound, err)
	}
}

func TestGetProject(t *testing.T) {
	repository := memory.NewProjectRepository()
	cmd := command.NewCreateProject(repository)
	createRequest := command.CreateProjectRequest{ProjectID: "p-123", Name: "Test"}
	_, err := cmd.Execute(t.Context(), createRequest)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	q := query.NewGetProject(repository)
	getRequest := query.GetProjectRequest{"p-123"}
	p, err := q.Execute(t.Context(), getRequest)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if p.ID != "p-123" {
		t.Errorf("wrong id, expected %q got %q", "p-123", p.ID)
	}
	if p.Name != "Test" {
		t.Errorf("wrong name, expected %q got %q", "Test", p.Name)
	}
}
