package cards

import "testing"

func TestKeywordsOrderAndLive(t *testing.T) {
	want := []string{"destroyed", "graveyard", "sacrifice", "blood", "self_destruct", "taunt", "kill"}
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
	want := []string{"destroyed", "graveyard", "sacrifice", "blood", "self_destruct", "taunt", "kill"}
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
		{"after_attack", "sau khi đánh"},
		{"own_turn_end", "cuối lượt của mình"},
		{"opponent_turn_end", "cuối lượt đối phương"},
		{"hand_empty", "khi hết bài trên tay"},
		{"targeted", "khi bị nhắm đến"},
	}
	tk := live[5]
	if tk.Label != "Khiêu khích" || tk.Color != "keyword.taunt" || len(tk.Conditions) != 0 ||
		tk.Explain != "Khi quái này còn trên field, đối phương chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công." {
		t.Errorf("taunt = %+v", tk)
	}
	kk := live[6]
	if kk.Label != "Tiêu diệt" || kk.Color != "keyword.kill" || len(kk.Conditions) != 0 ||
		kk.Explain != "Kích hoạt khi quái này tấn công và phá được một quái của đối phương." {
		t.Errorf("kill = %+v", kk)
	}
	got := live[4].Conditions
	if len(got) != len(wantConds) {
		t.Fatalf("conditions = %v", got)
	}
	for i, c := range got {
		if c != wantConds[i] {
			t.Errorf("condition %d = %v, want %v", i, c, wantConds[i])
		}
	}
}
