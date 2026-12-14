// Package db reads the legacy Onyx PostgreSQL schema. All connections are
// read-only: phase 1 must never modify the database.
package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laposa/onyx/app-go/internal/model"
)

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("not found")

// Params describes how to connect to the database.
type Params struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string // optional, pgx default ("prefer") when empty
	Schema   string // optional search_path, "public" when empty
}

// DSN builds a keyword/value connection string with properly quoted values.
func (p Params) DSN() string {
	q := func(v string) string {
		return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(v) + "'"
	}
	parts := []string{
		"host=" + q(p.Host),
		"dbname=" + q(p.Name),
		"user=" + q(p.User),
		"password=" + q(p.Password),
	}
	if p.Port != "" {
		parts = append(parts, "port="+q(p.Port))
	}
	if p.SSLMode != "" {
		parts = append(parts, "sslmode="+q(p.SSLMode))
	}
	return strings.Join(parts, " ")
}

func (p Params) runtimeParams() map[string]string {
	rp := map[string]string{
		// Safety net: any INSERT/UPDATE/DELETE/DDL fails.
		"default_transaction_read_only": "on",
		"application_name":              "onyx-go",
	}
	if p.Schema != "" {
		rp["search_path"] = p.Schema
	}
	return rp
}

// DB wraps a read-only connection pool.
type DB struct {
	pool   *pgxpool.Pool
	params Params
}

// Open connects and verifies the connection.
func Open(ctx context.Context, p Params) (*DB, error) {
	cfg, err := pgxpool.ParseConfig(p.DSN())
	if err != nil {
		return nil, fmt.Errorf("db: invalid connection settings: %w", err)
	}
	for k, v := range p.runtimeParams() {
		cfg.ConnConfig.RuntimeParams[k] = v
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: cannot connect to %s/%s: %w", p.Host, p.Name, err)
	}
	return &DB{pool: pool, params: p}, nil
}

// Close closes the pool.
func (d *DB) Close() { d.pool.Close() }

// CheckCredentials reports whether a database role with the given credentials
// can connect to the configured database. Used for superuser login.
func (d *DB) CheckCredentials(ctx context.Context, user, password string) bool {
	p := d.params
	p.User, p.Password = user, password
	cfg, err := pgx.ParseConfig(p.DSN())
	if err != nil {
		return false
	}
	cfg.ConnectTimeout = 5 * time.Second
	for k, v := range p.runtimeParams() {
		cfg.RuntimeParams[k] = v
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return false
	}
	_ = conn.Close(ctx)
	return true
}

const nodeColumns = `id, title, node_group, coalesce(node_controller, ''), parent,
	parent_container, priority, coalesce(strapline, ''), coalesce(content, ''),
	coalesce(description, ''), coalesce(keywords, ''), coalesce(page_title, ''),
	coalesce(browser_title, ''), coalesce(head, ''), coalesce(uri_title, ''),
	coalesce(css_class, ''), coalesce(layout_style, ''), publish, display_in_menu,
	display_title, coalesce(require_login, 0), link_to_node_id, created, modified,
	coalesce(component, ''), coalesce(other_data, ''), custom_fields`

func scanNode(row pgx.Row) (*model.Node, error) {
	var (
		n                                    model.Node
		publish, displayInMenu, requireLogin int
		displayTitle                         *int
		customFields                         []byte
	)
	err := row.Scan(&n.ID, &n.Title, &n.NodeGroup, &n.NodeController, &n.Parent,
		&n.ParentContainer, &n.Priority, &n.Strapline, &n.Content,
		&n.Description, &n.Keywords, &n.PageTitle,
		&n.BrowserTitle, &n.Head, &n.URITitle,
		&n.CSSClass, &n.LayoutStyle, &publish, &displayInMenu,
		&displayTitle, &requireLogin, &n.LinkToNodeID, &n.Created, &n.Modified,
		&n.RawComponent, &n.RawOtherData, &customFields)
	if err != nil {
		return nil, err
	}
	n.Publish = publish == 1
	n.DisplayInMenu = displayInMenu == 1
	n.RequireLogin = requireLogin == 1
	if displayTitle != nil {
		v := *displayTitle == 1
		n.DisplayTitle = &v
	}
	if len(customFields) > 0 {
		n.CustomFields = customFields
	}
	n.ApplyTitleFallbacks()
	return &n, nil
}

