package decks

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/uptrace/bun"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/collection"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/shop"
	"github.com/vukyn/card-fight/internal/store"
)

const poolSize = 10

// testPool is ten cards c00..c09 named "Card 0".."Card 9", each printed normal
// (default) and foil, so ten cards at three copies make a legal 30-card deck.
func testPool() (map[string]engine.Card, map[string]cards.CardMeta) {
	pool := map[string]engine.Card{}
	meta := map[string]cards.CardMeta{}
	for i := range poolSize {
		id := fmt.Sprintf("c%02d", i)
		pool[id] = engine.Card{ID: id, Name: fmt.Sprintf("Card %d", i), ATK: 1, DEF: 1, Printing: "normal"}
		meta[id] = cards.CardMeta{Printings: []cards.Printing{{Style: "normal"}, {Style: "foil"}}}
	}
	return pool, meta
}

type fixture struct {
	db  *bun.DB
	svc *Service
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	pool, meta := testPool()
	return fixture{db: db, svc: New(db, pool, meta, cards.Limits{}, collection.New(db))}
}

func (f fixture) user(t *testing.T, username string) int64 {
	t.Helper()
	res, err := f.db.ExecContext(context.Background(),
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

// own sets how many copies of one printing the account holds.
func (f fixture) own(t *testing.T, userID int64, cardID, printing string, count int) {
	t.Helper()
	if _, err := f.db.ExecContext(context.Background(),
		`INSERT INTO collection (user_id, card_id, printing, count) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, card_id, printing) DO UPDATE SET count = excluded.count`,
		userID, cardID, printing, count); err != nil {
		t.Fatal(err)
	}
}

// ownAll gives the account three normal copies of every pool card.
func (f fixture) ownAll(t *testing.T, userID int64) {
	t.Helper()
	for i := range poolSize {
		f.own(t, userID, fmt.Sprintf("c%02d", i), "normal", 3)
	}
}

// legalLines is three normal copies of each pool card, default printing left empty.
func legalLines() []Line {
	lines := make([]Line, 0, poolSize)
	for i := range poolSize {
		lines = append(lines, Line{CardID: fmt.Sprintf("c%02d", i), Count: 3})
	}
	return lines
}

func deckMsg(t *testing.T, err error) string {
	t.Helper()
	var de *cards.DeckError
	if !errors.As(err, &de) {
		t.Fatalf("err = %v (%T), want *cards.DeckError", err, err)
	}
	return de.Msg
}

func TestRoundTrip(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	f.ownAll(t, alice)
	f.own(t, alice, "c00", "foil", 1)

	empty, err := f.svc.List(ctx, alice)
	if err != nil {
		t.Fatal(err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("List on no decks = %#v, want empty non-nil", empty)
	}

	before := time.Now().UTC().Add(-time.Second)
	id, err := f.svc.Create(ctx, alice, "  Goblin  ", legalLines())
	if err != nil {
		t.Fatal(err)
	}
	list, err := f.svc.List(ctx, alice)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != id || list[0].Name != "Goblin" || list[0].Size != 30 {
		t.Fatalf("List = %#v", list)
	}
	if list[0].UpdatedAt.Before(before) || list[0].UpdatedAt.After(time.Now().UTC().Add(time.Second)) {
		t.Fatalf("UpdatedAt = %v, want about now", list[0].UpdatedAt)
	}

	got, err := f.svc.Get(ctx, alice, id)
	if err != nil {
		t.Fatal(err)
	}
	wantLines := make([]Line, 0, poolSize)
	for i := range poolSize {
		wantLines = append(wantLines, Line{CardID: fmt.Sprintf("c%02d", i), Printing: "normal", Count: 3})
	}
	if got.ID != id || got.Name != "Goblin" || !reflect.DeepEqual(got.Cards, wantLines) {
		t.Fatalf("Get = %#v", got)
	}

	// Update: rename, swap one normal c00 for a foil one.
	updated := legalLines()
	updated[0].Count = 2
	updated = append(updated, Line{CardID: "c00", Printing: "foil", Count: 1})
	if err := f.svc.Update(ctx, alice, id, "Rồng", updated); err != nil {
		t.Fatal(err)
	}
	got, err = f.svc.Get(ctx, alice, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Rồng" {
		t.Fatalf("name after update = %q", got.Name)
	}
	if got.Cards[0] != (Line{CardID: "c00", Printing: "foil", Count: 1}) ||
		got.Cards[1] != (Line{CardID: "c00", Printing: "normal", Count: 2}) || len(got.Cards) != poolSize+1 {
		t.Fatalf("lines after update = %#v", got.Cards)
	}

	if err := f.svc.Delete(ctx, alice, id); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Get(ctx, alice, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after delete err = %v, want ErrNotFound", err)
	}
	if err := f.svc.Delete(ctx, alice, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second Delete err = %v, want ErrNotFound", err)
	}
	var n int
	if err := f.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM deck_cards`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("deck_cards rows after delete = %d, want 0", n)
	}
}

func TestListSortedByName(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	f.ownAll(t, alice)
	for _, name := range []string{"Zeta", "Alpha", "Mid"} {
		if _, err := f.svc.Create(ctx, alice, name, legalLines()); err != nil {
			t.Fatal(err)
		}
	}
	list, err := f.svc.List(ctx, alice)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range list {
		names = append(names, s.Name)
	}
	if !reflect.DeepEqual(names, []string{"Alpha", "Mid", "Zeta"}) {
		t.Fatalf("names = %v", names)
	}
}

func TestLinesNormalised(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	f.ownAll(t, alice)
	lines := legalLines()[1:]
	lines = append(lines,
		Line{CardID: "c00", Printing: "normal", Count: 1},
		Line{CardID: "c00", Count: 2},
	)
	id, err := f.svc.Create(ctx, alice, "Merged", lines)
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.Get(ctx, alice, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Cards) != poolSize || got.Cards[0] != (Line{CardID: "c00", Printing: "normal", Count: 3}) {
		t.Fatalf("lines = %#v, want c00 merged into one normal line of 3", got.Cards)
	}
}

func TestNameRules(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	bob := f.user(t, "bob")
	f.ownAll(t, alice)
	f.ownAll(t, bob)

	for _, name := range []string{"", "   ", strings.Repeat("a", 41), strings.Repeat("ồ", 41)} {
		if _, err := f.svc.Create(ctx, alice, name, legalLines()); !errors.Is(err, ErrBadName) {
			t.Fatalf("Create(%q) err = %v, want ErrBadName", name, err)
		}
	}
	// The name is checked before the deck rules.
	if _, err := f.svc.Create(ctx, alice, "", nil); !errors.Is(err, ErrBadName) {
		t.Fatalf("empty name + empty deck err = %v, want ErrBadName", err)
	}
	long := strings.Repeat("ồ", 40)
	if _, err := f.svc.Create(ctx, alice, long, legalLines()); err != nil {
		t.Fatalf("40-character name refused: %v", err)
	}

	first, err := f.svc.Create(ctx, alice, "Goblin", legalLines())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Create(ctx, alice, " Goblin ", legalLines()); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("duplicate name err = %v, want ErrNameTaken", err)
	}
	if _, err := f.svc.Create(ctx, bob, "Goblin", legalLines()); err != nil {
		t.Fatalf("another account's name refused: %v", err)
	}
	second, err := f.svc.Create(ctx, alice, "Dragon", legalLines())
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Update(ctx, alice, second, "Goblin", legalLines()); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("rename onto a taken name err = %v, want ErrNameTaken", err)
	}
	if err := f.svc.Update(ctx, alice, first, "Goblin", legalLines()); err != nil {
		t.Fatalf("saving a deck under its own name: %v", err)
	}
	if err := f.svc.Update(ctx, alice, first, "  ", legalLines()); !errors.Is(err, ErrBadName) {
		t.Fatalf("Update blank name err = %v, want ErrBadName", err)
	}
}

func TestRuleErrors(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	// Owns nothing: a rule error still wins over ownership.
	lines := legalLines()[:6]
	lines[0].Count = 1
	_, err := f.svc.Create(ctx, alice, "Short", lines)
	if msg := deckMsg(t, err); msg != "Deck cần ít nhất 20 lá (đang có 16)" {
		t.Fatalf("msg = %q", msg)
	}
	_, err = f.svc.Create(ctx, alice, "Bad", []Line{{CardID: "nope", Count: 30}})
	if msg := deckMsg(t, err); msg != "Lá không tồn tại: nope" {
		t.Fatalf("msg = %q", msg)
	}
	lines = legalLines()
	lines[0].Count = 0
	lines = append(lines, Line{CardID: "c00", Count: 3})
	_, err = f.svc.Create(ctx, alice, "Zero", lines)
	if msg := deckMsg(t, err); msg != "Card 0: số lượng phải ≥ 1" {
		t.Fatalf("a zero-count line hidden by merging: msg = %q", msg)
	}
	if list, _ := f.svc.List(ctx, alice); len(list) != 0 {
		t.Fatalf("refused decks were saved: %#v", list)
	}
}

func TestOwnership(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	f.ownAll(t, alice)

	// Needs foil c00 the account owns only as normal.
	lines := legalLines()
	lines[0] = Line{CardID: "c00", Printing: "foil", Count: 2}
	lines = append(lines, Line{CardID: "c00", Printing: "normal", Count: 1})
	_, err := f.svc.Create(ctx, alice, "Foil", lines)
	if msg := deckMsg(t, err); msg != "Card 0 (Foil): bạn chỉ có 0 bản" {
		t.Fatalf("msg = %q", msg)
	}
	var de *cards.DeckError
	if !errors.As(err, &de) || de.Code != "deck_not_owned" ||
		!reflect.DeepEqual(de.Params, map[string]any{"card": "c00", "printing": "foil", "have": 0}) {
		t.Fatalf("code/params = %+v", de)
	}
	f.own(t, alice, "c00", "foil", 1)
	_, err = f.svc.Create(ctx, alice, "Foil", lines)
	if msg := deckMsg(t, err); msg != "Card 0 (Foil): bạn chỉ có 1 bản" {
		t.Fatalf("msg = %q", msg)
	}
	f.own(t, alice, "c00", "foil", 2)
	if _, err := f.svc.Create(ctx, alice, "Foil", lines); err != nil {
		t.Fatalf("owned deck refused: %v", err)
	}

	// An empty printing is the default (normal), and lines merge before comparing.
	f.own(t, alice, "c01", "normal", 2)
	lines = legalLines()
	lines[1] = Line{CardID: "c01", Printing: "normal", Count: 1}
	lines = append(lines, Line{CardID: "c01", Count: 2})
	_, err = f.svc.Create(ctx, alice, "Default", lines)
	if msg := deckMsg(t, err); msg != "Card 1 (Thường): bạn chỉ có 2 bản" {
		t.Fatalf("msg = %q", msg)
	}
}

func TestOtherAccountNotFound(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	bob := f.user(t, "bob")
	f.ownAll(t, alice)
	f.ownAll(t, bob)
	id, err := f.svc.Create(ctx, alice, "Mine", legalLines())
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []int64{id, id + 100} {
		if _, err := f.svc.Get(ctx, bob, target); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Get(%d) err = %v, want ErrNotFound", target, err)
		}
		if err := f.svc.Update(ctx, bob, target, "Stolen", legalLines()); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Update(%d) err = %v, want ErrNotFound", target, err)
		}
		if _, err := f.svc.Resolve(ctx, bob, target); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Resolve(%d) err = %v, want ErrNotFound", target, err)
		}
		if err := f.svc.Delete(ctx, bob, target); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Delete(%d) err = %v, want ErrNotFound", target, err)
		}
	}
	got, err := f.svc.Get(ctx, alice, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Mine" || len(got.Cards) != poolSize {
		t.Fatalf("alice's deck changed: %#v", got)
	}
	if list, _ := f.svc.List(ctx, bob); len(list) != 0 {
		t.Fatalf("bob lists alice's deck: %#v", list)
	}
}

func TestResolve(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	f.ownAll(t, alice)
	f.own(t, alice, "c00", "foil", 1)
	lines := legalLines()
	lines[0].Count = 2
	lines = append(lines, Line{CardID: "c00", Printing: "foil", Count: 1})
	id, err := f.svc.Create(ctx, alice, "Play", lines)
	if err != nil {
		t.Fatal(err)
	}
	deck, err := f.svc.Resolve(ctx, alice, id)
	if err != nil {
		t.Fatal(err)
	}
	if deck.Name != "Play" || len(deck.Cards) != 30 {
		t.Fatalf("deck = %s with %d cards", deck.Name, len(deck.Cards))
	}
	foils := 0
	for _, c := range deck.Cards {
		if c.Printing == "foil" {
			foils++
			if c.ID != "c00" {
				t.Fatalf("foil %s, want only c00", c.ID)
			}
		}
	}
	if foils != 1 {
		t.Fatalf("foil copies = %d, want 1", foils)
	}

	// The collection shrank since the save: match start refuses the deck.
	if _, err := f.db.ExecContext(ctx,
		`DELETE FROM collection WHERE user_id = ? AND card_id = 'c00' AND printing = 'foil'`, alice); err != nil {
		t.Fatal(err)
	}
	_, err = f.svc.Resolve(ctx, alice, id)
	if msg := deckMsg(t, err); msg != "Card 0 (Foil): bạn chỉ có 0 bản" {
		t.Fatalf("msg = %q", msg)
	}
}

func TestOwnershipThroughBuy(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	col := collection.New(f.db)
	var pulls []shop.Pull
	for i := range poolSize {
		for range 3 {
			pulls = append(pulls, shop.Pull{ID: fmt.Sprintf("c%02d", i), Printing: "normal", Rarity: "common"})
		}
	}
	if _, err := col.Buy(ctx, alice, 0, pulls); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Create(ctx, alice, "Bought", legalLines()); err != nil {
		t.Fatalf("deck from bought cards refused: %v", err)
	}
}

func TestSentinelsEnglish(t *testing.T) {
	for err, want := range map[error]string{
		ErrNotFound:  "decks: not found",
		ErrNameTaken: "decks: name taken",
		ErrBadName:   "decks: bad name",
	} {
		if err.Error() != want {
			t.Errorf("sentinel = %q, want %q", err.Error(), want)
		}
	}
}

// TestNameErrMatchesOnlyTheNameConstraint pins the text SQLite emits for the
// (user_id, name) UNIQUE violation and checks other UNIQUE failures pass through.
func TestNameErrMatchesOnlyTheNameConstraint(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.user(t, "alice")
	insert := `INSERT INTO decks (user_id, name, updated_at) VALUES (?, 'Same', ?)`
	if _, err := f.db.ExecContext(ctx, insert, alice, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	_, err := f.db.ExecContext(ctx, insert, alice, time.Now().UTC())
	if err == nil || !strings.Contains(err.Error(), nameConstraint) {
		t.Fatalf("duplicate insert err = %v, want it to contain %q", err, nameConstraint)
	}
	if !errors.Is(nameErr(err), ErrNameTaken) {
		t.Fatalf("nameErr(%v) is not ErrNameTaken", err)
	}
	_, err = f.db.ExecContext(ctx, `INSERT INTO users (username, password_hash) VALUES ('alice', 'hash')`)
	if err == nil || !strings.Contains(err.Error(), "UNIQUE constraint failed") {
		t.Fatalf("duplicate user err = %v, want a UNIQUE failure", err)
	}
	if errors.Is(nameErr(err), ErrNameTaken) {
		t.Fatalf("nameErr maps another UNIQUE failure (%v) to ErrNameTaken", err)
	}
}
