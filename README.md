# University Task Manager

A REST API built in Go for managing university tasks and assignments.

## Features

- CRUD operations for university tasks
- SQLite database for data persistence
- REST API for easy integration with frontend applications
- Tasks can be categorized by course, priority, and status

## Prerequisites

- Go 1.16 or higher
- SQLite3

## Installation

1. Clone the repository:
   ```
   git clone https://github.com/yourusername/university-task-manager.git
   cd university-task-manager
   ```

2. Install dependencies:
   ```
   go mod tidy
   ```

3. Build the application:
   ```
   go build -o task-manager.exe ./cmd/main.go
   ```

## Running the Application

Start the server:
```
./task-manager
```

The server will start at http://localhost:8080

## API Endpoints

### Tasks

- **GET /api/tasks** - Get all tasks
- **GET /api/tasks/:id** - Get a specific task
- **POST /api/tasks** - Create a new task
- **PUT /api/tasks/:id** - Update a task
- **DELETE /api/tasks/:id** - Delete a task

### Example Request Body for Creating/Updating a Task

```json
{
  "title": "Complete Math Homework",
  "description": "Chapters 5-7, problems 1-20",
  "due_date": "2025-04-15T23:59:59Z",
  "course": "Calculus II",
  "priority": "high",
  "status": "todo"
}
```

## Project Structure

- `cmd/` - Application entry point
- `pkg/` - Application packages
  - `models/` - Data models
  - `database/` - Database operations
  - `handlers/` - HTTP handlers
  - `router/` - HTTP router setup 