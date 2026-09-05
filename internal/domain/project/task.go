package project

import "fmt"

type TaskID int
type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
	StatusCancelled  Status = "cancelled"
)

type Task struct {
	id     TaskID
	title  string
	status Status
}

func newTask(id TaskID, title string) *Task {
	return &Task{id, title, StatusPending}
}

func (t *Task) start() error {
	if t.status != StatusPending {
		return fmt.Errorf("cannot start task %d in status %s: %w", t.id, t.status, ErrInvalidTransition)
	}
	t.status = StatusInProgress
	return nil
}

func (t *Task) complete() error {
	if t.status != StatusInProgress {
		return fmt.Errorf("cannot complete task %d in status %s: %w", t.id, t.status, ErrInvalidTransition)
	}
	t.status = StatusDone
	return nil
}

func (t *Task) cancel() error {
	if t.status == StatusDone || t.status == StatusCancelled {
		return fmt.Errorf("cannot complete task %d in status %s: %w", t.id, t.status, ErrInvalidTransition)
	}
	t.status = StatusCancelled
	return nil
}

type TaskView struct {
	ID     TaskID
	Title  string
	Status Status
}
