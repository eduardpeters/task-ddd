# task-ddd
Giving DDD a Go (pun intended)

### Scope

The application will manage projects and tasks. The same application is exposed through two inbound adapters:
- a command-line interface
- an HTTP JSON API

Use in-memory persistence initially, add a database later

The domain is simple, yet behavioural. Not CRUD-oriented.
Some basic operations include:
- Create a project
- Add a task
- Start a task
- Complete a task
- Cancel a task
- Archive a project

The models have business rules such as preventing invalid task status transitions or preventing a project with pending tasks from being archived.