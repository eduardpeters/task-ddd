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
	getProject := query.NewGetProject(repo)
	app := cli.New(createProject, getProject, os.Stdout)
	os.Exit(app.Run(os.Args[1:]))
}
