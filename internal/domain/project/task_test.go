package project

import (
	"errors"
	"testing"
)

var tests = []struct {
	name    string
	from    Status
	act     func(*Task) error
	want    Status
	wantErr error
}{
	{"new task without transition", StatusPending, func(t *Task) error { return nil }, StatusPending, nil},
	{"start from pending", StatusPending, (*Task).start, StatusInProgress, nil},
	{"start from in progress", StatusInProgress, (*Task).start, "", ErrInvalidTransition},
	{"start from complete", StatusDone, (*Task).start, "", ErrInvalidTransition},
	{"start from cancelled", StatusCancelled, (*Task).start, "", ErrInvalidTransition},
	{"complete from pending", StatusPending, (*Task).complete, "", ErrInvalidTransition},
	{"complete from in progress", StatusInProgress, (*Task).complete, StatusDone, nil},
	{"complete from complete", StatusDone, (*Task).complete, "", ErrInvalidTransition},
	{"complete from cancelled", StatusCancelled, (*Task).complete, "", ErrInvalidTransition},
	{"cancel from pending", StatusPending, (*Task).cancel, StatusCancelled, nil},
	{"cancel from in progress", StatusInProgress, (*Task).cancel, StatusCancelled, nil},
	{"cancel from complete", StatusDone, (*Task).cancel, "", ErrInvalidTransition},
	{"cancel from cancelled", StatusCancelled, (*Task).cancel, "", ErrInvalidTransition},
}

func TestStatusTransitions(t *testing.T) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := taskInStatus(t, tt.from)
			err := tt.act(task)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("unexpected error from status change: wanted %v got %v", tt.wantErr, err)
			}
			if tt.want != "" && task.status != tt.want {
				t.Errorf("incorrect final status: wanted %q got %q", tt.want, task.status)
			}
		})
	}
}

func taskInStatus(t testing.TB, status Status) *Task {
	t.Helper()

	task := newTask(TaskID(1), "test_task")
	if status == StatusPending {
		return task
	}
	if status == StatusCancelled {
		task.cancel()
		return task
	}
	task.start()
	if status == StatusDone {
		task.complete()
	}
	return task
}
