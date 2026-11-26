package collection

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/uptrace/bun"

	"github.com/vukyn/card-fight/internal/shop"
	"github.com/vukyn/card-fight/internal/store"
)

func openDB(t *testing.T) *bun.DB {
	t.Helper()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func newUser(t *testing.T, db *bun.DB, username string) int64 {
	t.Helper()
	res, err := db.ExecContext(context.Background(),
		`INSERT INTO users (username, password_hash) VALUES (?, 'hash')`, username)
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func seedBalance(t *testing.T, db *bun.DB, userID int64, balance int) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(),
		`INSERT INTO wallets (user_id, balance) VALUES (?, ?)`, userID, balance); err != nil {
		t.Fatal(err)
	}
}

func scoutPulls() []shop.Pull {
	return []shop.Pull{
		{ID: "goblin_scout", Printing: "normal", Rarity: "common"},
		{ID: "goblin_scout", Printing: "normal", Rarity: "common"},
		{ID: "goblin_scout", Printing: "foil", Rarity: "common"},
	}
}

func TestEmptyAccount(t *testing.T) {
	db := openDB(t)
	s := New(db)
	ctx := context.Background()
	user := newUser(t, db, "bob")

	balance, err := s.Balance(ctx, user)
	if err != nil || balance != 0 {
		t.Fatalf("Balance = %d, %v; want 0, nil", balance, err)
	}
	list, err := s.List(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if list == nil || len(list) != 0 {
		t.Fatalf("List = %#v, want empty non-nil", list)
	}
}

func TestBuyAddsPulls(t *testing.T) {
	db := openDB(t)
	s := New(db)
	ctx := context.Background()
	user := newUser(t, db, "bob")
	other := newUser(t, db, "ann")

	balance, err := s.Buy(ctx, user, 0, scoutPulls())
	if err != nil || balance != 0 {
		t.Fatalf("Buy = %d, %v; want 0, nil", balance, err)
	}
	list, err := s.List(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{{CardID: "goblin_scout", Printing: "foil", Count: 1}, {CardID: "goblin_scout", Printing: "normal", Count: 2}}
	if !reflect.DeepEqual(list, want) {
		t.Fatalf("List = %+v, want %+v", list, want)
	}
	var wallets int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wallets WHERE user_id = ? AND balance = 0`, user).Scan(&wallets); err != nil {
		t.Fatal(err)
	}
	if wallets != 1 {
		t.Fatalf("wallet rows at price 0 = %d, want 1", wallets)
	}
	if list, err := s.List(ctx, other); err != nil || len(list) != 0 {
		t.Fatalf("other account List = %+v, %v; want empty", list, err)
	}
}

func TestBuyChargesPrice(t *testing.T) {
	db := openDB(t)
	s := New(db)
	ctx := context.Background()
	user := newUser(t, db, "bob")
	seedBalance(t, db, user, 5)

	balance, err := s.Buy(ctx, user, 3, scoutPulls()[:1])
	if err != nil || balance != 2 {
		t.Fatalf("first Buy = %d, %v; want 2, nil", balance, err)
	}
	before, err := s.List(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, user, 3, scoutPulls()); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("second Buy err = %v, want ErrInsufficientFunds", err)
	}
	after, err := s.List(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("List changed by a failed Buy: %+v -> %+v", before, after)
	}
	if balance, err := s.Balance(ctx, user); err != nil || balance != 2 {
		t.Fatalf("Balance = %d, %v; want 2, nil", balance, err)
	}
}

func TestBuyNegativePrice(t *testing.T) {
	db := openDB(t)
	s := New(db)
	ctx := context.Background()
	user := newUser(t, db, "bob")
	seedBalance(t, db, user, 5)

	if _, err := s.Buy(ctx, user, -1, scoutPulls()[:1]); !errors.Is(err, ErrNegativePrice) {
		t.Fatalf("Buy err = %v, want ErrNegativePrice", err)
	}
	if balance, err := s.Balance(ctx, user); err != nil || balance != 5 {
		t.Fatalf("Balance = %d, %v; want 5, nil", balance, err)
	}
	if entries, err := s.List(ctx, user); err != nil || len(entries) != 0 {
		t.Fatalf("List = %+v, %v; want empty", entries, err)
	}
}

func TestBuyRace(t *testing.T) {
	db := openDB(t)
	s := New(db)
	ctx := context.Background()
	user := newUser(t, db, "bob")
	seedBalance(t, db, user, 5)

	// Each purchase waits after its balance read until the other one has read
	// too, or 300ms pass. The timeout is expected to fire in a correct
	// implementation: the second purchase is blocked on the write lock and
	// cannot arrive until the first commits. A transaction that holds the write lock before its
	// read keeps the second purchase blocked, so only the timeout releases it;
	// one that reads first would let both read 5 and both try to spend it.
	arrived := make(chan struct{}, 2)
	s.afterBalanceRead = func() {
		arrived <- struct{}{}
		deadline := time.After(300 * time.Millisecond)
		for len(arrived) < 2 {
			select {
			case <-deadline:
				return
			case <-time.After(5 * time.Millisecond):
			}
		}
	}

	errs := make([]error, 2)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = s.Buy(ctx, user, 3, scoutPulls()[:1])
		}()
	}
	close(start)
	wg.Wait()

	ok, poor := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrInsufficientFunds):
			poor++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if ok != 1 || poor != 1 {
		t.Fatalf("successes = %d, insufficient = %d; want 1 and 1", ok, poor)
	}
	if balance, err := s.Balance(ctx, user); err != nil || balance != 2 {
		t.Fatalf("Balance = %d, %v; want 2, nil", balance, err)
	}
	list, err := s.List(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Entry{{CardID: "goblin_scout", Printing: "normal", Count: 1}}; !reflect.DeepEqual(list, want) {
		t.Fatalf("List = %+v, want %+v", list, want)
	}
}

// COL-007: a new account opens its wallet with StarterBalance, once.
func TestGrantStarter(t *testing.T) {
	db := openDB(t)
	s := New(db)
	ctx := context.Background()
	user := newUser(t, db, "newbie")
	if StarterBalance != 1000 {
		t.Fatalf("StarterBalance = %d, want 1000 (owner decision 2026-11-26)", StarterBalance)
	}
	if err := s.GrantStarter(ctx, db, user); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Balance(ctx, user); err != nil || got != StarterBalance {
		t.Fatalf("Balance = %d, %v; want %d", got, err, StarterBalance)
	}
	// A second grant changes nothing: the wallet already exists.
	if err := s.GrantStarter(ctx, db, user); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Balance(ctx, user); got != StarterBalance {
		t.Fatalf("after a second grant Balance = %d, want %d", got, StarterBalance)
	}
	// An account whose wallet already holds coins keeps them.
	old := newUser(t, db, "old")
	seedBalance(t, db, old, 50)
	if err := s.GrantStarter(ctx, db, old); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Balance(ctx, old); got != 50 {
		t.Fatalf("existing wallet Balance = %d, want 50", got)
	}
}
