package cards

import (
	"strings"
	"testing"
)

// EFX-072: attack_needs (monsters only) parses like Hiện diện.
func TestAttackNeedsParsed(t *testing.T) {
	yml := spellHeader + monsterBody + "    attack_needs: {name: Prince Charming}\n"
	pool, _, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	if n := pool["x"].AttackNeeds; n == nil || n.Name != "Prince Charming" {
		t.Fatalf("attack_needs %+v", n)
	}
	yml = spellHeader + monsterBody + "    attack_needs: {faction: forest}\n"
	if pool, _, _, err = LoadPool(tokenDir(t, yml)); err != nil || pool["x"].AttackNeeds.Faction != "forest" {
		t.Fatalf("faction: %v %+v", err, pool["x"].AttackNeeds)
	}
}

func TestAttackNeedsInvalid(t *testing.T) {
	for name, yml := range map[string]string{
		"two keys":    spellHeader + monsterBody + "    attack_needs: {name: A, contains: B}\n",
		"empty":       spellHeader + monsterBody + "    attack_needs: {}\n",
		"bad faction": spellHeader + monsterBody + "    attack_needs: {faction: nope}\n",
		"on a spell":  spellCard("    attack_needs: {name: A}\n"),
		"on a trap":   trapCard("    attack_needs: {name: A}\n"),
	} {
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil || !strings.Contains(err.Error(), `"x"`) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}
