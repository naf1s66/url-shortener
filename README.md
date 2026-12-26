# Go URL Shortener

A backend engineering learning project built with Go and PostgreSQL.

The goal is to build a production-style URL shortener while learning API design, database engineering, authentication, security, caching, containerization, testing, and observability.


## Tech Stack

| Area | Technology |
| --- | --- |
| Language | Go 1.25 (`net/http`) |
| Database | PostgreSQL 16 |
| Database Access | `pgx/v5`, `pgxpool` |
| Cryptography | Go standard library (`crypto/rand`, `crypto/sha256`, `crypto/subtle`) |
| API Documentation | OpenAPI 3.1, Swagger UI |
| Containers | Multi-stage Dockerfile, Docker Compose v2 |
| Database Migrations | Plain SQL, golang-migrate v4.20.1 |
| Developer Tooling | GNU Make |

**Planned:** Redis caching, load testing with k6, structured logging, Prometheus, Grafana, GitHub Actions, and deployment.



## Implemented Features

- Create shortened URLs from valid HTTP/HTTPS links.
- Set optional expiration dates for shortened URLs.
- Redirect visitors to the original destination.
- Handle expired, revoked, and nonexistent links.
- Revoke your own links using private revocation tokens.
- Administratively revoke any link using a private admin token.
- Check API availability through a health endpoint.
- Generate cryptographically random six-character short codes with collision retries.
- Validate environment configuration before starting the server.
- Provide interactive API documentation using OpenAPI 3.1 and Swagger UI.
- Build the Go application using a multi-stage Dockerfile.
- Run Go and PostgreSQL together using Docker Compose.
- Wait for PostgreSQL readiness using a database health check.
- Manage database schema changes with versioned UP/DOWN SQL migrations.
- Apply pending migrations automatically using golang-migrate.
- Run automated unit tests and PostgreSQL repository integration tests.


## Project Structure

```text
.
├── main.go
├── utils.go
├── internal/
│   ├── config/
│   └── repository/
├── migrations/
│   ├── 000001_create_urls.up.sql
│   ├── 000001_create_urls.down.sql
│   ├── 000002_create_short_urls.up.sql
│   ├── 000002_create_short_urls.down.sql
│   ├── 000003_add_revocation_token_hash.up.sql
│   └── 000003_add_revocation_token_hash.down.sql
├── docs/
│   ├── openapi.yaml
│   └── swagger.html
├── Dockerfile
├── compose.yaml
├── .dockerignore
├── .env.example
└── Makefile
```

### Architecture

The project currently uses a lightweight separation of responsibilities:

- `main.go` handles application startup, HTTP routing, request validation, and HTTP responses.
- `internal/config` loads and validates environment configuration.
- `internal/repository` encapsulates PostgreSQL operations using pgxpool.
- `utils.go` contains short-code generation, revocation-token generation, and token hashing.
- `migrations/` contains versioned SQL schema changes managed by golang-migrate.

The application does not use an ORM.



## API Endpoints

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/health` | Check server health |
| `POST` | `/shorten` | Create a shortened URL |
| `GET` | `/{shortCode}` | Redirect to the original URL |
| `PATCH` | `/{shortCode}/revoke` | Revoke a URL using its per-link token |
| `PATCH` | `/admin/links/{shortCode}/revoke` | Revoke any URL using the admin token |

### Create a Short URL

**Request:** `POST /shorten`

```json
{
  "url": "https://example.com",
  "expires_at": "2027-12-31T23:59:59+06:00"
}
```

The `expires_at` field is optional. When omitted, the shortened URL has no scheduled expiration.

A successful request returns `201 Created` with a response shaped like:

```json
{
  "received_url": "https://example.com",
  "shortened_url": "http://localhost:8080/Ab3xY9",
  "revocation_token": "<generated-private-token>"
}
```

The revocation token is returned on creation. The server stores its SHA-256 hash, not the original token. The client must retain the original token securely if it wants to revoke the link later.

### Redirect

**Request:** `GET /{shortCode}`

| Link state | Response |
| --- | --- |
| Active | `302 Found`, with a `Location` header |
| Expired | `410 Gone` |
| Revoked | `404 Not Found` |
| Unknown short code | `404 Not Found` |

### Self-Service Revocation

**Request:** `PATCH /{shortCode}/revoke`

```http
Authorization: Bearer <revocation-token>
```

The server decodes the Base64URL token, computes its SHA-256 hash, and conditionally updates the matching short code and hash in PostgreSQL.

- `204 No Content`: Link revoked, including a repeat request with the correct token.
- `401 Unauthorized`: Missing, malformed, or incorrectly formatted bearer credential.
- `404 Not Found`: No matching short code and token hash.

### Administrator Revocation

**Request:** `PATCH /admin/links/{shortCode}/revoke`

```http
Authorization: Bearer <admin-token>
```

The server checks the supplied credential against `ADMIN_API_TOKEN` using a timing-resistant comparison. An authenticated administrator can revoke any existing link without its per-link token.

- `204 No Content`: Link revoked, including a repeat authorized request.
- `401 Unauthorized`: Missing or incorrect admin credential.
- `404 Not Found`: Short code does not exist.

Revocation preserves the original `revoked_at` timestamp through `COALESCE(revoked_at, NOW())`.


## Development Setup

### Requirements

- Go 1.25+
- PostgreSQL 16 (for local development)
- Docker and Docker Compose v2 (for containerized development)
- GNU Make
- OpenSSL
- golang-migrate v4.20.1 CLI (for local migrations)

### Environment Configuration

Copy the example configuration:

```bash
cp .env.example .env
```

Generate an administrator token:

```bash
openssl rand -hex 32
```

Configure the following variables in `.env`:

- `POSTGRES_PASSWORD`: Password for Docker PostgreSQL.
- `DATABASE_URL`: Connection string for locally installed PostgreSQL.
- `ADMIN_API_TOKEN`: Generated 64-character hexadecimal administrator token.

Docker Compose uses `POSTGRES_PASSWORD` to connect its services to the `db` container. Local development uses `DATABASE_URL`.

Never commit `.env` or share private tokens.

### Option A: Docker Compose

Start the backend and PostgreSQL:

```bash
make compose-up
```

Apply pending database migrations:

```bash
make migrate
```

Check the migration version:

```bash
make migrate-version
```

The PostgreSQL service includes a health check. The backend starts after PostgreSQL becomes healthy.

Database data persists in a named Docker volume across container recreation.

Useful commands:

```bash
make compose-ps
make compose-logs
make compose-down
```

`make compose-down` preserves database volumes. Avoid `docker compose down -v` unless you intentionally want to delete the database data.

### Option B: Local Go and PostgreSQL

Create the PostgreSQL role and database named `urlshortener` and `url_shortener`, respectively, with appropriate permissions.

Set `DATABASE_URL` in `.env` to point to your local PostgreSQL instance.

Install golang-migrate with PostgreSQL support:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
```

