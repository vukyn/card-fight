package cards

import "testing"

func TestKeywordsOrderAndLive(t *testing.T) {
	want := []string{"destroyed", "graveyard", "sacrifice", "blood", "self_destruct"}
	got := Keywords()
	if len(got) != len(want) {
		t.Fatalf("len = %d", len(got))
	}
	for i, k := range got {
		if k.ID != want[i] {
			t.Errorf("keyword %d = %q, want %q", i, k.ID, want[i])
		}
		if k.Live != (i < 2) {
			t.Errorf("%s live = %v", k.ID, k.Live)
		}
	}
	live := LiveKeywords()
	if len(live) != 2 || live[0].ID != "destroyed" || live[1].ID != "graveyard" {
		t.Fatalf("live = %v", live)
	}
}
