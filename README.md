# Imperial Spacecraft Fleet Management API

A backend service built with Go (Golang) for managing the Imperial Spacecraft inventory.
This application features a robust REST API, containerized development environment, environment-based configuration, and secure JWT + Refresh Token authentication.

---

## Features

- **Authentication**: JWT-based access tokens (15-minute lifetime) paired with refresh tokens (7-day lifetime, database-backed, supporting token rotation and logout/revocation).
- **CRUD Operations**: Manage spaceships (name, class, crew, image, value, status) and their armaments.
- **Relational Storage**: MySQL database storage with structured migrations.
- **Environment Management**: Configuration handled gracefully via a `.env` file (local development) or environment variables.
- **Containerization**: Easily launch the database, migrations, and application using Docker Compose.

---

## Prerequisites

To run this application, make sure you have the following installed:
- [Docker](https://www.docker.com/) & Docker Compose
- [Go](https://golang.org/) (version 1.26 or higher) - *optional, only if running locally*
- [Make](https://www.gnu.org/software/make/) - *optional, for shortcuts*

---

## Development Tools Installation

Before running local database migrations, linters, or generating Swagger documentation outside Docker, ensure your `GOPATH/bin` directory is included in your system's `PATH` (e.g., `export PATH=$PATH:$(go env GOPATH)/bin`).

Install all required CLI development tools automatically with a single command:

```bash
make install-tools
```

## Getting Started

### 1. Environment Configuration

Copy the example environment file to create your local configurations:

```bash
cp .env.example .env
```

Review `.env` and modify any database settings, ports, or the `JWT_SECRET` key.

### 2. Running with Docker Compose (Recommended)

Start the entire environment (MySQL, Auto-Migrations, and Go API application) with a single command:

```bash
make up
```

Alternatively, without `make`:
```bash
docker compose up -d --build
```

The database container includes health checks. The Go application and migration runner will wait until the database is fully ready.

Once started, the API will be available at: `http://localhost:8080` (or whichever port is defined in your `.env` as `APP_PORT`).

To view logs:
```bash
make logs
```

To stop all services:
```bash
make down
```

---

## Running Locally (Development Mode)

If you prefer to run the Go application natively outside Docker, while still running MySQL inside a container:

1. Update `DB_HOST` in your `.env` file to `localhost` (so the Go app can reach the forwarded MySQL port):
   ```env
   DB_HOST=localhost
   ```
2. Start only the MySQL database container:
   ```bash
   docker compose up -d mysql
   ```
3. Run migrations on the local database:
   ```bash
   make migrate-up
   ```
4. Run the Go application:
   ```bash
   make run
   ```

---

## Testing Authentication

A test user is automatically created during database migrations:
- **Username**: `vader`
- **Password**: `darkside`

### Flow:

1. **Login**: Send a `POST` request to `/api/v1/auth/login` with the credentials:
   ```json
   {
     "username": "vader",
     "password": "darkside"
   }
   ```
   **Response**:
   ```json
   {
     "token": "<JWT_ACCESS_TOKEN>",
     "refresh_token": "<RANDOM_REFRESH_TOKEN>"
   }
   ```

2. **Access Protected Routes**: Pass the `<JWT_ACCESS_TOKEN>` as a Bearer token in the `Authorization` header:
   ```http
   Authorization: Bearer <JWT_ACCESS_TOKEN>
   ```

3. **Refresh Tokens**: When the short-lived access token expires, request a new pair by sending a `POST` to `/api/v1/auth/refresh`:
   ```json
   {
     "refresh_token": "<RANDOM_REFRESH_TOKEN>"
   }
   ```

4. **Logout**: Invalidate the session by sending a `POST` to `/api/v1/auth/logout`:
   ```json
   {
     "refresh_token": "<RANDOM_REFRESH_TOKEN>"
   }
   ```

---

## Makefile Reference

Useful command shortcuts available in the project directory:

| Command | Description |
| :--- | :--- |
| `make help` | Display list of available Makefile targets with descriptions |
| `make install-tools` | Install CLI tools (`migrate`, `golangci-lint`, `swag`, `goimports`) |
| `make up` | Start all services (MySQL, App, Migrations) in background via Docker Compose |
| `make down` | Stop and tear down all container services |
| `make logs` | Stream live logs from the application container |
| `make build` | Build the Go API binary locally (`bin/imperial-fleet-api`) |
| `make run` | Run the Go API server locally |
| `make test` | Run all unit and integration tests |
| `make test-unit` | Run unit tests with race detection (`./internal/...`) |
| `make test-integration` | Run integration tests (`./tests/integration/...`) |
| `make cover` | Run unit tests and open coverage report in browser |
| `make migrate-up` | Apply all pending SQL migrations |
| `make migrate-down` | Rollback the latest SQL migration step |
| `make migrate-create` | Create a new SQL migration file (`make migrate-create name=filename`) |
| `make lint` | Run `golangci-lint` analysis |
| `make fmt` | Format source code using `gofmt` and `goimports` |
| `make swagger` | Generate OpenAPI / Swagger documentation |