Apply pending migrations:

```bash
make migrate-local
```

Check the migration version:

```bash
make migrate-local-version
```

Start the application:

```bash
make run
```

Local migration and application commands load `.env` automatically.

### Verify the API

The API listens on `http://localhost:8080`.

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{"status":"ok"}
```

Do not run the Docker and local backend simultaneously on the same port.

### Migration Notes

- Migrations use versioned `.up.sql` and `.down.sql` files.
- golang-migrate tracks applied versions in the `schema_migrations` table.
- Running migrations again applies only pending changes.
- `STEPS=2` rolls back two migrations; `VERSION=2` migrates to version 2.
- DOWN migrations may delete data, so use them carefully.
- The `force` command changes migration metadata without executing SQL and should only be used for verified recovery or baselining.

### API Documentation

Interactive API documentation is available through Swagger UI.

Start the API:

```bash
make run
```

Then open:

- **Swagger UI:** http://localhost:8080/docs/
- **OpenAPI 3.1 specification:** http://localhost:8080/openapi.yaml

Swagger UI documents all five API operations, including their request and response schemas, HTTP status codes, and bearer-token authentication requirements.

**Note:** The redirect endpoint returns HTTP 302. Swagger UI may report a cross-origin fetch error when following redirects to external websites. Open the shortened URL directly in a browser or use `curl -i` to inspect its response.

Validate the OpenAPI specification with:

```bash
make api-lint
```



### Developer Commands

| Command | Description |
| --- | --- |
| `make help` | Display available commands |
| `make run` | Start Go server using local PostgreSQL |
| `make test` | Run unit tests |
| `make fmt` | Format Go source |
| `make vet` | Run static analysis |
| `make check` | Run tests and static analysis |
| `make api-lint` | Validate OpenAPI specification |
| `make docker-build` | Build standalone Docker image |
| `make docker-run` | Build and run standalone Docker image |
| `make compose-up` | Build and start Compose services |
| `make compose-down` | Stop Compose services without deleting volumes |
| `make compose-ps` | Inspect Compose services |
| `make compose-logs` | Follow Compose logs |
| `make migrate` | Apply pending Docker PostgreSQL migrations |
| `make migrate-version` | Show Docker database version |
| `make migrate-down STEPS=n` | Roll back Docker migrations |
| `make migrate-goto VERSION=n` | Move Docker database to a version |
| `make migrate-local` | Apply local PostgreSQL migrations |
| `make migrate-local-version` | Show local database version |
| `make migrate-local-down STEPS=n` | Roll back local migrations |
| `make migrate-local-goto VERSION=n` | Move local database to a version |


Run all current quality checks with:

```bash
make check
```

## Testing

### Unit Tests and Static Analysis

Run automated unit tests:

```bash
make test
```

Unit tests cover configuration validation, short-code generation, revocation-token generation, and token hashing.

Run tests and static analysis:

```bash
make check
```

### PostgreSQL Integration Tests

Repository integration tests use the Go `integration` build tag.

They require a dedicated PostgreSQL database named `url_shortener_test`, with the project migrations applied.

Set `TEST_DATABASE_URL` to that database's connection string.

Verify the target database:

```bash
set -a; . ./.env; set +a
psql "$TEST_DATABASE_URL" -Atc 'SELECT current_database();'
```

Expected: `url_shortener_test`.

For a fresh test database, apply migrations:

```bash
"$(go env GOPATH)/bin/migrate" \
  -path migrations \
  -database "$TEST_DATABASE_URL" up
```

Run the integration tests:

```bash
go test -tags=integration ./internal/repository
```

The integration tests exercise database operations, URL creation, uniqueness constraints, retrieval, and revocation behavior.

`make check` does not include integration-tagged tests.

Never point `TEST_DATABASE_URL` at your normal development database.


## Roadmap

- Redis caching and invalidation
- Docker and Docker Compose
- Load testing with k6
- Structured logging, Prometheus metrics, and Grafana dashboards
- CI/CD with GitHub Actions
- Deployment

## Project Goal

Learn backend engineering by designing, implementing, testing, and understanding each component from scratch, including the tradeoffs involved in building reliable and secure systems.
