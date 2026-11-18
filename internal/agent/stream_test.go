package agent

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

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
			if !strings.Contains(it.Text, "pong") {
				t.Errorf("tool_result text = %q", it.Text)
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

func TestParseLineToolResultTruncatedAndArray(t *testing.T) {
	long := strings.Repeat("é", 2000)
	line, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"content": []any{
		map[string]any{"type": "tool_result", "content": long},
		map[string]any{"type": "tool_result", "is_error": true, "content": []any{map[string]any{"type": "text", "text": "boom"}}},
	}}})
	items, err := ParseLine(line)
	if err != nil || len(items) != 2 {
		t.Fatalf("%v %v", items, err)
	}
	if n := utf8.RuneCountInString(items[0].Text); n > 501 || !utf8.ValidString(items[0].Text) {
		t.Errorf("not truncated to ~500 runes: %d", n)
	}
	if !strings.Contains(items[1].Text, "boom") {
		t.Errorf("array content: %q", items[1].Text)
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
