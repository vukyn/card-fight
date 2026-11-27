# Trap cards, first cut (`RUL-012`) — design

Date: 2026-11-27. Status: approved by the owner ("duyệt, subagent", 2026-11-27).

## Intent

Lá Bẫy exist as a frame (`card.trap*`, `TypeEmblem` square) but no card is one and the engine has no
way to answer an opponent's move. `RUL-012` adds the first cut: a trap is set face down from the hand,
and when the opponent declares an attack on its owner the engine pauses before the battle and asks the
owner whether to fire it. It ships with one card, **Ancient Oath** (Lời Thề Cổ Xưa), and unblocks the
four faction traps (`EFX-032`..`EFX-035`).

## Owner decisions (2026-11-27)

1. **The response window opens only when a set trap can fire** (option (a)): its `can_trigger` gate passes
   for this attack. The opponent can read the pause as "a set card fits this attack"; the owner accepted that.
2. **A human trap window auto-answers `Bỏ qua` after 45 s** (the `EFX-040` ruling, applied here; a trap
   window always has `Bỏ qua`). The agent seat has no timeout (`AGT-006`).
3. **The proving card is Ancient Oath only.** Bẫy goblin, Bẫy dây leo and Lời thách đấu stay with their faction items.
4. **A trap can never fire in the turn it was set.**
5. Name **Ancient Oath**, `name_vi` **Lời Thề Cổ Xưa** (approved).

## Goals / non-goals

- Goal: set, hidden-information-safe zones, one trigger (attack declared on the trap owner), a private
  response window that pauses the attack, a trap that changes the attacker's ATK for that battle, the
  45 s human timeout, agent + UI support, one shipped card.
- Non-goals: chains (a response to a response), more than one trap per attack, other trigger events
  (summon, spell cast), traps that move cards or redirect attacks, a trap timeout for the agent.
- Anti-goal: any path that lets the opponent (human or agent, view, event, MCP result, Lua) learn a
  face-down card's id or name before it fires or leaves the field.

## Rules

- **Card data:** `type: trap` (no `spell:` kind, no ATK/DEF, no monster keys, never a token), with
  `effects.script` and an `effects.list` of exactly one effect whose trigger is **`attacked`** (keyword
  "Khi bị tấn công"). `attacked` is a load error on any other card type; a trap with no effect, another
  trigger, or two effects is a load error. A trap may carry `faction`.
- **Set:** legal action `set:<hand>` (type `set`) in the owner's own Main 1 / Main 2, no decision open
  or queued, while a Phép/Bẫy zone is free. It takes the **lowest free zone** (my call: the zone choice
  has no rules meaning, and it spares the UI and the agent a zone step). No summon used, no per-turn
  limit. Event `set` {player, card, zone}. A set trap stays until it fires or is destroyed (Gust).
- **Monster paths skip traps** exactly as they skip spells (summon, Hiện diện, `sacrifice_match`,
  `count_own_field`, `hand_cards` filters, `has_card`, `summon_card`, `summon_self`). A trap is never cast.
- **Hidden:** the owner sees the card and `face_down: true`; the other seat sees the zone as a blank
  trap card (`{type: "trap"}`, no id, no name, no printing) with `face_down: true`. The `set` event's
  card is blanked the same way in the other seat's `ViewEvents`. `ctx.spell_cards()` lists a face-down
  card with `id = ""`, `name = ""`, `face_down = true` for **both** sides (it feeds public decisions).
  Gust labels such a target "Lá úp (ô N)" and can destroy it; the `destroy` event then reveals it
  (it is going to the public graveyard).
