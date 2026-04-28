# Go Hexagonal Architecture Example

---

## Getting started

**Check your Go version**

Ensure you have the correct version of Go as specified in [go.mod](./go.mod).

**Install Docker**

We use `docker` to containerize and run applications.

Follow the [installation instructions](https://docs.docker.com/desktop/) for Docker desktop which will also include the `docker` CLI.

**Install goose**

We use `goose` to manage migrations.

Follow the [installation instructions](https://pressly.github.io/goose/installation/).

**Install task**

We use `task` to run helper scripts.

Follow the [installation instructions](https://taskfile.dev/docs/installation).

**Install sqlc**

We use `sqlc` to generate code from raw SQL.

Follow the [installation instructions](https://docs.sqlc.dev/en/latest/overview/install.html).

**Download modules**

```sh
go mod download
```

**Add local environment variables**

```
# Main DB config
POSTGRES_USER=<value_here>
POSTGRES_PASSWORD=<value_here>
POSTGRES_DB=<value_here>

# Test DB config
TEST_DB_USER=<value_here>
TEST_DB_PASSWORD=<value_here>
TEST_DB_DB=<value_here>
TEST_DB_PORT=5433

# App config
DSN="postgres://$POSTGRES_USER:$POSTGRES_PASSWORD@localhost:5432/$POSTGRES_DB"

# Goose config
GOOSE_DRIVER=postgres
GOOSE_DBSTRING=$DSN
```

**Start Docker**

```sh
task docker:up
```

**Run migrations**

```sh
task migration:up
```

**Run River migrations**

```sh
task river:up
```

**Generate from sqlc**

```sh
task sqlc:gen
```

---

## Local development
    
First, follow the instructions in [getting started](#getting-started).

Start the dev server:
```sh
task dev
```

Send a network request
```sh
curl -X POST http://localhost:8080/users/create \
  -H "Content-Type: application/json" \
  -d '{"first_name": "bob", "last_name": "smith", "email": "test@test.com"}'
```
