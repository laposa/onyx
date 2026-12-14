# onyx-go

Rewrite of PHP Onyx to Go, done in phases. Each phase has an intent and a spec in
[docs/intents](docs/intents) and [docs/specs](docs/specs).

**Phase 1** ([spec](docs/specs/0001-phase-1-foundation.md)) covers back office login, a
read-only node explorer and front-end page rendering, all against an existing Onyx database
without changes.

## Using it in a project

onyx-go is a library. A project imports it, registers Gomponents renderers and runs it. See
[examples/project/main.go](examples/project/main.go) and
[default-templates/](default-templates/), which projects copy and adapt.

The module lives in the `app-go` folder of the Onyx repository, so its import path is
`github.com/laposa/onyx/app-go` (package name `onyx`):

```go
import onyx "github.com/laposa/onyx/app-go"
```

Releases are tagged with the folder prefix, e.g. `app-go/v0.1.0`. Plain `v1.x` tags belong to
PHP Onyx and do not apply to this module.

To develop a project against a local checkout, run this in the project and keep `go.work` out
of git:

```bash
go work init . /path/to/onyx/app-go
```

## Development

Requires Go (see `go.mod`) and, for integration tests, Docker or any PostgreSQL.

```bash
go test ./...          # unit tests; integration tests are skipped
```

Integration tests create a throwaway schema with fixtures and drop it afterwards:

```bash
docker run -d --name onyxgo-pg -e POSTGRES_PASSWORD=onyxgo -p 127.0.0.1:55432:5432 postgres:16
ONYX_TEST_DATABASE_URL='postgres://postgres:onyxgo@127.0.0.1:55432/postgres?sslmode=disable' \
  go test ./...
```

To run the example project against a local copy of a project database:

```bash
psql -h 127.0.0.1 -p 55432 -U postgres -c 'CREATE DATABASE myproject'
psql -h 127.0.0.1 -p 55432 -U postgres -d myproject -f dump.sql

ONYX_DB_HOST=127.0.0.1 ONYX_DB_PORT=55432 ONYX_DB_NAME=myproject \
ONYX_DB_USER=postgres ONYX_DB_PASSWORD=onyxgo ONYX_DB_SSLMODE=disable \
ONYX_SESSION_SECRET=$(openssl rand -hex 32) \
ONYX_PROJECT_DIR=/path/to/project/web \
  go run ./examples/project
```

Then open http://localhost:8080/ and http://localhost:8080/backoffice.

Database dumps (`*.sql`) are git-ignored, because they contain personal data.
