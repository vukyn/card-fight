package store

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/vukyn/kuery/bun/migrate"
)

// Migrations is the ordered schema history. Append only; never edit a shipped one.
var Migrations = []migrate.Migration{
	{
		Name: "0001_accounts",
		Up: func(db bun.IDB) error {
			for _, stmt := range []string{
				`CREATE TABLE users (
					id INTEGER PRIMARY KEY AUTOINCREMENT,
					username TEXT NOT NULL UNIQUE,
					password_hash TEXT NOT NULL,
					created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
				)`,
				`CREATE TABLE sessions (
					token_hash TEXT PRIMARY KEY,
					user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
					expires_at TIMESTAMP NOT NULL
				)`,
				`CREATE INDEX idx_sessions_user_id ON sessions(user_id)`,
			} {
				if _, err := db.ExecContext(context.Background(), stmt); err != nil {
					return err
				}
			}
			return nil
		},
		Down: func(db bun.IDB) error {
			for _, stmt := range []string{`DROP TABLE sessions`, `DROP TABLE users`} {
				if _, err := db.ExecContext(context.Background(), stmt); err != nil {
					return err
				}
			}
			return nil
		},
	},
}
