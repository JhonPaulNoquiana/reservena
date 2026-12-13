//go:build integration

package database

import "github.com/jackc/pgx/v5/pgconn"

// WithTestDial is linked only into tests. Production exposes no dial/TLS bypass.
func WithTestDial(c Config, dial pgconn.DialFunc) Config {
	c.pool = c.pool.Copy()
	c.pool.ConnConfig.DialFunc = dial
	return c
}
