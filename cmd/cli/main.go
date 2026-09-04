package main

import (
	"os"

	"github.com/eduardpeters/task-ddd/internal/adapters/cli"
	"github.com/eduardpeters/task-ddd/internal/adapters/persistence/memory"
	"github.com/eduardpeters/task-ddd/internal/application/command"
	"github.com/eduardpeters/task-ddd/internal/application/query"
)

func main() {
	repo := memory.NewProjectRepository()
	createProject := command.NewCreateProject(repo)
	archiveProject := command.NewArchiveProject(repo)
	getProject := query.NewGetProject(repo)
	app := cli.New(os.Stdout, cli.NewCreateProjectCommand(createProject), cli.NewGetProjectCommand(getProject), cli.NewArchiveProjectCommand(archiveProject))
	os.Exit(app.Run(os.Args[1:]))
}
