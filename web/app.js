"use strict";
// UI only renders server state. Buttons come from `legal`; no rules are computed here.
const $ = (id) => document.getElementById(id);
let ws = null, matchId = null, retry = 0, closing = false;
let fails = 0; // consecutive WS attempts that closed without ever opening
let forceNext = false; // the user confirmed abandoning an unfinished match
let view = null, legal = [], sel = null; // sel: {kind:"hand"|"field", idx}
let agentState = null; // last agent_status payload
let msgTimer = null, reconnectTimer = null;
const MAX_WS_FAILS = 3;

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

function createMatch(force) {
  return fetch("/api/matches", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ human_deck: $("human-deck").value, agent_deck: $("agent-deck").value, force }),
  });
}

$("start-btn").onclick = async () => {
  $("start-err").textContent = "";
  let force = forceNext;
  let r = await createMatch(force);
  let j = await r.json();
  // 409: a match is unfinished or its review still runs. Ask before discarding it.
  if (r.status === 409 && !force &&
      confirm((j.error || "Ván trước chưa xong") + ". Dừng ván/agent cũ và tạo ván mới?")) {
    force = true;
    r = await createMatch(true);
    j = await r.json();
  }
  if (!r.ok) { $("start-err").textContent = j.error || "Lỗi " + r.status; return; }
  forceNext = false;
  enterMatch(j.id);
};

function enterMatch(id) {
  clearTimeout(reconnectTimer);
  matchId = id;
  fails = 0;
  retry = 0;
  view = null; legal = []; sel = null; agentState = null;
  history.replaceState(null, "", "#" + id);
  $("start").classList.add("hidden");
  $("game").classList.remove("hidden");
  $("log").textContent = "";
  $("agent-stream").textContent = "";
  setMsg("");
  connect();
}

// showStart leaves the match view and clears the URL hash. The match itself keeps
// running on the server until a new one replaces it.
function showStart(message) {
  clearTimeout(reconnectTimer);
  closing = true;
  if (ws) { ws.close(); ws = null; }
  matchId = null;
  view = null; legal = []; sel = null;
  history.replaceState(null, "", location.pathname + location.search);
  $("game").classList.add("hidden");
  $("start").classList.remove("hidden");
  $("start-err").textContent = message || "";
}

$("new-btn").onclick = () => {
  if (view && !view.over) {
    if (!confirm("Ván này chưa xong. Bỏ ván (dừng agent) và tạo ván mới?")) return;
    forceNext = true;
  }
  showStart("");
};

// ---- websocket ----
function connect() {
  if (!matchId) return;
  closing = false;
  const proto = location.protocol === "https:" ? "wss:" : "ws:";
  const sock = new WebSocket(`${proto}//${location.host}/ws/matches/${matchId}`);
  let opened = false;
  ws = sock;
  sock.onopen = () => { opened = true; retry = 0; fails = 0; };
  sock.onmessage = (ev) => handle(JSON.parse(ev.data));
  sock.onclose = () => {
    if (closing || ws !== sock) return;
    // A 404 (unknown match id) is not visible to WebSocket code: the socket just
    // closes without opening. After MAX_WS_FAILS such attempts in a row, give up.
    if (!opened && ++fails >= MAX_WS_FAILS) {
      showStart(`Không kết nối được ván ${matchId} (ván không tồn tại hoặc server đã khởi động lại).`);
      return;
    }
    const wait = Math.min(1000 * 2 ** retry++, 10000);
    setStatus("Mất kết nối, thử lại sau " + Math.round(wait / 1000) + "s...");
    reconnectTimer = setTimeout(connect, wait);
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
    case "entries": setMsg(""); (m.entries || []).forEach(addLog); break; // a play succeeded
    case "state": setState(m.view, m.legal); break;
    case "agent": addAgent(m.item); break;
    case "agent_status": applyStatus(m.status); break;
    case "error": setMsg(m.message, 8000); break;
  }
}

// setMsg shows an error under the actions. It is cleared by the next successful play
// (an "entries" message) or after ms milliseconds.
function setMsg(t, ms) {
  clearTimeout(msgTimer);
  $("msg").textContent = t;
  if (t && ms) msgTimer = setTimeout(() => { $("msg").textContent = ""; }, ms);
}

