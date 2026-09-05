package project

type TaskID int
type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
	StatusCancelled  Status = "cancelled"
)

type Task struct {
	id     ID
	title  string
	status Status
}

func (t *Task) start() {
	// Only for pending
}

func (t *Task) complete() {
	// Only for in progress
}

func (t *Task) cancel() {
	// Anytime
}

type TaskView struct {
	ID     TaskID
	Title  string
	Status Status
}
