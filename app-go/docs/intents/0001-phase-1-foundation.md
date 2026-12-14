# Intent 0001 — Phase 1: Foundation

## Why

Onyx (PHP) is being rewritten to Go step by step. Phase 1 proves the new architecture
end-to-end on a real project with the smallest useful slice: an existing Onyx project
can switch to onyx-go, log into the back office, browse its node tree and render a
simple front-end page — against its current database, untouched.

## What

- onyx-go is a **Go library**. Each project is a small Go program that imports it.
- **Back office login** with existing credentials (back office users from `client_customer`
  and the database "superusers").
- **Back office content explorer**: a read-only node tree. No node detail, no editing.
- **Front-end rendering** of a published page and its child nodes, read-only. No
  front-end editing and no components (menus, forms, …).
- **Templates belong to projects**, written in Gomponents. onyx-go ships none. A set of
  starter templates lives in `default-templates/`, and projects copy it manually.
- **No database migrations.** onyx-go reads the current schema as it is.

## Success looks like

Copy an existing project, add `go.mod` + `main.go` + the default templates,
point it at the existing database, then:
1. log into `/backoffice` with an existing account,
2. browse the node tree,
3. open a page URL and see its title and content rendered.

## Not in this phase

Node detail/editing, front-end editing, components (menu, forms, image gallery, …),
thumbnails/image processing, fine-grained permissions, ecommerce, API, scheduler,
writing to the database, sharing sessions with the PHP application.
