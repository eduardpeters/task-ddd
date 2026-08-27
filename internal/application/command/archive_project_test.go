package command_test

import (
	"errors"
	"testing"

	"github.com/eduardpeters/task-ddd/internal/adapters/persistence/memory"
	"github.com/eduardpeters/task-ddd/internal/application/command"
	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

func TestArchiveProject(t *testing.T) {
	repository := memory.NewProjectRepository()
	createRequest := command.CreateProjectRequest{"p-123", "Test"}
	created := ensureCreateProject(t, repository, createRequest)

	archiveCmd := command.NewArchiveProject(repository)
	archiveRequest := command.ArchiveProjectRequest{created.ID}
	p, err := archiveCmd.Execute(t.Context(), archiveRequest)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if p.ID != "p-123" {
		t.Errorf("wrong id, expected %q got %q", "p-123", p.ID)
	}
	if p.Name != "Test" {
		t.Errorf("wrong name, expected %q got %q", "Test", p.Name)
	}
	if !p.Archived {
		t.Error("project should be archived")
	}
}

func TestArchiveArchivedProject(t *testing.T) {
	repository := memory.NewProjectRepository()
	createRequest := command.CreateProjectRequest{"p-123", "Test"}
	created := ensureCreateProject(t, repository, createRequest)

	archiveCmd := command.NewArchiveProject(repository)
	archiveRequest := command.ArchiveProjectRequest{created.ID}
	_, err := archiveCmd.Execute(t.Context(), archiveRequest)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	p, err := archiveCmd.Execute(t.Context(), archiveRequest)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if p.ID != "p-123" {
		t.Errorf("wrong id, expected %q got %q", "p-123", p.ID)
	}
	if p.Name != "Test" {
		t.Errorf("wrong name, expected %q got %q", "Test", p.Name)
	}
	if !p.Archived {
		t.Error("project should be archived")
	}
}

func TestArchiveMissingProject(t *testing.T) {
	repository := memory.NewProjectRepository()
	cmd := command.NewArchiveProject(repository)
	request := command.ArchiveProjectRequest{"p-123"}
	_, err := cmd.Execute(t.Context(), request)
	if err == nil {
		t.Fatalf("expected error on missing project, got %v", err)
	}
	if !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("expected %v, got %v", project.ErrNotFound, err)
	}
}

func ensureCreateProject(t testing.TB, repository project.Repository, request command.CreateProjectRequest) command.CreateProjectResult {
	cmd := command.NewCreateProject(repository)
	p, err := cmd.Execute(t.Context(), request)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	return p
}
