package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"taskflow/internal/database"
	"taskflow/internal/handlers"
	"taskflow/internal/middleware"
	"taskflow/internal/utils"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	// Initialize database
	db, err := database.NewDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Seed database if needed
	if err := seedDatabase(db); err != nil {
		log.Println("Warning: Failed to seed database:", err)
	}

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db)
	projectHandler := handlers.NewProjectHandler(db)
	taskHandler := handlers.NewTaskHandler(db)

	// Setup router
	r := mux.NewRouter()

	// Apply logging middleware
	r.Use(middleware.LoggingMiddleware)

	// Auth routes (no auth required)
	r.HandleFunc("/auth/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/auth/login", authHandler.Login).Methods("POST")

	// Protected routes
	api := r.PathPrefix("").Subrouter()
	api.Use(middleware.AuthMiddleware)

	// Project routes
	api.HandleFunc("/projects", projectHandler.ListProjects).Methods("GET")
	api.HandleFunc("/projects", projectHandler.CreateProject).Methods("POST")
	api.HandleFunc("/projects/{id}", projectHandler.GetProject).Methods("GET")
	api.HandleFunc("/projects/{id}", projectHandler.UpdateProject).Methods("PATCH")
	api.HandleFunc("/projects/{id}", projectHandler.DeleteProject).Methods("DELETE")

	// Task routes
	api.HandleFunc("/projects/{id}/tasks", taskHandler.ListTasks).Methods("GET")
	api.HandleFunc("/projects/{id}/tasks", taskHandler.CreateTask).Methods("POST")
	api.HandleFunc("/tasks/{id}", taskHandler.UpdateTask).Methods("PATCH")
	api.HandleFunc("/tasks/{id}", taskHandler.DeleteTask).Methods("DELETE")

	// CORS configuration
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)

	// Server configuration
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start:", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

func seedDatabase(db *database.DB) error {
	// Check if seed user already exists
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = 'test@example.com')").Scan(&exists)
	if err != nil {
		return err
	}

	if exists {
		log.Println("Database already seeded")
		return nil
	}

	log.Println("Seeding database...")

	// Create test user
	hashedPassword, err := utils.HashPassword("password123")
	if err != nil {
		return err
	}

	var userID string
	err = db.QueryRow(`
		INSERT INTO users (name, email, password)
		VALUES ('Test User', 'test@example.com', $1)
		RETURNING id
	`, hashedPassword).Scan(&userID)
	if err != nil {
		return err
	}

	// Create test project
	var projectID string
	err = db.QueryRow(`
		INSERT INTO projects (name, description, owner_id)
		VALUES ('Sample Project', 'This is a sample project for testing', $1)
		RETURNING id
	`, userID).Scan(&projectID)
	if err != nil {
		return err
	}

	// Create test tasks
	tasks := []struct {
		title    string
		status   string
		priority string
	}{
		{"Design homepage mockup", "done", "high"},
		{"Implement user authentication", "in_progress", "high"},
		{"Write API documentation", "todo", "medium"},
	}

	for _, task := range tasks {
		_, err = db.Exec(`
			INSERT INTO tasks (title, status, priority, project_id, assignee_id)
			VALUES ($1, $2, $3, $4, $5)
		`, task.title, task.status, task.priority, projectID, userID)
		if err != nil {
			return err
		}
	}

	log.Println("Database seeded successfully")
	return nil
}
