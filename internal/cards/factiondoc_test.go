package cards

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

func TestFactionDocsUpToDate(t *testing.T) {
	docs, err := LoadFactionDocs(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range docs {
		existing, err := os.ReadFile(filepath.Join("..", "..", "docs", "factions", doc.File))
		if err != nil {
			t.Errorf("docs/factions/%s is stale: run make faction-docs (%v)", doc.File, err)
			continue
		}
		if block, ok := FactionDocBlock(existing); !ok || block != doc.Block {
			t.Errorf("docs/factions/%s is stale: run make faction-docs", doc.File)
		}
	}
}

func TestUpdateFactionDocReplaces(t *testing.T) {
	doc := FactionDoc{Title: "Phe X", Block: FactionDocBegin + "\nnew\n" + FactionDocEnd}
	existing := "# Phe X\n\nintro\n\n" + FactionDocBegin + "\nold\n" + FactionDocEnd + "\n\n## Planned\nkeep\n"
	got := string(UpdateFactionDoc([]byte(existing), doc))
	want := "# Phe X\n\nintro\n\n" + doc.Block + "\n\n## Planned\nkeep\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if again := string(UpdateFactionDoc([]byte(got), doc)); again != got {
		t.Fatal("not idempotent")
	}
}

func TestUpdateFactionDocInsertsAfterTitle(t *testing.T) {
	doc := FactionDoc{Title: "Phe X", Block: FactionDocBegin + "\nnew\n" + FactionDocEnd}
	got := string(UpdateFactionDoc([]byte("# Phe X\n\nhand written\n"), doc))
	want := "# Phe X\n\n" + doc.Block + "\n\nhand written\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if again := string(UpdateFactionDoc([]byte(got), doc)); again != got {
		t.Fatal("not idempotent")
	}
}

func TestUpdateFactionDocCreates(t *testing.T) {
	doc := FactionDoc{Title: "Phe X", Block: FactionDocBegin + "\nnew\n" + FactionDocEnd}
	got := string(UpdateFactionDoc(nil, doc))
	if got != "# Phe X\n\n"+doc.Block+"\n" {
		t.Fatalf("got %q", got)
	}
}

func TestRenderFactionDocCase(t *testing.T) {
	pool := map[string]engine.Card{
		"a_card": {
			ID: "a_card", Name: "Alpha", Faction: "dragon", ATK: 3, DEF: 3, Taunt: true, Undying: 2,
			Cost:         engine.Cost{Sacrifice: 1, SacrificeMatch: &engine.Presence{Faction: "goblin"}, HP: 2},
			SelfDestruct: []string{"after_attack"},
			Effects:      []engine.Effect{{Trigger: "destroyed", Text: "Summon Beta | now."}},
		},
		"b_spell": {ID: "b_spell", Name: "Beta", Faction: "dragon", Type: engine.CardTypeSpell, Spell: engine.SpellEquip, Text: "Plain text."},
	}
	series := Series{Code: "TST", Name: "Test"}
	meta := map[string]CardMeta{
		"a_card":  {NameVI: "Một", Series: series, No: 2, Rarity: "rare"},
		"b_spell": {NameVI: "Hai", Series: series, No: 1, Rarity: "common"},
	}
	docs := RenderFactionDocs(pool, meta)
	if len(docs) != len(engine.Factions)+1 || docs[0].File != "dragon.md" || docs[len(docs)-1].File != SharedDocFile {
		t.Fatalf("unexpected docs %v", docs)
	}
	block := docs[0].Block
	for _, want := range []string{
		"### TST · Test",
		"| 1 | Beta / Hai (`b_spell`) | equip spell · common | Plain text. |",
		`| 2 | Alpha / Một (` + "`a_card`" + `) | monster · rare · 3/3 · Hiến tế (1 Phe Goblin), Trả máu 2 | Khiêu khích. Bất tử 2. Tự huỷ (sau khi đánh). Bị phá: Summon Beta \| now. |`,
		"2 cards · by rarity: common 1, rare 1 · by kind: monster 1, spell 1",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("block lacks %q:\n%s", want, block)
		}
	}
	if strings.Index(block, "Beta / Hai") > strings.Index(block, "Alpha / Một") {
		t.Error("rows not sorted by no")
	}
}

// TestFactionDocEnvironmentATKLine: an environment whose rules are an effect still lists its ATK bonus
// in the shipped-cards table (CRD-016), with the faction label or "mọi quái".
func TestFactionDocEnvironmentATKLine(t *testing.T) {
	effects := []engine.Effect{{Trigger: engine.TriggerPerTurn, Text: "làm gì đó."}}
	faction := engine.Card{Type: engine.CardTypeSpell, Spell: engine.SpellEnvironment, Environment: engine.EnvStats{ATK: 1, Faction: "tay_du"}, Text: "x", Effects: effects}
	got := factionDocEffectCell(faction, CardMeta{})
	if !strings.HasPrefix(got, "+1 ATK cho quái Phe Tây Du. ") || !strings.Contains(got, "làm gì đó.") {
		t.Fatalf("faction env cell = %q", got)
	}
	any := engine.Card{Type: engine.CardTypeSpell, Spell: engine.SpellEnvironment, Environment: engine.EnvStats{ATK: 2}, Text: "x", Effects: effects}
	if got := factionDocEffectCell(any, CardMeta{}); !strings.HasPrefix(got, "+2 ATK cho mọi quái. ") {
		t.Fatalf("any env cell = %q", got)
	}
	plain := engine.Card{Type: engine.CardTypeSpell, Spell: engine.SpellEnvironment, Environment: engine.EnvStats{ATK: 1}, Text: "Mọi quái +1 ATK."}
	if got := factionDocEffectCell(plain, CardMeta{}); got != "Mọi quái +1 ATK." {
		t.Fatalf("text-only env cell = %q", got)
	}
}

