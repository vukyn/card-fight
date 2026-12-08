package effects

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	lua "github.com/yuin/gopher-lua"
)

// EFX-091: damage in an ally_battle_destroyed trap result (Lua API v66); Backfire (MYT 111).

func TestBattleDestroyResultDamage(t *testing.T) {
	L := lua.NewState()
	defer L.Close()
	tbl := func(kv map[string]lua.LValue) *lua.LTable {
		t := L.NewTable()
		for k, v := range kv {
			t.RawSetString(k, v)
		}
		return t
	}
	if res, err := battleDestroyResult(tbl(map[string]lua.LValue{"damage": lua.LNumber(3)})); err != nil || res.Damage != 3 || res.DestroyKiller {
		t.Fatalf("damage 3: %+v %v", res, err)
	}
	if res, err := battleDestroyResult(tbl(map[string]lua.LValue{"damage": lua.LNumber(2), "destroy": lua.LString("killer")})); err != nil || res.Damage != 2 || !res.DestroyKiller {
		t.Fatalf("both: %+v %v", res, err)
	}
	for _, bad := range []lua.LValue{lua.LNumber(0), lua.LNumber(10), lua.LNumber(1.5), lua.LString("3")} {
		if _, err := battleDestroyResult(tbl(map[string]lua.LValue{"damage": bad})); err == nil || !strings.Contains(err.Error(), "damage = 1..9") {
			t.Fatalf("damage %v: err %v", bad, err)
		}
	}
}

func TestBackfireData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["backfire"], meta["backfire"]
	if c.Name != "Backfire" || m.NameVI != "Phản Hoả" || m.Series.Code != "MYT" || m.No != 112 || m.Rarity != "rare" || c.Faction != "" || !c.IsTrap() {
		t.Fatalf("identity %+v meta %+v", c, m)
	}
	want := []engine.Effect{{Trigger: cards.TriggerAllyBattleDestroyed, Text: "deal 3 damage to your opponent."}}
	if !slices.Equal(c.Effects, want) {
		t.Fatalf("effects %+v", c.Effects)
	}
	_, r := loadReal(t)
	if got := r.OnTriggerBattleDestroyed(&recAPI{}, 1, c, engine.BattleDestroyInfo{}); got.Damage != 3 || got.DestroyKiller {
		t.Fatalf("result %+v", got)
	}
}

func TestBackfireBurnsOnBattleDestroy(t *testing.T) {
	g := spellDuel(t, shipped(t, "squire"), shipped(t, "backfire", "sprout"))
	playHand(t, g, 0, "squire", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "backfire", "set:%d")
	playHand(t, g, 1, "sprout", "summon:%d:1:defense")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	hp := g.View(0).Me.HP
	mustApply(t, g, 0, "attack:0:1")
	d := g.View(1).Decision
	if d == nil || d.Trigger != cards.TriggerAllyBattleDestroyed || len(d.Options) != 2 || d.Options[0].Label != "Backfire" {
		t.Fatalf("no Backfire window: %+v", d)
	}
	mustApply(t, g, 1, "choose:"+d.Options[0].ID)
	if got := g.View(0).Me.HP; got != hp-3 {
		t.Fatalf("attacker's owner hp %d -> %d, want 3 damage", hp, got)
	}
}
