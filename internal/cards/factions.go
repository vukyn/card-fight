package cards

import "github.com/vukyn/card-fight/internal/engine"

// FactionInfo is one faction as the UI receives it.
type FactionInfo struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	LabelEN string `json:"label_en"`
	Color   string `json:"color"` // theme token name
}

// LiveFactions returns every faction in display order, with its theme colour token.
func LiveFactions() []FactionInfo {
	out := make([]FactionInfo, 0, len(engine.Factions))
	for _, f := range engine.Factions {
		out = append(out, FactionInfo{ID: f.ID, Label: f.Label, LabelEN: f.LabelEN, Color: "faction." + f.ID})
	}
	return out
}
