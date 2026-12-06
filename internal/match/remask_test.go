package match

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// reasonOf returns the human's reason for the first entry of type typ.
func reasonOf(t *testing.T, m *Match, typ engine.EventType) Entry {
	t.Helper()
	for _, e := range m.History(m.Human, 0) {
		if e.Type == typ {
			return e
		}
	}
	t.Fatalf("no %s entry", typ)
	return Entry{}
}

// kindUpdates returns the backlog updates of one kind, as a new subscriber reads them.
func kindUpdates(m *Match, kind string) []Update {
	_, cancel, bl := m.Subscribe()
	defer cancel()
	var out []Update
	for _, u := range bl {
		if u.Kind == kind {
			out = append(out, u)
		}
	}
	return out
}

// snapshotReason is the reason of entry seq as a new subscriber's "entries" backlog carries it.
func snapshotReason(m *Match, seq int) string {
	for _, u := range kindUpdates(m, "entries") {
		for _, e := range u.Entries {
			if e.Seq == seq {
				return e.Reason
			}
		}
	}
	return "<missing>"
}

func TestReasonUnmaskedOnceSummoned(t *testing.T) {
	m := maskMatch(t)
	mustPlay(t, m, m.Agent, "set:"+itoa(handIdx(m, m.Agent, "vine_trap")))
	if _, err := m.Play(m.Agent, "to_battle", "giữ Elf Archer"); err != nil {
		t.Fatal(err)
	}
	var target Entry
	for _, e := range m.History(m.Human, 0) {
		if e.Reason != "" {
			target = e
		}
	}
	if target.Reason != "giữ [lá ẩn]" {
		t.Fatalf("before the summon: %q", target.Reason)
	}
	mustPlay(t, m, m.Agent, "end_battle")
	mustPlay(t, m, m.Agent, "summon:"+itoa(handIdx(m, m.Agent, "elf_archer"))+":1:attack")
	for _, e := range m.History(m.Human, 0) {
		if e.Seq == target.Seq && e.Reason != "giữ Elf Archer" {
			t.Fatalf("after the summon the human reads %q", e.Reason)
		}
	}
	if got := snapshotReason(m, target.Seq); got != "giữ Elf Archer" {
		t.Fatalf("a new subscriber's backlog reads %q", got)
	}
	patches := kindUpdates(m, "entry_patch")
	if len(patches) != 1 || len(patches[0].Entries) != 1 || patches[0].Entries[0].Seq != target.Seq ||
		patches[0].Entries[0].Reason != "giữ Elf Archer" {
		t.Fatalf("entry_patch updates: %+v", patches)
	}
}

func TestRemaskNoPatchWhenUnchanged(t *testing.T) {
	m := maskMatch(t)
	if _, err := m.Play(m.Agent, "to_battle", "giữ Elf Archer"); err != nil {
		t.Fatal(err)
	}
	mustPlay(t, m, m.Agent, "end_battle")
	if n := len(kindUpdates(m, "entry_patch")); n != 0 {
		t.Fatalf("%d patches while the card is still hidden", n)
	}
	mustPlay(t, m, m.Agent, "summon:"+itoa(handIdx(m, m.Agent, "elf_archer"))+":1:attack")
	mustPlay(t, m, m.Agent, "end_turn")
	if n := len(kindUpdates(m, "entry_patch")); n != 1 {
		t.Fatalf("%d patches, want exactly 1 (no re-broadcast once revealed)", n)
	}
}

func TestReasonUnmaskedAtGameOver(t *testing.T) {
	m := newTestMatch(t, true)
	// Any agent reason that names an agent hand card stays masked until game over, then reads raw.
	v, _ := m.View(m.Agent)
	if len(v.Me.Hand) == 0 {
		t.Skip("agent has no hand")
	}
	name := v.Me.Hand[0].Name
	m.mu.Lock()
	m.entries = append(m.entries, Entry{Event: engine.Event{Seq: 9999, Player: m.Agent}, Reason: m.maskLocked("giữ " + name), raw: "giữ " + name})
	m.mu.Unlock()
	if r := m.History(m.Human, 0); r[len(r)-1].Reason == "giữ "+name {
		t.Skip("name is public in this deal")
	}
	driveToLethal(t, m, m.Human)
	for _, e := range m.History(m.Human, 0) {
		if e.Seq == 9999 && e.Reason != "giữ "+name {
			t.Fatalf("after game over the human reads %q", e.Reason)
		}
	}
}

