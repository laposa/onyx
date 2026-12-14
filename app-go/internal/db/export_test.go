package db

import "context"

// ExecForTest runs a statement on the pool so tests can verify that the
// connection rejects writes. Compiled only into tests.
func (d *DB) ExecForTest(ctx context.Context, sql string) error {
	_, err := d.pool.Exec(ctx, sql)
	return err
}
