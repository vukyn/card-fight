package cards

import "github.com/vukyn/card-fight/internal/engine"

// LiveTags returns every card tag in display order, with both labels (the UI picks by language).
func LiveTags() []engine.Tag {
	return append([]engine.Tag(nil), engine.Tags...)
}
