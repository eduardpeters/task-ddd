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

func TestAddTask(t *testing.T) {
	p := ensureNewProject(t, "p-123", "Test")
	taskTitle := "task"
	task, err := p.AddTask(taskTitle)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tasks := p.Tasks()
	if len(tasks) != 1 {
		t.Fatalf("incorrect task count on project: wanted %d, got %d", 1, len(tasks))
	}
	if task != tasks[0].ID {
		t.Errorf("incorrect recorded ID: wanted %d got %d", task, tasks[0].ID)
	}
	if tasks[0].Title != taskTitle {
		t.Errorf("incorrect recorded title: wanted %q got %q", taskTitle, tasks[0].Title)
	}
	if tasks[0].Status != StatusPending {
		t.Errorf("incorrect recorded status: wanted %q got %q", StatusPending, tasks[0].Status)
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
