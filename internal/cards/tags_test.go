package cards

import (
	"slices"
	"strings"
	"testing"
)

func TestTagsLoaded(t *testing.T) {
	yml := strings.Replace(slimeYAML, "    rarity: common\n", "    rarity: common\n    tags: [offering]\n", 1)
	pool, _, err := poolFrom(t, yml)
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["slime"].Tags; !slices.Equal(got, []string{"offering"}) {
		t.Fatalf("tags %v", got)
	}
}

func TestTagsUnknownRejected(t *testing.T) {
	yml := strings.Replace(slimeYAML, "    rarity: common\n", "    rarity: common\n    tags: [feast]\n", 1)
	_, _, err := poolFrom(t, yml)
	wantErr(t, err, "a.yaml", "slime", "tag", "feast")
}

func TestTagsDuplicateRejected(t *testing.T) {
	yml := strings.Replace(slimeYAML, "    rarity: common\n", "    rarity: common\n    tags: [offering, offering]\n", 1)
	_, _, err := poolFrom(t, yml)
	wantErr(t, err, "a.yaml", "slime", "offering", "twice")
}

func TestTokenTagsRejected(t *testing.T) {
	yml := strings.Replace(slimeTokenYAML, "    def: 1\n", "    def: 1\n    tags: [offering]\n", 1)
	_, _, _, err := LoadPool(tokenDir(t, slimeYAML+yml))
	wantErr(t, err, "a.yaml", "tags")
}

func TestShippedOfferingCards(t *testing.T) {
	pool, _, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"hung_kings_offering", "square_rice_cake"} {
		if !slices.Equal(pool[id].Tags, []string{"offering"}) {
			t.Errorf("%s tags %v", id, pool[id].Tags)
		}
	}
}

func TestLiveTags(t *testing.T) {
	got := LiveTags()
	// EFX-076 adds Cự Thú (River Serpent), EFX-093 Lời thề (Oath of Two Blades).
	if len(got) != 3 || got[2].ID != "oath" || got[2].Label != "Lời thề" || got[2].LabelEN != "Oath" || got[0].ID != "offering" || got[0].Label != "Lễ vật" || got[0].LabelEN != "Offering" ||
		got[1].ID != "kaiju" || got[1].Label != "Cự Thú" || got[1].LabelEN != "Kaiju" {
		t.Fatalf("got %+v", got)
	}
}
