package tasks

import "time"

type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Priority    int       `json:"priority"` // 1 (low) to 5 (high)
	DueDate     time.Time `json:"dueDate"`
	CreatedAt   time.Time `json:"createdAt"`
}

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    int    `json:"priority"`
	// DueDate is expected in ISO 8601 format (e.g., "2025-12-31T00:00:00Z")
	DueDate string `json:"dueDate"`
}

type TaskResponse struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    int    `json:"priority"`
	DueDate     string `json:"dueDate"` // ISO 8601 string
}

type FilterParams struct {
	SearchText  string
	MinPriority int
	MaxPriority int
	MinDueDate  string // ISO 8601 string
	MaxDueDate  string // ISO 8601 string
}