func TestSetReasonStaysMaskedWhileFaceDown(t *testing.T) {
	twin := engine.Card{ID: "vine_twin", Name: "Vine Trap", ATK: 1, DEF: 1}
	rules := engine.DefaultRuleset()
	rules.StartHand, rules.MaxHand, rules.DeckMin, rules.DeckMax = 5, 7, 8, 8
	human := []engine.Card{twin, twin, twin, twin, maskPad, maskPad, maskPad, maskPad}
	agent := []engine.Card{maskVine, maskVine, maskVine, maskPad, maskPad, maskPad, maskPad, maskPad}
	for seed := int64(1); seed < 3000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{slices.Clone(human), slices.Clone(agent)}, seed)
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		m, err := New("m-twin2", g, 0, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		w := handIdx(m, 0, "vine_twin")
		if w < 0 {
			m.Close()
			continue
		}
		mustPlay(t, m, 0, "summon:"+itoa(w)+":0:attack")
		mustPlay(t, m, 0, "end_turn")
		v := handIdx(m, m.Agent, "vine_trap")
		if v < 0 {
			m.Close()
			continue
		}
		if _, err := m.Play(m.Agent, "set:"+itoa(v), "úp Vine Trap"); err != nil {
			t.Fatal(err)
		}
		mustPlay(t, m, m.Agent, "end_turn")
		set := reasonOf(t, m, engine.EvSet)
		m.Close()
		if set.Reason != "úp [lá ẩn]" {
			t.Fatalf("set reason after a later play: %q, want still masked while face down", set.Reason)
		}
		return
	}
	t.Fatal("no seed deals the scenario")
}

func TestLessonsSavedFlag(t *testing.T) {
	m := newTestMatch(t, true)
	if m.LessonsSaved() {
		t.Fatal("saved before any submit")
	}
	m.MarkLessonsSaved()
	if !m.LessonsSaved() {
		t.Fatal("not saved after MarkLessonsSaved")
	}
}

func TestAgentItemUnmaskedOnceSummoned(t *testing.T) {
	m := maskMatch(t)
	type item struct {
		Text string `json:"text"`
	}
	render := func(text string) func(func(string) string) any {
		return func(mask func(string) string) any { return item{Text: mask(text)} }
	}
	m.PublishAgent("agent", item{Text: "thô"}) // a plain agent item still counts toward the index
	m.PublishAgentMasked(render("mở đầu"))
	m.PublishAgent("agent_status", map[string]string{"state": "running"}) // must not shift the index
	m.PublishAgentMasked(render("Gọi Elf Archer"))
	items := kindUpdates(m, "agent")[1:]
	if len(items) != 2 || string(items[1].Agent) != `{"text":"Gọi [lá ẩn]"}` {
		t.Fatalf("published items: %+v", items)
	}
	mustPlay(t, m, m.Agent, "summon:"+itoa(handIdx(m, m.Agent, "elf_archer"))+":0:attack")
	items = kindUpdates(m, "agent")[1:]
	if string(items[1].Agent) != `{"text":"Gọi Elf Archer"}` || string(items[0].Agent) != `{"text":"mở đầu"}` {
		t.Fatalf("backlog after the summon: %s / %s", items[0].Agent, items[1].Agent)
	}
	patches := kindUpdates(m, "agent_patch")
	if len(patches) != 1 || patches[0].Index != 2 || string(patches[0].Agent) != `{"text":"Gọi Elf Archer"}` {
		t.Fatalf("agent_patch updates: %+v", patches)
	}
	mustPlay(t, m, m.Agent, "end_turn")
	if n := len(kindUpdates(m, "agent_patch")); n != 1 {
		t.Fatalf("%d agent patches after another play, want 1", n)
	}
}
