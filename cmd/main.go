package main

import (
	"log"
	"os"
	"path/filepath"

	"university-task-manager/pkg/database"
	"university-task-manager/pkg/router"
)

func main() {
	// Set up SQLite database
	dbPath := "./university_tasks.db"
	
	// Ensure the database directory exists
	dbDir := filepath.Dir(dbPath)
	if _, err := os.Stat(dbDir); os.IsNotExist(err) {
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			log.Fatalf("Failed to create database directory: %v", err)
		}
	}

	// Connect to the database
	db, err := database.New(dbPath)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize the database schema
	if err := db.Initialize(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Set up the router
	r := router.SetupRouter(db)

	// Start the server
	port := "8080"
	log.Printf("Server starting on port %s...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
} 