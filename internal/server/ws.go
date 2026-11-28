package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

type wsConn struct {
	c   *websocket.Conn
	ctx context.Context
	mu  sync.Mutex
}

func (w *wsConn) send(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	ctx, cancel := context.WithTimeout(w.ctx, 10*time.Second)
	defer cancel()
	return w.c.Write(ctx, websocket.MessageText, b)
}

// filterEntries hides what the human may not see (the opponent's drawn cards).
func filterEntries(es []match.Entry) []match.Entry {
	evts := make([]engine.Event, len(es))
	for i, e := range es {
		evts[i] = e.Event
	}
	vs := engine.ViewEvents(evts, humanSeat)
	out := make([]match.Entry, len(es))
	for i := range es {
		out[i] = match.Entry{Event: vs[i], Reason: es[i].Reason}
	}
	return out
}

func stateMsg(m *match.Match) map[string]any {
	v, legal := m.View(humanSeat)
	if legal == nil {
		legal = []engine.Action{}
	}
	msg := map[string]any{"type": "state", "view": v, "legal": legal}
	// While the human's trap window is open, when the match skips it for them (unix ms).
	if dl := m.DecisionDeadline(humanSeat); !dl.IsZero() {
		msg["decision_deadline"] = dl.UnixMilli()
	}
	return msg
}

// patchMsg is the UI message of a re-masked reason or agent item (AGT-013): the reason of the log
// entry with that seq, or the agent item at that index, is replaced. A snapshot needs none: the
// match patches its backlog too.
func patchMsg(u match.Update) (map[string]any, bool) {
	switch {
	case u.Kind == "entry_patch" && len(u.Entries) == 1:
		return map[string]any{"type": "entry_patch", "seq": u.Entries[0].Seq, "reason": u.Entries[0].Reason}, true
	case u.Kind == "agent_patch":
		return map[string]any{"type": "agent_patch", "index": u.Index, "item": u.Agent}, true
	}
	return nil, false
}

func snapshotMsg(m *match.Match, backlog []match.Update) map[string]any {
	entries := []match.Entry{}
	agent := []json.RawMessage{}
	chat := []match.ChatLine{}
	chatStatus := m.ChatStatus() // only used if the backlog has no chat_status yet
	var status json.RawMessage
	for _, u := range backlog {
		switch u.Kind {
		case "entries":
			entries = append(entries, u.Entries...)
		case "agent":
			agent = append(agent, u.Agent)
		case "agent_status":
			status = u.Agent
		case "chat":
			chat = append(chat, *u.Chat)
		case "chat_status":
			chatStatus = *u.Status
		}
	}
	msg := stateMsg(m)
	msg["type"] = "snapshot"
	msg["entries"] = filterEntries(entries)
	msg["agent"] = agent
	msg["chat"] = chat
	msg["chat_status"] = chatStatus
	if status == nil {
		msg["agent_status"] = nil
	} else {
		msg["agent_status"] = status
	}
	return msg
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	m := s.Match(r.PathValue("id"))
	if m == nil {
		http.Error(w, errNoMatch.Error(), http.StatusNotFound)
		return
	}
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	conn := &wsConn{c: c, ctx: ctx}

	go func() { // reader: client commands
		defer cancel()
		for {
			_, b, err := c.Read(ctx)
			if err != nil {
				return
			}
			var in struct {
				Type     string `json:"type"`
				ActionID string `json:"action_id"`
				Text     string `json:"text"` // chat
				On       bool   `json:"on"`   // chat_enabled
			}
			if json.Unmarshal(b, &in) != nil {
				continue
			}
			switch in.Type {
			case "play":
				if _, err := m.Play(humanSeat, in.ActionID, ""); err != nil {
					conn.send(map[string]any{"type": "error", "message": err.Error()})
					conn.send(stateMsg(m))
				}
			case "restart_agent":
				if err := s.launcher.Restart(m); err != nil {
					conn.send(map[string]any{"type": "error", "message": "restart agent: " + err.Error()})
				}
			case "chat":
				// Goes to the chat service only, never to the playing agent.
				if s.cfg.Chat == nil {
					conn.send(map[string]any{"type": "error", "message": "chat is off on this server"})
				} else if _, err := s.cfg.Chat.Say(m, in.Text); err != nil {
					conn.send(map[string]any{"type": "error", "message": err.Error()})
				}
			case "chat_enabled":
				if in.On && s.cfg.Chat == nil {
					conn.send(map[string]any{"type": "error", "message": "chat is off on this server"})
				} else {
					m.SetChatEnabled(in.On)
				}
			}
		}
	}()

	for ctx.Err() == nil {
		ch, unsub, backlog := m.Subscribe()
		if conn.send(snapshotMsg(m, backlog)) != nil {
			unsub()
			return
		}
		more := pump(ctx, conn, m, ch)
		unsub()
		if !more {
			return
		}
		// channel closed by the match (slow consumer): resubscribe and resync
	}
}

// pump forwards updates until ctx ends or a send fails (false), or the match closes the channel (true).
func pump(ctx context.Context, conn *wsConn, m *match.Match, ch <-chan match.Update) bool {
	for {
		select {
		case <-ctx.Done():
			return false
		case u, open := <-ch:
			if !open {
				return ctx.Err() == nil
			}
			var err error
			switch u.Kind {
			case "entries":
				err = conn.send(map[string]any{"type": "entries", "entries": filterEntries(u.Entries)})
				if err == nil {
					err = conn.send(stateMsg(m))
				}
			case "agent":
				err = conn.send(map[string]any{"type": "agent", "item": u.Agent})
			case "agent_status":
				err = conn.send(map[string]any{"type": "agent_status", "status": u.Agent})
			case "chat":
				err = conn.send(map[string]any{"type": "chat", "line": u.Chat})
			case "chat_status":
				err = conn.send(chatStatusMsg(*u.Status))
			case "entry_patch", "agent_patch":
				if msg, ok := patchMsg(u); ok {
					err = conn.send(msg)
				}
			}
			if err != nil {
				return false
			}
		}
	}
}

// chatStatusMsg is the flat {"type":"chat_status","on","busy","left"} message.
func chatStatusMsg(st match.ChatStatus) map[string]any {
	return map[string]any{"type": "chat_status", "on": st.On, "busy": st.Busy, "left": st.Left}
}
