package store

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOpenCreatesSchema(t *testing.T) {
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	res, err := db.ExecContext(ctx, `INSERT INTO users (username, password_hash) VALUES ('bob', 'hash')`)
	if err != nil {
		t.Fatal(err)
	}
	userID, _ := res.LastInsertId()
	if _, err := db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ('tok', ?, CURRENT_TIMESTAMP)`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("sessions left after user delete = %d, want 0 (foreign keys off?)", n)
	}
}

func TestOpenIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	first, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	first.Close()
	second, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	var n int
	if err := second.QueryRow(`SELECT COUNT(*) FROM migrations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != len(Migrations) {
		t.Fatalf("migration rows = %d, want %d", n, len(Migrations))
	}
}

func TestUsernameUnique(t *testing.T) {
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const insert = `INSERT INTO users (username, password_hash) VALUES ('bob', 'hash')`
	if _, err := db.Exec(insert); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(insert); err == nil {
		t.Fatal("duplicate username accepted")
	}
}

func TestOpenDatabaseMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no Unix permission bits: Go reports 0666 whatever chmod sets")
	}
	dir := t.TempDir()
	db, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	info, err := os.Stat(filepath.Join(dir, "cardfight.db"))
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("mode = %o, want 600", mode)
	}
}

func TestCollectionTablesCascade(t *testing.T) {
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	res, err := db.ExecContext(ctx, `INSERT INTO users (username, password_hash) VALUES ('bob', 'hash')`)
	if err != nil {
		t.Fatal(err)
	}
	userID, _ := res.LastInsertId()
	if _, err := db.ExecContext(ctx,
		`INSERT INTO collection (user_id, card_id, printing, count) VALUES (?, 'goblin_scout', 'normal', 2)`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO wallets (user_id, balance) VALUES (?, 5)`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO collection (user_id, card_id, printing, count) VALUES (?, 'goblin_scout', 'normal', 1)`, userID); err == nil {
		t.Fatal("duplicate (user, card, printing) row accepted")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"collection", "wallets"} {
		var n int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s rows left after user delete = %d, want 0", table, n)
		}
	}
}

func TestDeckTablesCascade(t *testing.T) {
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	var users []int64
	for _, name := range []string{"bob", "ann"} {
		res, err := db.ExecContext(ctx, `INSERT INTO users (username, password_hash) VALUES (?, 'hash')`, name)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		users = append(users, id)
	}
	const insertDeck = `INSERT INTO decks (user_id, name, updated_at) VALUES (?, 'Goblin', CURRENT_TIMESTAMP)`
	res, err := db.ExecContext(ctx, insertDeck, users[0])
	if err != nil {
		t.Fatal(err)
	}
	deckID, _ := res.LastInsertId()
	if _, err := db.ExecContext(ctx, insertDeck, users[0]); err == nil {
		t.Fatal("duplicate (user, name) deck accepted")
	}
	if _, err := db.ExecContext(ctx, insertDeck, users[1]); err != nil {
		t.Fatalf("two accounts cannot share a deck name: %v", err)
	}
	const insertLine = `INSERT INTO deck_cards (deck_id, card_id, printing, count) VALUES (?, 'goblin_scout', 'normal', 3)`
	if _, err := db.ExecContext(ctx, insertLine, deckID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, insertLine, deckID); err == nil {
		t.Fatal("duplicate (deck, card, printing) line accepted")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, users[0]); err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string]int{"decks": 1, "deck_cards": 0} {
		var n int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Fatalf("%s rows after user delete = %d, want %d", table, n, want)
		}
	}
}
