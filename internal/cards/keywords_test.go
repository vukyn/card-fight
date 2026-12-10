package cards

import (
	"slices"
	"strings"
	"testing"
)

func TestKeywordsOrderAndLive(t *testing.T) {
	want := []string{"destroyed", "graveyard", "presence", "sacrifice", "blood", "self_destruct", "taunt", "flying", "kill", "per_turn", "from_graveyard", "on_field", "special_summon", "normal_summon", "summoned", "turn_start", "opp_turn_start", "turn_end", "attack", "heal", "equip_destroyed", "equip_attached", "undying", "recall", "cast", "attacked", "opp_summon", "opp_effect", "opp_draw_effect", "ally_battle_destroyed", "ally_destroyed", "leave", "controller_turn_start", "from_hand", "opp_special_summon", "opp_third_summon", "follow_summon"}
	got := Keywords()
	if len(got) != len(want) {
		t.Fatalf("len = %d", len(got))
	}
	for i, k := range got {
		if k.ID != want[i] {
			t.Errorf("keyword %d = %q, want %q", i, k.ID, want[i])
		}
	}
}

func TestKeywordsAllLive(t *testing.T) {
	want := []string{"destroyed", "graveyard", "presence", "sacrifice", "blood", "self_destruct", "taunt", "flying", "kill", "per_turn", "from_graveyard", "on_field", "special_summon", "normal_summon", "summoned", "turn_start", "opp_turn_start", "turn_end", "attack", "heal", "equip_destroyed", "equip_attached", "undying", "recall", "cast", "attacked", "opp_summon", "opp_effect", "opp_draw_effect", "ally_battle_destroyed", "ally_destroyed", "leave", "controller_turn_start", "from_hand", "opp_special_summon", "opp_third_summon", "follow_summon"}
	live := LiveKeywords()
	if len(live) != len(want) {
		t.Fatalf("live = %v", live)
	}
	for i, k := range live {
		if k.ID != want[i] {
			t.Errorf("live %d = %q, want %q", i, k.ID, want[i])
		}
		if (k.ID == "self_destruct") != (len(k.Conditions) > 0) {
			t.Errorf("%s conditions = %v", k.ID, k.Conditions)
		}
	}
	wantConds := []Condition{
		{"after_attack", "sau khi đánh", "after attacking"},
		{"own_turn_end", "cuối lượt của mình", "at the end of your turn"},
		{"opponent_turn_end", "cuối lượt đối phương", "at the end of the opponent's turn"},
		{"hand_empty", "khi hết bài trên tay", "when your hand is empty"},
		{"targeted", "khi bị nhắm đến", "when targeted"},
	}
	pr := live[2]
	if pr.Label != "Hiện diện" || pr.Color != "keyword.presence" || len(pr.Conditions) != 0 ||
		pr.Explain != "Chỉ summon được lá này khi trên field của bạn có quái khớp điều kiện đã ghi (đúng tên, tên có chữ, hoặc cùng Phe; quái hoặc token, nhưng token không thuộc Phe nào). Quái đó không bị tiêu hao." {
		t.Errorf("presence = %+v", pr)
	}
	tk := live[6]
	if tk.Label != "Khiêu khích" || tk.Color != "keyword.taunt" || len(tk.Conditions) != 0 ||
		tk.Explain != "Khi quái này còn trên field, đối phương chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công." {
		t.Errorf("taunt = %+v", tk)
	}
	fl := live[7]
	if fl.ID != "flying" || fl.Label != "Bay" || fl.Color != "keyword.flying" || fl.InText || !fl.Live || len(fl.Conditions) != 0 ||
		fl.Explain != "Khi đối phương có quái trên field nhưng không có quái Khiêu khích, quái này được tấn công thẳng vào HP đối phương, bỏ qua các quái đó." {
		t.Errorf("flying = %+v", fl)
	}
	kk := live[8]
	if kk.Label != "Tiêu diệt" || kk.Color != "keyword.kill" || len(kk.Conditions) != 0 ||
		kk.Explain != "Kích hoạt khi quái này tấn công và phá được một quái của đối phương." {
		t.Errorf("kill = %+v", kk)
	}
	pt, fg := live[9], live[10]
	if pt.Label != "Mỗi lượt" || pt.Color != "keyword.per_turn" || len(pt.Conditions) != 0 ||
		pt.Explain != "Khi quái này ở trên field, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2." {
		t.Errorf("per_turn = %+v", pt)
	}
	if fg.Label != "Dưới mộ" || fg.Color != "keyword.from_graveyard" || len(fg.Conditions) != 0 ||
		fg.Explain != "Khi lá này nằm trong mộ, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2. Lá vẫn nằm lại trong mộ." {
		t.Errorf("from_graveyard = %+v", fg)
	}
	of := live[11]
	if of.Label != "Trên sân" || of.Color != "keyword.on_field" || len(of.Conditions) != 0 ||
		of.Explain != `Hiệu ứng liên tục: chỉ có tác dụng khi quái này ở trên field của bạn. Hiệu ứng đếm lá thì tính cả chính quái này, trừ khi ghi "khác" (hoặc "ngoại trừ bản thân").` {
		t.Errorf("on_field = %+v", of)
	}
	ss := live[12]
	if ss.Label != "Triệu hồi ĐB" || ss.Color != "keyword.special_summon" || !ss.InText || len(ss.Conditions) != 0 ||
		ss.Explain != "Triệu hồi đặc biệt: đưa quái lên field bằng hiệu ứng, chỉ khi còn ô trống. Không dùng lượt summon, không trả giá (Hiến tế, Trả máu, Hiện diện). Quái tấn công được ngay trong lượt đó nhưng không đổi thế được trong lượt đó. Không ghi thế thì người sở hữu chọn." {
		t.Errorf("special_summon = %+v", ss)
	}
	ns := live[13]
	if ns.ID != "normal_summon" || ns.Label != "Triệu hồi thường" || ns.Color != "keyword.normal_summon" || !ns.InText || !ns.Live || len(ns.Conditions) != 0 ||
		ns.Explain != "Đưa quái từ tay lên field bằng lượt summon của lượt, trả giá của nó (Hiến tế, Trả máu, Hiện diện). Triệu hồi ĐB, token xuất hiện, hay quái do hiệu ứng đưa lên đều không phải Triệu hồi thường." {
		t.Errorf("normal_summon = %+v", ns)
	}
	// Indices 12-13 (special_summon, normal_summon) are the in-text terms; the first 12 are not.
	for _, k := range live[:12] {
		if k.InText {
			t.Errorf("%s is in_text", k.ID)
		}
	}
	if TriggerOnField != "on_field" || !slices.Contains(Triggers, TriggerOnField) {
		t.Errorf("trigger %q, triggers %v", TriggerOnField, Triggers)
	}
	ts := live[15]
	if ts.ID != "turn_start" || ts.Label != "Đầu lượt" || ts.Color != "keyword.turn_start" || ts.InText || !ts.Live || len(ts.Conditions) != 0 ||
		ts.Explain != "Kích hoạt ở đầu lượt của người sở hữu, sau khi rút bài và trước Main 1, khi lá này còn trên field (quái, hoặc lá Môi trường còn trong ô Môi trường)." {
		t.Errorf("turn_start = %+v", ts)
	}
	if ots := live[16]; ots.ID != "opp_turn_start" || TriggerOppTurnStart != "opp_turn_start" || !slices.Contains(Triggers, TriggerOppTurnStart) {
		t.Errorf("opp_turn_start = %+v (EFX-071), triggers %v", ots, Triggers)
	}
	if TriggerTurnStart != "turn_start" || !slices.Contains(Triggers, TriggerTurnStart) {
		t.Errorf("trigger %q, triggers %v", TriggerTurnStart, Triggers)
	}
	te := live[17]
	if te.ID != "turn_end" || te.Label != "Cuối lượt" || te.Color != "keyword.turn_end" || te.InText || len(te.Conditions) != 0 ||
		te.Explain != "Kích hoạt ở đầu phase End của lượt người sở hữu, khi quái này còn trên field." {
		t.Errorf("turn_end = %+v", te)
	}
	if TriggerTurnEnd != "turn_end" || !slices.Contains(Triggers, TriggerTurnEnd) {
		t.Errorf("trigger %q, triggers %v", TriggerTurnEnd, Triggers)
	}
	at := live[18]
	if at.ID != "attack" || at.Label != "Khi tấn công" || at.Color != "keyword.attack" || at.InText || len(at.Conditions) != 0 ||
		at.Explain != "Kích hoạt khi quái này tấn công một quái của đối phương, trước khi tính trận." || !at.Live {
		t.Errorf("attack = %+v", at)
	}
	if TriggerAttack != "attack" || !slices.Contains(Triggers, TriggerAttack) {
		t.Errorf("trigger %q, triggers %v", TriggerAttack, Triggers)
	}
	hl := live[19]
	if hl.ID != "heal" || hl.Label != "Khi hồi máu" || hl.Color != "keyword.heal" || hl.InText || len(hl.Conditions) != 0 || !hl.Live ||
		hl.Explain != "Mỗi khi bạn hồi máu (hồi được ít nhất 1 HP) trong lúc quái này ở trên field của bạn." {
		t.Errorf("heal = %+v", hl)
	}
	if !slices.Contains(Triggers, TriggerHeal) {
		t.Errorf("heal is not a trigger: %v", Triggers)
	}
	ud, rc := live[22], live[23] // equip_destroyed (EFX-048) sits at 20, equip_attached (EFX-061) at 21
	if ud.ID != "undying" || ud.Label != "Bất tử" || ud.Color != "keyword.undying" || ud.InText || !ud.Live ||
		ud.Explain != "Mỗi lượt, N lần đầu quái này bị phá trong battle (tấn công hoặc bị tấn công) thì nó ở lại trên field. Sát thương vẫn tính. Không cản Tự huỷ, Hiến tế hay hiệu ứng phá." {
		t.Errorf("undying = %+v", ud)
	}
	if rc.ID != "recall" || rc.Label != "Thu hồi" || rc.Color != "keyword.recall" || !rc.InText || !rc.Live ||
		rc.Explain != "Quái rời field về tay người sở hữu (vị trí ngẫu nhiên), hoặc về deck của người sở hữu (deck được xáo) khi hiệu ứng ghi \"về deck\". Không tính là bị phá: Bất tử, Arcane Ward hay Màn Chắn Thiêng đều không cản. Quái có từ khoá Thu hồi tự trở về tay sau khi đánh xong (đã tính sát thương) mà vẫn còn trên field." {
		t.Errorf("recall = %+v", rc)
	}
	got := live[5].Conditions
	if len(got) != len(wantConds) {
		t.Fatalf("conditions = %v", got)
	}
	for i, c := range got {
		if c != wantConds[i] {
			t.Errorf("condition %d = %v, want %v", i, c, wantConds[i])
		}
	}
}

