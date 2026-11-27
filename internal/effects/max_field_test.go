package effects

import (
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

// TestMaxFieldEveryHook: ctx.max_field() is read-only and public, so every hook (the gate and
// on_field included) reads the API's answer, a non-default value as well as the default.
func TestMaxFieldEveryHook(t *testing.T) {
	for _, slots := range []int{3, 5} {
		for name, tc := range map[string]struct {
			src     string
			trigger string
			run     func(t *testing.T, r *Runner, api *recAPI)
		}{
			"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) return ctx.max_field() == " + string(rune('0'+slots)) + " end\n", cards.TriggerPerTurn,
				func(t *testing.T, r *Runner, api *recAPI) {
					if !r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn)) {
						t.Error("can_activate did not see the field size")
					}
				}},
			"on_field": {"function on_field(ctx) return ctx.max_field() end\n", cards.TriggerOnField,
				func(t *testing.T, r *Runner, api *recAPI) {
					if b := r.OnField(api, 0, probeAs(cards.TriggerOnField)); b.Self != slots {
						t.Errorf("on_field saw bonus %+v, want %d", b, slots)
					}
				}},
			"on_destroyed": {"function on_destroyed(ctx) ctx.draw(ctx.owner, ctx.max_field()) end\n", cards.TriggerDestroyed,
				func(t *testing.T, r *Runner, api *recAPI) {
					r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
					if len(api.calls) != 1 || api.calls[0][1] != slots {
						t.Errorf("draw calls %v, want one of %d", api.calls, slots)
					}
				}},
		} {
			t.Run(name, func(t *testing.T) {
				r, l := loadTriggers(t, tc.src, tc.trigger)
				tc.run(t, r, &recAPI{maxField: slots})
				if l.text() != "" {
					t.Fatalf("log %q", l.text())
				}
			})
		}
	}
}
