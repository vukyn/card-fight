package engine

import (
	"errors"
	"testing"
)

// EFX-087: DiscardHand empties either seat's hand into its graveyard, one public discard event per card;
// a created card vanishes; only in on_cast.
func TestDiscardHand(t *testing.T) {
	g := setup(t)
	a := Card{ID: "a", Name: "A"}
	b := Card{ID: "b", Name: "B"}
	made := Card{ID: "cake", Name: "Cake", Created: true}
	g.hands[0] = []Card{a, b}
	g.hands[1] = []Card{b, made}
	api := effectAPI{g: g, hook: hookCast, owner: 0, slot: -1, trigger: TriggerCast}
	start := len(g.log)
	n, err := api.DiscardHand(1)
	if err != nil || n != 2 || len(g.hands[1]) != 0 {
		t.Fatalf("opponent: n %d err %v hand %v", n, err, g.hands[1])
	}
	if len(g.discard[1]) != 1 || g.discard[1][0].ID != "b" {
		t.Fatalf("opponent graveyard %v, want b only (the created card vanishes)", g.discard[1])
	}
	discards := 0
	for _, e := range g.log[start:] {
		if e.Type == EvDiscard && e.Player == 1 {
			discards++
		}
	}
	if discards != 2 {
		t.Fatalf("%d discard events, want 2", discards)
	}
	if n, err := api.DiscardHand(0); err != nil || n != 2 || len(g.hands[0]) != 0 || len(g.discard[0]) != 2 {
		t.Fatalf("own: n %d err %v hand %v graveyard %v", n, err, g.hands[0], g.discard[0])
	}
	if n, err := api.DiscardHand(0); err != nil || n != 0 {
		t.Fatalf("empty hand: n %d err %v", n, err)
	}

	g.hands[1] = []Card{a}
	bad := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	if _, err := bad.DiscardHand(1); !errors.Is(err, ErrBadDiscardHand) || len(g.hands[1]) != 1 {
		t.Fatalf("on_choice: err %v hand %v, want refused", err, g.hands[1])
	}
	if _, err := api.DiscardHand(2); !errors.Is(err, ErrBadDiscardHand) {
		t.Fatalf("bad player: err %v", err)
	}
}
