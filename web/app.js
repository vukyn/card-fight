"use strict";
// UI only renders server state. Buttons come from `legal`; no rules are computed here.
const $ = (id) => document.getElementById(id);
let ws = null, matchId = null, retry = 0, closing = false;
let view = null, legal = [], sel = null; // sel: {kind:"hand"|"field", idx}

function el(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined) e.textContent = text;
  return e;
}

// ---- start screen ----
async function loadDecks() {
  const decks = await (await fetch("/api/decks")).json();
  for (const id of ["human-deck", "agent-deck"]) {
    const s = $(id);
    s.textContent = "";
    for (const d of decks) {
      const o = el("option", "", d.name);
      o.value = d.key;
      s.appendChild(o);
    }
  }
  if (decks.length > 1) $("agent-deck").value = decks[decks.length - 1].key;
}

$("start-btn").onclick = async () => {
  $("start-err").textContent = "";
  const r = await fetch("/api/matches", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ human_deck: $("human-deck").value, agent_deck: $("agent-deck").value }),
  });
  const j = await r.json();
  if (!r.ok) { $("start-err").textContent = j.error || "Lỗi " + r.status; return; }
  enterMatch(j.id);
};

function enterMatch(id) {
  matchId = id;
  history.replaceState(null, "", "#" + id);
  $("start").classList.add("hidden");
  $("game").classList.remove("hidden");
  $("log").textContent = "";
  $("agent-stream").textContent = "";
  connect();
}

// ---- websocket ----
function connect() {
  closing = false;
  const proto = location.protocol === "https:" ? "wss:" : "ws:";
  ws = new WebSocket(`${proto}//${location.host}/ws/matches/${matchId}`);
  ws.onopen = () => { retry = 0; };
  ws.onmessage = (ev) => handle(JSON.parse(ev.data));
  ws.onclose = () => {
    if (closing) return;
    const wait = Math.min(1000 * 2 ** retry++, 10000);
    setStatus("Mất kết nối, thử lại sau " + Math.round(wait / 1000) + "s...");
    setTimeout(connect, wait);
  };
}

function send(o) { if (ws && ws.readyState === 1) ws.send(JSON.stringify(o)); }

function handle(m) {
  switch (m.type) {
    case "snapshot":
      $("log").textContent = "";
      $("agent-stream").textContent = "";
      (m.entries || []).forEach(addLog);
      (m.agent || []).forEach(addAgent);
      setState(m.view, m.legal);
      applyStatus(m.agent_status);
      break;
    case "entries": (m.entries || []).forEach(addLog); break;
    case "state": setState(m.view, m.legal); break;
    case "agent": addAgent(m.item); break;
    case "agent_status": applyStatus(m.status); break;
    case "error": $("msg").textContent = m.message; break;
  }
}

// ---- table ----
function setState(v, l) {
  view = v; legal = l || []; sel = null;
  $("msg").textContent = "";
  render();
}

function cardText(c) { return `${c.name} (${c.atk}/${c.def})`; }

function renderField(container, units, mine) {
  container.textContent = "";
  const n = Math.max(3, units.length);
  for (let i = 0; i < n; i++) {
    const slot = el("div", "slot");
    const u = units[i];
    if (u) {
      const c = el("div", "card" + (u.stance === "defense" ? " def" : ""));
      c.appendChild(el("div", "", cardText(u.card)));
      c.appendChild(el("div", "st", u.stance === "attack" ? "Tấn công" : "Phòng thủ"));
      if (mine) {
        c.classList.add("clickable");
        if (sel && sel.kind === "field" && sel.idx === i) c.classList.add("sel");
        c.onclick = () => { sel = { kind: "field", idx: i }; render(); };
      }
      slot.appendChild(c);
    }
    container.appendChild(slot);
  }
}

function render() {
  if (!view) return;
  const o = view.opponent, me = view.me;
  $("opp-info").textContent = `Claude  HP ${o.hp}  Deck ${o.deck_count}  Tay ${o.hand_count}`;
  $("me-info").textContent = `Bạn  HP ${me.hp}  Deck ${me.deck_count}` +
    (view.over ? (view.winner === view.you ? "  - BẠN THẮNG" : "  - BẠN THUA")
      : view.current === view.you ? "  - Lượt của bạn" : "  - Lượt của Claude");
  renderField($("opp-field"), o.field || [], false);
  renderField($("me-field"), me.field || [], true);
  const hand = $("hand");
  hand.textContent = "";
  (me.hand || []).forEach((c, i) => {
    const d = el("div", "card clickable" + (sel && sel.kind === "hand" && sel.idx === i ? " sel" : ""), cardText(c));
    d.onclick = () => { sel = { kind: "hand", idx: i }; render(); };
    hand.appendChild(d);
  });
  renderActions();
}