- **The window:** when the attacker plays `attack:<i>:<j|direct>`, before anything else of the attack
  (before `Attacked` is set), the engine lists the defender's **firable** traps: face down, set in an
  earlier turn (`SetTurn != turn`), trigger `attacked` handled by a loaded script, and `can_trigger`
  true (no `can_trigger` = true). None: the attack resolves as today. Some: event `declare`
  {player = attacker, card, slot, target card + target slot, or detail `direct`}, then a **private**
  decision opens: decider = defender, `window: "trap"`, trigger `attacked`, card = blank trap card,
  options `trap:<zone>` (label = the trap's name) for each firable trap in zone order, plus `skip`
  ("Bỏ qua"). The attacker has no legal action while it is open.
- **Answer `trap:<zone>`:** event `trap` {player = owner, card (revealed), zone}, then `effect`
  (detail `attacked`), then `on_trigger` runs (read-only) and returns `{attacker_atk = n}`, n in -9..0
  (missing = 0; any other shape or an error: logged, no mod, the trap is still spent); the zone empties
  and the card goes to the graveyard with no `destroy` or `discard` event (as an instant spell). Then the
  attack resolves exactly as today, with the attacker's effective ATK lowered by n **for that battle
  only** (floor 0, never stored), in a battle and in a direct attack alike. The `attack` event carries
  `attacker_mod` (omitted when 0). Answer `skip`: the attack resolves as today.
- **Resume guard:** the attack resolves only if the attacking unit is still the same `*Unit` in its slot
  and a targeted defender is still the same `*Unit` (with read-only trap hooks nothing can move them; the
  guard is defensive) and the game is not over. Otherwise the attack is dropped (the attacker keeps its
  attack).
- **Timeout (human seat only):** when a trap window opens for seat 0, `internal/match` arms a 45 s timer
  keyed to that window; if the same window is still open when it fires, the match plays `choose:skip`
  for seat 0 with reason `timeout`, through the normal `Apply` path (logged, replayable). Answering,
  game over, a new window or closing the match disarms it. The WS state carries `decision_deadline`
  (unix ms) while the human's window is open; the dialog shows a countdown. The engine stays clock-free.

## Lua API v17

- New trigger `attacked` → hook **`on_trigger(ctx)`**, optional gate **`can_trigger(ctx)`**
  (`can_trigger` without an `attacked` effect is a load error; `on_trigger` is required for it).
- `ctx.event` (only in these two hooks; nil elsewhere): `{ attacker = {slot, id, name, faction, atk},
  target = {slot, id, name, faction} or nil }` — `atk` the attacker's effective ATK, `faction` `""` for
  a token or a card without one, `target` nil for a direct attack. Slots 0-based.
- Both hooks are read-only: `draw`, `offer`, `summon_*`, `add_atk`, `heal`, `damage`, `pay_hp`,
  `sacrifice*`, `destroy_spell` raise. Read-only getters (`owner_hp`, `max_hp`, `max_field`,
  `spell_cards`, `hand_count`) answer.
- `can_trigger` returns a boolean; an error or non-boolean counts as false (logged, rate-limited).
- `ctx.spell_cards()` entries gain `face_down` (boolean).
- Engine side: a new optional interface (fakes unaffected), asserted like `CastGate`:
  `TrapEffects{ CanTrigger(api, owner, card, AttackInfo) bool; OnTrigger(api, owner, card, AttackInfo) AttackMod }`;
  `AttackMod` gains `AttackerATK`.

## The card

| id | no | name / name_vi | type | rarity | faction | effect |
|---|---|---|---|---|---|---|
| `ancient_oath` | 34 | Ancient Oath / Lời Thề Cổ Xưa | trap | rare | dragon | Khi bị tấn công: "Nếu mục tiêu là quái Phe Rồng của bạn, quái tấn công −3 ATK trong trận đó." |

`can_trigger`: `ctx.event.target ~= nil and ctx.event.target.faction == "dragon"` (a direct attack or a
non-Rồng target never opens the window). `on_trigger`: `{ attacker_atk = -3 }`. Printings `normal`,
`foil`, image `ancient_oath.webp` (art already made; record `data/cards/art/ancient_oath.md`).
The effect text is my wording of the owner's "Khi quái Phe Rồng của bạn bị tấn công: quái tấn công −3
ATK trong trận đó." under the keyword chip.

## Agent and UI

- MCP: the `play` description and the action-id list name `set:<hand>` and the trap window
  (`choose:trap:<zone>` / `choose:skip`, private, decided on the opponent's turn; `wait_for_my_turn`
  already wakes for it). The prompt gets a Lá Bẫy section. `TestNoLeakAcrossTools`-style tests prove a
  human's face-down trap never reaches the agent (view, events, decision, `spell_cards` via Gust).
- UI: the hand menu entry "Úp" for a legal `set`; a face-down zone strip (card back pattern, label
  "Lá úp"; the owner also sees the name, marked úp); a `set` flight (face down for the opponent); log
  lines for `set` ("úp một lá"), `declare` ("tuyên bố tấn công"), `trap` ("kích hoạt bẫy <name>") and
  the attacker mod; `DecisionDialog` with `window: "trap"` titled "Phản hồi đòn tấn công", naming the
  attacker and target from the `declare` event, with the countdown; the hint while Claude decides a
  window reads "Claude đang cân nhắc phản hồi…" (no card name). Rules text in `docs/HowToPlay.md` and
  `HowToPlayDialog` (edit both).

## Left to the builder

Event and helper names not fixed above, file layout inside packages, story names, exact log wording
within the meaning above.
