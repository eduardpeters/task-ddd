package project

import (
	"errors"
	"testing"
)

var newProjectTests = []struct {
	name      string
	inputID   ID
	inputName string
	wantErr   error
}{
	{"new project", ID("p-123"), "Test", nil},
	{"fails empty ID", ID(""), "Test", ErrMissingValue},
	{"fails whitespace ID", ID(" "), "Test", ErrMissingValue},
	{"fails empty name", ID("p-123"), "", ErrMissingValue},
	{"fails whitespace name", ID("p-123"), " ", ErrMissingValue},
}

func TestNewProject(t *testing.T) {
	for _, tt := range newProjectTests {
		t.Run(tt.inputName, func(t *testing.T) {
			p, err := New(tt.inputID, tt.inputName)
			if err != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			if p.ID() != tt.inputID {
				t.Errorf("incorrect project ID: wanted %q got %q", tt.inputID, p.ID())
			}
			if p.Name() != tt.inputName {
				t.Errorf("incorrect project name: wanted %q got %q", tt.inputName, p.Name())
			}
		})
	}
}
