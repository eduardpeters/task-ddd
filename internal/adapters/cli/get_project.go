package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/eduardpeters/task-ddd/internal/application/query"
	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

type ProjectGetter interface {
	Execute(ctx context.Context, request query.GetProjectRequest) (query.GetProjectResult, error)
}

type getProjectCommand struct {
	getter ProjectGetter
}

func NewGetProjectCommand(getter ProjectGetter) Command {
	return &getProjectCommand{getter}
}

func (gp *getProjectCommand) name() string {
	return "get-project"
}

func (gp *getProjectCommand) run(out io.Writer, args []string) int {
	fs := flag.NewFlagSet("get-project", flag.ContinueOnError)
	fs.SetOutput(out)
	id := fs.String("id", "", "project id")

	if err := fs.Parse(args); err != nil {
		return USER_ERROR
	}

	if *id == "" {
		writeOutput(out, "--id is required\n")
		return USER_ERROR
	}

	request := query.GetProjectRequest{ProjectID: *id}
	result, err := gp.getter.Execute(context.Background(), request)
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			writeOutput(out, fmt.Sprintf("A project with id %q does not exist\n", *id))
			return USER_ERROR
		}
		writeOutput(out, fmt.Sprintf("Unknown error: %v\n", err))
		return RUNTIME_ERROR
	}

	writeOutput(out, fmt.Sprintf("Created project:\nID: %s\nName: %s\nArchived: %v\n", result.ID, result.Name, result.Archived))
	return SUCCESS
}
