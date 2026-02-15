# Portfolio Backend

A lightweight, modular monolith Go backend service for managing portfolio content.

## Features

- ✅ RESTful API for portfolio content management
- ✅ Modular service architecture (ready for microservices extraction)
- ✅ MySQL database support (generic for easy migration to RDS)
- ✅ CORS middleware for Next.js frontend integration
- ✅ Parameterized SQL queries (no SQL injection)
- ✅ Request validation and error handling
- ✅ Connection pooling for database

## Project Structure

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── common/                  # Shared infrastructure
│   │   ├── config/              # Configuration management
│   │   ├── database/            # Database connection
│   │   ├── middleware/          # HTTP middleware (CORS, validation)
│   │   └── response/            # Standard response format
│   └── services/
│       └── portfolio/           # Portfolio service (isolated)
│           ├── models/          # Data structures
│           ├── handlers/        # HTTP handlers
│           ├── repository/      # Database queries
│           └── routes.go        # Route registration
├── migrations/                  # SQL migrations
├── .env.example                 # Environment configuration template
├── go.mod
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21+
- MySQL 8.0+

### Setup

1. **Copy environment file:**
   ```bash
   cp .env.example .env
   ```

2. **Update `.env` with your MySQL credentials:**
   ```env
   DB_HOST=localhost
   DB_PORT=3306
   DB_USER=root
   DB_PASSWORD=your_password
   DB_NAME=portfolio_db
   ```

3. **Create database:**
   ```bash
   mysql -u root -p -e "CREATE DATABASE portfolio_db;"
   ```

4. **Install dependencies:**
   ```bash
   go mod download
   ```

5. **Run the server:**
   ```bash
   go run cmd/server/main.go
   ```

   Server will start at `http://localhost:8080`
   
   **Note:** Migrations run automatically on startup and create all required tables.

## API Endpoints

### Health Check
```
GET /health
```

### About Section
```
GET    /api/v1/about              # Get about content
POST   /api/v1/about              # Create/update about (admin)
```

### Experience
```
GET    /api/v1/experience         # Get all experiences
POST   /api/v1/experience         # Create experience (admin)
PUT    /api/v1/experience/{id}    # Update experience (admin)
DELETE /api/v1/experience/{id}    # Delete experience (admin)
```

### Projects
```
GET    /api/v1/projects           # Get all projects
POST   /api/v1/projects           # Create project (admin)
PUT    /api/v1/projects/{id}      # Update project (admin)
DELETE /api/v1/projects/{id}      # Delete project (admin)
```

### Resume
```
GET    /api/v1/resume             # Get resume
POST   /api/v1/resume             # Create/update resume (admin)
```

## Request/Response Format

### Success Response
```json
{
  "success": true,
  "data": {
    "id": 1,
    "content": "..."
  }
}
```

### Error Response
```json
{
  "success": false,
  "error": "error message",
  "status": 400
}
```

## Example Requests

### Get About
```bash
curl http://localhost:8080/api/v1/about
```

### Create Experience
```bash
curl -X POST http://localhost:8080/api/v1/experience \
  -H "Content-Type: application/json" \
  -d '{
    "company": "Tech Corp",
    "role": "Software Engineer",
    "start_date": "2023-01-15",
    "end_date": null,
    "description": "Building amazing things"
  }'
```

### Update Project
```bash
curl -X PUT http://localhost:8080/api/v1/projects/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Project",
    "description": "Project description",
    "link": "https://github.com/user/project",
    "tags": "golang,nextjs,react"
  }'
```

## Integration with Next.js Frontend

The frontend fetches content using ISR (Incremental Static Regeneration):

```typescript
// In Next.js API route or server component
const response = await fetch('http://localhost:8080/api/v1/about');
const { data } = await response.json();

// On content update from admin portal
revalidateTag('about');
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `GO_ENV` | `development` | Environment (development/production) |
| `PORT` | `8080` | Server port |
| `FRONTEND_URL` | `http://localhost:3000` | Frontend URL for CORS |
| `DB_HOST` | `localhost` | MySQL host |
| `DB_PORT` | `3306` | MySQL port |
| `DB_USER` | `root` | MySQL user |
| `DB_PASSWORD` | `` | MySQL password |
| `DB_NAME` | `portfolio_db` | MySQL database name |

## Migrations

This project uses [golang-migrate](https://github.com/golang-migrate/migrate) for database migrations.

### Automatic Migration

Migrations run automatically when the server starts. The migration version is tracked in the `schema_migrations` table.

### Creating New Migrations

To create a new migration, add timestamped SQL files to the `migrations/` directory:

```
migrations/
├── 20260215000001_init.up.sql      # Migrations to apply
├── 20260215000001_init.down.sql    # Migrations to rollback
├── 20260216000001_add_features.up.sql
└── 20260216000001_add_features.down.sql
```

**Naming format:** `YYYYMMDDHHMMSS_description.{up|down}.sql`

Example - Adding a new table:

```sql
-- migrations/20260216000001_add_features.up.sql
CREATE TABLE features (
    id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- migrations/20260216000001_add_features.down.sql
DROP TABLE IF EXISTS features;
```

## Logging

This project uses Go's built-in `log/slog` package for structured logging.

### Log Levels

- **Debug:** Detailed diagnostic information (enabled in development)
- **Info:** General informational messages (startup, migrations, operations)
- **Warn:** Warning messages (invalid input, recoverable issues)
- **Error:** Error messages (failures, critical issues)

### Output Format

**Development** (`GO_ENV=development`):
```
time=2026-02-15T10:30:45.123Z level=INFO msg="database connected" host=localhost database=portfolio_db
time=2026-02-15T10:30:46.456Z level=DEBUG msg="request completed" method=GET path=/api/v1/about duration_ms=5
```

**Production** (`GO_ENV=production`):
```json
{"time":"2026-02-15T10:30:45.123Z","level":"INFO","msg":"database connected","host":"localhost","database":"portfolio_db"}
{"time":"2026-02-15T10:30:46.456Z","level":"ERROR","msg":"failed to create project","error":"validation failed","id":1}
```

### Key Logged Events

- Server startup and configuration
- Database connections and migrations
- API request details (method, path, remote address)
- Operation results (create, update, delete)
- Errors with context
