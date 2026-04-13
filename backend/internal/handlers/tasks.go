package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"taskflow/internal/database"
	"taskflow/internal/middleware"
	"taskflow/internal/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type TaskHandler struct {
	db *database.DB
}

func NewTaskHandler(db *database.DB) *TaskHandler {
	return &TaskHandler{db: db}
}

func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	vars := mux.Vars(r)
	projectID, err := uuid.Parse(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid project id", nil)
		return
	}

	// Check access
	var hasAccess bool
	err = h.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM projects p
			LEFT JOIN tasks t ON t.project_id = p.id
			WHERE p.id = $1 AND (p.owner_id = $2 OR t.assignee_id = $2)
		)
	`, projectID, userID).Scan(&hasAccess)

	if err != nil || !hasAccess {
		respondError(w, http.StatusForbidden, "forbidden", nil)
		return
	}

	query := "SELECT id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at FROM tasks WHERE project_id = $1"
	args := []interface{}{projectID}
	argCount := 2

	// Filter by status
	if status := r.URL.Query().Get("status"); status != "" {
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, status)
		argCount++
	}

	// Filter by assignee
	if assigneeStr := r.URL.Query().Get("assignee"); assigneeStr != "" {
		assigneeID, err := uuid.Parse(assigneeStr)
		if err == nil {
			query += fmt.Sprintf(" AND assignee_id = $%d", argCount)
			args = append(args, assigneeID)
		}
	}

	query += " ORDER BY created_at DESC"

	rows, err := h.db.Query(query, args...)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error fetching tasks", nil)
		return
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.ProjectID, &t.AssigneeID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			respondError(w, http.StatusInternalServerError, "error scanning tasks", nil)
			return
		}
		tasks = append(tasks, t)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{"tasks": tasks})
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	vars := mux.Vars(r)
	projectID, err := uuid.Parse(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid project id", nil)
		return
	}

	// Check access
	var hasAccess bool
	err = h.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM projects WHERE id = $1 AND owner_id = $2
		)
	`, projectID, userID).Scan(&hasAccess)

	if err != nil || !hasAccess {
		respondError(w, http.StatusForbidden, "forbidden", nil)
		return
	}

	var req models.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	fields := make(map[string]string)
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "is required"
	}
	if req.Priority != "" && req.Priority != "low" && req.Priority != "medium" && req.Priority != "high" {
		fields["priority"] = "must be low, medium, or high"
	}

	if len(fields) > 0 {
		respondError(w, http.StatusBadRequest, "validation failed", fields)
		return
	}

	priority := req.Priority
	if priority == "" {
		priority = "medium"
	}

	var task models.Task
	err = h.db.QueryRow(`
		INSERT INTO tasks (title, description, priority, project_id, assignee_id, due_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at
	`, req.Title, req.Description, priority, projectID, req.AssigneeID, req.DueDate).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority,
		&task.ProjectID, &task.AssigneeID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt,
	)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "error creating task", nil)
		return
	}

	respondJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	vars := mux.Vars(r)
	taskID, err := uuid.Parse(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid task id", nil)
		return
	}

	var req models.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Validate status and priority
	if req.Status != nil && *req.Status != "todo" && *req.Status != "in_progress" && *req.Status != "done" {
		respondError(w, http.StatusBadRequest, "validation failed", map[string]string{"status": "must be todo, in_progress, or done"})
		return
	}
	if req.Priority != nil && *req.Priority != "low" && *req.Priority != "medium" && *req.Priority != "high" {
		respondError(w, http.StatusBadRequest, "validation failed", map[string]string{"priority": "must be low, medium, or high"})
		return
	}

	// Check if task exists and user has access
	var projectID uuid.UUID
	err = h.db.QueryRow("SELECT project_id FROM tasks WHERE id = $1", taskID).Scan(&projectID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "not found", nil)
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error fetching task", nil)
		return
	}

	var hasAccess bool
	err = h.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM projects p
			LEFT JOIN tasks t ON t.project_id = p.id
			WHERE p.id = $1 AND (p.owner_id = $2 OR t.assignee_id = $2)
		)
	`, projectID, userID).Scan(&hasAccess)

	if err != nil || !hasAccess {
		respondError(w, http.StatusForbidden, "forbidden", nil)
		return
	}

	// Build update query
	updates := []string{}
	args := []interface{}{}
	argCount := 1

	if req.Title != nil && strings.TrimSpace(*req.Title) != "" {
		updates = append(updates, fmt.Sprintf("title = $%d", argCount))
		args = append(args, *req.Title)
		argCount++
	}

	if req.Description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argCount))
		args = append(args, *req.Description)
		argCount++
	}

	if req.Status != nil {
		updates = append(updates, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *req.Status)
		argCount++
	}

	if req.Priority != nil {
		updates = append(updates, fmt.Sprintf("priority = $%d", argCount))
		args = append(args, *req.Priority)
		argCount++
	}

	if req.AssigneeID != nil {
		updates = append(updates, fmt.Sprintf("assignee_id = $%d", argCount))
		args = append(args, *req.AssigneeID)
		argCount++
	}

	if req.DueDate != nil {
		updates = append(updates, fmt.Sprintf("due_date = $%d", argCount))
		args = append(args, *req.DueDate)
		argCount++
	}

	if len(updates) == 0 {
		respondError(w, http.StatusBadRequest, "no fields to update", nil)
		return
	}

	args = append(args, taskID)
	query := fmt.Sprintf("UPDATE tasks SET %s WHERE id = $%d RETURNING id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at", strings.Join(updates, ", "), argCount)

	var task models.Task
	err = h.db.QueryRow(query, args...).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority,
		&task.ProjectID, &task.AssigneeID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error updating task", nil)
		return
	}

	respondJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	vars := mux.Vars(r)
	taskID, err := uuid.Parse(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid task id", nil)
		return
	}

	// Check if user is project owner
	var ownerID uuid.UUID
	err = h.db.QueryRow(`
		SELECT p.owner_id FROM projects p
		JOIN tasks t ON t.project_id = p.id
		WHERE t.id = $1
	`, taskID).Scan(&ownerID)

	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "not found", nil)
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error fetching task", nil)
		return
	}

	if ownerID != userID {
		respondError(w, http.StatusForbidden, "forbidden", nil)
		return
	}

	_, err = h.db.Exec("DELETE FROM tasks WHERE id = $1", taskID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error deleting task", nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
