package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/uptrace/bun"
	"github.com/vukyn/kuery/cryp"

	"github.com/vukyn/card-fight/internal/store"
)

// fixturePassword is a test value, not a credential.
const fixturePassword = "fixture-value-not-a-credential"

func newService(t *testing.T) (*Service, *bun.DB) {
	t.Helper()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return New(db), db
}

func TestRegisterStoresHashesOnly(t *testing.T) {
	s, db := newService(t)
	ctx := context.Background()

	user, token, err := s.Register(ctx, "Bob", fixturePassword)
	if err != nil {
		t.Fatal(err)
	}
	if user.Username != "bob" || user.ID == 0 {
		t.Fatalf("user = %+v, want username bob with an id", user)
	}
	if token == "" {
		t.Fatal("empty token")
	}

	var passwordHash string
	if err := db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE id = ?`, user.ID).Scan(&passwordHash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(passwordHash, "$argon2id$") {
		t.Fatalf("password_hash = %q, want an argon2id hash", passwordHash)
	}

	sum := sha256.Sum256([]byte(token))
	var tokenHash string
	if err := db.QueryRowContext(ctx, `SELECT token_hash FROM sessions WHERE user_id = ?`, user.ID).Scan(&tokenHash); err != nil {
		t.Fatal(err)
	}
	if tokenHash != hex.EncodeToString(sum[:]) {
		t.Fatalf("token_hash = %q, want hex sha256 of the token", tokenHash)
	}
	if tokenHash == token {
		t.Fatal("raw token stored")
	}
}

func TestLogin(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	registered, _, err := s.Register(ctx, "Bob", fixturePassword)
	if err != nil {
		t.Fatal(err)
	}

	user, token, err := s.Login(ctx, " BOB ", fixturePassword)
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != registered.ID || user.Username != "bob" || token == "" {
		t.Fatalf("login = %+v %q, want user %d", user, token, registered.ID)
	}
	if got, err := s.UserBySession(ctx, token); err != nil || got.ID != registered.ID {
		t.Fatalf("UserBySession = %+v, %v", got, err)
	}

	if _, _, err := s.Login(ctx, "bob", "wrongpass1"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("wrong password err = %v, want ErrBadCredentials", err)
	}
	if _, _, err := s.Login(ctx, "nobody", fixturePassword); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("unknown user err = %v, want ErrBadCredentials", err)
	}
}

func TestRegisterTaken(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	if _, _, err := s.Register(ctx, "bob", fixturePassword); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Register(ctx, "BOB", fixturePassword); !errors.Is(err, ErrTaken) {
		t.Fatalf("duplicate err = %v, want ErrTaken", err)
	}
}

func TestRegisterConcurrentTaken(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, errs[i] = s.Register(ctx, "carol", fixturePassword)
		}()
	}
	wg.Wait()
	taken, ok := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrTaken):
			taken++
		default:
			t.Fatalf("unexpected err = %v", err)
		}
	}
	if ok != 1 || taken != 1 {
		t.Fatalf("ok=%d taken=%d, want 1 and 1", ok, taken)
	}
}

func TestValidation(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	for _, name := range []string{"ab", "a b", "Bô", strings.Repeat("a", 21), ""} {
		if _, _, err := s.Register(ctx, name, fixturePassword); !errors.Is(err, ErrInvalidUsername) {
			t.Errorf("username %q err = %v, want ErrInvalidUsername", name, err)
		}
	}
	for _, password := range []string{strings.Repeat("x", 7), strings.Repeat("x", 73)} {
		if _, _, err := s.Register(ctx, "dave", password); !errors.Is(err, ErrInvalidPassword) {
			t.Errorf("password of %d bytes err = %v, want ErrInvalidPassword", len(password), err)
		}
	}
	for _, password := range []string{strings.Repeat("x", 8), strings.Repeat("x", 72)} {
		name := "len" + strings.Repeat("_", len(password)/8)
		if _, _, err := s.Register(ctx, name, password); err != nil {
			t.Errorf("password of %d bytes err = %v, want nil", len(password), err)
		}
	}
	if _, _, err := s.Register(ctx, "abc_123_xyz_456_7890", fixturePassword); err != nil {
		t.Errorf("20-char username err = %v, want nil", err)
	}
}

func TestSessionLifecycle(t *testing.T) {
	s, db := newService(t)
	ctx := context.Background()
	registered, token, err := s.Register(ctx, "bob", fixturePassword)
	if err != nil {
		t.Fatal(err)
	}

	user, err := s.UserBySession(ctx, token)
	if err != nil || user != registered {
		t.Fatalf("UserBySession = %+v, %v, want %+v", user, err, registered)
	}
	if _, err := s.UserBySession(ctx, "not-a-token"); !errors.Is(err, ErrNoSession) {
		t.Fatalf("unknown token err = %v, want ErrNoSession", err)
	}

	if err := s.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserBySession(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Fatalf("after logout err = %v, want ErrNoSession", err)
	}

	_, token, err = s.Login(ctx, "bob", fixturePassword)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	s.Now = func() time.Time { return start.Add(SessionTTL + time.Minute) }
	if _, err := s.UserBySession(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Fatalf("expired err = %v, want ErrNoSession", err)
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("sessions left = %d, want the expired row deleted", n)
	}
}

func TestLoginRehashesLegacyHash(t *testing.T) {
	s, db := newService(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `INSERT INTO users (username, password_hash) VALUES ('legacy', ?)`,
		cryp.HashBcrypt(fixturePassword, 4)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Login(ctx, "legacy", fixturePassword); err != nil {
		t.Fatal(err)
	}
	var passwordHash string
	if err := db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE username = 'legacy'`).Scan(&passwordHash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(passwordHash, "$argon2id$") {
		t.Fatalf("password_hash = %q, want rehashed to argon2id", passwordHash)
	}
}

