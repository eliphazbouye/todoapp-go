# Go Todo CLI Project Structure

This document outlines the basic project structure for the Go Todo CLI application.

## Directory Structure

```
todoapp/
├── cmd/
│   └── todo/
│       └── main.go              # Main CLI application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── storage/
│   │   ├── file.go              # File-based storage implementation
│   │   └── storage.go           # Storage interface
│   ├── models/
│   │   └── todo.go              # Todo data models
│   ├── todo/
│   │   ├── handler.go           # Todo business logic handlers
│   │   └── service.go           # Todo business services
│   └── utils/
│       └── utils.go             # Utility functions
├── pkg/                          # Public libraries (for external use)
├── go.mod                        # Go module file
├── go.sum                        # Go module checksums
├── Makefile                      # Build and development automation
├── README.md                     # Project documentation
├── .gitignore                    # Git ignore file
└── docs/                         # Additional documentation
    └── API.md                    # API documentation (if needed)
```

## Key Components

### `cmd/todo/main.go`
- Main CLI entry point
- Command definitions and flag parsing
- Initialization of dependencies

### `internal/config/`
- Configuration management
- Environment variable handling
- Configuration file parsing

### `internal/storage/`
- Data persistence layer
- Interface definitions for different storage backends
- File-based storage implementation

### `internal/models/`
- Data structures and models
- Todo item structure
- Validation methods

### `internal/todo/`
- Business logic
- Todo CRUD operations
- Business rules and validations

### `internal/utils/`
- Utility functions
- Helper functions
- Common operations

## Development Workflow

1. **Build**: Use `make build` or `go build ./cmd/todo`
2. **Test**: Use `make test` or `go test ./...`
3. **Run**: Use `go run ./cmd/todo` or `./bin/todo`

## Features Structure

The CLI will support commands like:
- `todo add <task>` - Add a new todo
- `todo list` - List all todos
- `todo complete <id>` - Mark todo as complete
- `todo delete <id>` - Delete a todo
- `todo init` - Initialize storage