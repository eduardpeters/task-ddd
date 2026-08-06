package cli_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/eduardpeters/task-ddd/internal/adapters/cli"
	"github.com/eduardpeters/task-ddd/internal/application/command"
	"github.com/eduardpeters/task-ddd/internal/application/query"
	"github.com/eduardpeters/task-ddd/internal/domain/project"
)

type mockCreateProject struct {
	calls   int
	lastReq command.CreateProjectRequest
	result  command.CreateProjectResult
	err     error
}

func (f *mockCreateProject) Execute(ctx context.Context, request command.CreateProjectRequest) (command.CreateProjectResult, error) {
	f.calls++
	f.lastReq = request
	return f.result, f.err
}

type mockGetProject struct {
	calls   int
	lastReq query.GetProjectRequest
	result  query.GetProjectResult
	err     error
}

func (f *mockGetProject) Execute(ctx context.Context, request query.GetProjectRequest) (query.GetProjectResult, error) {
	f.calls++
	f.lastReq = request
	return f.result, f.err
}

func newTestCLI(cp *mockCreateProject, gp *mockGetProject) (*cli.CLI, *bytes.Buffer) {
	var buf bytes.Buffer
	app := cli.New(cp, gp, &buf)
	return app, &buf
}

func TestRunNoArgs(t *testing.T) {
	cp := &mockCreateProject{}
	gp := &mockGetProject{}
	app, out := newTestCLI(cp, gp)

	code := app.Run([]string{})
	if code != cli.USER_ERROR {
		t.Errorf("expected exit code 2 for usage error, got %d", code)
	}
	if out.Len() == 0 {
		t.Error("expected usage text to be written, got empty output")
	}
	if cp.calls != 0 || gp.calls != 0 {
		t.Error("expected no use case to be invoked when no args given")
	}
}

func TestRunCreateProjectNoFlags(t *testing.T) {
	cp := &mockCreateProject{}
	gp := &mockGetProject{}
	app, out := newTestCLI(cp, gp)

	code := app.Run([]string{"create-project"})
	if code != cli.USER_ERROR {
		t.Errorf("expected exit code 2 for usage error, got %d", code)
	}
	if out.Len() == 0 {
		t.Error("expected missing flags text to be written, got empty output")
	}
	if cp.calls != 0 || gp.calls != 0 {
		t.Error("expected no use case to be invoked when no flags given")
	}
}

func TestRunCreateProjectMissingName(t *testing.T) {
	cp := &mockCreateProject{}
	gp := &mockGetProject{}
	app, out := newTestCLI(cp, gp)

	code := app.Run([]string{"create-project", "--id", "p-123"})
	if code != cli.USER_ERROR {
		t.Errorf("expected exit code 2 for usage error, got %d", code)
	}
	if out.Len() == 0 {
		t.Error("expected missing flags text to be written, got empty output")
	}
	if cp.calls != 0 || gp.calls != 0 {
		t.Error("expected no use case to be invoked when no flags given")
	}
}

func TestRunCreateProjectMissingID(t *testing.T) {
	cp := &mockCreateProject{}
	gp := &mockGetProject{}
	app, out := newTestCLI(cp, gp)

	code := app.Run([]string{"create-project", "--name", "Test"})
	if code != cli.USER_ERROR {
		t.Errorf("expected exit code 2 for usage error, got %d", code)
	}
	if out.Len() == 0 {
		t.Error("expected missing flags text to be written, got empty output")
	}
	if cp.calls != 0 || gp.calls != 0 {
		t.Error("expected no use case to be invoked when no flags given")
	}
}

func TestRunCreateProject(t *testing.T) {
	cp := &mockCreateProject{}
	gp := &mockGetProject{}
	app, out := newTestCLI(cp, gp)

	code := app.Run([]string{"create-project", "--id", "p-123", "--name", "Test"})
	if code != cli.SUCCESS {
		t.Errorf("expected exit code 0 for success, got %d", code)
	}
	if out.Len() == 0 {
		t.Error("expected project details to be written, got empty output")
	}
	if cp.calls != 1 {
		t.Errorf("expected create project use case to be invoked exactly once, got %d", cp.calls)
	}
	if gp.calls != 0 {
		t.Error("expected no other use case to be invoked")
	}
}

func TestRunCreateProjectDuplicate(t *testing.T) {
	cp := &mockCreateProject{err: project.ErrAlreadyExists}
	gp := &mockGetProject{}
	app, out := newTestCLI(cp, gp)

	code := app.Run([]string{"create-project", "--id", "p-123", "--name", "Test"})
	if code != cli.USER_ERROR {
		t.Errorf("expected exit code 2 for usage error, got %d", code)
	}
	if out.Len() == 0 {
		t.Error("expected project details to be written, got empty output")
	}
	if cp.calls != 1 {
		t.Errorf("expected create project use case to be invoked exactly once, got %d", cp.calls)
	}
	if gp.calls != 0 {
		t.Error("expected no other use case to be invoked")
	}
}

func TestRunGetProjectNoFlags(t *testing.T) {
	cp := &mockCreateProject{}
	gp := &mockGetProject{}
	app, out := newTestCLI(cp, gp)

	code := app.Run([]string{"get-project"})
	if code != cli.USER_ERROR {
		t.Errorf("expected exit code 2 for usage error, got %d", code)
	}
	if out.Len() == 0 {
		t.Error("expected missing flags text to be written, got empty output")
	}
	if cp.calls != 0 || gp.calls != 0 {
		t.Error("expected no use case to be invoked when no flags given")
	}
}

func TestRunGetMissingProject(t *testing.T) {
	cp := &mockCreateProject{}
	gp := &mockGetProject{err: project.ErrNotFound}
	app, out := newTestCLI(cp, gp)

	code := app.Run([]string{"get-project", "--id", "n0t"})
	if code != cli.SUCCESS {
		t.Errorf("expected exit code 0 for success, got %d", code)
	}

	if out.Len() == 0 {
		t.Error("expected project details to be written, got empty output")
	}
	if cp.calls != 0 {
		t.Error("expected no other use case to be invoked")
	}
	if gp.calls != 1 {
		t.Errorf("expected create project use case to be invoked exactly once, got %d", cp.calls)
	}
}

func TestRunGetProject(t *testing.T) {
	cp := &mockCreateProject{}
	gp := &mockGetProject{result: query.GetProjectResult{ID: "p-123", Name: "Test"}}
	app, out := newTestCLI(cp, gp)

	code := app.Run([]string{"get-project", "--id", "p-123"})
	if code != cli.SUCCESS {
		t.Errorf("expected exit code 0 for success, got %d", code)
	}

	if out.Len() == 0 {
		t.Error("expected project details to be written, got empty output")
	}
	if cp.calls != 0 {
		t.Error("expected no other use case to be invoked")
	}
	if gp.calls != 1 {
		t.Errorf("expected create project use case to be invoked exactly once, got %d", cp.calls)
	}
}
