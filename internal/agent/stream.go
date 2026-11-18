package agent

import (
	"bytes"
	"encoding/json"
	"strings"
	"unicode/utf8"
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

// maxResultRunes caps tool_result text sent to the UI.
const maxResultRunes = 500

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
			txt := truncate(contentText(b.Content), maxResultRunes)
			if b.IsError {
				txt = "[lỗi] " + txt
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
