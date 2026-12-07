package agent

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/vukyn/card-fight/internal/match"
)

// vineMask masks "Vine Trap" the way match.MaskHidden would for a hidden Vine Trap.
func vineMask(s string) string { return strings.ReplaceAll(s, "Vine Trap", "[lá ẩn]") }

// TestMaskItemText (AGT-010): a text item reaches the panel masked.
func TestMaskItemText(t *testing.T) {
	got := maskItem(StreamItem{Kind: "text", Text: "I set Vine Trap"}, vineMask)
	if got.Text != "I set [lá ẩn]" {
		t.Fatalf("text %q", got.Text)
	}
}

// TestMaskItemToolUseReason (AGT-010): only the reason inside a tool_use input is masked; the
// action id and other fields survive, and an input that is not an object is left alone.
func TestMaskItemToolUseReason(t *testing.T) {
	got := maskItem(StreamItem{Kind: "tool_use", Tool: "mcp__cardfight__play", Input: json.RawMessage(`{"action_id":"set:2","reason":"set Vine Trap"}`)}, vineMask)
	var in map[string]string
	if err := json.Unmarshal(got.Input, &in); err != nil {
		t.Fatal(err)
	}
	if in["action_id"] != "set:2" || in["reason"] != "set [lá ẩn]" || got.Tool != "mcp__cardfight__play" {
		t.Fatalf("item %+v input %v", got, in)
	}
	if got := maskItem(StreamItem{Kind: "tool_use", Input: json.RawMessage(`"x"`)}, vineMask); string(got.Input) != `"x"` {
		t.Fatalf("non-object input changed: %s", got.Input)
	}
}

// TestMaskItemDropsCardGuard (AGT-010, review C2): a play's card guard names the hand card it
// uses, a face-down trap's for set:, so the panel never receives it.
func TestMaskItemDropsCardGuard(t *testing.T) {
	got := maskItem(StreamItem{Kind: "tool_use", Input: json.RawMessage(`{"action_id":"set:2","card":"vine_trap","reason":"x"}`)}, vineMask)
	var in map[string]string
	if err := json.Unmarshal(got.Input, &in); err != nil {
		t.Fatal(err)
	}
	if _, ok := in["card"]; ok || in["action_id"] != "set:2" {
		t.Fatalf("input %v", in)
	}
}

