# Running an existing Onyx project on onyx-go

This guide adds the Go version of Onyx to an existing PHP Onyx project and runs it locally
against a copy of the project's database.

The PHP site is not changed and can keep running next to the Go one.

**What works now (phase 1):** front-end pages, back office login and a read-only content tree.
**What doesn't yet:** editing, menus, forms and other components, thumbnails, and the `/image`,
`/thumbnail`, `/download` and `/view` URLs. See [Known gaps](#known-gaps).

## Requirements

- Go, the version in [`app-go/go.mod`](../../go.mod) or newer
- An existing Onyx project with a PostgreSQL database
- A checkout of this repository, to copy the example files from
- Docker and the PostgreSQL client tools (`pg_dump`, `pg_restore`), for a local database
- The project's media files in `var/files`, if you want images to show

The commands are for a Bash-like shell (Linux, macOS or WSL). They use two variables. Set them
to your own paths:

```bash
ONYX=/path/to/onyx          # checkout of this repository
PROJECT=/path/to/project    # the folder that contains public_html/, often web/
```

The guide calls the Go app `mysite`. Use any name you like, but use the same one everywhere.

## 1. Create the Go app

Create a `go/` folder **inside** the project folder, next to `public_html/`, `templates/` and
`vendor/`. In many Onyx repositories the project folder is called `web/`, so the new folder is
`web/go/`:

```
web/                    the project folder ($PROJECT)
├── public_html/        existing
├── templates/          existing
├── var/                existing
├── vendor/             existing, Composer packages
└── go/                 NEW: everything in this guide goes in here
    ├── go.mod
    ├── main.go
    ├── .env            local settings, not committed
    ├── .env.example
    ├── .gitignore
    └── views/          the project's Go templates
```

> Keep all Go files, including `go.mod`, inside `go/`. If `go.mod` is directly in the project
> folder, next to Composer's `vendor/`, Go fails with `inconsistent vendoring`.

Create the folder and copy the example files and starter templates into it:

```bash
mkdir "$PROJECT/go" && cd "$PROJECT/go"
go mod init mysite

cp "$ONYX/app-go/examples/project/main.go" .
cp "$ONYX/app-go/examples/project/.gitignore" .
cp "$ONYX/app-go/examples/project/.env.example" .
cp -r "$ONYX/app-go/default-templates" views
rm views/README.md
```

Run the commands in the rest of this guide from this `go/` folder.

The copies now belong to your project. Adjust them:

1. **`main.go`, required:** replace the `views "github.com/laposa/onyx/app-go/default-templates"`
   import with `"mysite/views"`. Without this the app still runs, but ignores your changes in
   `views/`.
2. **`main.go`:** add an `app.Static` line for every other folder in `public_html` that the site
   uses, such as `fonts`.
3. **`views/site.go`:** if your stylesheet is not `/css/screen.css`, change its name.

## 2. Get onyx-go

```bash
go get github.com/laposa/onyx/app-go@master
go mod tidy
```

To use another version, replace `master` with a branch, a commit or a release. Releases are
tagged `app-go/v…`, and you leave out the prefix here, for example `@v0.1.0`.

If you also want to change onyx-go itself, use your local checkout. `go.work` is for your
machine only, so don't commit it:

```bash
go work init . "$ONYX/app-go"
```

## 3. Prepare a local database

Skip this step if you already have a local copy. Otherwise start PostgreSQL on port 55432, with
the same major version as your server or a newer one:

```bash
docker run -d --name mysite-pg \
  -e POSTGRES_USER=mysite -e POSTGRES_PASSWORD=mysite -e POSTGRES_DB=mysite \
  -p 127.0.0.1:55432:5432 postgres:17
```

Dump the project's database, using the connection values from the PHP project's configuration
(it asks for the password), and restore it locally. The local password is `mysite`:

```bash
pg_dump -h <host> -p <port> -U <user> -Fc -f /tmp/mysite.pgsql <database>
pg_restore -h 127.0.0.1 -p 55432 -U mysite -d mysite --no-owner --no-acl /tmp/mysite.pgsql
rm /tmp/mysite.pgsql
```

`pg_dump` must be at least as new as the server it connects to. Dumps can contain personal
data, so never commit them.

onyx-go opens its connections as read-only, but use a local copy for development anyway.

## 4. Configure

```bash
cp .env.example .env
echo "ONYX_SESSION_SECRET=$(openssl rand -hex 32)" >> .env
```

The values in [`.env.example`](.env.example) match the local database from step 3. If yours is
different, change them in `.env`. The `ONYX_DB_*` names are the same as in PHP Onyx projects.

All variables are listed in the [spec](../../docs/specs/0001-phase-1-foundation.md#3-configuration-env-optionally-env).

## 5. Run

Start it from the `go/` folder, because `.env` is read from the current folder:

```bash
go run .
```

Open:

- <http://127.0.0.1:8081/> for the site
- <http://127.0.0.1:8081/backoffice> for the back office. Log in with an existing back office
  email and password, or with a PostgreSQL user (`mysite` / `mysite` in this setup)

Pages will look unfinished at first. Content types without a Go template use the plain
default one, and the header and footer are generic until you port them.

## 6. Port the project's templates

PHP templates are in `templates/node/<group>/<controller>.html`. Each becomes a Go function
registered for the same group and controller.

[`views/hero.go`](views/hero.go) is a small example that shows a PHP template and its Go version.
To try it, copy it:

```bash
cp "$ONYX/app-go/examples/project/views/hero.go" views/
```

Then register it in `main.go` after `views.Register(app)`, and restart the app:

```go
app.Node("content", "hero", views.Hero)
```

| PHP template | Go |
|---|---|
| `{NODE.title\|htmlspecialchars}` | `g.Text(n.Title)` (escaped) |
| `{NODE.content}` | `g.Raw(n.Content)` (not escaped, for CMS HTML) |
| `{NODE.css_class}` | `n.CSSClass` |
| `{CONTAINER.0}` | `n.Container(0)` |
| `{CONFIGURATION.global.title}` | `c.Conf("global", "title")` |
| `{NODE.custom_fields.author}` | Decode `n.CustomFields`, which is raw JSON |

A good order is the site header and footer (`views/site.go`), then `page/default`,
then the content templates used on the homepage.

## Known gaps

- **Components,** such as menus and forms: these are not available. Write menu links by hand in
  `views/site.go` for now.
- **Images through `/image/…` or `/thumbnail/…`:** these return 404. Link to the original file
  under `/var/files/…` instead.
- **Files directly in `public_html`,** such as `favicon.ico` and `robots.txt`: these return 404,
  because `app.Static` serves folders only.
- **Pages that need a customer login:** these return 403.

## Troubleshooting

| Problem | Cause and fix |
|---|---|
| `inconsistent vendoring` | `go.mod` is directly in the project folder, next to Composer's `vendor/`. Move it into `go/` |
| `ONYX_DB_HOST is required` | `.env` was not found. Run the command from `go/` |
| `address already in use` | Something else uses the port. Change `ONYX_LISTEN` |
| The database refuses TLS | Set `ONYX_DB_SSLMODE=disable` for the local container |
| Changes in `views/` have no effect | `main.go` still imports `default-templates`. See step 1 |
| `ONYX_SESSION_SECRET is required` | Run the `echo` command in step 4 |
| Pages have no styling | Check `ONYX_PROJECT_DIR` and the stylesheet name in `views/site.go` |
| `Missing renderer for …` on a page | That node type has no template and no default. Register one |
| 404 for a page you expect | It is unpublished or in the bin. It shows if you are logged in to the back office |

## Clean up

```bash
docker rm -f mysite-pg
```
