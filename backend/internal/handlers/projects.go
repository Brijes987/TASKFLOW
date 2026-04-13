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

type ProjectHandler struct {
	db *database.DB
}

func NewProjectHandler(db *database.DB) *ProjectHandler {
	return &ProjectHandler{db: db}
}

func (h *ProjectHandler) ListProjects(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	rows, err := h.db.Query(`
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id
		WHERE p.owner_id = $1 OR t.assignee_id = $1
		ORDER BY p.created_at DESC
	`, userID)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "error fetching projects", nil)
		return
	}
	defer rows.Close()

	projects := []models.Project{}
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt); err != nil {
			respondError(w, http.StatusInternalServerError, "error scanning projects", nil)
			return
		}
		projects = append(projects, p)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{"projects": projects})
}

func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	var req models.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		respondError(w, http.StatusBadRequest, "validation failed", map[string]string{"name": "is required"})
		return
	}

	var project models.Project
	err := h.db.QueryRow(
		"INSERT INTO projects (name, description, owner_id) VALUES ($1, $2, $3) RETURNING id, name, description, owner_id, created_at",
		req.Name, req.Description, userID,
	).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "error creating project", nil)
		return
	}

	respondJSON(w, http.StatusCreated, project)
}

func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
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

	var project models.Project
	err = h.db.QueryRow(
		"SELECT id, name, description, owner_id, created_at FROM projects WHERE id = $1",
		projectID,
	).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt)

	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "not found", nil)
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error fetching project", nil)
		return
	}

	// Check if user has access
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

	// Fetch tasks
	rows, err := h.db.Query(`
		SELECT id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at
		FROM tasks WHERE project_id = $1 ORDER BY created_at DESC
	`, projectID)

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

	project.Tasks = tasks
	respondJSON(w, http.StatusOK, project)
}

func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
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

	var req models.UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Check ownership
	var ownerID uuid.UUID
	err = h.db.QueryRow("SELECT owner_id FROM projects WHERE id = $1", projectID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "not found", nil)
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error fetching project", nil)
		return
	}

	if ownerID != userID {
		respondError(w, http.StatusForbidden, "forbidden", nil)
		return
	}

	// Build update query
	updates := []string{}
	args := []interface{}{}
	argCount := 1

	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		updates = append(updates, fmt.Sprintf("name = $%d", argCount))
		args = append(args, *req.Name)
		argCount++
	}

	if req.Description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argCount))
		args = append(args, *req.Description)
		argCount++
	}

	if len(updates) == 0 {
		respondError(w, http.StatusBadRequest, "no fields to update", nil)
		return
	}

	args = append(args, projectID)
	query := fmt.Sprintf("UPDATE projects SET %s WHERE id = $%d RETURNING id, name, description, owner_id, created_at", strings.Join(updates, ", "), argCount)

	var project models.Project
	err = h.db.QueryRow(query, args...).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error updating project", nil)
		return
	}

	respondJSON(w, http.StatusOK, project)
}

func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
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

	// Check ownership
	var ownerID uuid.UUID
	err = h.db.QueryRow("SELECT owner_id FROM projects WHERE id = $1", projectID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "not found", nil)
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error fetching project", nil)
		return
	}

	if ownerID != userID {
		respondError(w, http.StatusForbidden, "forbidden", nil)
		return
	}

	_, err = h.db.Exec("DELETE FROM projects WHERE id = $1", projectID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error deleting project", nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
