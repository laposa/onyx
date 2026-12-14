# Spec 0001 — Phase 1: Foundation

Implements [intent 0001](../intents/0001-phase-1-foundation.md).

## 1. Stack

- Go (current stable), module `github.com/laposa/onyx/app-go`
- `net/http` (Go 1.22+ pattern routing). No web framework.
- PostgreSQL via `github.com/jackc/pgx/v5` (`pgxpool`). PostgreSQL is the only database.
- UI: `maragu.dev/gomponents`, HTMX and Alpine.js. BO assets are embedded with `embed.FS`.
- PHP-serialized columns are decoded by a small built-in decoder (`internal/phpserialize`), read-only.
- The database pool sets `default_transaction_read_only=on`, so any write fails.

## 2. Repository layout

```
onyx.go, config.go       public API: App, Config, Static, Run
render.go, frontend.go   Ctx, NodeView, renderer registry, URL resolution, page rendering
internal/model           Node and other row types (onyx.Node is an alias)
internal/db              read-only pool, queries (common_node, common_uri_mapping, client_*, common_configuration)
internal/settings        common_configuration resolution and id_map-* values
internal/auth            login adapters, signed session cookie, login rate limiter
internal/bo              back office handlers and views (Gomponents)
internal/bo/assets       embedded htmx/alpine/css (versioned file names)
internal/phpserialize    PHP unserialize()
internal/dotenv          .env loader
internal/testdb          fixture schema for integration tests
default-templates/       starter Gomponents renderers, copied into projects
examples/project/        reference project (imports default-templates directly to keep it compiling)
docs/intents, docs/specs
```

## 3. Configuration (env, optionally `.env`)

| Variable | Default | Notes |
|---|---|---|
| `ONYX_DB_HOST`, `ONYX_DB_PORT`, `ONYX_DB_NAME`, `ONYX_DB_USER`, `ONYX_DB_PASSWORD` | — | Same names as the PHP projects use. Host, name and user are required |
| `ONYX_DB_SSLMODE` | pgx default (`prefer`) | e.g. `require`, `disable` |
| `ONYX_DB_SCHEMA` | — | Optional `search_path` (used by tests) |
| `ONYX_AUTH_TYPE` | `postgresql` | `postgresql` or `flat` |
| `ONYX_EDITOR_USERNAME`, `ONYX_EDITOR_PASSWORD` | — | Only for `flat` |
| `ONYX_LISTEN` | `:8080` | |
| `ONYX_SESSION_SECRET` | — | Required. Used to sign the session cookie |
| `ONYX_SESSION_COOKIE` | `OnyxGoSID` | Must differ from PHP's `OnyxSID` |
| `ONYX_PROJECT_DIR` | `.` | Base for relative static paths |

## 4. Public API (contract for projects)

```go
app, err := onyx.New(onyx.ConfigFromEnv())
app.Static("/css/", "public_html/css")             // prefix → directory
app.Site(views.Site)                               // SiteRenderer
app.Node("page", "default", views.PageDefault)     // node_group, node_controller → NodeRenderer
err = app.Run()

type NodeRenderer func(c *onyx.Ctx, n *onyx.NodeView) g.Node
type SiteRenderer func(c *onyx.Ctx, page *onyx.NodeView, body g.Node) g.Node
```

- `onyx.Node`: typed fields from `common_node` (ID, Title, NodeGroup, NodeController,
  Parent, ParentContainer, Priority, Content, Description, Keywords, PageTitle,
  BrowserTitle, CSSClass, LayoutStyle, Publish, DisplayTitle, CustomFields as `json.RawMessage`, …).
  `PageTitle` falls back to `Title`, and `BrowserTitle` falls back to `PageTitle`, as in PHP.
- `onyx.NodeView`: embeds `*Node`, plus:
  - `Container(i int) g.Node`: rendered children with `parent_container = i`, ordered by
    `priority DESC, id ASC`. As in `common_node::parseChildren`, only `layout`, `content`
    and `variable` children are rendered (sub-pages are navigation, not content), and only
    those visible to an anonymous visitor: `publish = 1` and `display_permission` 0, 2 or 4
  - `Children() []*Node`: the same children as data
  - `Component()`, `OtherData()`: the PHP-serialized columns decoded to `map[string]any`
  - `ShowTitle() bool`: `display_title = 1`. For pages, NULL falls back to the
    `global.display_title` configuration, as in PHP
- `onyx.Ctx`: `Request *http.Request`, `Page *NodeView` (the page being rendered), and
  `Conf(object, property string) string`, which reads `common_configuration`: `global`
  (node 0) with PHP's core defaults, overlaid with the page's own rows and its ancestors'
  rows that have `apply_to_children` (nearest wins).

**Renderer lookup** mirrors PHP: `group/controller` → `group/default` → built-in placeholder.
The placeholder is a `<div class="onyx-missing-renderer">` naming the group/controller, so
missing templates are visible but never break the page.