// Node returns a single node.
func (d *DB) Node(ctx context.Context, id int) (*model.Node, error) {
	row := d.pool.QueryRow(ctx, `SELECT `+nodeColumns+` FROM common_node WHERE id = $1`, id)
	n, err := scanNode(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return n, err
}

// ContentChildren returns the children of a node that are rendered inside it
// (node::parseChildren): layout, content and variable nodes, ordered by
// priority DESC, id ASC. Pages are navigation, not content, and are excluded.
// With visitor set, only nodes visible to an anonymous visitor are returned:
// published, and display_permission 0 (always), 2 (hide when logged in) or
// 4 (hide for trade). Front-end customer login is not part of phase 1.
func (d *DB) ContentChildren(ctx context.Context, parentID int, visitor bool) ([]*model.Node, error) {
	q := `SELECT ` + nodeColumns + ` FROM common_node
		WHERE parent = $1 AND node_group IN ('layout', 'content', 'variable')`
	if visitor {
		q += ` AND publish = 1 AND display_permission IN (0, 2, 4)`
	}
	q += ` ORDER BY priority DESC, id ASC`
	rows, err := d.pool.Query(ctx, q, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Node
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

const treeColumns = `n.id, n.title, n.node_group, coalesce(n.node_controller, ''), n.publish,
	(SELECT count(*) FROM common_node c WHERE c.parent = n.id)`

func scanTree(rows pgx.Rows) ([]model.TreeItem, error) {
	defer rows.Close()
	var out []model.TreeItem
	for rows.Next() {
		var (
			t       model.TreeItem
			publish int
		)
		if err := rows.Scan(&t.ID, &t.Title, &t.NodeGroup, &t.NodeController, &publish, &t.ChildCount); err != nil {
			return nil, err
		}
		t.Publish = publish == 1
		out = append(out, t)
	}
	return out, rows.Err()
}

// TreeRoots returns nodes without a parent (normally just node 0, "Root").
func (d *DB) TreeRoots(ctx context.Context) ([]model.TreeItem, error) {
	rows, err := d.pool.Query(ctx, `SELECT `+treeColumns+` FROM common_node n
		WHERE n.parent IS NULL ORDER BY n.priority DESC, n.id ASC`)
	if err != nil {
		return nil, err
	}
	return scanTree(rows)
}

// TreeChildren returns all children (published or not) of a node for the
// back office explorer.
func (d *DB) TreeChildren(ctx context.Context, parentID int) ([]model.TreeItem, error) {
	rows, err := d.pool.Query(ctx, `SELECT `+treeColumns+` FROM common_node n
		WHERE n.parent = $1 ORDER BY n.priority DESC, n.id ASC`, parentID)
	if err != nil {
		return nil, err
	}
	return scanTree(rows)
}

// Path returns the node id followed by its ancestors, nearest first.
func (d *DB) Path(ctx context.Context, id int) ([]int, error) {
	rows, err := d.pool.Query(ctx, `
		WITH RECURSIVE up(id, parent, depth) AS (
			SELECT id, parent, 0 FROM common_node WHERE id = $1
			UNION ALL
			SELECT n.id, n.parent, up.depth + 1 FROM common_node n
			JOIN up ON n.id = up.parent WHERE up.depth < 100
		)
		SELECT id FROM up ORDER BY depth`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int])
}

// Configuration returns all common_configuration rows.
func (d *DB) Configuration(ctx context.Context) ([]model.ConfigRow, error) {
	rows, err := d.pool.Query(ctx, `SELECT node_id, coalesce(object, ''),
		coalesce(property, ''), coalesce(value, ''), coalesce(apply_to_children, 0)
		FROM common_configuration ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ConfigRow
	for rows.Next() {
		var (
			r     model.ConfigRow
			apply int
		)
		if err := rows.Scan(&r.NodeID, &r.Object, &r.Property, &r.Value, &apply); err != nil {
			return nil, err
		}
		r.ApplyToChildren = apply == 1
		out = append(out, r)
	}
	return out, rows.Err()
}

// URIMapping is a row of common_uri_mapping.
type URIMapping struct {
	NodeID int
	Type   string // "generic" or "301"
}

// LookupURI finds a mapping by exact public_uri, preferring generic over 301.
func (d *DB) LookupURI(ctx context.Context, uri string) (*URIMapping, error) {
	var m URIMapping
	err := d.pool.QueryRow(ctx, `SELECT node_id, coalesce(type, 'generic') FROM common_uri_mapping
		WHERE public_uri = $1 AND node_id IS NOT NULL
		ORDER BY (type = '301') ASC, id ASC LIMIT 1`, uri).Scan(&m.NodeID, &m.Type)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// LookupURIFold finds a generic mapping ignoring case.
func (d *DB) LookupURIFold(ctx context.Context, uri string) (int, error) {
	var id int
	err := d.pool.QueryRow(ctx, `SELECT node_id FROM common_uri_mapping
		WHERE lower(public_uri) = lower($1) AND type = 'generic' AND node_id IS NOT NULL
		ORDER BY id LIMIT 1`, uri).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return id, err
}

// PublicURIs returns the generic public URI for each of the given node ids
// that has one.
func (d *DB) PublicURIs(ctx context.Context, ids []int) (map[int]string, error) {
	out := map[int]string{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := d.pool.Query(ctx, `SELECT DISTINCT ON (node_id) node_id, public_uri
		FROM common_uri_mapping WHERE node_id = ANY($1) AND type = 'generic'
		ORDER BY node_id, id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id  int
			uri string
		)
		if err := rows.Scan(&id, &uri); err != nil {
			return nil, err
		}
		out[id] = uri
	}
	return out, rows.Err()
}

const customerColumns = `id, coalesce(email, ''), coalesce(username, ''), coalesce(first_name, ''),
	coalesce(last_name, ''), coalesce(password, ''), coalesce(status, 0)`

func scanCustomers(rows pgx.Rows) ([]model.Customer, error) {
	defer rows.Close()
	var out []model.Customer
	for rows.Next() {
		var c model.Customer
		if err := rows.Scan(&c.ID, &c.Email, &c.Username, &c.FirstName, &c.LastName, &c.Password, &c.Status); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CustomersByEmail returns customers with the given email (case-insensitive),
// newest first.
func (d *DB) CustomersByEmail(ctx context.Context, email string) ([]model.Customer, error) {
	rows, err := d.pool.Query(ctx, `SELECT `+customerColumns+` FROM client_customer
		WHERE lower(email) = lower($1) ORDER BY id DESC`, email)
	if err != nil {
		return nil, err
	}
	return scanCustomers(rows)
}

// CustomersByUsername returns customers with the given username
// (case-insensitive), newest first.
func (d *DB) CustomersByUsername(ctx context.Context, username string) ([]model.Customer, error) {
	rows, err := d.pool.Query(ctx, `SELECT `+customerColumns+` FROM client_customer
		WHERE lower(username) = lower($1) ORDER BY id DESC`, username)
	if err != nil {
		return nil, err
	}
	return scanCustomers(rows)
}

// IsBackofficeUser reports whether the customer has a role with at least one
// permission (client_role_permission::isBackofficeUser).
func (d *DB) IsBackofficeUser(ctx context.Context, customerID int) (bool, error) {
	var ok bool
	err := d.pool.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM client_role_permission p
		JOIN client_customer_role r ON r.role_id = p.role_id
		WHERE r.customer_id = $1)`, customerID).Scan(&ok)
	return ok, err
}
