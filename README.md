# Go Student API

A simple RESTful API for managing students, built with Go's standard library and SQLite.

## Architecture

The project follows a clean architecture pattern using Go interfaces to decouple HTTP handlers from storage logic:

```
cmd/students-api/main.go          → Entry point (wires everything together)
internal/http/handlers/student/   → HTTP handlers (depends on Storage interface)
internal/storage/storage.go       → Storage interface (contract)
internal/storage/sqlite/          → SQLite implementation (satisfies Storage interface)
internal/types/types.go           → Shared data types
internal/utils/response/          → Response helpers
internal/config/                  → Configuration
```

### Key Pattern: Interface-Based Storage

The `Storage` interface in `internal/storage/storage.go` defines a contract with methods like `CreateStudent`, `GetStudentById`, etc. The SQLite implementation (`internal/storage/sqlite/sqlite.go`) satisfies this interface by implementing all its methods.

This means:

- **Handlers never talk to the database directly** — they only know about the interface
- **Storage backends are swappable** — replace SQLite with PostgreSQL by creating a new implementation of the same interface
- **Easy to test** — pass a mock implementation to handlers

## API Endpoints

| Method   | Endpoint             | Description                |
| -------- | -------------------- | -------------------------- |
| `POST`   | `/api/students`      | Create a new student       |
| `GET`    | `/api/students`      | List all students          |
| `GET`    | `/api/students/{id}` | Get a student by ID        |
| `PATCH`  | `/api/students/{id}` | Update a student (partial) |
| `DELETE` | `/api/students/{id}` | Delete a student           |

## Quick Start

```bash
# Run the server
go run cmd/students-api/main.go
```

The server will start on the address configured in your environment (default: `localhost:8080`). It automatically creates the SQLite database file and the `student` table on first run.

## Example Usage

```bash
# Create a student
curl -X POST http://localhost:8080/api/students \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","age":25}'

# Get all students
curl http://localhost:8080/api/students

# Get a student by ID
curl http://localhost:8080/api/students/1

# Update a student (partial)
curl -X PATCH http://localhost:8080/api/students/1 \
  -H "Content-Type: application/json" \
  -d '{"email":"newemail@example.com"}'

# Delete a student
curl -X DELETE http://localhost:8080/api/students/1
```

## Student Fields

| Field   | Type   | Required |
| ------- | ------ | -------- |
| `name`  | string | Yes      |
| `email` | string | Yes      |
| `age`   | int    | Yes      |

## Tech Stack

- **Go** (standard library `net/http`, `encoding/json`)
- **SQLite** (via `mattn/go-sqlite3`)
- **Validator** (via `go-playground/validator/v10`)
