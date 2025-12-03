package tasks

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
)

type TaskRepository interface {
	Create(ctx context.Context, task Task) error
	FindByFilters(ctx context.Context, params FilterParams) ([]TaskResponse, error)
}

type taskRepositoryImpl struct {
	db *sql.DB
}

func NewTaskRepository(database *sql.DB) TaskRepository {
	return &taskRepositoryImpl{db: database}
}

func (r *taskRepositoryImpl) Create(ctx context.Context, task Task) error {
	query := `
		INSERT INTO tasks (title, description, priority, due_date, created_at)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err := r.db.Exec(query, task.Title, task.Description, task.Priority, task.DueDate.Format(time.RFC3339), time.Now().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("failed to insert task: %w", err)
	}

	return nil
}
func (r *taskRepositoryImpl) FindByFilters(ctx context.Context, params FilterParams) ([]TaskResponse, error) {
	baseQuery := "SELECT id, title, description, priority, due_date FROM tasks"
	var conditions []string
	var args []interface{}

	if params.SearchText != "" {
		conditions = append(conditions, "(title LIKE ? OR description LIKE ?)")
		searchTerm := "%" + params.SearchText + "%"
		args = append(args, searchTerm, searchTerm)
	}

	minP := params.MinPriority
	maxP := params.MaxPriority

	if minP > 0 && maxP > 0 && minP <= maxP {
		conditions = append(conditions, "priority BETWEEN ? AND ?")
		args = append(args, minP, maxP)
	} else if minP > 0 {
		conditions = append(conditions, "priority >= ?")
		args = append(args, minP)
	} else if maxP > 0 {
		conditions = append(conditions, "priority <= ?")
		args = append(args, maxP)
	}

	if params.MinDueDate != "" {
		conditions = append(conditions, "due_date >= ?")
		args = append(args, params.MinDueDate)
	}
	if params.MaxDueDate != "" {
		conditions = append(conditions, "due_date <= ?")
		args = append(args, params.MaxDueDate)
	}

	finalQuery := baseQuery
	if len(conditions) > 0 {
		finalQuery += " WHERE " + strings.Join(conditions, " AND ")
	}
	finalQuery += " ORDER BY due_date ASC, priority DESC"

	rows, err := r.db.Query(finalQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w. Query: %s", err, finalQuery)
	}
	defer rows.Close()

	responses := []TaskResponse{}
	for rows.Next() {
		var task Task
		var dueDateStr string

		err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Priority, &dueDateStr)
		if err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}

		if t, err := time.Parse(time.RFC3339, dueDateStr); err == nil {
			task.DueDate = t
		}

		responses = append(responses, TaskResponse{
			ID:          task.ID,
			Title:       task.Title,
			Description: task.Description,
			Priority:    task.Priority,
			DueDate:     task.DueDate.Format(time.RFC3339),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating through rows: %w", err)
	}

	return responses, nil
}