function label(a) {
  switch (a.type) {
    case "summon": return a.stance === "attack" ? "Summon (tấn công)" : "Summon (phòng thủ)";
    case "change_stance": return "Đổi thế";
    case "attack": return a.direct ? "Đánh trực tiếp" : `Tấn công ô ${a.target_idx + 1}`;
    case "end_battle": return "Kết thúc battle";
    case "end_turn": return "Kết thúc lượt";
  }
  return a.id;
}

function renderActions() {
  const box = $("actions");
  box.textContent = "";
  const has = (t) => legal.some((a) => a.type === t);
  const picked = legal.filter((a) => {
    if (!sel) return false;
    if (sel.kind === "hand") return a.type === "summon" && a.hand_idx === sel.idx;
    return (a.type === "change_stance" && a.field_idx === sel.idx) ||
      (a.type === "attack" && a.attacker_idx === sel.idx);
  });
  for (const a of picked) {
    const b = el("button", "", label(a));
    b.onclick = () => send({ type: "play", action_id: a.id });
    box.appendChild(b);
  }
  for (const t of ["end_battle", "end_turn"]) {
    const a = legal.find((x) => x.type === t);
    const b = el("button", "", label({ type: t }));
    b.disabled = !a || !has(t);
    if (a) b.onclick = () => send({ type: "play", action_id: a.id });
    box.appendChild(b);
  }
}

// ---- log ----
function addLog(e) {
  const who = e.player === 0 ? "Bạn" : "Claude";
  let t;
  switch (e.type) {
    case "game_start": t = "Bắt đầu ván"; break;
    case "first_player": t = `${who} đi trước`; break;
    case "draw": t = `${who} rút ${e.card ? e.card.name : "1 lá"}`; break;
    case "turn_start": t = `Lượt ${e.turn} - ${who}`; break;
    case "summon": t = `${who} summon ${e.card.name} (${e.detail})`; break;
    case "change_stance": t = `${who} đổi ${e.card.name} sang ${e.detail}`; break;
    case "attack": t = `${who}: ${e.card.name} tấn công ${e.target ? e.target.name : "trực tiếp"}`; break;
    case "damage": t = `Sát thương ${e.amount}` + (e.detail ? ` (${e.detail})` : ""); break;
    case "destroy": t = `${e.card ? e.card.name : "?"} bị tiêu diệt`; break;
    case "end_battle": t = `${who} kết thúc battle`; break;
    case "end_turn": t = `${who} kết thúc lượt`; break;
    case "game_over": t = "Hết ván" + (e.detail ? ": " + e.detail : ""); break;
    default: t = e.type + (e.detail ? " " + e.detail : "");
  }
  const line = el("div", "log-line", t);
  if (e.reason) line.appendChild(el("span", "why", ' - "' + e.reason + '"'));
  const log = $("log");
  log.appendChild(line);
  log.scrollTop = log.scrollHeight;
}

// ---- agent panel ----
function addAgent(it) {
  if (!it || typeof it !== "object") return;
  const box = $("agent-stream");
  let node;
  switch (it.kind) {
    case "thinking": node = el("div", "ag thinking", "đang suy nghĩ…"); break;
    case "text": node = el("div", "ag", it.text || ""); break;
    case "tool_use": {
      const inp = it.input && typeof it.input === "object" ? it.input : {};
      let t;
      if (it.tool === "mcp__cardfight__play" || it.tool === "play") {
        t = `play(${inp.action_id !== undefined ? inp.action_id : "?"})`;
        if (inp.reason) t += ` — "${inp.reason}"`;
      } else {
        t = `${it.tool || "tool"} ${safeJSON(it.input)}`;
      }
      node = el("div", "ag tool", t);
      break;
    }
    case "tool_result": {
      node = el("details", "ag tool-result");
      const txt = it.text || "";
      node.appendChild(el("summary", "", "kết quả: " + txt.slice(0, 60).replace(/\s+/g, " ")));
      node.appendChild(el("div", "", txt));
      break;
    }
    case "result": node = el("div", "ag result", it.text || "(xong)"); break;
    default: node = el("div", "ag tool-result", safeJSON(it));
  }
  box.appendChild(node);
  box.scrollTop = box.scrollHeight;
}

function safeJSON(v) { try { return v === undefined ? "" : JSON.stringify(v); } catch (_) { return String(v); } }

function setStatus(t) { $("agent-status").textContent = t; }

function applyStatus(st) {
  const btn = $("restart-btn");
  if (!st) { setStatus("Agent: chưa có trạng thái"); btn.classList.add("hidden"); return; }
  const state = st.state || "";
  setStatus("Agent: " + state + (st.message ? " - " + st.message : st.error ? " - " + st.error : ""));
  btn.classList.toggle("hidden", state !== "stopped");
}

$("restart-btn").onclick = () => send({ type: "restart_agent" });

// ---- boot ----
loadDecks().then(() => {
  if (location.hash.length > 1) enterMatch(location.hash.slice(1));
});
