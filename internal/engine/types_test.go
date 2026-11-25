package engine

import "testing"

func TestHasTrigger(t *testing.T) {
	none := Card{ID: "plain"}
	if none.HasTrigger("kill") || none.HasTrigger("") {
		t.Fatal("a card with no effects has no trigger")
	}
	multi := Card{ID: "multi", Effects: []Effect{{Trigger: "destroyed", Text: "a."}, {Trigger: "kill", Text: "b."}}}
	for trigger, want := range map[string]bool{"destroyed": true, "kill": true, "graveyard": false, "": false} {
		if got := multi.HasTrigger(trigger); got != want {
			t.Errorf("HasTrigger(%q) = %v, want %v", trigger, got, want)
		}
	}
}