// TestFactionDocEnvironmentDEFLine: a DEF bonus (EFX-066) is listed the same way, beside ATK.
func TestFactionDocEnvironmentDEFLine(t *testing.T) {
	effects := []engine.Effect{{Trigger: engine.TriggerPerTurn, Text: "làm gì đó."}}
	def := engine.Card{Type: engine.CardTypeSpell, Spell: engine.SpellEnvironment, Environment: engine.EnvStats{DEF: 1, Faction: "lac_hong"}, Text: "x", Effects: effects}
	if got := factionDocEffectCell(def, CardMeta{}); !strings.HasPrefix(got, "+1 DEF cho quái Phe Lạc Hồng. ") {
		t.Fatalf("def env cell = %q", got)
	}
	both := engine.Card{Type: engine.CardTypeSpell, Spell: engine.SpellEnvironment, Environment: engine.EnvStats{ATK: 2, DEF: 1}, Text: "x", Effects: effects}
	if got := factionDocEffectCell(both, CardMeta{}); !strings.HasPrefix(got, "+2 ATK, +1 DEF cho mọi quái. ") {
		t.Fatalf("both env cell = %q", got)
	}
	// CRD-011: the stance and own-side filters are named, in the UI's order.
	castle := engine.Card{Type: engine.CardTypeSpell, Spell: engine.SpellEnvironment, Environment: engine.EnvStats{DEF: 2, Stance: engine.StanceDefense, OwnOnly: true}, Text: "x", Effects: effects}
	if got := factionDocEffectCell(castle, CardMeta{}); !strings.HasPrefix(got, "+2 DEF cho quái Phòng thủ của bạn. ") {
		t.Fatalf("castle env cell = %q", got)
	}
	banner := engine.Card{Type: engine.CardTypeSpell, Spell: engine.SpellEnvironment, Environment: engine.EnvStats{ATK: 1, Stance: engine.StanceAttack, Faction: "lac_hong"}, Text: "x", Effects: effects}
	if got := factionDocEffectCell(banner, CardMeta{}); !strings.HasPrefix(got, "+1 ATK cho quái Tấn công Phe Lạc Hồng. ") {
		t.Fatalf("banner env cell = %q", got)
	}
}

// TestFactionDocCostSacrificeWeight: a card-level sacrifice weight (RUL-019) reads after the count.
func TestFactionDocCostSacrificeWeight(t *testing.T) {
	for _, c := range []struct {
		match engine.Presence
		want  string
	}{
		{engine.Presence{Faction: "lac_hong"}, "Hiến tế 2 (quái Phe Lạc Hồng tính 2)"},
		{engine.Presence{Name: "X"}, `Hiến tế 2 (quái "X" tính 2)`},
		{engine.Presence{Contains: "X"}, `Hiến tế 2 (quái tên có "X" tính 2)`},
	} {
		cost := engine.Cost{Sacrifice: 2, SacrificeWeight: &engine.MatchWeight{Match: c.match, Weight: 2}}
		if got := factionDocCost(cost); got != c.want {
			t.Errorf("cost %+v = %q, want %q", c.match, got, c.want)
		}
	}
}

// TestFactionDocSummonOpp (RUL-031): summon_opp and special_only print as rule lines.
func TestFactionDocSummonOpp(t *testing.T) {
	c := engine.Card{ID: "serpent", Name: "Serpent", ATK: 5, DEF: 6, SummonOpp: &engine.SummonOpp{Sacrifice: 2}, SpecialOnly: true}
	got := factionDocEffectCell(c, CardMeta{})
	for _, want := range []string{"Chỉ Triệu hồi ĐB.", "Triệu hồi ĐB từ tay lên sân đối thủ (đối thủ điều khiển) bằng cách hiến tế 2 quái của đối thủ."} {
		if !strings.Contains(got, want) {
			t.Errorf("cell %q missing %q", got, want)
		}
	}
}

// TestFactionDocKaiju (EFX-076): tag_limit and summon_free print as rule lines.
func TestFactionDocKaiju(t *testing.T) {
	c := engine.Card{ID: "serpent", Name: "Serpent", ATK: 5, DEF: 6, Tags: []string{"kaiju"}, TagLimit: "kaiju", SummonFree: &engine.SummonFree{OppTag: "kaiju"}}
	got := factionDocEffectCell(c, CardMeta{})
	for _, want := range []string{"Mỗi sân chỉ 1 quái Cự Thú.", "Nếu sân đối thủ có quái Cự Thú: có thể Triệu hồi ĐB lá này từ tay lên sân bạn, không tốn gì."} {
		if !strings.Contains(got, want) {
			t.Errorf("cell %q missing %q", got, want)
		}
	}
}
