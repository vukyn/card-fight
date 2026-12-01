package cards

import (
	"os"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"gopkg.in/yaml.v3"
)

// The first Lạc Hồng wave (CRD-015, five cards) and the DEF-mod four (EFX-059, nos 6-9): MYT cards in file order, Phe Lạc Hồng,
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
		"coconut_boy":         {2, 0, 4, "common", "Draw 1 card.", ""},
		"mai_an_tiem":         {3, 1, 3, "common", "If it did not attack this turn, draw 1 card.", ""},
		"square_rice_cake":    {4, 0, 0, "common", "Heal 3 HP, draw 1 card. Use only while you are below full HP.", engine.CardTypeSpell},
		"hung_kings_offering": {5, 0, 0, "rare", "Draw 1 card. If Hung King XVIII is on your field, heal 3 HP and draw 1 more card.", engine.CardTypeSpell},
		"lac_lord":            {34, 2, 3, "common", "+1 ATK for each token on your field.", ""},
		"bo_chinh":            {35, 1, 2, "common", "Your tokens get +1 ATK.", ""},
		"lang_lieu":           {43, 2, 3, "common", "Add 1 Square Rice Cake to your hand. It vanishes when it leaves your hand.", ""},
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

	_, _, tokens, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	for id, w := range map[string][3]any{
		"egg_sac_token":        {"Hundred-Egg Sac", 0, 3},
		"lac_viet_child_token": {"Lac Viet Child", 1, 1},
		"pearl_token":          {"Pearl", 0, 2},
	} {
		tk, ok := tokens[id]
		if !ok || tk.Name != w[0] || tk.ATK != w[1] || tk.DEF != w[2] || len(tk.Printings) == 0 || tk.Printings[0].Style != "normal" {
			t.Errorf("token %s = %+v (found %v)", id, tk, ok)
		}
		if _, inPool := pool[id]; inPool {
			t.Errorf("token %s is in the pool", id)
		}
	}

	raw, err := os.ReadFile("../../data/cards/myt.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var file cardFileYAML
	if err := yaml.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	// The Lạc Hồng cards in file order: nos 1-10, then 34 (lac_lord) and 35 (bo_chinh), the two Trên sân
	// cards of EFX-056 numbered after the Tây Du wave, then 39-41 (EFX-062: Nỏ Thần, Thần Kim Quy,
	// An Dương Vương), 43 (EFX-065: Lang Liêu), 48 (RUL-019: Lạc Long Quân), 49-53 (RUL-020: Thủy Tinh, Sơn Tinh,
	// Sóng Thần, Văn Lang, Lạc Hầu), 54 (RUL-022: Cây Tre Trăm Đốt), 55, 56, 58 (EFX-058: Kinh Dương Vương, Cao Lỗ, Vua Hùng Thứ 18), 59 (RUL-021: Trọng Thủy), 60 (EFX-066: Đền Hùng), 61-65 (EFX-061: three wedding gifts, Ngựa Sắt, Mị Nương), 66 (EFX-063: Mị Châu).
	wantNos := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 34, 35, 39, 40, 41, 43, 48, 49, 50, 51, 52, 53, 54, 55, 56, 58, 59, 60, 61, 62, 63, 64, 65, 66, 68, 69}
	var gotNos []int
	for _, c := range file.Cards {
		if c.Faction == "lac_hong" {
			gotNos = append(gotNos, c.No)
		}
	}
	if !slices.Equal(gotNos, wantNos) {
		t.Errorf("lac_hong card nos %v, want %v", gotNos, wantNos)
	}
}
