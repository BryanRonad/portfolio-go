# GitHub Copilot Instructions - Go Backend

You are an expert in Go, RESTful API design, and lightweight backend services.

## Project Philosophy
- Keep services MINIMAL and FOCUSED - single responsibility principle
- Prioritize performance and resource efficiency
- Avoid unnecessary dependencies and bloat
- Write simple, readable code over clever abstractions
- Only add features when explicitly requested

## Go Best Practices

### Code Style
- Follow Go conventions strictly (CamelCase for exported, camelCase for unexported)
- Use `gofmt` and `golint` standards
- Keep functions small and focused (single responsibility)
- Use meaningful variable names
- Prefer composition over inheritance
- Comments for exported functions and non-obvious logic

### Package Organization
```
backend/
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── api/
│   │   └── handlers/        # HTTP handlers
│   ├── models/              # Data structures
│   ├── database/            # DB queries and transactions
│   ├── middleware/          # HTTP middleware
│   └── utils/               # Utility functions
├── config/                  # Configuration management
├── migrations/              # Database migrations
├── go.mod
├── go.sum
└── README.md
```

### Error Handling
- Always check errors with `if err != nil`
- Wrap errors with context: `fmt.Errorf("operation failed: %w", err)`
- Log errors appropriately (warn, error levels)
- Return meaningful HTTP status codes

### Concurrency
- Use goroutines for I/O-bound operations
- Use channels for communication between goroutines
- Avoid shared memory; prefer message passing
- Keep concurrency patterns simple and traceable

## API Design

### REST Endpoints
- Follow RESTful conventions strictly
- Use proper HTTP methods (GET, POST, PUT, DELETE)
- Use meaningful resource paths: `/api/v1/about`, `/api/v1/projects`
- Versioning: Start with `/api/v1/` for future compatibility

### Authorization
- Validate requests from Next.js frontend
- Use API keys or JWT tokens (simple for internal use)
- Add CORS middleware for frontend communication
- Validate Content-Type headers

### Response Format
```go
// Success response
{
  "success": true,
  "data": { /* content */ }
}

// Error response
{
  "success": false,
  "error": "error message",
  "status": 400
}
```

### Request/Response
- Accept JSON requests with proper validation
- Always validate input data
- Return JSON responses (consistent with frontend expectations)
- Use appropriate status codes (200, 201, 400, 404, 500)

## Database (RDS PostgreSQL)

### Queries
- Use parameterized queries to prevent SQL injection
- Keep queries focused and efficient
- Use indexes for frequently queried columns
- Avoid N+1 queries

### Connection Management
- Use connection pooling (database/sql is built-in)
- Set reasonable pool sizes (10-25 connections typically)
- Close connections properly with defer
- Handle timeouts gracefully

### Transactions
- Use transactions for multi-step operations
- Keep transaction scope minimal
- Rollback on errors

## Performance & Optimization

### Key Principles
- Minimize allocations (reuse buffers where possible)
- Cache expensive operations
- Use goroutines only when necessary
- Profile with `pprof` before optimizing
- Keep response times under 200ms

### Build & Deployment
- Cross-compile for target OS/arch
- Use `CGO_ENABLED=0` for static binaries
- Build small Docker images (Alpine base)
- Use `-ldflags` to embed version info

## Integration with Next.js Frontend

### Communication Pattern
- Frontend calls `GET /api/v1/{resource}` for content
- Admin portal calls `POST/PUT /api/v1/{resource}` to update
- Frontend uses ISR with `revalidateTag()` on updates
- Include revalidation signals in update responses

### Content Endpoints Example
```
GET    /api/v1/about              # Fetch about content
GET    /api/v1/experience         # Fetch experiences
GET    /api/v1/projects           # Fetch projects
GET    /api/v1/resume             # Fetch resume
POST   /api/v1/about              # Update about (admin only)
PUT    /api/v1/projects/:id       # Update project
DELETE /api/v1/projects/:id       # Delete project
```

### Response Headers
- Include `Cache-Control` headers for frontend caching
- Set appropriate `Content-Type: application/json`
- Support CORS for frontend domain

## Logging & Monitoring

### Logging
- Use structured logging via `log/slog` for all significant events
- Use `logger.Info()` for important operations (startup, data updates)
- Use `logger.Warn()` for validation issues or unexpected conditions
- Use `logger.Error()` for failures with context (include relevant IDs/data)
- Use `logger.Debug()` for diagnostic information in development
- Log format: `logger.Info("action", "key1", value1, "key2", value2)`
- Never log sensitive data (passwords, tokens, personal information)

### Log Levels by Environment
- **Development (`GO_ENV=development`):** Text format, Debug level enabled
- **Production (`GO_ENV=production`):** JSON format, Info level only

### Monitoring
- Track response times
- Monitor error rates
- Track database connection pool usage
- Set up simple health checks

## Testing

### Unit Tests
- Write tests for business logic
- Use `testing` package (no external frameworks needed)
- Test edge cases and error conditions
- Mock database interactions

### Integration Tests
- Test API endpoints with test database
- Clean up test data after runs
- Use sub-tests (`t.Run`) for organization

## Dependencies

### Core Libraries
- `net/http` - HTTP server (standard library, sufficient)
- `database/sql` + `github.com/lib/pq` - PostgreSQL driver
- `encoding/json` - JSON handling (standard library)
- Optional: `github.com/gorilla/mux` for advanced routing

### Avoid
- Heavy frameworks (Gin, Echo) - overkill for lightweight service
- ORM complexity (GORM) - use raw queries or light wrapper
- Excessive external dependencies

## Environment & Configuration

### Configuration Management
- Use environment variables for secrets and deployment-specific settings
- Load config at startup
- Validate config on startup (fail fast)
- Support .env files for local development

### Environment Variables
```
GO_ENV=production|development
DATABASE_URL=postgres://user:pass@host:port/dbname
PORT=8080
LOG_LEVEL=info|debug
FRONTEND_URL=http://localhost:3000
```

## Security

### Core Practices
- Validate all input data
- Use parameterized queries (no SQL injection)
- Sanitize output
- Set security headers (CORS, X-Frame-Options, etc.)
- Use HTTPS in production
- Implement rate limiting for admin endpoints
- Validate request origins for CORS

### Admin Endpoints
- Require authentication (simple API key or JWT)
- Log all admin actions
- Rate limit aggressively
- Only expose to internal network if possible

## General Guidelines
- Write self-documenting code
- Keep main() simple with dependency injection
- Use interfaces minimally (only when needed for abstraction)
- Follow the "error as value" Go philosophy
- Prefer simple solutions over complex abstractions
- Document public APIs with examples
