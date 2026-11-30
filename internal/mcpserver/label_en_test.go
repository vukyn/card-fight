package mcpserver

import (
	"strings"
	"testing"
)

// TestAgentSeesEnglishOptionLabels (AGT-016): an engine placement decision reaches the agent in
// every tool result with the English label and no label_en field, while the human's view keeps
// the Vietnamese label and the twin.
func TestAgentSeesEnglishOptionLabels(t *testing.T) {
	m, cs := agentDecides(t)
	playMCP(t, cs, "choose:summon")
	for _, tool := range []string{"get_state", "legal_actions", "wait_for_my_turn"} {
		txt, _ := call(t, cs, tool, nil)
		out := decode(t, tool, txt)
		d := out.Decision
		if d == nil || len(d.Options) < 2 {
			t.Fatalf("%s decision %+v", tool, d)
		}
		for _, o := range d.Options {
			if !strings.HasPrefix(o.Label, "Slot ") || o.LabelEN != "" {
				t.Errorf("%s option %+v, want an English slot label", tool, o)
			}
		}
		if strings.Contains(txt, "Ô ") || strings.Contains(txt, "label_en") {
			t.Errorf("%s leaks the Vietnamese label or the twin: %s", tool, txt)
		}
	}
	hd := m.View
	hv, _ := hd(0)
	if hv.Decision == nil || hv.Decision.Options[0].Label != "Ô 2" && !strings.HasPrefix(hv.Decision.Options[0].Label, "Ô ") || !strings.HasPrefix(hv.Decision.Options[0].LabelEN, "Slot ") {
		t.Fatalf("human view %+v keeps both labels", hv.Decision)
	}
	txt := playMCP(t, cs, "choose:slot:1")
	if !strings.Contains(txt, `"label":"Slot 2"`) || strings.Contains(txt, "label_en") || strings.Contains(txt, "Ô ") {
		t.Fatalf("answer event: %s", txt)
	}
	txt, _ = call(t, cs, "get_state", nil)
	out := decode(t, "stance", txt)
	if out.Decision == nil || out.Decision.Options[0].Label != "Attack" || out.Decision.Options[1].Label != "Defense" || strings.Contains(txt, "Tấn công") {
		t.Fatalf("stance step: %s", txt)
	}
	playMCP(t, cs, "choose:attack")
	hist, _ := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if !strings.Contains(hist, `"label":"Slot 2"`) || strings.Contains(hist, "label_en") || strings.Contains(hist, "Ô 2") || strings.Contains(hist, "Phòng thủ") {
		t.Fatalf("history: %s", hist)
	}
}
