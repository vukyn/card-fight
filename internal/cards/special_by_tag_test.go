package cards

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-093: special_by_tag beside no_special_summon.

func TestSpecialByTagLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, monsterWith("    no_special_summon: true\n    special_by_tag: oath\n")))
	if err != nil {
		t.Fatal(err)
	}
	if c := pool["x"]; c.SpecialByTag != "oath" || !c.NoSpecialSummon {
		t.Fatalf("card %+v", c)
	}
	pool, _, _, err = LoadPool(tokenDir(t, monsterWith("    no_special_summon: true\n")))
	if err != nil || pool["x"].SpecialByTag != "" {
		t.Fatalf("default: err %v card %+v", err, pool["x"])
	}
}

func TestSpecialByTagValidated(t *testing.T) {
	const key = "special_by_tag: oath\n"
	wantLoadError(t, "without no_special_summon", monsterWith("    "+key), "special_by_tag needs no_special_summon")
	wantLoadError(t, "unknown tag", monsterWith("    no_special_summon: true\n    special_by_tag: nope\n"), `special_by_tag "nope" is not a known tag`)
	wantLoadError(t, "with summon_to", monsterWith("    no_special_summon: true\n    summon_to: opponent\n    "+key), "special_by_tag cannot go with summon_to")
	wantLoadError(t, "with summon_by_tag", monsterWith("    no_special_summon: true\n    summon_by_tag: offering\n    "+key), "special_by_tag cannot go with summon_to")
	wantLoadError(t, "on an instant", spellCard("    "+key), "cannot have special_by_tag")
	wantLoadError(t, "on a trap", trapCard("    "+key), "cannot have special_by_tag")
}

func TestFactionDocLineForSpecialByTag(t *testing.T) {
	cell := factionDocEffectCell(engine.Card{ID: "x", Name: "X", NoSpecialSummon: true, SpecialByTag: "oath"}, CardMeta{})
	if want := "Chỉ Triệu hồi thường, hoặc Triệu hồi ĐB bằng lá Lời thề."; !strings.Contains(cell, want) {
		t.Errorf("cell %q lacks %q", cell, want)
	}
	if strings.Contains(cell, "Chỉ Triệu hồi thường.") {
		t.Errorf("cell %q still has the plain line", cell)
	}
}
