# Todo CLI

A simple, fast, and efficient command-line Todo application built in Go.

## Features

- ✅ Add new todos
- ✅ List all todos
- ✅ Mark todos as complete
- ✅ Delete todos
- ✅ Persistent storage
- ✅ Simple and intuitive CLI interface

## Installation

```bash
# Clone the repository
git clone <repository-url>
cd todoapp

# Build the application
make build

# Or install using go install
go install ./cmd/todo
```

## Usage

```bash
# Initialize storage (creates default data file)
todo init

# Add a new todo
todo add "Complete the project documentation"

# List all todos
todo list

# Mark a todo as complete (use ID from list command)
todo complete 1

# Delete a todo
todo delete 1

# Show help
todo --help
```

## Project Structure

```
todoapp/
├── cmd/todo/              # Main CLI application
├── internal/              # Private application code
│   ├── config/            # Configuration management
│   ├── storage/           # Data persistence
│   ├── models/            # Data models
│   ├── todo/              # Business logic
│   └── utils/             # Utility functions
├── pkg/                   # Public libraries
├── Makefile               # Build automation
├── PROJECT_STRUCTURE.md   # Detailed structure documentation
└── README.md             # This file
```

## Development

### Prerequisites
- Go 1.19 or later

### Building
```bash
make build              # Build the application
make test               # Run tests
make lint               # Run linting
make clean              # Clean build artifacts
```

### Adding New Features
1. Create new business logic in `internal/todo/`
2. Add data models to `internal/models/`
3. Extend storage if needed in `internal/storage/`
4. Update CLI commands in `cmd/todo/main.go`

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.