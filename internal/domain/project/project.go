package project

import (
	"errors"
	"strings"
)

type ID string

type Project struct {
	id       ID
	name     string
	archived bool
}

func New(id ID, name string) (*Project, error) {
	name = strings.TrimSpace(name)

	if id == "" {
		return nil, errors.New("project ID cannot be empty")
	}

	if name == "" {
		return nil, errors.New("project name cannot be empty")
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
