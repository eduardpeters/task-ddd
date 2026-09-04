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

type ProjectCreator interface {
	Execute(ctx context.Context, request command.CreateProjectRequest) (command.CreateProjectResult, error)
}

type createProjectCommand struct {
	creator ProjectCreator
}

func NewCreateProjectCommand(creator ProjectCreator) Command {
	return &createProjectCommand{creator}
}

func (cp *createProjectCommand) name() string {
	return "create-project"
}

func (cp *createProjectCommand) run(out io.Writer, args []string) int {
	fs := flag.NewFlagSet("create-project", flag.ContinueOnError)
	fs.SetOutput(out)
	id := fs.String("id", "", "project id")
	name := fs.String("name", "", "project name")

	if err := fs.Parse(args); err != nil {
		return USER_ERROR
	}

	if *id == "" || *name == "" {
		writeOutput(out, "Both --id and --name are required\n")
		return USER_ERROR
	}

	request := command.CreateProjectRequest{ProjectID: *id, Name: *name}
	result, err := cp.creator.Execute(context.Background(), request)
	if err != nil {
		if errors.Is(err, project.ErrAlreadyExists) {
			writeOutput(out, fmt.Sprintf("A project with id %q already exists\n", *id))
			return USER_ERROR
		}
		writeOutput(out, fmt.Sprintf("Unknown error: %v\n", err))
		return RUNTIME_ERROR
	}

	writeOutput(out, fmt.Sprintf("Created project:\nID: %s\nName: %s\n", result.ID, request.Name))
	return SUCCESS
}
