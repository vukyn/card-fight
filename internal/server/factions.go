package server

import (
	"net/http"

	"github.com/vukyn/card-fight/internal/cards"
)

// handleFactions lists the factions for the UI.
func (s *Server) handleFactions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, cards.LiveFactions())
}
