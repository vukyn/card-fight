package effects

import (
	"strings"
	"testing"
)

// TestOfferDeciderOpponent (EFX-081, v67): ctx.offer{ decider = "opponent" } queues a public step
// the opponent of the card's owner answers; "owner" is the default; anything else, and a private
// opponent step, is a script error with no offer.
func TestOfferDeciderOpponent(t *testing.T) {
	api := &recAPI{}
	if log := runHook(t, "on_destroyed", `ctx.offer{ step = "pick", decider = "opponent" }`, api); log != "" {
		t.Fatalf("log %q", log)
	}
	if len(api.offered) != 1 || api.offered[0] != (offerRec{step: "pick", opponent: true}) {
		t.Fatalf("offered %+v", api.offered)
	}
	api = &recAPI{}
	runHook(t, "on_choice", `ctx.offer{ decider = "owner" }`, api)
	if len(api.offered) != 1 || api.offered[0] != (offerRec{}) {
		t.Fatalf("owner offered %+v", api.offered)
	}
	for _, body := range []string{
		`ctx.offer{ decider = "them" }`,
		`ctx.offer{ decider = 1 }`,
		`ctx.offer{ decider = "opponent", private = true }`,
	} {
		t.Run(body, func(t *testing.T) {
			api := &recAPI{}
			if log := runHook(t, "on_destroyed", body, api); !strings.Contains(log, "offer") || len(api.offered) != 0 {
				t.Fatalf("log %q offered %+v, want a script error and no offer", log, api.offered)
			}
		})
	}
}
