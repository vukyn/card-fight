package server

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"

	"github.com/vukyn/card-fight/internal/cards"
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
		Slots    []shop.Slot                  `json:"slots"`
		Printing map[string]int               `json:"printing"`
		Cards    map[string][]shop.CardChoice `json:"cards"`
	}
	out := []item{}
	if s.cfg.Packs != nil {
		for _, p := range s.cfg.Packs.Packs() {
			it := item{ID: p.ID, Name: p.Name, Series: cards.Series{Code: p.Series, Name: p.SeriesName},
				Size: p.Size, Slots: p.Slots, Printing: p.Printing, Cards: s.cfg.Packs.Cards(p.ID)}
			if p.Image != "" {
				it.Image = imageURLPrefix + url.PathEscape(p.Image)
			}
			out = append(out, it)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// handleOpenPack rolls one pack and answers in reveal order. It has no other
// effect: nothing is stored and the match seed is never read. The body is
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
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cards": shop.RevealOrder(pulls)})
}