// ---- table ----
function setState(v, l) {
  view = v; legal = l || []; sel = null;
  render(); // #msg is left alone: the server sends an error right before the state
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

const PHASES = [["draw", "Draw"], ["main1", "Main 1"], ["battle", "Battle"], ["main2", "Main 2"], ["end", "End"]];
const PHASE_LABEL = Object.fromEntries(PHASES);

function renderPhaseBar() {
  const bar = $("phase-bar");
  bar.textContent = "";
  bar.classList.toggle("over", !!view.over);
  for (const [key, name] of PHASES) {
    bar.appendChild(el("span", "phase" + (key === view.phase ? " on" : ""), name));
  }
}

function render() {
  if (!view) return;
  renderPhaseBar();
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
  updateRestart();
}

function label(a) {
  switch (a.type) {
    case "summon": return a.stance === "attack" ? "Summon (tấn công)" : "Summon (phòng thủ)";
    case "change_stance": return "Đổi thế";
    case "attack": return a.direct ? "Đánh trực tiếp" : `Tấn công ô ${a.target_idx + 1}`;
    case "to_battle": return "Vào battle";
    case "discard": return "Bỏ lá này";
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
    if (sel.kind === "hand") return (a.type === "summon" || a.type === "discard") && a.hand_idx === sel.idx;
    return (a.type === "change_stance" && a.field_idx === sel.idx) ||
      (a.type === "attack" && a.attacker_idx === sel.idx);
  });
  for (const a of picked) {
    const b = el("button", "", label(a));
    b.onclick = () => send({ type: "play", action_id: a.id });
    box.appendChild(b);
  }
  for (const t of ["to_battle", "end_battle", "end_turn"]) {
    const a = legal.find((x) => x.type === t);
    const b = el("button", "", label({ type: t }));
    b.disabled = !a || !has(t);
    if (a) b.onclick = () => send({ type: "play", action_id: a.id });
    box.appendChild(b);
  }
  // Only discards are legal: the hand is over the limit and phase buttons stay disabled.
  if (view.current === view.you && legal.length > 0 && legal.every((a) => a.type === "discard")) {
    box.appendChild(el("div", "hint", "Tay quá giới hạn: chọn 1 lá trên tay để bỏ"));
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
    case "damage": t = `${who} nhận ${e.amount} sát thương` + (e.detail ? ` (${e.detail})` : ""); break; // e.player = victim
    case "destroy": t = `${e.card ? e.card.name : "?"} bị tiêu diệt`; break;
    case "to_battle": t = `${who} vào battle`; break;
    case "discard": t = `${who} bỏ ${e.card ? e.card.name : "1 lá"}`; break;
    case "phase_start": {
      const sep = el("div", "log-line phase-line", `— ${PHASE_LABEL[e.detail] || e.detail} —`);
      const lg = $("log");
      lg.appendChild(sep);
      lg.scrollTop = lg.scrollHeight;
      return;
    }
    case "phase_end": return;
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
    case "init": node = el("div", "ag thinking", "Agent khởi động" + (it.text ? " (model " + it.text + ")" : "")); break;
    default: node = el("div", "ag tool-result", safeJSON(it));
  }
  box.appendChild(node);
  box.scrollTop = box.scrollHeight;
}

function safeJSON(v) { try { return v === undefined ? "" : JSON.stringify(v); } catch (_) { return String(v); } }

function setStatus(t) { $("agent-status").textContent = t; }

const STATE_LABEL = { running: "đang chạy", stopped: "đã dừng", done: "xong" };

// applyStatus renders an agent_status payload {state, exit_code, stderr_tail}.
function applyStatus(st) {
  agentState = st && typeof st === "object" ? st : null;
  const box = $("agent-stderr");
  if (!agentState) {
    setStatus("Agent: chưa có trạng thái");
    box.classList.add("hidden");
    updateRestart();
    return;
  }
  const state = agentState.state || "?";
  let t = "Agent: " + (STATE_LABEL[state] || state);
  if (typeof agentState.exit_code === "number" && state !== "running") t += " (exit " + agentState.exit_code + ")";
  setStatus(t);
  const tail = agentState.stderr_tail || "";
  $("agent-stderr-text").textContent = tail;
  box.classList.toggle("hidden", tail === "");
  if (tail === "") box.open = false;
  updateRestart();
}

// The restart button is offered only for a stopped agent in an unfinished game.
function updateRestart() {
  const show = !!agentState && agentState.state === "stopped" && !(view && view.over);
  $("restart-btn").classList.toggle("hidden", !show);
}

$("restart-btn").onclick = () => send({ type: "restart_agent" });

// ---- boot ----
loadDecks().then(() => {
  if (location.hash.length > 1) enterMatch(location.hash.slice(1));
});
