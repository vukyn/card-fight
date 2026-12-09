// Package decks keeps each account's own decks. A deck is saved only when it
// follows the deck rules (cards.BuildDeck) and the account owns every printing it
// uses; match start re-checks both through Resolve.
package decks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/uptrace/bun"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/collection"
	"github.com/vukyn/card-fight/internal/engine"
)

// MaxNameLen is the longest deck name, in characters, after trimming.
const MaxNameLen = 40

var (
	// ErrNotFound means the deck does not exist or belongs to another account.
	ErrNotFound = errors.New("decks: not found")
	// ErrNameTaken means the account already has a deck with that name.
	ErrNameTaken = errors.New("decks: name taken")
	// ErrBadName means the trimmed name is empty or longer than MaxNameLen.
	ErrBadName = errors.New("decks: bad name")
)

// Summary is one deck in an account's list.
type Summary struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	UpdatedAt time.Time `json:"updated_at"`
	Size      int       `json:"size"`
}

// Line is Count copies of one card in one printing. An empty Printing in input
// means the card's default printing; stored lines always name it.
type Line struct {
	CardID   string `json:"card_id"`
	Printing string `json:"printing"`
	Count    int    `json:"count"`
}

// Detail is one deck with its lines, sorted by card id, then printing.
type Detail struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Cards []Line `json:"cards"`
}

// Service reads and writes account decks in the store database.
type Service struct {
	db     *bun.DB
	pool   map[string]engine.Card
	meta   map[string]cards.CardMeta
	limits cards.Limits
	col    *collection.Service
}

// New returns a Service over a database opened by store.Open. pool, meta and
// limits are the loaded card data the deck rules check against; col supplies
// what each account owns.
func New(db *bun.DB, pool map[string]engine.Card, meta map[string]cards.CardMeta, limits cards.Limits, col *collection.Service) *Service {
	return &Service{db: db, pool: pool, meta: meta, limits: limits, col: col}
}

