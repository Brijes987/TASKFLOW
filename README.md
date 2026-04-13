# TaskFlow

A full-stack task management system with authentication, projects, and task assignment capabilities.

## Overview

TaskFlow is a production-ready task management application built with:
- **Backend**: Go 1.21 with PostgreSQL
- **Frontend**: React 18 with TypeScript
- **Infrastructure**: Docker & Docker Compose
- **Database**: PostgreSQL 16 with migrations
- **Authentication**: JWT with bcrypt password hashing (cost 12)

The application allows users to register, create projects, add tasks to projects, assign tasks, and track progress through different status columns (To Do, In Progress, Done).

## Architecture Decisions

### Backend Architecture
- **Clean Architecture**: Separated concerns with `handlers`, `models`, `middleware`, `database`, and `utils` packages
- **Database Layer**: Direct SQL queries using `database/sql` for transparency and control, avoiding ORM magic
- **Migration Management**: Using `golang-migrate` for versioned schema changes with both up and down migrations
- **Security**: 
  - Passwords hashed with bcrypt (cost 12)
  - JWT tokens with 24-hour expiry
  - Proper HTTP status codes (401 for unauthenticated, 403 for forbidden)
  - SQL injection prevention through parameterized queries
- **Graceful Shutdown**: SIGTERM handling for clean container stops
- **Structured Logging**: Request logging middleware for observability

### Frontend Architecture
- **React with TypeScript**: Type safety throughout the application
- **Context API**: Auth state management with localStorage persistence
- **Axios**: Centralized API client with interceptors for auth tokens
- **Component Structure**: Reusable components (Navbar, TaskModal, ProtectedRoute)
- **Optimistic UI**: Task status changes update immediately, revert on error
- **Responsive Design**: Works on mobile (375px) and desktop (1280px+)
- **Client-side Routing**: React Router with protected routes

### Infrastructure
- **Multi-stage Docker Builds**: Separate build and runtime stages for minimal image size
- **Health Checks**: PostgreSQL health check ensures database is ready before backend starts
- **Automatic Migrations**: Migrations run on container startup via entrypoint script
- **Environment Variables**: All configuration externalized via `.env`
- **Database Seeding**: Automatic seed data creation on first run

### Tradeoffs Made
1. **No ORM**: Direct SQL for better control and performance, at the cost of more verbose code
2. **Simple CSS**: Inline styles instead of CSS-in-JS library to reduce dependencies
3. **No WebSockets**: REST-only for simplicity; real-time updates would require WebSocket implementation
4. **Basic Validation**: Server-side validation is functional but could be more comprehensive
5. **No Pagination**: List endpoints return all results; would need pagination for large datasets
6. **Single JWT Secret**: Production would need key rotation and refresh tokens

## Running Locally

### Prerequisites
- Docker and Docker Compose installed
- Git

### Steps

```bash
# Clone the repository
git clone https://github.com/Brijes987/TASKFLOW
cd taskflow

# Copy environment variables
cp .env.example .env

# Start all services
docker compose up --build

# The application will be available at:
# - Frontend: http://localhost:3000
# - Backend API: http://localhost:8080
```

The first startup will:
1. Create the PostgreSQL database
2. Run migrations to create tables
3. Seed the database with test data
4. Start the backend API server
5. Build and serve the frontend

## Running Migrations

Migrations run automatically when the backend container starts. The entrypoint script:
1. Waits for PostgreSQL to be ready
2. Runs `migrate -path=./migrations -database="${DATABASE_URL}" up`
3. Starts the API server

### Manual Migration Commands

If you need to run migrations manually:

```bash
# Enter the backend container
docker compose exec backend sh

# Run migrations up
migrate -path=./migrations -database="${DATABASE_URL}" up

# Run migrations down
migrate -path=./migrations -database="${DATABASE_URL}" down

# Check migration version
migrate -path=./migrations -database="${DATABASE_URL}" version
```

## Test Credentials

The database is automatically seeded with a test user:

