// storage.go - Storage interface definitions
package storage

import (
	// Internal package imports
	"todoapp/internal/models"
)

// Storage defines the interface for todo persistence
// TODO: This interface allows us to swap storage implementations easily
//
//	(file, database, cloud storage, etc.)
type Storage interface {
	// Initialize storage system
	// TODO: Create data directory if it doesn't exist
	// TODO: Set up file permissions
	// TODO: Return error if initialization fails
	Initialize() error

	// Get all todos
	// TODO: Return all todo items sorted by creation date
	// TODO: Handle empty storage gracefully
	// TODO: Return error if reading fails
	GetAll() ([]models.Todo, error)

	// Get todo by ID
	// TODO: Return nil if todo not found
	// TODO: Return error if ID is invalid
	GetByID(id int) (*models.Todo, error)

	// Create new todo
	// TODO: Generate unique ID (auto-increment or UUID)
	// TODO: Set created_at timestamp
	// TODO: Return created todo with generated ID
	Create(todo *models.Todo) (*models.Todo, error)

	// Update existing todo
	// TODO: Only update provided fields
	// TODO: Set completed_at when marking as complete
	// TODO: Return error if todo not found
	Update(id int, updates *models.UpdateTodoRequest) (*models.Todo, error)

	// Delete todo by ID
	// TODO: Return error if todo not found
	// TODO: Physically remove from storage
	Delete(id int) error

	// Get storage statistics
	// TODO: Return total count, completed count, etc.
	// TODO: Useful for reporting and performance
	GetStats() (*models.TodoList, error)
}

// FileStorage implements Storage for file-based persistence
// TODO: Store data in JSON format for easy reading/writing
// TODO: Use atomic file operations to prevent data corruption
// TODO: Add file locking for concurrent access

// DatabaseStorage would implement Storage for database persistence
// TODO: Support SQLite for local development
// TODO: Support PostgreSQL for production
// TODO: Support other databases as needed
// TODO: Handle database migrations
type DatabaseStorage struct {
	// Database connection details
	// TODO: Support connection string
	// TODO: Handle connection pooling
	// TODO: Support multiple database types
	Connection string
}

// Storage factory function (planned):
// TODO: func NewStorage(storageType string, config map[string]interface{}) (Storage, error)

// Storage configuration (planned):
// TODO: const DefaultDataPath = "~/.todoapp/todos.json"
// TODO: const DefaultFileMode = 0644
