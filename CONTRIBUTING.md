# Contributing

Thanks for your interest in Go Live Config Reloader.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./reloader/... -v`
- Run the race detector for concurrency changes: `go test -race ./reloader/...`

## Process

- Open an issue first for schema, validation, or API shape changes.
- Every behaviour change needs tests, including empty object, unknown fields, negative values, double Stop, zero interval, deleted file, and restore with an older timestamp.
- Reload failure must always keep the previous configuration live.
- Standard library only unless a dependency is clearly justified.
- One focused change per pull request, with test output in the description.