// List returns the account's decks sorted by name. It is never nil.
func (s *Service) List(ctx context.Context, userID int64) ([]Summary, error) {
	list := []Summary{}
	rows, err := s.db.QueryContext(ctx,
		`SELECT d.id, d.name, d.updated_at, COALESCE(SUM(c.count), 0)
		FROM decks d LEFT JOIN deck_cards c ON c.deck_id = d.id
		WHERE d.user_id = ?
		GROUP BY d.id, d.name, d.updated_at
		ORDER BY d.name, d.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sum Summary
		if err := rows.Scan(&sum.ID, &sum.Name, &sum.UpdatedAt, &sum.Size); err != nil {
			return nil, err
		}
		sum.UpdatedAt = sum.UpdatedAt.UTC()
		list = append(list, sum)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

// Get returns one of the account's decks; another account's or an unknown id is
// ErrNotFound.
func (s *Service) Get(ctx context.Context, userID, id int64) (Detail, error) {
	return get(ctx, s.db, userID, id)
}

// Create saves a new deck and returns its id. Checks, first failure wins: the
// name (ErrBadName), the deck rules and ownership (*cards.DeckError), then the
// name being free in this account (ErrNameTaken).
func (s *Service) Create(ctx context.Context, userID int64, name string, lines []Line) (int64, error) {
	name, normalised, err := s.validate(ctx, userID, name, lines)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO decks (user_id, name, updated_at) VALUES (?, ?, ?)`, userID, name, time.Now().UTC())
		if err != nil {
			return nameErr(err)
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		return insertLines(ctx, tx, id, normalised)
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// Update renames the account's deck and replaces its lines, with Create's checks.
// Another account's or an unknown id is ErrNotFound.
func (s *Service) Update(ctx context.Context, userID, id int64, name string, lines []Line) error {
	name, normalised, err := s.validate(ctx, userID, name, lines)
	if err != nil {
		return err
	}
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE decks SET name = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			name, time.Now().UTC(), id, userID)
		if err != nil {
			return nameErr(err)
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return ErrNotFound
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM deck_cards WHERE deck_id = ?`, id); err != nil {
			return err
		}
		return insertLines(ctx, tx, id, normalised)
	})
}

// Delete removes the account's deck and its lines. Another account's or an
// unknown id is ErrNotFound.
func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM decks WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Resolve builds the account's stored deck for a match, re-checking the deck
// rules and ownership against today's card data and collection.
func (s *Service) Resolve(ctx context.Context, userID, id int64) (cards.Deck, error) {
	detail, err := get(ctx, s.db, userID, id)
	if err != nil {
		return cards.Deck{}, err
	}
	deck, err := cards.BuildDeck(detail.Name, toDeckLines(detail.Cards), s.pool, s.meta, s.limits)
	if err != nil {
		return cards.Deck{}, err
	}
	if err := s.checkOwned(ctx, userID, normalise(detail.Cards, s.defaultPrinting)); err != nil {
		return cards.Deck{}, err
	}
	return deck, nil
}

// validate checks the name, the deck rules and ownership, and returns the trimmed
// name and the normalised lines to store.
func (s *Service) validate(ctx context.Context, userID int64, name string, lines []Line) (string, []Line, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > MaxNameLen {
		return "", nil, ErrBadName
	}
	// The raw lines go to the rules first, so a bad line (a zero count) is reported
	// before merging could hide it.
	if _, err := cards.BuildDeck(name, toDeckLines(lines), s.pool, s.meta, s.limits); err != nil {
		return "", nil, err
	}
	normalised := normalise(lines, s.defaultPrinting)
	if err := s.checkOwned(ctx, userID, normalised); err != nil {
		return "", nil, err
	}
	return name, normalised, nil
}

// checkOwned refuses the first line, in normalised order, that needs more copies
// of a printing than the account owns.
func (s *Service) checkOwned(ctx context.Context, userID int64, lines []Line) error {
	entries, err := s.col.List(ctx, userID)
	if err != nil {
		return err
	}
	owned := map[[2]string]int{}
	for _, e := range entries {
		owned[[2]string{e.CardID, e.Printing}] = e.Count
	}
	for _, l := range lines {
		if have := owned[[2]string{l.CardID, l.Printing}]; l.Count > have {
			return &cards.DeckError{
				Msg: fmt.Sprintf("%s (%s): bạn chỉ có %d bản",
					s.pool[l.CardID].Name, cards.PrintingLabel(l.Printing), have),
				Code:   "deck_not_owned",
				Params: map[string]any{"card": l.CardID, "printing": l.Printing, "have": have},
			}
		}
	}
	return nil
}

// defaultPrinting is the card's first printing, or "" for an unknown card.
func (s *Service) defaultPrinting(cardID string) string {
	if m, ok := s.meta[cardID]; ok && len(m.Printings) > 0 {
		return m.Printings[0].Style
	}
	return s.pool[cardID].Printing
}

// normalise fills empty printings with the default, merges lines of the same card
// and printing, and sorts by card id, then printing.
func normalise(lines []Line, defaultPrinting func(string) string) []Line {
	merged := map[[2]string]int{}
	for _, l := range lines {
		printing := l.Printing
		if printing == "" {
			printing = defaultPrinting(l.CardID)
		}
		merged[[2]string{l.CardID, printing}] += l.Count
	}
	out := make([]Line, 0, len(merged))
	for key, count := range merged {
		out = append(out, Line{CardID: key[0], Printing: key[1], Count: count})
	}
	sortLines(out)
	return out
}

func sortLines(lines []Line) {
	sort.Slice(lines, func(i, j int) bool {
		if lines[i].CardID != lines[j].CardID {
			return lines[i].CardID < lines[j].CardID
		}
		return lines[i].Printing < lines[j].Printing
	})
}

func toDeckLines(lines []Line) []cards.DeckLine {
	out := make([]cards.DeckLine, 0, len(lines))
	for _, l := range lines {
		out = append(out, cards.DeckLine{ID: l.CardID, Count: l.Count, Printing: l.Printing})
	}
	return out
}

func get(ctx context.Context, db bun.IDB, userID, id int64) (Detail, error) {
	detail := Detail{ID: id, Cards: []Line{}}
	err := db.QueryRowContext(ctx, `SELECT name FROM decks WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&detail.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return Detail{}, ErrNotFound
	}
	if err != nil {
		return Detail{}, err
	}
	rows, err := db.QueryContext(ctx,
		`SELECT card_id, printing, count FROM deck_cards WHERE deck_id = ? ORDER BY card_id, printing`, id)
	if err != nil {
		return Detail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.CardID, &l.Printing, &l.Count); err != nil {
			return Detail{}, err
		}
		detail.Cards = append(detail.Cards, l)
	}
	if err := rows.Err(); err != nil {
		return Detail{}, err
	}
	return detail, nil
}

func insertLines(ctx context.Context, tx bun.Tx, deckID int64, lines []Line) error {
	for _, l := range lines {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO deck_cards (deck_id, card_id, printing, count) VALUES (?, ?, ?, ?)`,
			deckID, l.CardID, l.Printing, l.Count); err != nil {
			return err
		}
	}
	return nil
}

// nameConstraint is the text SQLite emits when the decks (user_id, name)
// UNIQUE constraint fails; any other failure must not read as a taken name.
const nameConstraint = "UNIQUE constraint failed: decks.user_id, decks.name"

// nameErr maps the (user_id, name) UNIQUE violation to ErrNameTaken. The
// constraint decides, so a concurrent duplicate is caught too.
func nameErr(err error) error {
	if strings.Contains(err.Error(), nameConstraint) {
		return ErrNameTaken
	}
	return err
}
