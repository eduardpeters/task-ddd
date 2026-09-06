package project

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type ID string

type Project struct {
	id       ID
	name     string
	archived bool

	tasks      map[TaskID]*Task
	nextTaskID TaskID
}

func New(id ID, name string) (*Project, error) {
	name = strings.TrimSpace(name)

	if id == "" {
		return nil, fmt.Errorf("project ID cannot be empty: %w", ErrMissingValue)
	}

	if name == "" {
		return nil, fmt.Errorf("project name cannot be empty: %w", ErrMissingValue)
	}

	return &Project{
		id:         id,
		name:       name,
		archived:   false,
		tasks:      make(map[TaskID]*Task),
		nextTaskID: 1,
	}, nil
}

func (p *Project) ID() ID {
	return p.id
}

func (p *Project) Name() string {
	return p.name
}

func (p *Project) IsArchived() bool {
	return p.archived
}

func (p *Project) Archive() {
	p.archived = true
}

func (p *Project) AddTask(title string) (TaskID, error) {
	title = strings.TrimSpace(title)

	if title == "" {
		return 0, fmt.Errorf("task title cannot be empty: %w", ErrMissingValue)
	}

	t := newTask(p.nextTaskID, title)
	p.tasks[t.id] = t
	p.nextTaskID++
	return t.id, nil
}

func (p *Project) StartTask(id TaskID) (TaskView, error) {
	return TaskView{}, nil
}

func (p *Project) CompleteTask(id TaskID) (TaskView, error) {
	return TaskView{}, nil
}

func (p *Project) CancelTask(id TaskID) (TaskView, error) {
	return TaskView{}, nil
}

func (p *Project) Tasks() []TaskView {
	tasks := slices.Collect(maps.Values(p.tasks))
	views := make([]TaskView, len(tasks))
	for i, t := range tasks {
		views[i] = TaskView{t.id, t.title, t.status}
	}
	return views
}
