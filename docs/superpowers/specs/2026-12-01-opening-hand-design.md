# Defense battles, opening redraw, four-card hand (`RUL-026`, `RUL-027`, `RUL-028`)

Date 2026-12-01. Owner answers 2026-12-01: one PR for the three; the agent's merged lessons stay
untouched (`agent/lessons.md` is never edited by hand) and the prompt states the new rule and that it
overrides older lessons; both players decide the redraw **at the same time**; the redraw dialog has
only two buttons.

## `RUL-026`: a battle against a Defense monster deals no HP damage to its owner

- `resolveBattle` (`internal/engine/battle.go`): when the target is in Defense and the attacker's
  value beats the DEF, the target is destroyed (Bất tử, wards and every effect as today) and its
  owner loses **no** HP. The `damage(opp, diff)` call is skipped only for a defending target; an
  Attack-stance target keeps today's damage.
- When the DEF is higher, the attacker's owner still loses `DEF − ATK` (owner decision, unchanged).
- Tie rules unchanged.
- Anything else that reads "damage from a battle won against a Defense monster" (Tiêu diệt, battle
  log lines, `hp_zero` checks) follows from the engine; the UI reads events.
- Text: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both) and the worked examples
  (`ui/src/components/help/examples.ts` if it shows a Defense loss), the agent prompt, the
  card-design register note on the −DEF cards (Elf Archer, Cavalier, Erlang Shen, Huntsman: their
  value is the kill only now).

## `RUL-028`: four opening cards

`DefaultRuleset.StartHand` becomes 4. Seeded tests that relied on a 3-card hand are fixed one by one
(a test that needs a known hand may pin `StartHand: 3` in its own Ruleset, or pick a new seed); docs
and the prompt say 4.

## `RUL-027`: opening redraw

**Flow.** `order:*` as today sets the first player and deals the opening hands (alternating, first
player first). The game then stays in `PhaseSetup` in an **opening step** instead of entering turn 1:

- Both players act **at the same time**. Each player who has not decided yet has exactly two legal
  actions: `redraw` and `keep` (type `opening`), through `Apply` like every action, so seed + log
  still replay (the log records the order the answers came in).
- An answer is recorded, not applied: it emits `opening_choice` {player} (public, no detail, so the
  other side learns only that this player has decided).
- When **both** have answered, the engine resolves them in seat order, the first player first: a
  `redraw` puts the player's whole hand back into the deck, shuffles that deck with `g.rng`, draws the
  same number of cards and emits `redraw` {player} (public, no cards; the draws are `draw` events,
  hidden from the other seat as always). A `keep` emits nothing more. Then turn 1 starts as today
  (`turn_start`, Draw phase).
- Once per player, free, only here.

**Who may act.** `Game.Actor()` keeps its meaning for every other phase. New
`func (g *Game) CanAct(p PlayerID) bool`: true when p has a legal action (in the opening step, both
undecided players; elsewhere `p == Actor()`). `Apply` and `match` waits use `CanAct`. During the
opening step `Actor()` returns the first undecided player in seat order (first player first) so old
callers stay sane. Views carry `opening: {decided: bool, opponent_decided: bool}` (omitted outside the
step).

**Timeouts.** The human seat's decision timer (45 s, `DecisionTimeout`) also arms for the opening step
and plays `keep`. The agent's optional limit (`-agent-turn-timeout`, `AGT-006`) times its opening
choice and plays `keep`; with no limit nothing is armed.

**UI.** After the coin-toss overlay, while the human is undecided: a dialog "Đổi bài đầu trận?"
showing the hand, with two buttons **Giữ bài** / **Đổi bài** (keyboard: arrows + Enter, as
`DecisionDialog`) and the countdown from the deadline. After the human answers and Claude has not:
the hint "Claude đang cân nhắc đổi bài…". Log lines: "<who> đổi bài đầu trận" for `redraw`;
nothing for `opening_choice` beyond an optional "<who> đã chọn". The UI never computes legality; it
reads `legal`.

**Agent.** `play` with `redraw` / `keep`; `wait_for_my_turn` wakes for the opening step; the prompt
says when a hand is a brick (no monster it can summon without a sacrifice, no ATK ≥ 4 to play in the
first turns) and that the choice is simultaneous and free.

**Replay note.** Every seed's RNG order changes from the first redraw on; the deal itself is
unchanged except for its size (`RUL-028`).

## Not in scope

Changing `agent/lessons.md`; a second redraw; partial redraws (pick cards to replace).

## Review focus

1. Both players answer: resolution order is the first player first regardless of answer order, so
   two logs with the answers in different order differ only by the `opening_choice` order.
2. The other seat never sees the redrawn cards (draw events hidden) nor the decision before both
   answered (only `opening_choice`, no detail).
3. The human times out while the agent has already answered: `keep` is played, turn 1 starts.
4. A deck smaller than the hand cannot happen at 30 cards, but the redraw must not lose cards (hand
   size and deck size after = before).
5. A match restored mid-opening (WS reconnect) shows the dialog again with the right state.