func TestAttackedKeyword(t *testing.T) {
	var found bool
	for _, k := range LiveKeywords() {
		if k.ID == "attacked" {
			found = true
			if k.Label != "Khi bị tấn công" || k.Color != "keyword.attacked" || k.InText || len(k.Conditions) != 0 {
				t.Errorf("attacked = %+v", k)
			}
		}
	}
	if !found {
		t.Fatal("attacked keyword is not live")
	}
	if n := len(LiveKeywords()); n != 37 {
		t.Errorf("live keywords = %d, want 37", n)
	}
}

func TestSummonedKeyword(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == "summoned" {
			if k.Label != "Khi được Triệu hồi thường" || k.Color != "keyword.summoned" || k.InText || len(k.Conditions) != 0 {
				t.Errorf("summoned = %+v", k)
			}
			return
		}
	}
	t.Fatal("summoned keyword is not live")
}

func TestOppEffectKeyword(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == "opp_effect" {
			if k.Label != "Khi đối thủ kích hoạt hiệu ứng" || k.Color != "keyword.opp_effect" || k.InText {
				t.Fatalf("keyword = %+v", k)
			}
			return
		}
	}
	t.Fatal("opp_effect is not live")
}

func TestAllyBattleDestroyedKeyword(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == "ally_battle_destroyed" {
			if k.Label != "Khi quái của bạn bị phá trong chiến đấu" || k.LabelEN != "When Your Monster Is Destroyed in Battle" ||
				k.Color != "keyword.ally_battle_destroyed" || k.InText || k.Explain == "" || k.ExplainEN == "" || !k.Live {
				t.Fatalf("keyword = %+v", k)
			}
			if !slices.Contains(Triggers, TriggerAllyBattleDestroyed) {
				t.Fatalf("not a trigger: %v", Triggers)
			}
			return
		}
	}
	t.Fatal("ally_battle_destroyed is not live")
}

func TestSacrificeExplainMatchesCostLine(t *testing.T) {
	const wantVI = "Muốn summon lá này, phải đưa X quái của bạn trên field vào mộ. Có ghi điều kiện thì chỉ quái khớp mới được hiến tế, ví dụ Hiến tế (1 Phe Goblin) hay Hiến tế (1 \"X\")."
	for _, k := range Keywords() {
		if k.ID != "sacrifice" {
			continue
		}
		if !strings.Contains(k.ExplainEN, `for example Sacrifice (1 Goblin) or Sacrifice (1 "X").`) {
			t.Errorf("ExplainEN = %q", k.ExplainEN)
		}
		if strings.Contains(k.ExplainEN, "Goblin faction") {
			t.Errorf("ExplainEN still says Goblin faction: %q", k.ExplainEN)
		}
		if k.Explain != wantVI {
			t.Errorf("Explain changed: %q", k.Explain)
		}
		return
	}
	t.Fatal("no sacrifice keyword")
}
