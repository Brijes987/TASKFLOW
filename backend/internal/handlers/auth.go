package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"taskflow/internal/database"
	"taskflow/internal/models"
	"taskflow/internal/utils"

	"github.com/google/uuid"
)

type AuthHandler struct {
	db *database.DB
}

func NewAuthHandler(db *database.DB) *AuthHandler {
	return &AuthHandler{db: db}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	fields := make(map[string]string)
	if strings.TrimSpace(req.Name) == "" {
		fields["name"] = "is required"
	}
	if strings.TrimSpace(req.Email) == "" {
		fields["email"] = "is required"
	}
	if strings.TrimSpace(req.Password) == "" {
		fields["password"] = "is required"
	}
	if len(req.Password) < 6 {
		fields["password"] = "must be at least 6 characters"
	}

	if len(fields) > 0 {
		respondError(w, http.StatusBadRequest, "validation failed", fields)
		return
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error processing password", nil)
		return
	}

	var user models.User
	err = h.db.QueryRow(
		"INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id, name, email, created_at",
		req.Name, req.Email, hashedPassword,
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			respondError(w, http.StatusBadRequest, "validation failed", map[string]string{"email": "already exists"})
			return
		}
		respondError(w, http.StatusInternalServerError, "error creating user", nil)
		return
	}

	token, err := utils.GenerateJWT(user.ID, user.Email)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error generating token", nil)
		return
	}

	respondJSON(w, http.StatusCreated, models.AuthResponse{
		Token: token,
		User:  user,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	fields := make(map[string]string)
	if strings.TrimSpace(req.Email) == "" {
		fields["email"] = "is required"
	}
	if strings.TrimSpace(req.Password) == "" {
		fields["password"] = "is required"
	}

	if len(fields) > 0 {
		respondError(w, http.StatusBadRequest, "validation failed", fields)
		return
	}

	var user models.User
	err := h.db.QueryRow(
		"SELECT id, name, email, password, created_at FROM users WHERE email = $1",
		req.Email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt)

	if err == sql.ErrNoRows || !utils.CheckPassword(req.Password, user.Password) {
		respondError(w, http.StatusUnauthorized, "invalid credentials", nil)
		return
	}

	if err != nil {
		respondError(w, http.StatusInternalServerError, "error during login", nil)
		return
	}

	token, err := utils.GenerateJWT(user.ID, user.Email)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "error generating token", nil)
		return
	}

	user.Password = ""
	respondJSON(w, http.StatusOK, models.AuthResponse{
		Token: token,
		User:  user,
	})
}
