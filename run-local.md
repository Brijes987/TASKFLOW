# Running TaskFlow Locally Without Docker

If Docker Desktop is taking too long or having issues, you can run the components separately for testing.

## Prerequisites

- Go 1.21+ installed
- Node.js 18+ installed
- PostgreSQL 16 installed and running locally

## Setup Database

```bash
# Create database
createdb taskflow

# Set environment variable
$env:DATABASE_URL="postgres://postgres:password@localhost:5432/taskflow?sslmode=disable"
```

## Run Backend

```bash
cd backend

# Install dependencies
go mod download

# Run migrations
# Install migrate tool first:
# go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

migrate -path=./migrations -database="postgres://postgres:password@localhost:5432/taskflow?sslmode=disable" up

# Set environment variables
$env:DATABASE_URL="postgres://postgres:password@localhost:5432/taskflow?sslmode=disable"
$env:JWT_SECRET="your-secret-key-change-this-in-production-min-32-chars"
$env:API_PORT="8080"

# Run the server
go run ./cmd/api
```

## Run Frontend

Open a new terminal:

```bash
cd frontend

# Install dependencies
npm install

# Set environment variable
$env:VITE_API_URL="http://localhost:8080"

# Run dev server
npm run dev
```

## Access

- Frontend: http://localhost:5173 (Vite default port)
- Backend: http://localhost:8080

## Test Credentials

Email: test@example.com
Password: password123

---

**Note**: Docker is still the recommended way to run the full application. This is just a backup option for testing.
