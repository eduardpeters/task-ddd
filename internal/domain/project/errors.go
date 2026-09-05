package project

import "errors"

var ErrNotFound = errors.New("project not found")
var ErrAlreadyExists = errors.New("project already exists")
var ErrProjectArchived = errors.New("project is archived")
var ErrHasOpenTasks = errors.New(("project has open tasks"))

var ErrTaskNotFound = errors.New("task not found")
var ErrInvalidTransition = errors.New("invalid task status transition")
