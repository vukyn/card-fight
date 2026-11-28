package server

import (
	"encoding/json"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

// AGT-013: a re-masked reason and agent item reach the UI as patches.
func TestPatchMessages(t *testing.T) {
	e := match.Entry{Event: engine.Event{Seq: 7, Type: engine.EvToBattle, Player: 1}, Reason: "giữ Elf Archer"}
	got, ok := patchMsg(match.Update{Kind: "entry_patch", Entries: []match.Entry{e}})
	if !ok || got["type"] != "entry_patch" || got["seq"] != 7 || got["reason"] != "giữ Elf Archer" {
		t.Fatalf("entry_patch message: %v %v", got, ok)
	}
	item := json.RawMessage(`{"kind":"text","text":"Gọi Elf Archer"}`)
	got, ok = patchMsg(match.Update{Kind: "agent_patch", Index: 0, Agent: item})
	if !ok || got["type"] != "agent_patch" || got["index"] != 0 || string(got["item"].(json.RawMessage)) != string(item) {
		t.Fatalf("agent_patch message: %v %v", got, ok)
	}
	if _, ok := patchMsg(match.Update{Kind: "agent", Agent: item}); ok {
		t.Fatal("a plain agent update is not a patch")
	}
}
