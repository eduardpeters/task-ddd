package project

import (
	"fmt"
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
		id:   id,
		name: name,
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

func (p *Project) AddTask(name string) (TaskID, error) {
	return 0, nil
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
	return []TaskView{}
}
