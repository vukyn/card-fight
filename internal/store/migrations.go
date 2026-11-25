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
	{
		Name: "0002_collection",
		Up: func(db bun.IDB) error {
			for _, stmt := range []string{
				`CREATE TABLE collection (
					user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					card_id TEXT NOT NULL,
					printing TEXT NOT NULL,
					count INTEGER NOT NULL,
					PRIMARY KEY (user_id, card_id, printing)
				)`,
				`CREATE TABLE wallets (
					user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
					balance INTEGER NOT NULL DEFAULT 0
				)`,
			} {
				if _, err := db.ExecContext(context.Background(), stmt); err != nil {
					return err
				}
			}
			return nil
		},
		Down: func(db bun.IDB) error {
			for _, stmt := range []string{`DROP TABLE wallets`, `DROP TABLE collection`} {
				if _, err := db.ExecContext(context.Background(), stmt); err != nil {
					return err
				}
			}
			return nil
		},
	},
	{
		Name: "0003_decks",
		Up: func(db bun.IDB) error {
			for _, stmt := range []string{
				`CREATE TABLE decks (
					id INTEGER PRIMARY KEY AUTOINCREMENT,
					user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					name TEXT NOT NULL,
					updated_at TIMESTAMP NOT NULL,
					UNIQUE (user_id, name)
				)`,
				`CREATE TABLE deck_cards (
					deck_id INTEGER NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
					card_id TEXT NOT NULL,
					printing TEXT NOT NULL,
					count INTEGER NOT NULL,
					PRIMARY KEY (deck_id, card_id, printing)
				)`,
			} {
				if _, err := db.ExecContext(context.Background(), stmt); err != nil {
					return err
				}
			}
			return nil
		},
		Down: func(db bun.IDB) error {
			for _, stmt := range []string{`DROP TABLE deck_cards`, `DROP TABLE decks`} {
				if _, err := db.ExecContext(context.Background(), stmt); err != nil {
					return err
				}
			}
			return nil
		},
	},
}
