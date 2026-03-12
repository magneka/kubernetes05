---
name: run-tests
description: 'Run Go unit tests for the products-api. Use when: running tests, checking tests, verifying tests, testing code changes.'
argument-hint: 'Optional: package path (default: all packages)'
---

# Run Tests

Run the Go unit tests for the products-api application.

## When to Use

- After making code changes to verify nothing is broken
- Before building and deploying a new image
- When asked to run tests, check tests, or verify tests

## Prerequisites

- Docker installed and running

## Procedure

1. **Run all tests** with verbose output (uses Docker — no local Go needed):
   ```bash
   docker run --rm -v "$(pwd)/app:/app" -w /app golang:1.22-alpine sh -c "go mod tidy && go test ./... -v"
   ```
   If a specific package was requested (e.g., "handler tests"), run only that:
   ```bash
   docker run --rm -v "$(pwd)/app:/app" -w /app golang:1.22-alpine sh -c "go mod tidy && go test ./handler/... -v"
   ```

2. **Check for race conditions** (optional, if specifically requested — requires CGO):
   ```bash
   docker run --rm -v "$(pwd)/app:/app" -w /app golang:1.22-alpine sh -c "apk add --no-cache gcc musl-dev && go mod tidy && CGO_ENABLED=1 go test ./... -v -race"
   ```

4. **Report results** including:
   - Total number of tests run
   - Pass / fail count
   - Any failing test names and error messages
   - Overall PASS or FAIL status

## Test Structure

- `handler/testutil_test.go` — shared mock DB setup using `go-sqlmock`
- `handler/health_test.go` — health endpoint tests
- `handler/product_test.go` — product CRUD endpoint tests
- `handler/customer_test.go` — customer CRUD endpoint tests
- `handler/user_test.go` — user CRUD endpoint tests (includes password hash stripping verification)

## Notes

- Tests use `github.com/DATA-DOG/go-sqlmock` to mock MySQL — no running database needed.
- Tests run inside Docker using `golang:1.22-alpine` — no local Go installation required.
- Always run from the workspace root (the command mounts `app/` into the container).
