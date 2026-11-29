package cards

import (
	"os"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"gopkg.in/yaml.v3"
)

// The first Lạc Hồng wave (CRD-015): five MYT cards, numbered 1-5 in file order, Phe Lạc Hồng,
// with the stats, rarities and texts the owner approved for CRD-010 on 2026-11-29.
func TestLacHongWaveData(t *testing.T) {
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	type want struct {
		no, atk, def int
		rarity, text string
		kind         string
	}
	cases := map[string]want{
		"lac_viet_warrior":    {1, 4, 2, "common", "", ""},
		"coconut_boy":         {2, 0, 4, "common", "Rút 1 lá.", ""},
		"mai_an_tiem":         {3, 1, 3, "common", "Nếu quái này không tấn công lượt này, rút 1 lá.", ""},
		"square_rice_cake":    {4, 0, 0, "common", "Hồi 3 HP, rút 1 lá. Chỉ dùng khi chưa đầy máu.", engine.CardTypeSpell},
		"hung_kings_offering": {5, 0, 0, "rare", "Rút 1 lá. Nếu Hung King XVIII ở trên sân của bạn, hồi 3 HP và rút thêm 1 lá.", engine.CardTypeSpell},
	}
	for id, w := range cases {
		c, m := pool[id], meta[id]
		if m.Series.Code != "MYT" || m.No != w.no || m.Rarity != w.rarity || c.Faction != "lac_hong" || c.ATK != w.atk || c.DEF != w.def || c.Type != w.kind {
			t.Errorf("%s: card %+v meta %+v", id, c, m)
		}
		if w.text != "" && (len(c.Effects) != 1 || c.Effects[0].Text != w.text) {
			t.Errorf("%s effects %+v", id, c.Effects)
		}
	}
	if p := pool["lac_viet_warrior"].Cost.Presence; p == nil || p.Faction != "lac_hong" {
		t.Errorf("Lac Viet Warrior presence %+v", p)
	}

	raw, err := os.ReadFile("../../data/cards/myt.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var file cardFileYAML
	if err := yaml.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	for i, c := range file.Cards {
		if c.No != i+1 {
			t.Errorf("myt card %d (%s) no %d, want %d", i, c.ID, c.No, i+1)
		}
	}
}
