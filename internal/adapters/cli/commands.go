package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/eduardpeters/task-ddd/internal/application/command"
	"github.com/eduardpeters/task-ddd/internal/application/query"
	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

const (
	SUCCESS       = 0
	RUNTIME_ERROR = 1
	USER_ERROR    = 2
)

type ProjectCreator interface {
	Execute(ctx context.Context, request command.CreateProjectRequest) (command.CreateProjectResult, error)
}

type ProjectGetter interface {
	Execute(ctx context.Context, request query.GetProjectRequest) (query.GetProjectResult, error)
}

type ProjectArchiver interface {
	Execute(ctx context.Context, request command.ArchiveProjectRequest) (command.ArchiveProjectResult, error)
}

type CLI struct {
	createProject  ProjectCreator
	getProject     ProjectGetter
	archiveProject ProjectArchiver
	out            io.Writer
}

func New(cp ProjectCreator, gp ProjectGetter, ap ProjectArchiver, out io.Writer) *CLI {
	return &CLI{cp, gp, ap, out}
}

func (c *CLI) Run(args []string) int {
	if len(args) == 0 {
		c.writeOutput("Usage: [create-project|get-project|archive-project] [flags]\n")
		return USER_ERROR
	}

	switch args[0] {
	case "create-project":
		return c.runCreateProject(args[1:])
	case "get-project":
		return c.runGetProject(args[1:])
	case "archive-project":
		return c.runArchiveProject(args[1:])
	default:
		c.writeOutput(fmt.Sprintf("unknown command: %q\n", args[0]))
		return USER_ERROR
	}
}

func (c *CLI) runCreateProject(args []string) int {
	fs := flag.NewFlagSet("create-project", flag.ContinueOnError)
	fs.SetOutput(c.out)
	id := fs.String("id", "", "project id")
	name := fs.String("name", "", "project name")

	if err := fs.Parse(args); err != nil {
		return USER_ERROR
	}

	if *id == "" || *name == "" {
		c.writeOutput("Both --id and --name are required\n")
		return USER_ERROR
	}

	request := command.CreateProjectRequest{ProjectID: *id, Name: *name}
	result, err := c.createProject.Execute(context.Background(), request)
	if err != nil {
		if errors.Is(err, project.ErrAlreadyExists) {
			c.writeOutput(fmt.Sprintf("A project with id %q already exists\n", *id))
			return USER_ERROR
		}
		c.writeOutput(fmt.Sprintf("Unknown error: %v\n", err))
		return RUNTIME_ERROR
	}

	c.writeOutput(fmt.Sprintf("Created project:\nID: %s\nName: %s\n", result.ID, request.Name))
	return SUCCESS
}

func (c *CLI) runGetProject(args []string) int {
	fs := flag.NewFlagSet("get-project", flag.ContinueOnError)
	fs.SetOutput(c.out)
	id := fs.String("id", "", "project id")

	if err := fs.Parse(args); err != nil {
		return USER_ERROR
	}

	if *id == "" {
		c.writeOutput("--id is required\n")
		return USER_ERROR
	}

	request := query.GetProjectRequest{ProjectID: *id}
	result, err := c.getProject.Execute(context.Background(), request)
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			c.writeOutput(fmt.Sprintf("A project with id %q does not exist\n", *id))
			return USER_ERROR
		}
		c.writeOutput(fmt.Sprintf("Unknown error: %v\n", err))
		return RUNTIME_ERROR
	}

	c.writeOutput(fmt.Sprintf("Created project:\nID: %s\nName: %s\nArchived: %v\n", result.ID, result.Name, result.Archived))
	return SUCCESS
}

func (c *CLI) runArchiveProject(args []string) int {
	fs := flag.NewFlagSet("archive-project", flag.ContinueOnError)
	fs.SetOutput(c.out)
	id := fs.String("id", "", "project id")

	if err := fs.Parse(args); err != nil {
		return USER_ERROR
	}

	if *id == "" {
		c.writeOutput("--id is required\n")
		return USER_ERROR
	}

	request := command.ArchiveProjectRequest{ProjectID: *id}
	result, err := c.archiveProject.Execute(context.Background(), request)
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			c.writeOutput(fmt.Sprintf("A project with id %q does not exist\n", *id))
			return USER_ERROR
		}
		c.writeOutput(fmt.Sprintf("Unknown error: %v\n", err))
		return RUNTIME_ERROR
	}

	c.writeOutput(fmt.Sprintf("Archived project:\nID: %s\nName: %s\nArchived: %v\n", result.ID, result.Name, result.Archived))
	return SUCCESS
}

func (c *CLI) writeOutput(s string) {
	c.out.Write([]byte(s))
}