// TestSetCardOf (AGT-014): a set: play's tool_use names the card it sets, by its card guard or,
// without one, its hand index; any other item names none.
func TestSetCardOf(t *testing.T) {
	tool := func(in string) StreamItem {
		return StreamItem{Kind: "tool_use", Tool: "mcp__cardfight__play", Input: json.RawMessage(in)}
	}
	cases := []struct {
		name string
		it   StreamItem
		want []match.SetCard
	}{
		{"guard", tool(`{"action_id":"set:2","card":"vine_trap","reason":"x"}`), []match.SetCard{{ID: "vine_trap", Hand: 2}}},
		{"index", tool(`{"action_id":"set:3","reason":"x"}`), []match.SetCard{{Hand: 3}}},
		{"summon", tool(`{"action_id":"summon:0:1:attack","card":"x"}`), nil},
		{"bad index", tool(`{"action_id":"set:x"}`), nil},
		{"text", StreamItem{Kind: "text", Text: "set:1"}, nil},
		{"other tool", StreamItem{Kind: "tool_use", Tool: "mcp__cardfight__legal_actions", Input: json.RawMessage(`{"action_id":"set:1"}`)}, nil},
	}
	for _, c := range cases {
		if got := setCardOf(c.it); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func parseFile(t *testing.T, path string) []StreamItem {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	var out []StreamItem
	for sc.Scan() {
		items, err := ParseLine(sc.Bytes())
		if err != nil {
			t.Fatalf("ParseLine: %v", err)
		}
		out = append(out, items...)
	}
	return out
}

func TestParseLineFixture(t *testing.T) {
	items := parseFile(t, "testdata/stream-sample.jsonl")
	var init, ping, result, text, toolRes int
	for _, it := range items {
		switch it.Kind {
		case "init":
			if it.SessionID == "" {
				t.Errorf("init without session id")
			}
			init++
		case "tool_use":
			if it.Tool == "mcp__cardfight__ping" {
				ping++
			}
		case "tool_result":
			if it.Text != "" { // WEB-004: a result's payload never reaches the UI
				t.Errorf("tool_result text = %q, want empty", it.Text)
			}
			toolRes++
		case "text":
			text++
		case "result":
			result++
		}
	}
	if init < 1 || ping < 1 || result < 1 || text < 1 || toolRes < 1 {
		t.Fatalf("counts init=%d ping=%d result=%d text=%d tool_result=%d; items=%+v", init, ping, result, text, toolRes, items)
	}
}

func TestParseLineThinkingFixture(t *testing.T) {
	items := parseFile(t, "testdata/stream-thinking-sample.jsonl")
	n := 0
	for _, it := range items {
		if it.Kind == "thinking" {
			n++
		}
	}
	if n < 1 {
		t.Fatalf("no thinking item: %+v", items)
	}
}

func TestParseLineIgnoresNoise(t *testing.T) {
	for _, l := range []string{"", `{"type":"rate_limit_event"}`, `{"type":"system","subtype":"thinking_tokens","estimated_tokens":5}`, `{"type":"tool_progress"}`} {
		items, err := ParseLine([]byte(l))
		if err != nil || len(items) != 0 {
			t.Errorf("%q -> %v, %v", l, items, err)
		}
	}
	if _, err := ParseLine([]byte("not json")); err == nil {
		t.Error("want error for invalid JSON")
	}
}

// WEB-004: a tool result can hold the agent's hand (view.me.hand) and its private
// decision options, so its payload never reaches the panel; an error keeps only the
// message before its Legal list, with choose ids masked.
func TestParseLineToolResultHidesPayload(t *testing.T) {
	hand := `{"view":{"me":{"hand":[{"id":"dragon_whelp","name":"SECRETxWhelp"}]}},"legal":[{"id":"choose:pick:goblin_warrior"}]}`
	line, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"content": []any{
		map[string]any{"type": "tool_result", "content": hand},
		map[string]any{"type": "tool_result", "content": []any{map[string]any{"type": "text", "text": hand}}},
		map[string]any{"type": "tool_result", "is_error": true, "content": `illegal action "choose:pick:dragon_whelp". Legal: choose:pick:goblin_warrior, end_turn`},
		map[string]any{"type": "tool_result", "is_error": true, "content": []any{map[string]any{"type": "text", "text": "boom"}}},
		map[string]any{"type": "tool_result", "is_error": true, "content": strings.Repeat("é", 2000)},
	}}})
	items, err := ParseLine(line)
	if err != nil || len(items) != 5 {
		t.Fatalf("%v %v", items, err)
	}
	for i, it := range items {
		b, _ := json.Marshal(it)
		for _, secret := range []string{"SECRETx", "dragon_whelp", "goblin_warrior", "hand", "Legal"} {
			if strings.Contains(string(b), secret) {
				t.Errorf("item %d leaks %q: %s", i, secret, b)
			}
		}
	}
	if items[0].Text != "" || items[1].Text != "" {
		t.Errorf("success payloads = %q, %q; want empty", items[0].Text, items[1].Text)
	}
	if want := `[lỗi] illegal action "choose:…".`; items[2].Text != want {
		t.Errorf("error = %q, want %q", items[2].Text, want)
	}
	if items[3].Text != "[lỗi] boom" {
		t.Errorf("array error = %q", items[3].Text)
	}
	if n := utf8.RuneCountInString(items[4].Text); n > 210 || !utf8.ValidString(items[4].Text) {
		t.Errorf("long error not truncated: %d runes", n)
	}
}

func TestStreamItemJSONOmitsEmpty(t *testing.T) {
	b, _ := json.Marshal(StreamItem{Kind: "text", Text: "hi"})
	if string(b) != `{"kind":"text","text":"hi"}` {
		t.Errorf("got %s", b)
	}
	b, _ = json.Marshal(StreamItem{Kind: "tool_use", Tool: "x", Input: json.RawMessage(`{"a":1}`)})
	if string(b) != `{"kind":"tool_use","tool":"x","input":{"a":1}}` {
		t.Errorf("got %s", b)
	}
}

// TestMaskItemHidesHandAnswerIndex (RUL-030): the panel shows a chain-window hand answer without
// its hand index; other choose ids are kept.
func TestMaskItemHidesHandAnswerIndex(t *testing.T) {
	id := func(s string) string { return s }
	got := maskItem(StreamItem{Kind: "tool_use", Tool: "mcp__cardfight__play", Input: json.RawMessage(`{"action_id":"choose:hand:3"}`)}, id)
	if string(got.Input) != `{"action_id":"choose:hand"}` {
		t.Fatalf("input %s", got.Input)
	}
	got = maskItem(StreamItem{Kind: "tool_use", Tool: "mcp__cardfight__play", Input: json.RawMessage(`{"action_id":"choose:trap:1"}`)}, id)
	if string(got.Input) != `{"action_id":"choose:trap:1"}` {
		t.Fatalf("trap answer changed: %s", got.Input)
	}
}
