package repository

import (
	"context"
	"database/sql"
	"fmt"

	// Pure-Go SQLite driver (no cgo): builds with CGO_ENABLED=0.
	_ "modernc.org/sqlite"
)

// DB is the SQLite handle shared by repository implementations.
type DB struct {
	*sql.DB
}

// Open connects to a SQLite database at dsn.
func Open(dsn string) (*DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite has a single writer; one connection avoids SQLITE_BUSY.
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	return &DB{DB: db}, nil
}

// Ping checks the connection is usable.
func (d *DB) Ping(ctx context.Context) error {
	return d.DB.PingContext(ctx)
}
