package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/decks"
)

// maxDeckLines caps the lines in a saved deck body, so a huge array is refused
// before any rule or database work. A legal deck has at most 30.
const maxDeckLines = 200

// myDeckPrefix marks an account deck key in /api/decks and POST /api/matches.
const myDeckPrefix = "my:"

// deckBody is the POST/PUT /api/my-decks body.
type deckBody struct {
	Name  string       `json:"name"`
	Cards []decks.Line `json:"cards"`
}

// handleMyDecks lists the session user's decks.
func (s *Server) handleMyDecks(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Chưa đăng nhập"})
		return
	}
	list, err := s.cfg.Decks.List(r.Context(), user.ID)
	if err != nil {
		writeDeckError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleMyDeck answers one of the session user's decks with its lines.
func (s *Server) handleMyDeck(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Chưa đăng nhập"})
		return
	}
	id, ok := deckID(r.PathValue("id"))
	if !ok {
		writeDeckError(w, decks.ErrNotFound)
		return
	}
	detail, err := s.cfg.Decks.Get(r.Context(), user.ID, id)
	if err != nil {
		writeDeckError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// handleCreateDeck saves a new deck for the session user: 201 {id}.
func (s *Server) handleCreateDeck(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Chưa đăng nhập"})
		return
	}
	body, ok := readDeckBody(w, r)
	if !ok {
		return
	}
	id, err := s.cfg.Decks.Create(r.Context(), user.ID, body.Name, body.Cards)
	if err != nil {
		writeDeckError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// handleUpdateDeck replaces the name and lines of one of the session user's decks.
func (s *Server) handleUpdateDeck(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Chưa đăng nhập"})
		return
	}
	body, ok := readDeckBody(w, r)
	if !ok {
		return
	}
	id, ok := deckID(r.PathValue("id"))
	if !ok {
		writeDeckError(w, decks.ErrNotFound)
		return
	}
	if err := s.cfg.Decks.Update(r.Context(), user.ID, id, body.Name, body.Cards); err != nil {
		writeDeckError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"id": id})
}

// handleDeleteDeck removes one of the session user's decks: 204.
func (s *Server) handleDeleteDeck(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Chưa đăng nhập"})
		return
	}
	if !requireJSON(w, r) {
		return
	}
	// The body is unused, but the cap applies like on every state-changing route.
	r.Body = http.MaxBytesReader(w, r.Body, maxCreateBody)
	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		writeBodyError(w, err)
		return
	}
	id, ok := deckID(r.PathValue("id"))
	if !ok {
		writeDeckError(w, decks.ErrNotFound)
		return
	}
	if err := s.cfg.Decks.Delete(r.Context(), user.ID, id); err != nil {
		writeDeckError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readDeckBody applies the JSON content-type guard and the body cap, then
// decodes {name, cards} strictly (unknown fields are bad json).
func readDeckBody(w http.ResponseWriter, r *http.Request) (deckBody, bool) {
	var body deckBody
	if !requireJSON(w, r) {
		return body, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCreateBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeBodyError(w, err)
		return body, false
	}
	if len(body.Cards) > maxDeckLines {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "too many cards"})
		return body, false
	}
	return body, true
}

// writeBodyError answers 413 for a body over the cap, else 400 bad json.
func writeBodyError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "body too large"})
		return
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
}

// deckID parses a route or key id: a positive int64, else not ok.
func deckID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}

// writeDeckError maps decks errors to responses; anything unexpected is logged
// (never the request body) and answered with a generic 500.
func writeDeckError(w http.ResponseWriter, err error) {
	var deckErr *cards.DeckError
	switch {
	case errors.Is(err, decks.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Không tìm thấy deck"})
	case errors.Is(err, decks.ErrNameTaken):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Tên deck đã có"})
	case errors.Is(err, decks.ErrBadName):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tên deck 1–40 ký tự"})
	case errors.As(err, &deckErr):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": deckErr.Msg})
	default:
		log.Printf("server: decks: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "lỗi máy chủ"})
	}
}

// resolveHumanDeck finds the human seat's deck for a new match: a shipped key,
// or my:<id> for one of the session user's decks, re-checked against today's
// rules and collection. A refusal is 400 with its message; code is 0 on success.
func (s *Server) resolveHumanDeck(ctx context.Context, key string) (cards.Deck, int, string) {
	raw, mine := strings.CutPrefix(key, myDeckPrefix)
	if !mine {
		if d, ok := s.decks[key]; ok {
			return d, 0, ""
		}
		return cards.Deck{}, http.StatusBadRequest, "unknown deck"
	}
	user, ok := userFrom(ctx)
	id, okID := deckID(raw)
	if s.cfg.Decks == nil || !ok || !okID {
		return cards.Deck{}, http.StatusBadRequest, "unknown deck"
	}
	deck, err := s.cfg.Decks.Resolve(ctx, user.ID, id)
	var deckErr *cards.DeckError
	switch {
	case err == nil:
		return deck, 0, ""
	case errors.Is(err, decks.ErrNotFound):
		return cards.Deck{}, http.StatusBadRequest, "unknown deck"
	case errors.As(err, &deckErr):
		return cards.Deck{}, http.StatusBadRequest, deckErr.Msg
	default:
		log.Printf("server: resolve deck: %v", err)
		return cards.Deck{}, http.StatusInternalServerError, "lỗi máy chủ"
	}
}