```
Email:    test@example.com
Password: password123
```

The seed data includes:
- 1 test user
- 1 sample project ("Sample Project")
- 3 tasks with different statuses (done, in_progress, todo)

## API Reference

### Authentication

#### POST /auth/register
Register a new user.

**Request:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}
```

**Response (201):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "uuid",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2026-04-10T10:00:00Z"
  }
}
```

#### POST /auth/login
Login with existing credentials.

**Request:**
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```

**Response (200):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "uuid",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2026-04-10T10:00:00Z"
  }
}
```

### Projects

All project endpoints require `Authorization: Bearer <token>` header.

#### GET /projects
List all projects the user owns or has tasks in.

**Response (200):**
```json
{
  "projects": [
    {
      "id": "uuid",
      "name": "Website Redesign",
      "description": "Q2 project",
      "owner_id": "uuid",
      "created_at": "2026-04-01T10:00:00Z"
    }
  ]
}
```

#### POST /projects
Create a new project.

**Request:**
```json
{
  "name": "New Project",
  "description": "Optional description"
}
```

**Response (201):**
```json
{
  "id": "uuid",
  "name": "New Project",
  "description": "Optional description",
  "owner_id": "uuid",
  "created_at": "2026-04-10T10:00:00Z"
}
```

#### GET /projects/:id
Get project details with all tasks.

**Response (200):**
```json
{
  "id": "uuid",
  "name": "Website Redesign",
  "description": "Q2 project",
  "owner_id": "uuid",
  "created_at": "2026-04-01T10:00:00Z",
  "tasks": [
    {
      "id": "uuid",
      "title": "Design homepage",
      "description": "Create mockups",
      "status": "in_progress",
      "priority": "high",
      "project_id": "uuid",
      "assignee_id": "uuid",
      "due_date": "2026-04-15",
      "created_at": "2026-04-01T10:00:00Z",
      "updated_at": "2026-04-10T10:00:00Z"
    }
  ]
}
```

#### PATCH /projects/:id
Update project (owner only).

**Request:**
```json
{
  "name": "Updated Name",
  "description": "Updated description"
}
```

**Response (200):** Returns updated project object.

#### DELETE /projects/:id
Delete project and all its tasks (owner only).

**Response (204):** No content.

### Tasks

#### GET /projects/:id/tasks
List tasks with optional filters.

**Query Parameters:**
- `status`: Filter by status (todo, in_progress, done)
- `assignee`: Filter by assignee UUID

**Response (200):**
```json
{
  "tasks": [
    {
      "id": "uuid",
      "title": "Design homepage",
      "status": "in_progress",
      "priority": "high",
      "project_id": "uuid",
      "assignee_id": "uuid",
      "due_date": "2026-04-15",
      "created_at": "2026-04-01T10:00:00Z",
      "updated_at": "2026-04-10T10:00:00Z"
    }
  ]
}
```

#### POST /projects/:id/tasks
Create a new task.

**Request:**
```json
{
  "title": "Design homepage",
  "description": "Create mockups",
  "priority": "high",
  "assignee_id": "uuid",
  "due_date": "2026-04-15"
}
```

**Response (201):** Returns created task object.

#### PATCH /tasks/:id
Update a task.

**Request:**
```json
{
  "title": "Updated title",
  "status": "done",
  "priority": "low",
  "assignee_id": "uuid",
  "due_date": "2026-04-20"
}
```

**Response (200):** Returns updated task object.

#### DELETE /tasks/:id
Delete a task (project owner only).

**Response (204):** No content.

### Error Responses

#### 400 Bad Request
```json
{
  "error": "validation failed",
  "fields": {
    "email": "is required",
    "password": "must be at least 6 characters"
  }
}
```

#### 401 Unauthorized
```json
{
  "error": "unauthorized"
}
```

#### 403 Forbidden
```json
{
  "error": "forbidden"
}
```

#### 404 Not Found
```json
{
  "error": "not found"
}
```

