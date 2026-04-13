# TaskFlow - Quick Start Guide

Get TaskFlow running in under 2 minutes!

## Prerequisites

- Docker Desktop installed and running
- Git installed
- Ports 3000, 5432, and 8080 available

## Installation

```bash
# 1. Clone the repository
git clone https://github.com/your-name/taskflow
cd taskflow

# 2. Set up environment variables
cp .env.example .env

# 3. Start the application
docker compose up --build
```

That's it! Wait for the services to start (about 1-2 minutes on first run).

## Access the Application

Open your browser and navigate to:
```
http://localhost:3000
```

## Login

Use the pre-seeded test account:
```
Email:    test@example.com
Password: password123
```

## What You'll See

1. **Projects Page**: List of all your projects
   - The test account has 1 sample project with 3 tasks

2. **Create a Project**: Click "+ New Project"
   - Enter a name and optional description
   - Click "Create"

3. **View Project Details**: Click on any project card
   - See all tasks organized by status
   - Filter by status (All, To Do, In Progress, Done)

4. **Create a Task**: Click "+ New Task"
   - Enter title, description, priority, and due date
   - Click "Save"

5. **Manage Tasks**:
   - Change status using the dropdown
   - Click "Edit" to modify task details
   - Click "Delete" to remove a task

## API Access

The backend API is available at:
```
http://localhost:8080
```

### Test the API

```bash
# Login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Copy the token from the response, then:

# List projects
curl http://localhost:8080/projects \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### Import Postman Collection

Import `TaskFlow.postman_collection.json` into Postman for complete API testing.

## Stopping the Application

```bash
# Stop all services
docker compose down

# Stop and remove all data
docker compose down -v
```

## Troubleshooting

### Port Already in Use

If port 3000, 5432, or 8080 is already in use:

1. Stop the conflicting service, or
2. Edit `docker-compose.yml` to use different ports

### Database Connection Error

```bash
# Check if database is running
docker compose ps

# View database logs
docker compose logs db

# Restart services
docker compose restart
```

### Frontend Can't Connect to Backend

```bash
# Check backend is running
curl http://localhost:8080/projects

# Rebuild frontend
docker compose up --build frontend
```

### Migrations Failed

```bash
# Run migrations manually
docker compose exec backend migrate -path=./migrations -database="${DATABASE_URL}" up
```

## Next Steps

- Read [README.md](README.md) for complete documentation
- Check [VERIFICATION.md](VERIFICATION.md) for testing checklist
- Review [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) for architecture details
- Import [TaskFlow.postman_collection.json](TaskFlow.postman_collection.json) for API testing

## Common Tasks

### Create a New User

1. Click "Register" on the login page
2. Enter name, email, and password
3. Click "Register"
4. You'll be automatically logged in

### Create Your First Project

1. Click "+ New Project"
2. Enter "My First Project" as the name
3. Add a description (optional)
4. Click "Create"

### Add Tasks to Your Project

1. Click on your project
2. Click "+ New Task"
3. Enter task details
4. Click "Save"
5. Repeat for more tasks

### Organize Tasks

1. Use the status dropdown to move tasks between columns
2. Click filter buttons to view specific statuses
3. Edit tasks to update details
4. Delete tasks you no longer need

## Tips

- **Optimistic UI**: Task status changes happen immediately in the UI
- **Filters**: Use status filters to focus on specific task types
- **Responsive**: Works on mobile (375px) and desktop (1280px+)
- **Persistence**: Your login session persists across page refreshes

## Support

If you encounter any issues:

1. Check the [Troubleshooting](#troubleshooting) section above
2. Review [VERIFICATION.md](VERIFICATION.md) for detailed testing steps
3. Check Docker logs: `docker compose logs`
4. Ensure all prerequisites are met

## Development

### View Logs

```bash
# All services
docker compose logs -f

# Specific service
docker compose logs -f backend
docker compose logs -f frontend
docker compose logs -f db
```

### Access Database

```bash
docker compose exec db psql -U taskflow -d taskflow
```

### Rebuild After Code Changes

```bash
# Rebuild specific service
docker compose up --build backend

# Rebuild all services
docker compose up --build
```

## Success!

If you can:
- ✅ Login with test credentials
- ✅ See the sample project
- ✅ Create a new project
- ✅ Add tasks to a project
- ✅ Change task status
- ✅ Filter tasks by status

Then TaskFlow is working correctly! 🎉

Enjoy using TaskFlow!
