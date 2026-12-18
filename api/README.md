# Interview Question 004 API

A REST API for registering users and managing occupations. The project is built with Go, Gin, GORM, and PostgreSQL. A separate Vue 3 frontend is located in the `../web` directory.

## Features

- Health and version endpoints
- Occupation creation and listing
- User registration with profile attachment data
- User retrieval by ID
- CORS configuration through environment variables
- Automatic GORM database migrations

## Requirements

### Docker setup

- Docker
- Docker Compose

### Local Go setup

- Go 1.27.5 or compatible
- PostgreSQL

## Project Structure

```text
api/
  configs/                 Environment configuration
  init/                    Dependency initialization
  internal/
    core/
      domain/              GORM data models
      entity/              Composite API entities
      handler/             Gin HTTP handlers
      port/                Service and repository interfaces
      repo/                GORM repositories
      service/             Validation and business logic
    rest/                  Router and CORS middleware
    dto/                   API response types
    utils/                 Response helpers
  pkg/
    db/                    PostgreSQL connection
  app.env                  Default environment configuration
  docker-compose.yml       API and PostgreSQL services
  main.go                  Application entry point
web/                       Vue 3 frontend
```

## Quick Start with Docker

From the `api` directory, start PostgreSQL and the API:

```sh
docker compose up --build
```

The services use these ports:

- API: `http://localhost:8080`
- PostgreSQL: `localhost:54321`

Stop the services:

```sh
docker compose down
```

The PostgreSQL data is stored in the `postgres_data` Docker volume. To remove that data and start with a clean database:

```sh
docker compose down -v
```

Docker Compose uses `app.env` and overrides `DB_HOST` and `DB_PORT` for the API container:

```env
DB_HOST=db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_DBNAME=interview_question_004
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://127.0.0.1:5173
```

## Local Go Setup

1. Start PostgreSQL and create a database named `interview_question_004`.
2. Copy or update `app.env` in the `api` directory:

```env
DB_HOST=localhost
DB_PORT=54321
DB_USER=postgres
DB_PASSWORD=postgres
DB_DBNAME=interview_question_004
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://127.0.0.1:5173
```

3. Install dependencies and start the API:

```sh
cd api
go mod download
go run .
```

If PostgreSQL is running on its default port, set `DB_PORT=5432`. Environment variables override values read from `app.env`.

The server listens on port `8080`.

## Frontend Setup

From the repository root:

```sh
cd web
npm install
```

Create `web/.env`:

```env
VITE_API_ENDPOINT=http://localhost:8080
```

Start the frontend:

```sh
npm run dev
```

The frontend expects the API to allow its development origin. The default allowed origins are `http://localhost:5173` and `http://127.0.0.1:5173`.

## API Routes

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/api/health` | Basic health check |
| `GET` | `/api/health/version` | API version information |
| `POST` | `/api/occupation` | Create an occupation |
| `GET` | `/api/occupation` | List occupations |
| `POST` | `/api/user` | Create a user and profile |
| `GET` | `/api/user/:id` | Get a user and profile by ID |

## Example Requests

### Create an occupation

```sh
curl -X POST http://localhost:8080/api/occupation ^
  -H "Content-Type: application/json" ^
  -d "{\"name\":\"Engineer\",\"description\":\"Software engineering\"}"
```

On Windows PowerShell, use the following equivalent request:

```powershell
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/occupation" `
  -ContentType "application/json" `
  -Body '{"name":"Engineer","description":"Software engineering"}'
```

### Create a user

```json
{
  "user_data": {
    "name": "John",
    "surname": "Doe",
    "email": "john.doe@example.com",
    "phone": "0123456789",
    "birth_date": "1995-05-20T00:00:00Z",
    "occupation": "Engineer",
    "gender": "Male"
  },
  "user_profile": {
    "filename": "profile.jpg",
    "filetype": "image/jpeg",
    "size": 12345,
    "filedata": "base64-data"
  }
}
```

```sh
curl -X POST http://localhost:8080/api/user ^
  -H "Content-Type: application/json" ^
  -d @request.json
```

For PowerShell, replace `@request.json` usage with `Invoke-RestMethod` and a JSON string or convert a PowerShell object with `ConvertTo-Json`.

### Get a user

```sh
curl http://localhost:8080/api/user/1
```

## Validation Rules

User registration validates:

- First name and surname: letters, permitted person-name marks, spaces, hyphens, apostrophes, or periods; each name must contain at least one letter and be at most 100 characters
- Email: a valid address with a domain containing a period
- Phone: exactly 10 digits beginning with `0`
- Birth date: a non-zero date that is not in the future
- Occupation: non-empty text, at most 100 characters, with no control characters
- Profile: `filename` or `filedata` must be provided

## Tests

Run the Go test suite from the `api` directory:

```sh
go test ./...
```

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `54321` | PostgreSQL port |
| `DB_USER` | none | PostgreSQL username |
| `DB_PASSWORD` | none | PostgreSQL password |
| `DB_DBNAME` | `interview_question_004` | PostgreSQL database name |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173,http://127.0.0.1:5173` | Comma-separated origins allowed by CORS |
