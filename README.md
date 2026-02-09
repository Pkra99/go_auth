# Go Auth Service

A plug-and-play authentication service built with Go, featuring JWT tokens, bcrypt password hashing, and clean architecture.

## Features

- **User Registration & Login** — Email/password authentication
- **JWT Tokens** — Access and refresh token management
- **Password Security** — bcrypt hashing
- **Session Management** — Track active sessions
- **Rate Limiting** — Token bucket algorithm
- **CORS Support** — Configurable cross-origin requests
- **Graceful Shutdown** — Proper signal handling

## API Endpoints

### Public Routes
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/auth/register` | Register new user |
| POST | `/auth/login` | Login, get tokens |
| POST | `/auth/refresh` | Refresh access token |

### Protected Routes (requires Bearer token)
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/auth/logout` | Invalidate token |
| GET | `/auth/verify` | Verify token is valid |
| GET | `/users/me` | Get current user profile |
| PUT | `/users/me` | Update profile |
| POST | `/users/password` | Change password |
| DELETE | `/users/me` | Delete account |

## Project Structure

```
go_auth/
├── cmd/server/
│   └── main.go                 # Entry point
├── internal/
│   ├── application/
│   │   ├── dto/                # Data transfer objects
│   │   └── useCase/            # Business logic
│   ├── delivery/
│   │   ├── grpc/               # gRPC server (future)
│   │   └── http/
│   │       ├── handler/        # HTTP handlers
│   │       ├── middleware/     # Auth, CORS, logging, rate limit
│   │       ├── response/       # JSON response helpers
│   │       ├── router.go       # Route definitions
│   │       └── server.go       # HTTP server
│   ├── domain/
│   │   ├── entity/             # User, Token, Session, Role
│   │   └── repository/         # Repository interfaces
│   └── infrastructure/
│       ├── config/             # Configuration loading
│       ├── persistence/postgres/  # PostgreSQL repositories
│       └── security/           # JWT, bcrypt, OAuth (future)
├── migrations/postgres/        # SQL migrations
├── pkg/
│   ├── errors/                 # Custom error types
│   ├── logger/                 # Structured logging
│   └── validator/              # Input validation
├── .env.example
├── docker-compose.yaml
├── Dockerfile
└── Makefile
```

## Quick Start

### 1. Prerequisites
- Go 1.21+
- PostgreSQL 15+
- Docker (optional)

### 2. Setup

```bash
# Clone the repository
git clone https://github.com/Pkra99/go_auth.git
cd go_auth

# Copy environment file
cp .env.example .env
# Edit .env with your database credentials

# Install dependencies
go mod tidy

# Run migrations
psql -U your_user -d go_auth -f migrations/postgres/001_init_schema.up.sql

# Start the server
go run ./cmd/server/
```

### 3. Using Docker

```bash
docker-compose up -d
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | — |
| `DB_NAME` | Database name | `go_auth` |
| `JWT_SECRET` | JWT signing secret | — |
| `SERVER_HOST` | Server host | `localhost` |
| `SERVER_PORT` | Server port | `8080` |

## Example Usage

```bash
# Register
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"Password123"}'

# Login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"Password123"}'

# Get profile (with token)
curl http://localhost:8080/users/me \
  -H "Authorization: Bearer <access_token>"
```

## Architecture

This project follows **Clean Architecture** principles:

- **Domain Layer** — Entities and repository interfaces (no dependencies)
- **Application Layer** — Use cases and business logic
- **Infrastructure Layer** — Database, external services
- **Delivery Layer** — HTTP/gRPC handlers

## License

MIT
