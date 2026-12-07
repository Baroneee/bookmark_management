# Bookmark Management API

A Go HTTP API for checking service health, creating and resolving shortened URLs, and registering users. Gin handles HTTP requests, Redis stores shortened URLs, and PostgreSQL stores users through GORM.

## Requirements

- Go version specified by `go.mod` (currently Go 1.27.1)
- Docker Compose for local Redis and PostgreSQL dependencies
- `swag` CLI to regenerate Swagger files (`go install github.com/swaggo/swag/cmd/swag@v1.16.6`)

## Run Locally

Start the data services from the repository root:

```powershell
docker compose up -d redis postgres
```

Run the API from the repository root. The default configuration connects to Redis at `localhost:6379` and PostgreSQL at `localhost:5432`:

```powershell
go run ./cmd/api
```

The API listens on `http://localhost:8081` by default. Stop the dependencies with `docker compose stop redis postgres`.

## Configuration

All settings are optional and have defaults.

| Environment variable | Default            | Description                                  |
| -------------------- | ------------------ | -------------------------------------------- |
| `APP_NAME`           | `bookmark-service` | Service name returned by health check        |
| `APP_PORT`           | `8081`             | HTTP listen port                             |
| `INSTANCE_ID`        | empty              | Instance identifier returned by health check |
| `APP_BASE_PATH`      | `/`                | Swagger base path                            |
| `REDIS_ADDR`         | `localhost:6379`   | Redis host and port                          |
| `REDIS_PASSWORD`     | empty              | Redis password                               |
| `REDIS_DB`           | `0`                | Redis database number                        |
| `DB_HOST`            | `localhost`        | PostgreSQL host                              |
| `DB_PORT`            | `5432`             | PostgreSQL port                              |
| `DB_USER`            | `admin`            | PostgreSQL user                              |
| `DB_PASS`            | `admin`            | PostgreSQL password                          |
| `DB_NAME`            | `bookmark`         | PostgreSQL database                          |
| `DB_SSL_MODE`        | `disable`          | PostgreSQL SSL mode                          |
| `DB_TIME_ZONE`       | `UTC`              | PostgreSQL session time zone                 |

## HTTP API

Interactive Swagger documentation is available at [http://localhost:8081/swagger/index.html](http://localhost:8081/swagger/index.html).

| Method | Path                        | Purpose                      |
| ------ | --------------------------- | ---------------------------- |
| `GET`  | `/health`                   | Check service health         |
| `POST` | `/v1/links/shorten`         | Create a shortened URL       |
| `GET`  | `/v1/links/redirect/{code}` | Redirect to the original URL |
| `POST` | `/v1/users/register`        | Register a user              |

Create a shortened URL:

```json
{
  "url": "https://example.com",
  "expireTime": 3600
}
```

Register a user:

```json
{
  "display_name": "Example User",
  "username": "example",
  "password": "a-password-with-8-or-more-characters",
  "email": "example@example.com"
}
```

Registration returns `200` with the created user's public fields and a message. The password/hash is not included. Invalid input or duplicate username/email returns `400`; unexpected server failures return `500`.

## Tests and API Docs

Run all unit and integration tests:

```powershell
go test ./...
```

Regenerate the checked-in Swagger documentation after changing endpoint annotations:

```powershell
make swagger
```
