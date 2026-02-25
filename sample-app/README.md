# Reflect Sample App — Todo API

End-to-end demo of Reflect with a real Go REST API backed by PostgreSQL.

## Prerequisites

- Docker and Docker Compose
- `reflect` binary (built from parent directory or installed)

## One Command Demo

```bash
make demo
```

This orchestrates the full workflow:

```
make demo
  │
  ├─ 1. docker compose up          (app + PostgreSQL start)
  ├─ 2. reflect record              (proxy starts on :9090)
  ├─ 3. seed-traffic.sh             (sends 9 requests through proxy)
  ├─ 4. stop recording              (session saved to .reflect/)
  ├─ 5. reflect generate            (creates .test.rf files)
  ├─ 6. docker compose down -v      (tear down everything)
  ├─ 7. docker compose up           (fresh start, new DB)
  ├─ 8. reflect replay --json       (run tests against fresh instance)
  └─ 9. docker compose down -v      (cleanup)
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/health` | Health check (includes DB ping) |
| GET | `/api/todos` | List all todos |
| GET | `/api/todos/:id` | Get todo by ID |
| POST | `/api/todos` | Create a todo |
| PUT | `/api/todos/:id` | Update a todo |
| DELETE | `/api/todos/:id` | Delete a todo |

## Individual Targets

```bash
make up          # Start app + PostgreSQL
make down        # Tear down everything
make record      # Record traffic session
make generate    # Generate test files
make replay      # Replay tests
make clean       # Remove .reflect/ and tests/
```
