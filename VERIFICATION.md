# TaskFlow Verification Checklist

Use this checklist to verify the application is working correctly.

## Pre-flight Checks

- [ ] Docker and Docker Compose are installed
- [ ] Ports 3000, 5432, and 8080 are available
- [ ] `.env` file exists (copied from `.env.example`)

## Startup Verification

```bash
# Start the application
docker compose up --build
```

Expected output:
- [ ] PostgreSQL container starts and becomes healthy
- [ ] Backend runs migrations successfully
- [ ] Backend seeds database with test data
- [ ] Backend server starts on port 8080
- [ ] Frontend builds successfully
- [ ] Frontend serves on port 3000

## Backend API Tests

### 1. Health Check
```bash
curl http://localhost:8080/projects
# Expected: 401 Unauthorized (no token)
```

### 2. Login with Test User
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
# Expected: 200 OK with token and user object
```

### 3. List Projects (with token from step 2)
```bash
curl http://localhost:8080/projects \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
# Expected: 200 OK with projects array
```

### 4. Register New User
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Test User 2","email":"test2@example.com","password":"password123"}'
# Expected: 201 Created with token and user object
```

## Frontend UI Tests

### 1. Login Flow
- [ ] Navigate to http://localhost:3000
- [ ] Should redirect to /login if not authenticated
- [ ] Enter test@example.com / password123
- [ ] Click "Login"
- [ ] Should redirect to /projects
- [ ] Should see "Test User" in navbar

### 2. Projects Page
- [ ] Should see "Sample Project" in the list
- [ ] Should see "+ New Project" button
- [ ] Click "+ New Project"
- [ ] Fill in name and description
- [ ] Click "Create"
- [ ] New project should appear in the list

### 3. Project Detail Page
- [ ] Click on "Sample Project"
- [ ] Should see project name and description
- [ ] Should see 3 tasks in different columns
- [ ] Should see filter buttons (All, To Do, In Progress, Done)

### 4. Task Management
- [ ] Click "+ New Task"
- [ ] Fill in task details
- [ ] Click "Save"
- [ ] Task should appear in "To Do" column
- [ ] Change task status using dropdown
- [ ] Task should move to appropriate column immediately
- [ ] Click "Edit" on a task
- [ ] Modify task details
- [ ] Click "Save"
- [ ] Changes should be reflected

### 5. Filters
- [ ] Click "In Progress" filter
- [ ] Should only show in-progress tasks
- [ ] Click "All" filter
- [ ] Should show all tasks again

### 6. Logout
- [ ] Click "Logout" in navbar
- [ ] Should redirect to /login
- [ ] Trying to access /projects should redirect to /login

### 7. Registration
- [ ] Click "Register" link
- [ ] Fill in name, email, password
- [ ] Click "Register"
- [ ] Should be logged in and redirected to /projects

### 8. Responsive Design
- [ ] Resize browser to 375px width (mobile)
- [ ] All elements should be visible and usable
- [ ] Resize to 1280px width (desktop)
- [ ] Layout should adapt appropriately

### 9. Error Handling
- [ ] Try to login with wrong password
- [ ] Should see error message
- [ ] Try to register with existing email
- [ ] Should see "email already exists" error
- [ ] Try to create task with empty title
- [ ] Should see validation error

### 10. Loading States
- [ ] Refresh projects page
- [ ] Should see "Loading..." briefly
- [ ] Click on a project
- [ ] Should see loading state before tasks appear

## Database Verification

```bash
# Connect to PostgreSQL
docker compose exec db psql -U taskflow -d taskflow

# Check users table
SELECT id, name, email FROM users;
# Expected: At least 1 user (test@example.com)

# Check projects table
SELECT id, name, owner_id FROM projects;
# Expected: At least 1 project

# Check tasks table
SELECT id, title, status, priority FROM tasks;
# Expected: At least 3 tasks

# Exit
\q
```

## Migration Verification

```bash
# Check migration status
docker compose exec backend migrate -path=./migrations -database="${DATABASE_URL}" version
# Expected: Current version shown

# Test down migration (CAUTION: This will delete data)
docker compose exec backend migrate -path=./migrations -database="${DATABASE_URL}" down
# Expected: Tables dropped

# Test up migration
docker compose exec backend migrate -path=./migrations -database="${DATABASE_URL}" up
# Expected: Tables recreated
```

## Security Verification

### 1. Password Hashing
```bash
# Check that passwords are hashed in database
docker compose exec db psql -U taskflow -d taskflow -c "SELECT password FROM users LIMIT 1;"
# Expected: Should see bcrypt hash (starts with $2a$ or $2b$)
```

### 2. JWT Secret
```bash
# Verify JWT_SECRET is not hardcoded
grep -r "your-secret-key" backend/
# Expected: Only found in .env.example, not in source code
```

### 3. Authorization
```bash
# Try to access protected endpoint without token
curl http://localhost:8080/projects
# Expected: 401 Unauthorized

# Try to delete someone else's project
# (Would need to create two users and test)
```

## Performance Checks

### 1. Database Indexes
```bash
docker compose exec db psql -U taskflow -d taskflow -c "\d tasks"
# Expected: Should see indexes on project_id, assignee_id, status
```

### 2. Docker Image Sizes
```bash
docker images | grep taskflow
# Expected: Backend image < 50MB, Frontend image < 50MB
```

## Cleanup

```bash
# Stop all containers
docker compose down

# Remove volumes (deletes database data)
docker compose down -v

# Remove images
docker rmi taskflow-backend taskflow-frontend
```

## Common Issues

### Port Already in Use
```bash
# Check what's using the port
netstat -ano | findstr :8080  # Windows
lsof -i :8080                 # Mac/Linux

# Change port in docker-compose.yml if needed
```

### Database Connection Failed
```bash
# Check database logs
docker compose logs db

# Verify DATABASE_URL in .env
# Should be: postgres://taskflow:taskflow_password@db:5432/taskflow?sslmode=disable
```

### Frontend Can't Connect to Backend
```bash
# Check VITE_API_URL in .env
# Should be: http://localhost:8080

# Rebuild frontend
docker compose up --build frontend
```

### Migrations Failed
```bash
# Check migration files exist
ls backend/migrations/

# Check database is accessible
docker compose exec backend pg_isready -h db -U taskflow

# Run migrations manually
docker compose exec backend migrate -path=./migrations -database="${DATABASE_URL}" up
```

## Success Criteria

All of the following should be true:
- [ ] `docker compose up` starts all services without errors
- [ ] Can login with test credentials
- [ ] Can create, read, update, and delete projects
- [ ] Can create, read, update, and delete tasks
- [ ] Task status changes work with optimistic UI
- [ ] Filters work correctly
- [ ] Logout works and clears auth state
- [ ] Registration creates new users
- [ ] All pages are responsive
- [ ] Error messages are clear and helpful
- [ ] Loading states are visible
- [ ] No console errors in browser
- [ ] No errors in backend logs
- [ ] Database has proper indexes
- [ ] Passwords are hashed
- [ ] JWT secret is in environment variable

If all checks pass, the application is ready for submission! 🎉