## 5. Back office

- `GET /backoffice/login` shows the form. `POST /backoffice/login` checks the credentials.
  `POST /backoffice/logout`. Every other `/backoffice/*` route redirects to login if there is no session.
- **Authentication** (ported from `lib/onyx.bo.authentication.php`):
  - Username contains a valid email → `client_customer`: `lower(email)` matches,
    `password = md5(input)`, and the customer has at least one role in
    `client_customer_role` that has a row in `client_role_permission`. → admin. When several
    customers share the email, the newest that is not deleted (4) or a guest (5) is used.
    Status 0 (disabled), 3 (newsletter only) and 4 (deleted) cannot log in. With
    `client_customer` conf `login_type = username`, the lookup uses `username` instead.
  - Otherwise → superuser via `ONYX_AUTH_TYPE`. `postgresql` opens a one-off connection to
    the configured host/port/db with the given credentials and succeeds if it connects.
    `flat` compares against the env values.
- **Session**: a signed (HMAC) cookie, HttpOnly, SameSite=Lax, Secure on HTTPS, 8 h expiry.
  It holds user id, username, email and superuser flag. Nothing is written to `common_session`.
- **Login protection**: compare in constant time, return a generic error message, and use an
  in-memory rate limit: 10 failures per IP and per username within 15 minutes.
- **CSRF**: state-changing requests go through Go's `http.CrossOriginProtection`
  (`Sec-Fetch-Site`/`Origin` checks).
- `GET /backoffice` → redirects to `/backoffice/content`.
- **Content explorer** `GET /backoffice/content`: a layout with the node tree.
  - Roots: nodes with `parent IS NULL`.
  - `GET /backoffice/content/children/{id}` returns an HTMX fragment: the children of `{id}`
    ordered by `priority DESC, id ASC`, including unpublished ones.
  - Each item shows its title, `node_group`/`node_controller`, a published/unpublished
    indicator and the id. Items with children can be expanded, which loads them lazily
    (`hx-get`, `hx-trigger="click once"`). Alpine handles toggle state.
  - Pages have a "view" link to their front-end URL.
- **Permissions**: any authenticated user can see the whole tree in phase 1.

## 6. Front-end

- URL resolution follows `controllers/uri_mapping.php`, in order (trailing slashes ignored):
  1. `/1234` → 301 to the page's canonical URL
  2. `/page/1234` → render node 1234
  3. exact `public_uri` match: `generic` renders the node, `301` redirects to the node's URL
  4. `/` → homepage (`id_map-homepage`, default 5)
  5. case-insensitive `generic` match → 301 to the canonical URL
  6. otherwise 404
- A canonical URL is `/` for the homepage, else the node's `generic` URI, else `/page/{id}`.
- Only `node_group = 'page'` nodes are rendered. Without a BO session the page must be
  published and not inside the bin (`id_map-bin`, default 94). Pages with `require_login`
  return 403, because front-end customer login is not part of phase 1.
- 404s render the 404 page (`id_map-404`, default 14) with status 404 if it is viewable,
  otherwise a plain 404. Only GET and HEAD are allowed.
- Rendering: `SiteRenderer(c, page, NodeRenderer(page))`. Child nodes are rendered recursively
  through `Container()`. Recursion stops at depth 20. The page is rendered into a buffer, so
  a database error returns a 500 rather than half a page.
- `Content` fields are trusted CMS HTML and are output raw (`g.Raw`).
- Static files: everything registered with `app.Static`, plus `/var/files/` → `var/files`
  by default. No thumbnails (`/thumbnail/...` returns 404 in this phase).

## 7. Default templates (`default-templates/`)

A Go package (`package views`) that ports the legacy core templates to Gomponents, keeping
the same markup and CSS classes so existing project CSS still applies: site/default (without
components), page/default, layout default/1column/2columns/3columns,
content default/rte/html. `Register(app)` registers all of them. Projects copy the
folder (e.g. to `views/`) and own it from then on.

## 8. Acceptance

1. `examples/project` and an existing Onyx project start with `go run .` against a copy of that project's database.
2. Login works for a BO user from `client_customer` and for a PostgreSQL role. Wrong
   credentials fail with a generic message. Logout clears the session.
3. The content explorer lists the root nodes and lazily expands children. The node count per
   parent matches `SELECT count(*) FROM common_node WHERE parent = $1`.
4. `/` and at least one other mapped page render with the page title and RTE content.
   Unknown controllers show the placeholder. Unpublished pages return 404 to anonymous users.
5. No `INSERT`/`UPDATE`/`DELETE`/DDL is issued against the database.
6. Unit tests cover auth adapters, sessions, rate limiting, configuration resolution,
   renderer lookup fallback and PHP-unserialize. Integration tests (`ONYX_TEST_DATABASE_URL`)
   cover URL resolution, visibility rules, rendering, back office login/tree and the
   read-only guard against a fixture schema.
