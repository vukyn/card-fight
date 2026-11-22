package engine

// maxEffectDraw caps one Draw call so a script cannot loop the deck.
const maxEffectDraw = 5

// EffectAPI is what an effect may do to the game. Every call goes through the
// engine, so an effect cannot bypass the rules or touch hidden state.
type EffectAPI interface {
	// Draw draws up to n cards for p, stops on an empty deck, never loses the
	// game, and returns how many were drawn.
	Draw(p PlayerID, n int) int
}

// Effects runs card effects. The engine logs an effect event and calls a hook only for
// a card the runner handles, so a card without an effect leaves no trace in the log.
type Effects interface {
	// Handles reports whether the card with this id has an effect.
	Handles(cardID string) bool
	OnDestroyed(api EffectAPI, owner PlayerID, card Card)
}

// Option configures a Game at New.
type Option func(*Game)

// WithEffects turns on card effects; without it no card has any.
func WithEffects(e Effects) Option { return func(g *Game) { g.effects = e } }

type effectAPI struct{ g *Game }

func (a effectAPI) Draw(p PlayerID, n int) int {
	if p < 0 || p > 1 {
		return 0
	}
	n = min(max(n, 0), maxEffectDraw)
	drawn := 0
	for ; drawn < n; drawn++ {
		if !a.g.draw(p) {
			break
		}
	}
	return drawn
}
