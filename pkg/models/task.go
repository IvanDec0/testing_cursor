package models

import (
	"time"
)

// Task represents a university task
type Task struct {
	ID          int       `json:"id" db:"id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	DueDate     time.Time `json:"due_date" db:"due_date"`
	Course      string    `json:"course" db:"course"`
	Priority    string    `json:"priority" db:"priority"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// TaskRequest is the struct used for creating or updating a task
type TaskRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date" binding:"required"`
	Course      string    `json:"course" binding:"required"`
	Priority    string    `json:"priority" binding:"required,oneof=low medium high"`
	Status      string    `json:"status" binding:"required,oneof=todo in_progress completed"`
} 