// todo.go - Todo data models and structures
package models

import (
	"time"
)

// Todo represents a single todo item
type Todo struct {
	// Unique identifier for the todo item
	// TODO: Consider using UUID for better uniqueness
	ID int `json:"id"`

	// The actual todo task text
	// TODO: Add length validation (max 500 characters)
	// TODO: Add trim whitespace functionality
	Text string `json:"text"`

	// Completion status
	// TODO: Default should be false
	Completed bool `json:"completed"`

	// Creation timestamp
	// TODO: Should be set automatically when creating
	CreatedAt time.Time `json:"created_at"`

	// Completion timestamp
	// TODO: Should be set when completed
	// TODO: Should be nil if not completed
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	// Priority level (1=low, 2=medium, 3=high)
	// TODO: Add validation (1-3)
	// TODO: Default to medium priority
	Priority int `json:"priority"`
}

// NewTodoRequest represents the data needed to create a new todo
type NewTodoRequest struct {
	// Required: Todo text
	// TODO: Add validation for non-empty
	Text string `json:"text"`

	// Optional: Priority level
	// TODO: Default to 2 (medium)
	Priority int `json:"priority"`
}

// UpdateTodoRequest represents the data needed to update a todo
type UpdateTodoRequest struct {
	// Optional: New text
	// TODO: Add validation if provided
	Text *string `json:"text,omitempty"`

	// Optional: Completion status
	// TODO: Should accept boolean values
	Completed *bool `json:"completed,omitempty"`

	// Optional: Priority level
	// TODO: Add validation if provided
	Priority *int `json:"priority,omitempty"`
}

// TodoList represents a collection of todos
type TodoList struct {
	// List of todo items
	Todos []Todo `json:"todos"`

	// Total count of todos
	Total int `json:"total"`

	// Count of completed todos
	Completed int `json:"completed"`

	// Count of pending todos
	Pending int `json:"pending"`
}

// Validation methods (planned):
// TODO: func (t *Todo) Validate() error
// TODO: func (r *NewTodoRequest) Validate() error
// TODO: func (r *UpdateTodoRequest) Validate() error

// JSON methods (planned):
// TODO: func (t *Todo) ToJSON() ([]byte, error)
// TODO: func (t *Todo) FromJSON(data []byte) error

// Utility methods (planned):
// TODO: func (t *Todo) MarkComplete()
// TODO: func (t *Todo) MarkIncomplete()
// TODO: func (t *Todo) IsOverdue() bool
// TODO: func (l *TodoList) FilterByStatus(completed bool) []Todo
