// Package auth owns accounts and login sessions. Passwords are stored as
// argon2id hashes and session tokens only as their SHA-256; neither the
// plaintext password nor the raw token is ever stored or logged.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/uptrace/bun"
	"github.com/vukyn/kuery/cryp"
)

// SessionTTL is how long a session stays valid after login.
const SessionTTL = 30 * 24 * time.Hour

const (
	minPasswordBytes = 8
	maxPasswordBytes = 72
	tokenBytes       = 32
)

var (
	ErrInvalidUsername = errors.New("invalid username")
	ErrInvalidPassword = errors.New("invalid password")
	ErrTaken           = errors.New("username taken")
	ErrBadCredentials  = errors.New("bad credentials")
	ErrNoSession       = errors.New("no session")
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

// User is the public view of an account.
type User struct {
	ID       int64
	Username string
}

type userRow struct {
	bun.BaseModel `bun:"table:users"`

	ID           int64     `bun:"id,pk,autoincrement"`
	Username     string    `bun:"username,notnull"`
	PasswordHash string    `bun:"password_hash,notnull"`
	CreatedAt    time.Time `bun:"created_at,notnull"`
}

type sessionRow struct {
	bun.BaseModel `bun:"table:sessions"`

	TokenHash string    `bun:"token_hash,pk"`
	UserID    int64     `bun:"user_id,notnull"`
	CreatedAt time.Time `bun:"created_at,notnull"`
	ExpiresAt time.Time `bun:"expires_at,notnull"`
}

// Service registers users and manages their sessions.
type Service struct {
	db *bun.DB
	// Now is the clock; tests replace it to expire sessions.
	Now func() time.Time
	// OnRegister, when set, runs inside the transaction that creates a user, with
	// that transaction: an error rolls the new account back. cmd/arena uses it to
	// open the starter wallet (collection.GrantStarter, COL-007).
	OnRegister func(ctx context.Context, tx bun.IDB, userID int64) error
}

// New returns a Service over a database opened by store.Open. It builds the
// unknown-user dummy hash up front, so the first login for a missing account is
// not slower than every later one.
func New(db *bun.DB) *Service {
	dummyPasswordHash()
	return &Service{db: db, Now: time.Now}
}

// NormalizeUsername trims surrounding space and lowercases.
func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func validUsername(username string) bool { return usernamePattern.MatchString(username) }

func validPassword(password string) bool {
	return len(password) >= minPasswordBytes && len(password) <= maxPasswordBytes
}

var (
	dummyHashOnce sync.Once
	dummyHash     string
)

// dummyPasswordHash is checked against for unknown users so a login for a
// missing account costs the same as one with a wrong password.
func dummyPasswordHash() string {
	dummyHashOnce.Do(func() { dummyHash = cryp.HashArgon2id("card-fight-dummy-password") })
	return dummyHash
}

// Register creates an account and logs it in, returning the raw session token.
func (s *Service) Register(ctx context.Context, username, password string) (User, string, error) {
	username = NormalizeUsername(username)
	if !validUsername(username) {
		return User{}, "", ErrInvalidUsername
	}
	if !validPassword(password) {
		return User{}, "", ErrInvalidPassword
	}
	row := &userRow{
		Username:     username,
		PasswordHash: cryp.HashArgon2id(password),
		CreatedAt:    s.Now().UTC(),
	}
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// No pre-check: the UNIQUE constraint decides, so a concurrent duplicate is caught too.
		if _, err := tx.NewInsert().Model(row).Exec(ctx); err != nil {
			if isUniqueViolation(err) {
				return ErrTaken
			}
			return fmt.Errorf("insert user: %w", err)
		}
		if s.OnRegister != nil {
			if err := s.OnRegister(ctx, tx, row.ID); err != nil {
				return fmt.Errorf("new account: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return User{}, "", err
	}
	user := User{ID: row.ID, Username: row.Username}
	token, err := s.createSession(ctx, user.ID)
	if err != nil {
		return User{}, "", err
	}
	return user, token, nil
}

// Login checks the credentials and opens a new session. Every failure is ErrBadCredentials.
func (s *Service) Login(ctx context.Context, username, password string) (User, string, error) {
	username = NormalizeUsername(username)
	if !validUsername(username) || !validPassword(password) {
		return User{}, "", ErrBadCredentials
	}
	row := new(userRow)
	err := s.db.NewSelect().Model(row).Where("username = ?", username).Limit(1).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		cryp.VerifyPassword(password, dummyPasswordHash())
		return User{}, "", ErrBadCredentials
	}
	if err != nil {
		return User{}, "", fmt.Errorf("select user: %w", err)
	}
	ok, needsRehash := cryp.VerifyPassword(password, row.PasswordHash)
	if !ok {
		return User{}, "", ErrBadCredentials
	}
	if needsRehash {
		// Best effort: the old hash still verifies, so a failed update is not a login failure.
		_, _ = s.db.NewUpdate().Model((*userRow)(nil)).
			Set("password_hash = ?", cryp.HashArgon2id(password)).
			Where("id = ?", row.ID).Exec(ctx)
	}
	user := User{ID: row.ID, Username: row.Username}
	token, err := s.createSession(ctx, user.ID)
	if err != nil {
		return User{}, "", err
	}
	return user, token, nil
}

// UserBySession resolves a raw token. An expired session is deleted and refused.
func (s *Service) UserBySession(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrNoSession
	}
	tokenHash := hashToken(token)
	session := new(sessionRow)
	err := s.db.NewSelect().Model(session).Where("token_hash = ?", tokenHash).Limit(1).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoSession
	}
	if err != nil {
		return User{}, fmt.Errorf("select session: %w", err)
	}
	if !s.Now().Before(session.ExpiresAt) {
		if err := s.deleteSession(ctx, tokenHash); err != nil {
			return User{}, err
		}
		return User{}, ErrNoSession
	}
	row := new(userRow)
	err = s.db.NewSelect().Model(row).Where("id = ?", session.UserID).Limit(1).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoSession
	}
	if err != nil {
		return User{}, fmt.Errorf("select user: %w", err)
	}
	return User{ID: row.ID, Username: row.Username}, nil
}

// Logout deletes the session; an unknown token is not an error.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.deleteSession(ctx, hashToken(token))
}

func (s *Service) createSession(ctx context.Context, userID int64) (string, error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	now := s.Now().UTC()
	session := &sessionRow{
		TokenHash: hashToken(token),
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(SessionTTL),
	}
	if _, err := s.db.NewInsert().Model(session).Exec(ctx); err != nil {
		return "", fmt.Errorf("insert session: %w", err)
	}
	return token, nil
}

func (s *Service) deleteSession(ctx context.Context, tokenHash string) error {
	if _, err := s.db.NewDelete().Model((*sessionRow)(nil)).Where("token_hash = ?", tokenHash).Exec(ctx); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func isUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}
