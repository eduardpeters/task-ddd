package command_test

import (
	"errors"
	"testing"

	"github.com/eduardpeters/task-ddd/internal/adapters/persistence/memory"
	"github.com/eduardpeters/task-ddd/internal/application/command"
	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

func TestCreateProject(t *testing.T) {
	repository := memory.NewProjectRepository()
	cmd := command.NewCreateProject(repository)
	request := command.CreateProjectRequest{"p-123", "Test"}
	p, err := cmd.Execute(t.Context(), request)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if p.ID != "p-123" {
		t.Errorf("wrong id, expected %q got %q", "p-123", p.ID)
	}
	if p.Name != "Test" {
		t.Errorf("wrong name, expected %q got %q", "Test", p.Name)
	}
	if p.Archived {
		t.Error("a new project should not be archived")
	}
}

func TestCreateDuplicateProject(t *testing.T) {
	repository := memory.NewProjectRepository()
	cmd := command.NewCreateProject(repository)
	request := command.CreateProjectRequest{"p-123", "Test"}
	_, err := cmd.Execute(t.Context(), request)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	_, err = cmd.Execute(t.Context(), request)
	if err == nil {
		t.Fatalf("expected error on duplicate, got %v", err)
	}
	if !errors.Is(err, project.ErrAlreadyExists) {
		t.Fatalf("expected %v, got %v", project.ErrAlreadyExists, err)
	}
}
