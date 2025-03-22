package database

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite" // Use the pure Go SQLite implementation
	"university-task-manager/pkg/models"
)

// DB represents the database connection
type DB struct {
	*sqlx.DB
}

// New creates a new database connection
func New(dbPath string) (*DB, error) {
	db, err := sqlx.Connect("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &DB{db}, nil
}

// Initialize creates the necessary tables if they don't exist
func (db *DB) Initialize() error {
	// Create tasks table
	schema := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		due_date DATETIME NOT NULL,
		course TEXT NOT NULL, 
		priority TEXT NOT NULL,
		status TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	log.Println("Database initialized successfully")
	return nil
}

// GetTasks retrieves all tasks from the database
func (db *DB) GetTasks() ([]models.Task, error) {
	var tasks []models.Task
	err := db.Select(&tasks, "SELECT * FROM tasks ORDER BY due_date ASC")
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}
	return tasks, nil
}

// GetTaskByID retrieves a single task by ID
func (db *DB) GetTaskByID(id int) (models.Task, error) {
	var task models.Task
	err := db.Get(&task, "SELECT * FROM tasks WHERE id = ?", id)
	if err != nil {
		return models.Task{}, fmt.Errorf("failed to get task with ID %d: %w", id, err)
	}
	return task, nil
}

// CreateTask inserts a new task into the database
func (db *DB) CreateTask(req models.TaskRequest) (models.Task, error) {
	now := time.Now()
	
	result, err := db.Exec(`
		INSERT INTO tasks (title, description, due_date, course, priority, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Title, req.Description, req.DueDate, req.Course, req.Priority, req.Status, now, now)
	
	if err != nil {
		return models.Task{}, fmt.Errorf("failed to create task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Task{}, fmt.Errorf("failed to get last insert ID: %w", err)
	}

	return db.GetTaskByID(int(id))
}

// UpdateTask updates an existing task
func (db *DB) UpdateTask(id int, req models.TaskRequest) (models.Task, error) {
	now := time.Now()
	
	_, err := db.Exec(`
		UPDATE tasks 
		SET title = ?, description = ?, due_date = ?, course = ?, priority = ?, status = ?, updated_at = ?
		WHERE id = ?`,
		req.Title, req.Description, req.DueDate, req.Course, req.Priority, req.Status, now, id)
	
	if err != nil {
		return models.Task{}, fmt.Errorf("failed to update task with ID %d: %w", id, err)
	}

	return db.GetTaskByID(id)
}

// DeleteTask removes a task from the database
func (db *DB) DeleteTask(id int) error {
	_, err := db.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete task with ID %d: %w", id, err)
	}
	return nil
} 