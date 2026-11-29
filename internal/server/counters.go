package server

import (
	"net/http"

	"github.com/vukyn/card-fight/internal/engine"
)

// counterKindInfo is one counter kind as the UI receives it.
type counterKindInfo struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	LabelEN string `json:"label_en"`
}

// handleCounters lists the counter kinds, in the order views show them, for the UI.
func (s *Server) handleCounters(w http.ResponseWriter, r *http.Request) {
	out := make([]counterKindInfo, 0, len(engine.CounterKinds))
	for _, kind := range engine.CounterKinds {
		out = append(out, counterKindInfo{ID: kind.ID, Label: kind.Label, LabelEN: kind.LabelEN})
	}
	writeJSON(w, http.StatusOK, out)
}
