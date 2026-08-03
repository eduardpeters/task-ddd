package project

import "errors"

var ErrNotFound = errors.New("project not found")
var ErrAlreadyExists = errors.New("project already exists")
