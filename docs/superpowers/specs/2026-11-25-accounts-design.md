# Accounts (ACC-001) — design

Approved by the owner 2026-11-25. First of three steps: **accounts** (this), then the collection
(`COL-004` part A), then the deck builder (`COL-002`).

## Intent

Several people may play on the owner's machine. Each needs their own collection (and later their own
decks), so the game needs accounts: register and log in with a username and password, each account
keeping its data apart. The owner asked to keep it simple: **register and log in only**, everything
else (password change, recovery, admin) later. Data lives in a database.

## Owner decisions

- Accounts with a password (option B of the brainstorm), stored in a DB.
- **kuery** for the DB and the password hash; **SQLite** (one file, no server to run).
- Claude keeps using the shipped decks; Aggro and Balanced stay available to every account.
- Register + log in (+ a log-out button, trivial); nothing else for now.

## Goals

- `state/cardfight.db` (SQLite, gitignored; path from a new `-state` flag, default `state`), opened
  through `kuery/bun/db` (`Driver: sqlite`, `SQLitePath`), schema through `kuery/bun/migrate`
  migrations compiled into the binary and run at startup.
- Tables: `users (id INTEGER PK, username TEXT UNIQUE NOT NULL, password_hash TEXT NOT NULL,
  created_at)`, `sessions (token_hash TEXT PK, user_id → users ON DELETE CASCADE, created_at,
  expires_at)`.
- Passwords hashed with `kuery/cryp.HashArgon2id`, checked with `cryp.VerifyPassword` (rehash when
  it says so).
- Sessions: 32 random bytes (`crypto/rand`), sent once as cookie `cf_session` (`HttpOnly`,
  `SameSite=Strict`, `Path=/`, `Max-Age` 30 days; no `Secure`: the server is plain-HTTP loopback);
  only the SHA-256 of the token is stored. An expired session is refused and deleted.
- API (all POSTs keep the existing JSON content-type guard and 64 KiB body cap):
  - `POST /api/auth/register {username, password}` → 201 + cookie (registering logs you in);
    409 `username taken`.
  - `POST /api/auth/login {username, password}` → 200 + cookie; 401 with one message for every
    failure, `Sai tên đăng nhập hoặc mật khẩu` (no hint which part is wrong).
  - `POST /api/auth/logout` → 204, deletes the session, clears the cookie.
  - `GET /api/auth/me` → `{username}` or 401.
- Rules: username 3–20 chars `[a-z0-9_]` (lowercased on input), password 8–72 bytes. 400 with a
  Vietnamese message otherwise.
- Every other `/api/` route and `/ws/` requires a session (401 JSON without one). `/mcp/` does **not**
  (the agent seat has no account; loopback + Host allowlist stay its protection). Static UI files and
  `/cards/img/` stay public (the login screen needs them).
- UI: without a session every page shows a login/register screen (two tabs or a toggle, keyboard
  usable, Enter submits, errors inline); after login the app opens as today. The start screen shows
  the username and `Đăng xuất`. Storybook stories for the screen (empty, error, busy) on the real
  theme.

## Non-goals

- Password change/recovery, email, admin, rate limiting, account deletion: later.
- Per-account matches: still one match at a time for the whole server; any logged-in account may open
  or resume it (unchanged behaviour, now behind login).
- Collection, currency, decks per account: `COL-004` A and `COL-002`.
- Anything for the agent: it never logs in.

## Anti-goals

- Never weaken the loopback listener, the Host allowlist or the WS Origin check; never put the auth
  on `/mcp/`'s critical path.
- Never store or log a plaintext password or session token.
- `CLAUDE.md` says "no DB, no kuery": this design overturns that by owner decision, so `CLAUDE.md`
  must be updated in the same change.

## Approaches considered

1. **SQLite via kuery `bun/db` + `bun/migrate` (picked).** One file, pure-Go driver, the platform's
   shared migration runner and password hash.
2. Postgres (Neon/container): a server to run for a local game. Rejected.
3. Hand-rolled `database/sql` + `x/crypto/argon2`: duplicates what kuery already ships, against the
   platform's shared-code rule. Rejected by the owner ("xài kuery").

## Left to the builder

Package layout (suggested `internal/store` for DB + migrations, `internal/auth` for users/sessions,
middleware in `internal/server`), how tests get a DB (a temp-dir SQLite file per test), the exact UI
component split.
