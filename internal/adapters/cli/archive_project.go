package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/eduardpeters/task-ddd/internal/application/command"
	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

type ProjectArchiver interface {
	Execute(ctx context.Context, request command.ArchiveProjectRequest) (command.ArchiveProjectResult, error)
}

type archiveProjectCommand struct {
	archiver ProjectArchiver
}

func NewArchiveProjectCommand(archiver ProjectArchiver) Command {
	return &archiveProjectCommand{archiver}
}

func (ap *archiveProjectCommand) name() string {
	return "archive-project"
}

func (ap *archiveProjectCommand) run(out io.Writer, args []string) int {
	fs := flag.NewFlagSet("archive-project", flag.ContinueOnError)
	fs.SetOutput(out)
	id := fs.String("id", "", "project id")

	if err := fs.Parse(args); err != nil {
		return USER_ERROR
	}

	if *id == "" {
		writeOutput(out, "--id is required\n")
		return USER_ERROR
	}

	request := command.ArchiveProjectRequest{ProjectID: *id}
	result, err := ap.archiver.Execute(context.Background(), request)
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			writeOutput(out, fmt.Sprintf("A project with id %q does not exist\n", *id))
			return USER_ERROR
		}
		writeOutput(out, fmt.Sprintf("Unknown error: %v\n", err))
		return RUNTIME_ERROR
	}

	writeOutput(out, fmt.Sprintf("Archived project:\nID: %s\nName: %s\nArchived: %v\n", result.ID, result.Name, result.Archived))
	return SUCCESS
}
