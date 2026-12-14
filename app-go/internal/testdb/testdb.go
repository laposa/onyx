// Package testdb creates a throwaway schema with the legacy Onyx tables and a
// small fixture tree for integration tests. Tests using it are skipped unless
// ONYX_TEST_DATABASE_URL points at a PostgreSQL database, e.g.
//
//	ONYX_TEST_DATABASE_URL=postgres://postgres:pw@127.0.0.1:5432/postgres?sslmode=disable
package testdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/laposa/onyx/app-go/internal/db"
)

// Fixture credentials.
const (
	EditorEmail    = "editor@example.com"
	EditorPassword = "editor-pass"
	ShopperEmail   = "shopper@example.com"
	ShopperPass    = "shopper-pass"
)

// Setup creates a schema with fixtures and returns connection parameters
// pointing at it, plus the database user's own password for superuser tests.
// The schema is dropped when the test ends.
func Setup(t *testing.T) db.Params {
	t.Helper()
	url := os.Getenv("ONYX_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("ONYX_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		t.Fatalf("ONYX_TEST_DATABASE_URL: %v", err)
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)

	b := make([]byte, 6)
	_, _ = rand.Read(b)
	schema := "onyxtest_" + hex.EncodeToString(b)

	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+schema+"; SET search_path TO "+schema+";"+ddl+fixtures); err != nil {
		t.Fatalf("create fixtures: %v", err)
	}
	t.Cleanup(func() {
		c, err := pgx.ConnectConfig(context.Background(), cfg)
		if err != nil {
			t.Logf("cleanup connect: %v", err)
			return
		}
		defer c.Close(context.Background())
		if _, err := c.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Logf("cleanup: %v", err)
		}
	})

	sslmode := "prefer"
	if cfg.TLSConfig == nil {
		sslmode = "disable"
	}
	return db.Params{
		Host:     cfg.Host,
		Port:     strconv.Itoa(int(cfg.Port)),
		Name:     cfg.Database,
		User:     cfg.User,
		Password: cfg.Password,
		SSLMode:  sslmode,
		Schema:   schema,
	}
}

// ddl is the subset of the legacy schema onyx-go reads, with the same column
// names and types as the PHP models' getCreateTableSql().
const ddl = `
CREATE TABLE client_customer (
    id serial PRIMARY KEY,
    email varchar(255),
    username varchar(255),
    first_name varchar(255),
    last_name varchar(255),
    password varchar(255),
    status smallint
);
CREATE TABLE client_role_permission (
    id serial PRIMARY KEY,
    role_id integer NOT NULL,
    resource varchar(255),
    operation varchar(255)
);
CREATE TABLE client_customer_role (
    id serial PRIMARY KEY,
    role_id integer NOT NULL,
    customer_id integer NOT NULL REFERENCES client_customer
);
CREATE TABLE common_node (
    id serial NOT NULL PRIMARY KEY,
    title character varying(255) NOT NULL,
    node_group character varying(255) NOT NULL,
    node_controller character varying(255),
    parent integer REFERENCES common_node ON UPDATE CASCADE ON DELETE CASCADE,
    parent_container smallint DEFAULT 0 NOT NULL,
    priority integer DEFAULT 0 NOT NULL,
    strapline text,
    content text,
    description text,
    keywords text,
    page_title character varying(255),
    head text,
    body_attributes character varying(255),
    created timestamp(0) without time zone DEFAULT now() NOT NULL,
    modified timestamp(0) without time zone DEFAULT now() NOT NULL,
    publish integer DEFAULT 0 NOT NULL,
    display_in_menu smallint DEFAULT 1 NOT NULL,
    author integer NOT NULL DEFAULT 0,
    uri_title character varying(255),
    display_permission smallint DEFAULT 0 NOT NULL,
    other_data text,
    css_class character varying(255) DEFAULT '' NOT NULL,
    layout_style character varying(255) DEFAULT '' NOT NULL,
    component text,
    relations text,
    display_title smallint,
    display_secondary_navigation smallint,
    require_login smallint,
    display_breadcrumb smallint NOT NULL DEFAULT 0,
    browser_title varchar(255) NOT NULL DEFAULT '',
    link_to_node_id integer NOT NULL DEFAULT 0,
    require_ssl smallint NOT NULL DEFAULT 0,
    display_permission_group_acl text,
    share_counter int NOT NULL DEFAULT 0,
    customer_id integer,
    custom_fields jsonb
);
CREATE TABLE common_uri_mapping (
    id serial NOT NULL PRIMARY KEY,
    node_id integer REFERENCES common_node ON UPDATE CASCADE ON DELETE CASCADE,
    public_uri text,
    "type" character varying(255)
);
CREATE TABLE common_configuration (
    id serial NOT NULL PRIMARY KEY,
    node_id int NOT NULL DEFAULT 0 REFERENCES common_node(id),
    object varchar(255),
    property varchar(255),
    value text,
    description text,
    apply_to_children smallint NULL DEFAULT '0'
);
`