// New builds the unknown-user dummy hash, so the first missing-account login is
// not an extra-slow timing outlier.
func TestNewBuildsDummyHashEagerly(t *testing.T) {
	dummyHashOnce = sync.Once{}
	dummyHash = ""
	New(nil)
	if dummyHash == "" {
		t.Fatal("dummy hash not built by New")
	}
}

// COL-007: OnRegister runs inside the transaction that creates the user, so the
// account and its starter wallet exist together or not at all.
func TestRegisterRunsOnRegister(t *testing.T) {
	s, db := newService(t)
	ctx := context.Background()
	var got int64
	s.OnRegister = func(ctx context.Context, tx bun.IDB, userID int64) error {
		got = userID
		_, err := tx.ExecContext(ctx, `INSERT INTO wallets (user_id, balance) VALUES (?, 7)`, userID)
		return err
	}
	user, _, err := s.Register(ctx, "carol", fixturePassword)
	if err != nil {
		t.Fatal(err)
	}
	if got != user.ID {
		t.Fatalf("hook got user %d, want %d", got, user.ID)
	}
	var balance int
	if err := db.NewRaw(`SELECT balance FROM wallets WHERE user_id = ?`, user.ID).Scan(ctx, &balance); err != nil || balance != 7 {
		t.Fatalf("wallet balance = %d, %v; want 7", balance, err)
	}
}

func TestRegisterHookErrorRollsBack(t *testing.T) {
	s, db := newService(t)
	ctx := context.Background()
	s.OnRegister = func(context.Context, bun.IDB, int64) error { return errors.New("wallet down") }
	if _, _, err := s.Register(ctx, "dave", fixturePassword); err == nil {
		t.Fatal("Register succeeded although OnRegister failed")
	}
	var n int
	if err := db.NewRaw(`SELECT COUNT(*) FROM users WHERE username = 'dave'`).Scan(ctx, &n); err != nil || n != 0 {
		t.Fatalf("users named dave = %d, %v; want 0 (rolled back)", n, err)
	}
	s.OnRegister = nil
	if _, _, err := s.Register(ctx, "dave", fixturePassword); err != nil {
		t.Fatalf("the name stays free after a rollback: %v", err)
	}
}
