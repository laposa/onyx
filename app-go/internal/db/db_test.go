package db_test

import (
	"context"
	"testing"

	"github.com/laposa/onyx/app-go/internal/db"
	"github.com/laposa/onyx/app-go/internal/testdb"
)

func TestReadOnly(t *testing.T) {
	p := testdb.Setup(t)
	d, err := db.Open(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, q := range []string{
		"UPDATE common_node SET title = 'x' WHERE id = 5",
		"INSERT INTO common_uri_mapping (node_id, public_uri, type) VALUES (5, '/x', 'generic')",
		"CREATE TABLE should_fail (id int)",
	} {
		if err := d.ExecForTest(context.Background(), q); err == nil {
			t.Errorf("%q succeeded on a read-only connection", q)
		}
	}
}

func TestQueries(t *testing.T) {
	p := testdb.Setup(t)
	d, err := db.Open(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	ctx := context.Background()

	path, err := d.Path(ctx, 51)
	if err != nil || len(path) != 5 || path[0] != 51 || path[4] != 0 {
		t.Errorf("Path(51) = %v, %v", path, err)
	}
	kids, err := d.ContentChildren(ctx, 5, true)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for _, k := range kids {
		ids = append(ids, k.ID)
	}
	if len(ids) != 2 || ids[0] != 54 || ids[1] != 50 {
		t.Errorf("ContentChildren(5) = %v, want [54 50]", ids)
	}
	tree, err := d.TreeChildren(ctx, 1)
	if err != nil || len(tree) != 4 {
		t.Errorf("TreeChildren(1) = %v, %v", tree, err)
	}
	if n, err := d.Node(ctx, 6); err != nil || n.BrowserTitle != "About" || n.DisplayTitle == nil || !*n.DisplayTitle {
		t.Errorf("Node(6) = %+v, %v", n, err)
	}
	if _, err := d.Node(ctx, 12345); err != db.ErrNotFound {
		t.Errorf("missing node: %v", err)
	}
}
