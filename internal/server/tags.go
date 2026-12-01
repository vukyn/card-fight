package server

import (
	"net/http"

	"github.com/vukyn/card-fight/internal/cards"
)

// handleTags lists the card tags (EFX-058) for the UI.
func (s *Server) handleTags(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, cards.LiveTags())
}
