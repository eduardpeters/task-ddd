package project

import (
	"errors"
	"strings"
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
			if p.IsArchived() {
				t.Errorf("incorrect archive stated, wanted %v for %v", true, p.IsArchived())
			}
		})
	}
}

func TestTasksEmpty(t *testing.T) {
	p := ensureNewProject(t, "p-123", "Test")
	tasks := p.Tasks()
	if len(tasks) != 0 {
		t.Errorf("unexpected tasks in empty project: wanted %d, got %d", 0, len(tasks))
	}
}

var newTaskTests = []struct {
	name    string
	titles  []string
	wantErr error
}{
	{"new task", []string{"task"}, nil},
	{"new task trimmed title", []string{" task "}, nil},
	{"new task empty title", []string{""}, ErrMissingValue},
	{"new task only whitespace", []string{"  "}, ErrMissingValue},
}

func TestAddTask(t *testing.T) {
	for _, tt := range newTaskTests {
		t.Run(tt.name, func(t *testing.T) {
			p := ensureNewProject(t, "p-123", "Test")
			titleMap := map[string]TaskID{}
			for _, title := range tt.titles {
				id, err := p.AddTask(title)
				if err != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("unexpected error: %v", err)
					}
					return
				}
				if tt.wantErr != nil {
					t.Fatalf("expected error: %v", err)
				}
				titleMap[strings.TrimSpace(title)] = id
			}

			tasks := p.Tasks()
			if len(tasks) != len(tt.titles) {
				t.Fatalf("incorrect task count on project: wanted %d, got %d", len(tt.titles), len(tasks))
			}
			for _, got := range tasks {
				recordedID, ok := titleMap[got.Title]
				if !ok {
					t.Fatalf("task %q was not added", got.Title)
				}
				if recordedID != got.ID {
					t.Errorf("incorrect recorded ID: wanted %d got %d", recordedID, got.ID)
				}
				if got.Status != StatusPending {
					t.Errorf("incorrect recorded status: wanted %q got %q", StatusPending, got.Status)
				}
			}

		})

	}

}

func ensureNewProject(t testing.TB, id ID, name string) *Project {
	t.Helper()
	p, err := New(id, name)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return p
}
