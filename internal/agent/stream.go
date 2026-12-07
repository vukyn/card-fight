package agent

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/vukyn/card-fight/internal/match"
)

// StreamItem is one UI-facing piece of the agent's stream-json output.
// Kind: "thinking" | "text" | "tool_use" | "tool_result" | "result" | "init".
// Thinking text is redacted by the CLI, so a "thinking" item usually has empty Text and
// only signals that the agent is thinking.
type StreamItem struct {
	Kind      string          `json:"kind"`
	Text      string          `json:"text,omitempty"`
	Tool      string          `json:"tool,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	SessionID string          `json:"session_id,omitempty"`
}

// setCardOf returns the card a play tool_use sets face down (AGT-014): its card guard id, and the
// hand index of its set:<hand> action; nil for any other item. The panel masks that card's name
// even where a copy of it is public, as a set: reason is (review I2 of AGT-010).
func setCardOf(it StreamItem) []match.SetCard {
	if it.Kind != "tool_use" || (it.Tool != "play" && !strings.HasSuffix(it.Tool, "__play")) {
		return nil
	}
	var in struct {
		ActionID string `json:"action_id"`
		Card     string `json:"card"`
	}
	if json.Unmarshal(it.Input, &in) != nil {
		return nil
	}
	h, ok := strings.CutPrefix(in.ActionID, "set:")
	if !ok {
		return nil
	}
	n, err := strconv.Atoi(h)
	if err != nil || n < 0 {
		return nil
	}
	return []match.SetCard{{ID: in.Card, Hand: n}}
}

// maskItem returns it with the human-visible text passed through mask (AGT-010): Text for every
// kind, and the string "reason" of a tool_use input object, whose "card" guard is dropped and whose
// chain-window hand answer "choose:hand:<idx>" loses its index (RUL-030: the position stays hidden;
// the card is named by the hand_trap event). Every other input field is kept; an input that is not
// a JSON object is left as it was.
func maskItem(it StreamItem, mask func(string) string) StreamItem {
	it.Text = mask(it.Text)
	if it.Kind != "tool_use" || len(it.Input) == 0 {
		return it
	}
	var in map[string]any
	if err := json.Unmarshal(it.Input, &in); err != nil {
		return it
	}
	_, guard := in["card"]
	reason, ok := in["reason"].(string)
	action, _ := in["action_id"].(string)
	handAnswer := handAnswerID.MatchString(action)
	if !ok && !guard && !handAnswer {
		return it
	}
	if handAnswer {
		in["action_id"] = "choose:hand"
	}
	if ok {
		in["reason"] = mask(reason)
	}
	// A play's card guard names the hand card it uses, a face-down trap's for set: (AGT-011);
	// the panel never needs it (review C2).
	delete(in, "card")
	if b, err := json.Marshal(in); err == nil {
		it.Input = b
	}
	return it
}

// maxResultRunes caps the final result text sent to the UI.
const maxResultRunes = 500

// maxErrorRunes caps a tool error's message sent to the UI.
const maxErrorRunes = 200

// chooseID matches a decision answer id, which may name a hand or deck card.
var chooseID = regexp.MustCompile(`choose:[A-Za-z0-9_:-]+`)

// handAnswerID is a chain window's hand answer (RUL-030), whose index maskItem hides.
var handAnswerID = regexp.MustCompile(`^choose:hand:[0-9]+$`)

// errorSummary is what the panel may show of a tool error: the message before its
// ". Legal:" list (the legal ids can name the agent's hand or deck cards), with every
// choose id masked, capped at maxErrorRunes.
func errorSummary(msg string) string {
	if i := strings.Index(msg, " Legal:"); i >= 0 {
		msg = msg[:i]
	}
	msg = chooseID.ReplaceAllString(msg, "choose:…")
	return truncate(strings.TrimSpace(msg), maxErrorRunes)
}

type streamLine struct {
	Type      string `json:"type"`
	Subtype   string `json:"subtype"`
	SessionID string `json:"session_id"`
	Model     string `json:"model"`
	Result    string `json:"result"`
	IsError   bool   `json:"is_error"`
	Message   struct {
		Content []struct {
			Type     string          `json:"type"`
			Text     string          `json:"text"`
			Thinking string          `json:"thinking"`
			Name     string          `json:"name"`
			Input    json.RawMessage `json:"input"`
			Content  json.RawMessage `json:"content"` // tool_result: string or [{type,text}]
			IsError  bool            `json:"is_error"`
		} `json:"content"`
	} `json:"message"`
}

// ParseLine turns one stream-json line into zero or more StreamItems. Lines the UI
// does not show (rate limits, heartbeats, thinking-token estimates, blank lines) yield
// nothing; malformed JSON is an error.
func ParseLine(line []byte) ([]StreamItem, error) {
	line = bytes.TrimSpace(line)
	if len(line) == 0 {
		return nil, nil
	}
	var l streamLine
	if err := json.Unmarshal(line, &l); err != nil {
		return nil, err
	}
	switch l.Type {
	case "system":
		if l.Subtype == "init" {
			return []StreamItem{{Kind: "init", Text: l.Model, SessionID: l.SessionID}}, nil
		}
	case "assistant":
		var out []StreamItem
		for _, b := range l.Message.Content {
			switch b.Type {
			case "thinking":
				out = append(out, StreamItem{Kind: "thinking", Text: b.Thinking})
			case "text":
				if strings.TrimSpace(b.Text) != "" {
					out = append(out, StreamItem{Kind: "text", Text: b.Text})
				}
			case "tool_use":
				out = append(out, StreamItem{Kind: "tool_use", Tool: b.Name, Input: b.Input})
			}
		}
		return out, nil
	case "user":
		var out []StreamItem
		for _, b := range l.Message.Content {
			if b.Type != "tool_result" {
				continue
			}
			// WEB-004: the human reads this panel, and a result can hold the agent's hand
			// and its private decision options, so a result's payload is never forwarded.
			// An error keeps its message only (see errorSummary).
			txt := ""
			if b.IsError {
				txt = "[lỗi] " + errorSummary(contentText(b.Content))
			}
			out = append(out, StreamItem{Kind: "tool_result", Text: txt})
		}
		return out, nil
	case "result":
		txt := l.Result
		if l.IsError || (l.Subtype != "" && l.Subtype != "success") {
			txt = "[" + l.Subtype + "] " + txt
		}
		return []StreamItem{{Kind: "result", Text: truncate(txt, maxResultRunes), SessionID: l.SessionID}}, nil
	}
	return nil, nil
}

// contentText extracts text from a tool_result content: a JSON string or an array of
// {type:"text", text} blocks.
func contentText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) == nil {
		var sb strings.Builder
		for _, p := range parts {
			if p.Type == "text" {
				sb.WriteString(p.Text)
			}
		}
		return sb.String()
	}
	return string(raw)
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n]) + "…"
}
