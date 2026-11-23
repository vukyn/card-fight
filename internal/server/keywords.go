package server

import (
	"net/http"

	"github.com/vukyn/card-fight/internal/cards"
)

// handleKeywords lists the live effect keywords for the UI.
func (s *Server) handleKeywords(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, cards.LiveKeywords())
}