// fixtures: a small site.
//
//	0 Root (site)
//	├── 1 Primary navigation (container)
//	│   ├── 5 Home (page)
//	│   │   ├── 54 hero (content, falls back to content/default)
//	│   │   ├── 50 two columns (layout)
//	│   │   │   ├── 51 Left (rte, container 1)
//	│   │   │   └── 52 Right (rte, container 2)
//	│   │   ├── 53 unpublished (rte)
//	│   │   └── 55 members only (rte, display_permission 1)
//	│   ├── 6 About (page)
//	│   │   ├── 60 about text (rte)
//	│   │   └── 7 Sub page (page)
//	│   ├── 8 Draft (page, unpublished)
//	│   └── 9 Members (page, require_login)
//	├── 3 Special (container)
//	│   └── 14 404 (page)
//	└── 94 Bin (container)
//	    └── 95 Binned (page)
const fixtures = `
INSERT INTO common_node (id, title, node_group, node_controller, parent, parent_container, priority, content, publish, display_title, display_permission, require_login, component) VALUES
 (0,  'Root', 'site', 'default', NULL, 0, 0, NULL, 1, NULL, 0, 0, NULL),
 (1,  'Primary navigation', 'container', 'default', 0, 0, 10, NULL, 1, NULL, 0, 0, NULL),
 (3,  'Special', 'container', 'default', 0, 0, 0, NULL, 1, NULL, 0, 0, NULL),
 (94, 'Bin', 'container', 'default', 0, 0, 0, NULL, 1, NULL, 0, 0, NULL),
 (5,  'Home', 'page', 'default', 1, 0, 100, NULL, 1, NULL, 0, 0, NULL),
 (6,  'About', 'page', 'default', 1, 0, 50, NULL, 1, 1, 0, 0, NULL),
 (7,  'Sub page', 'page', 'default', 6, 0, 0, NULL, 1, NULL, 0, 0, NULL),
 (8,  'Draft', 'page', 'default', 1, 0, 0, NULL, 0, NULL, 0, 0, NULL),
 (9,  'Members', 'page', 'default', 1, 0, 0, NULL, 1, NULL, 0, 1, NULL),
 (14, '404', 'page', 'default', 3, 0, 0, NULL, 1, NULL, 0, 0, NULL),
 (95, 'Binned', 'page', 'default', 94, 0, 0, NULL, 1, NULL, 0, 0, NULL),
 (54, 'Hero', 'content', 'hero', 5, 0, 90, '<p>HERO-CONTENT</p>', 1, 0, 0, 0, NULL),
 (50, 'Two columns', 'layout', '2columns', 5, 0, 50, NULL, 1, 1, 0, 0, NULL),
 (51, 'Left', 'content', 'rte', 50, 1, 0, '<p>LEFT-COLUMN</p>', 1, 0, 0, 0, 'a:1:{s:4:"text";s:5:"hello";}'),
 (52, 'Right', 'content', 'rte', 50, 2, 0, '<p>RIGHT-COLUMN</p>', 1, 0, 0, 0, NULL),
 (53, 'Unpublished', 'content', 'rte', 5, 0, 0, '<p>UNPUBLISHED-CONTENT</p>', 0, 0, 0, 0, NULL),
 (55, 'Members only', 'content', 'rte', 5, 0, 0, '<p>MEMBERS-CONTENT</p>', 1, 0, 1, 0, NULL),
 (60, 'About text', 'content', 'rte', 6, 0, 0, '<p>ABOUT-CONTENT</p>', 1, 0, 0, 0, NULL);

INSERT INTO common_uri_mapping (node_id, public_uri, type) VALUES
 (5, '/home', 'generic'),
 (6, '/about', 'generic'),
 (7, '/about/sub', 'generic'),
 (8, '/draft', 'generic'),
 (9, '/members', 'generic'),
 (14, '/404', 'generic'),
 (95, '/binned', 'generic'),
 (6, '/old-about', '301');

INSERT INTO common_configuration (node_id, object, property, value, apply_to_children) VALUES
 (0, 'global', 'title', 'Test Site', 0),
 (0, 'global', 'html_title_suffix', '- Test', 0),
 (6, 'global', 'html_title_suffix', '| About', 0);

INSERT INTO client_customer (id, email, username, first_name, last_name, password, status) VALUES
 (1, 'editor@example.com', 'editor', 'Ed', 'Itor', md5('editor-pass'), 1),
 (2, 'shopper@example.com', 'shopper', 'Sho', 'Pper', md5('shopper-pass'), 1);
INSERT INTO client_role_permission (role_id, resource, operation) VALUES (1, 'nodes', '_all_');
INSERT INTO client_customer_role (role_id, customer_id) VALUES (1, 1);
`
