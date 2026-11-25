// Package store opens the SQLite database that holds accounts and sessions.
package store

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/uptrace/bun"
	kueryDB "github.com/vukyn/kuery/bun/db"
	"github.com/vukyn/kuery/bun/migrate"
)

// Open creates dir if needed, opens <dir>/cardfight.db and applies pending migrations.
func Open(dir string) (*bun.DB, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("state dir: %w", err)
	}
	path := filepath.Join(dir, "cardfight.db")
	db, err := kueryDB.Open(kueryDB.Config{
		Driver:     kueryDB.DriverSQLite,
		SQLitePath: path,
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if _, err := migrate.Run(db, Migrations); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		db.Close()
		return nil, fmt.Errorf("chmod database: %w", err)
	}
	return db, nil
}
