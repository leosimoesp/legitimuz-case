package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/case/internal/tasks"
)

type TaskApi struct {
	Service tasks.TaskService
}

func (h *TaskApi) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPost:
		h.CreateTask(w, r)
	case http.MethodGet:
		h.GetTasks(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		err := json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
		if err != nil {
			log.Printf("Failed to encode error response: %v", err)
		}
	}
}

func (h *TaskApi) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req tasks.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request payload"})
		if err != nil {
			log.Printf("Failed to encode error response: %v", err)
		}
		return
	}

	dueDate, err := time.Parse(time.RFC3339, req.DueDate)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(w).Encode(map[string]string{"error": "Invalid date format. Use ISO 8601 (e.g., 2025-12-31T00:00:00Z)"})
		if err != nil {
			log.Printf("Failed to encode error response: %v", err)
		}
		return
	}

	task := tasks.Task{
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		DueDate:     dueDate,
	}

	ctx := r.Context()
	response, err := h.Service.CreateTask(ctx, task)
	if err != nil {
		log.Printf("Service error creating task: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		err := json.NewEncoder(w).Encode(map[string]string{"error": "Failed to create task due to service error"})
		if err != nil {
			log.Printf("Failed to encode error response: %v", err)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

func (h *TaskApi) GetTasks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	params := tasks.FilterParams{
		SearchText: query.Get("searchText"),
		MinDueDate: query.Get("minDueDate"),
		MaxDueDate: query.Get("maxDueDate"),
	}

	if minP := query.Get("minPriority"); minP != "" {
		if val, err := strconv.Atoi(minP); err == nil {
			params.MinPriority = val
		}
	}
	if maxP := query.Get("maxPriority"); maxP != "" {
		if val, err := strconv.Atoi(maxP); err == nil {
			params.MaxPriority = val
		}
	}

	w.Header().Set("Content-Type", "application/json")
	ctx := r.Context()

	responses, err := h.Service.GetTasks(ctx, params)
	if err != nil {
		log.Printf("Service error getting tasks: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		if err := json.NewEncoder(w).Encode(map[string]string{"error": "Failed to retrieve tasks due to service error"}); err != nil {
			log.Printf("Failed to encode error response: %v", err)
		}
		return
	}

	if err := json.NewEncoder(w).Encode(responses); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}
