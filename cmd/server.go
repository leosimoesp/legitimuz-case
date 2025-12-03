package cmd

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/case/api"
	"github.com/case/internal/tasks"
	_ "github.com/mattn/go-sqlite3"
)

func Run() {
	dbPath := "./task_manager.db"
	db, err := InitDB(dbPath)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer db.Close()
	log.Printf("Database connected successfully at %s", dbPath)

	taskRepo := tasks.NewTaskRepository(db)
	taskService := tasks.NewTaskService(taskRepo)
	taskApi := &api.TaskApi{Service: taskService}

	// Router setup
	mux := http.NewServeMux()
	mux.Handle("/tasks", taskApi)

	log.Println("Server starting on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func InitDB(dbPath string) (*sql.DB, error) {

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Create table if not exists
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		priority INTEGER NOT NULL,
		due_date TEXT NOT NULL, -- Stored as ISO 8601 string for easy sorting
		created_at TEXT NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create tasks table: %w", err)
	}

	return db, nil
}
