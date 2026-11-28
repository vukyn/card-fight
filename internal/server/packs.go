package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/collection"
	"github.com/vukyn/card-fight/internal/shop"
)

// handlePacks lists every pack with the tables the roll uses, so the odds a
// player reads are the odds rolled.
func (s *Server) handlePacks(w http.ResponseWriter, r *http.Request) {
	type item struct {
		ID       string                       `json:"id"`
		Name     string                       `json:"name"`
		Series   cards.Series                 `json:"series"`
		Size     int                          `json:"size"`
		Image    string                       `json:"image,omitempty"`
		Price    int                          `json:"price"`
		Slots    []shop.Slot                  `json:"slots"`
		Printing map[string]int               `json:"printing"`
		Cards    map[string][]shop.CardChoice `json:"cards"`
		// ComingSoon: on the shelf, not for sale yet (CRD-006); opening it answers 409.
		ComingSoon bool `json:"coming_soon,omitempty"`
	}
	out := []item{}
	if s.cfg.Packs != nil {
		for _, p := range s.cfg.Packs.Packs() {
			it := item{ID: p.ID, Name: p.Name, Series: cards.Series{Code: p.Series, Name: p.SeriesName},
				Size: p.Size, Price: p.Price, Slots: p.Slots, Printing: p.Printing, Cards: s.cfg.Packs.Cards(p.ID),
				ComingSoon: p.ComingSoon}
			if it.Cards == nil {
				it.Cards = map[string][]shop.CardChoice{}
			}
			if p.Image != "" {
				it.Image = imageURLPrefix + url.PathEscape(p.Image)
			}
			out = append(out, it)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// handleOpenPack rolls one pack and answers in reveal order. With a collection
// wired it also charges the pack price and saves the pulls to the session's
// account in one transaction (402 when the balance is short, the roll
// discarded); the match seed is never read. The body is
// ignored beyond being valid JSON, but the JSON content-type guard and body cap
// match POST /api/matches.
func (s *Server) handleOpenPack(w http.ResponseWriter, r *http.Request) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "content-type must be application/json"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCreateBody)
	var ignored json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&ignored); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "body too large"})
			return
		}
		if !errors.Is(err, io.EOF) { // an empty body is fine
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
			return
		}
	}
	if s.cfg.Packs == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown pack"})
		return
	}
	s.packMu.Lock()
	pulls, err := s.cfg.Packs.Open(r.PathValue("id"), s.packRng)
	s.packMu.Unlock()
	if errors.Is(err, shop.ErrUnknownPack) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown pack"})
		return
	}
	if errors.Is(err, shop.ErrComingSoon) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Gói sắp ra mắt"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	price := 0
	for _, p := range s.cfg.Packs.Packs() {
		if p.ID == r.PathValue("id") {
			price = p.Price
		}
	}
	answer := map[string]any{"cards": shop.RevealOrder(pulls)}
	if s.cfg.Collection != nil {
		user, ok := userFrom(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Chưa đăng nhập"})
			return
		}
		balance, err := s.cfg.Collection.Buy(r.Context(), user.ID, price, pulls)
		if errors.Is(err, collection.ErrInsufficientFunds) {
			writeJSON(w, http.StatusPaymentRequired, map[string]string{"error": "Không đủ tiền để mở gói"})
			return
		}
		if err != nil {
			log.Printf("server: save pack: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "không lưu được gói"})
			return
		}
		answer["balance"] = balance
	}
	writeJSON(w, http.StatusOK, answer)
}

// handleCollection answers the session user's wallet balance and owned cards.
func (s *Server) handleCollection(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Chưa đăng nhập"})
		return
	}
	balance, err := s.cfg.Collection.Balance(r.Context(), user.ID)
	if err == nil {
		var entries []collection.Entry
		if entries, err = s.cfg.Collection.List(r.Context(), user.ID); err == nil {
			writeJSON(w, http.StatusOK, map[string]any{"balance": balance, "cards": entries})
			return
		}
	}
	log.Printf("server: read collection: %v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "không đọc được bộ sưu tập"})
}
