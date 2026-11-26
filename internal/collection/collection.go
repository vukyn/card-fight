// Package collection keeps each account's owned cards and wallet balance. A
// pack purchase charges the wallet and records the pulls in one transaction.
package collection

import (
	"context"
	"errors"

	"github.com/uptrace/bun"

	"github.com/vukyn/card-fight/internal/shop"
)

// ErrInsufficientFunds means the wallet balance is below the price.
var ErrInsufficientFunds = errors.New("insufficient funds")

// ErrNegativePrice means Buy was called with a price below zero.
var ErrNegativePrice = errors.New("negative price")

// Entry is one owned card printing and how many copies the account holds.
type Entry struct {
	CardID   string `json:"card_id"`
	Printing string `json:"printing"`
	Count    int    `json:"count"`
}

// Service reads and writes collections and wallets in the store database.
type Service struct {
	db *bun.DB
	// afterBalanceRead, when set, runs inside Buy's transaction right after the
	// balance is read. Tests use it to hold two purchases open at once.
	afterBalanceRead func()
}

// New returns a Service over a database opened by store.Open.
func New(db *bun.DB) *Service {
	return &Service{db: db}
}

// StarterBalance is what a new account's wallet opens with: ten packs at the
// BAS price of 100, enough to build a first deck (owner decision 2026-11-26, COL-007).
const StarterBalance = 1000

// GrantStarter opens userID's wallet with StarterBalance. It runs on db, which is
// the transaction that creates the account (auth.Service.OnRegister). A wallet
// that already exists is left as it is, so the grant can never be paid twice.
func (s *Service) GrantStarter(ctx context.Context, db bun.IDB, userID int64) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO wallets (user_id, balance) VALUES (?, ?) ON CONFLICT (user_id) DO NOTHING`, userID, StarterBalance)
	return err
}

// Balance returns the account's wallet balance; an account without a wallet row has 0.
func (s *Service) Balance(ctx context.Context, userID int64) (int, error) {
	return balance(ctx, s.db, userID)
}

// List returns the account's owned printings sorted by card id, then printing.
// It is never nil.
func (s *Service) List(ctx context.Context, userID int64) ([]Entry, error) {
	entries := []Entry{}
	rows, err := s.db.QueryContext(ctx,
		`SELECT card_id, printing, count FROM collection WHERE user_id = ? ORDER BY card_id, printing`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var entry Entry
		if err := rows.Scan(&entry.CardID, &entry.Printing, &entry.Count); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

// Buy charges price from the account's wallet and adds each pull to its
// collection, all in one transaction. A balance below price returns
// ErrInsufficientFunds and changes nothing; a negative price returns
// ErrNegativePrice. A userID with no account yields a foreign-key error. The
// wallet row is created even at price 0, so a free purchase still leaves one.
// It returns the balance after the charge.
func (s *Service) Buy(ctx context.Context, userID int64, price int, pulls []shop.Pull) (int, error) {
	if price < 0 {
		return 0, ErrNegativePrice
	}
	var after int
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// The first statement is a write, so the transaction takes SQLite's write
		// lock before it reads the balance: a concurrent Buy waits on the busy
		// timeout instead of failing to upgrade a stale read snapshot.
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO wallets (user_id, balance) VALUES (?, 0) ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
			return err
		}
		current, err := balance(ctx, tx, userID)
		if err != nil {
			return err
		}
		if s.afterBalanceRead != nil {
			s.afterBalanceRead()
		}
		if current < price {
			return ErrInsufficientFunds
		}
		after = current - price
		if _, err := tx.ExecContext(ctx,
			`UPDATE wallets SET balance = ? WHERE user_id = ?`, after, userID); err != nil {
			return err
		}
		for _, pull := range pulls {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO collection (user_id, card_id, printing, count) VALUES (?, ?, ?, 1)
				ON CONFLICT (user_id, card_id, printing) DO UPDATE SET count = collection.count + 1`,
				userID, pull.ID, pull.Printing); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return after, nil
}

func balance(ctx context.Context, db bun.IDB, userID int64) (int, error) {
	var amounts []int
	if err := db.NewSelect().Table("wallets").Column("balance").
		Where("user_id = ?", userID).Scan(ctx, &amounts); err != nil {
		return 0, err
	}
	if len(amounts) == 0 {
		return 0, nil
	}
	return amounts[0], nil
}
