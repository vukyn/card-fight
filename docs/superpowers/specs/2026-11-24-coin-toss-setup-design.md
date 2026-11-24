# Coin toss, choose to go first or second, dealt opening hands (`RUL-008`)

## Intent

Today a match starts all at once: `engine.New` shuffles both decks, picks the first player with
`g.rng.IntN(2)` and deals three cards each, and the UI only prints "Claude đi trước" in the log.
The owner wants the start of a match to feel like sitting down at a table: a coin is tossed, the
winner **really chooses** to go first or second, the decks are shuffled visibly and the opening
hands are drawn card by card.

The choice is a real rule, not decoration: whoever wins the toss (the human or Claude) decides,
and the match plays out from that decision.

## Goals

- A new pre-game phase `setup`. The coin winner's only legal actions are `order:first` and
  `order:second`; until one is played no hand is dealt and nobody else can act.
- Claude decides through the existing MCP tools when it wins the toss (no new tool).
- Determinism kept: a seed reproduces the decks and the toss winner; the log records the choice,
  so seed + log replays the match.
- UI: shuffle animation on both deck piles, coin-flip animation that lands on the engine's
  result, a choice dialog for the human, Claude's choice shown when it decides, then the opening
  hands drawn one card at a time.
- Every shuffle shows: Dragon Egg's mid-match deck reshuffle (`summon_card` from the deck)
  emits the same `shuffle` event and plays the same animation on that deck pile.

## Non-goals

- No mulligan, no redraw, no "call heads or tails" bet (the toss is 50/50 from the seed).
- No change to the turn rules after the choice (first player still skips the turn-1 draw and
  has no battle on turn 1).

## Anti-goals

- The UI or MCP deciding anything: the toss and the choice go through `engine.New` /
  `LegalActions` / `Apply` like every other rule.
- Leaking hidden information: the setup events carry no card; the opening `draw` events are
  filtered by `View`/`ViewEvents` exactly like today.
- An animation that can be stuck or that hides the choice: the human must always be able to
  choose, under reduced motion too.

## Approaches

| | Approach | Trade-off |
|---|---|---|
| **A (chosen)** | New engine phase `PhaseSetup` with actions `order:first` / `order:second`. | All through `Apply`; replayable; MCP needs no new tool. Touches engine tests that assume hands are dealt by `New`. |
| B | Reuse the effect decision (`choose:<id>`). | Reuses `DecisionDialog`, but `Decision` is tied to a source card and the Lua hooks; a card-less decision muddles `EFX-002`. |
| C | Pick the order in `match` before `engine.New`. | Breaks "every action goes through `engine.Apply`"; the log would not record the choice. Dropped. |

The owner picked A.

## Engine design (`internal/engine`)

### `New`

1. Validate decks (unchanged).
2. Shuffle both decks (unchanged RNG use and order), set HP and fields.
3. `winner := PlayerID(g.rng.IntN(2))`, the same RNG draw that picked the first player before,
   so an existing seed gives the same decks and the same toss winner as its old first player.
4. `g.turn = 0`, `g.current = winner`, `g.phase = PhaseSetup`.
5. Events, in order: `game_start` (player = winner), `shuffle` (player 0), `shuffle` (player 1),
   `coin_toss` (player = winner), `phase_start` (detail `setup`).
6. No hand is dealt. `New` returns.

### Setup phase

- `PhaseSetup Phase = "setup"`. `LegalActions(p)` in setup: for `p == Actor()` (the winner),
  exactly `[order:first, order:second]` (new `ActionType` `ActOrder`, ids fixed), else nil. No
  `end_turn`.
- `Apply(winner, "order:first" | "order:second")`:
  1. emit `order` (player = winner, detail `first` | `second`);
  2. `g.current` = winner for `first`, `other(winner)` for `second`;
  3. emit `first_player` (player = new current) — the existing event, same meaning;
  4. `g.turn = 1`;
  5. deal `StartHand` cards each, alternating, first player first (`draw` events; hands are the
     same as dealing one player after the other, since each deck is separate);
  6. emit `turn_start`, then `enterPhase(PhaseDraw)` (which emits `phase_end setup` because the
     phase is not empty, then the usual draw-phase flow).
- `Turn()` is 0 during setup. Events emitted in setup carry `turn: 0`.
- No decision can be open in setup (no effect can fire); `hand_empty` self-destruct, offers and
  `resumeEnd` are not reached by an `order` action. The builder confirms `Apply`'s post-action
  hooks are no-ops here (empty fields and hands before the deal; after the deal the hands hold 3).

### New event types (`types.go`)

- `EvShuffle = "shuffle"`: a player's deck was shuffled. No card. Public.
- `EvCoinToss = "coin_toss"`: player = the toss winner. Public.
- `EvOrder = "order"`: player = winner, detail `first` | `second`. Public.

`ViewEvents` passes them to both seats unchanged.

### Mid-match reshuffle

`summon_card` with zone `deck` (`internal/engine/effects.go`, the `g.rng.Shuffle` after the
take) emits `shuffle` (player = owner) right after the summoned unit is placed, so the log reads
`summon` then `shuffle`. RNG use is unchanged, so seeds still replay. A hand take emits nothing.
Any future engine reshuffle emits `shuffle` the same way. The opening `draw` events keep today's
filtering (the opponent sees a draw without the card).

### View

`PlayerView.Phase` reports `setup`, `turn` 0, hands empty, deck counts 30. No new view field:
the winner is the `current` seat during setup, and both seats see it.

## Match / MCP / agent

- `match`: no logic change. `WaitForTurn` already returns `your_turn` to the `Actor()`, so the
  agent is woken when it won the toss, and waits (`still_waiting`) while the human chooses.
- `mcpserver`: `play` description gains one sentence: in phase `setup` the coin winner plays
  `order:first` or `order:second`. `wait_for_my_turn` description unchanged.
  `TestNoLeakAcrossTools` must still pass; add a check that no MCP result during setup names a
  card of the human's deck.
- Agent prompt (`agent/strategy.md`): a short rule of thumb for the choice: going first means no
  turn-1 draw and no turn-1 battle but the first summon; going second means one extra card and
  the first attack. Leave the actual pick to the agent.
- Chat (`internal/chat/prompt.go`): labels for `shuffle`, `coin_toss`, `order`.

## UI (`ui/src`)

- **Types:** `Phase` gets `setup`; `GameEvent.type` gets `shuffle`, `coin_toss`, `order`;
  `ActionType` gets `order`.
- **Opening overlay** (new component, e.g. `components/duel/CoinToss.tsx`), shown over the table
  while `view.phase === "setup"` and through the first deal:
  1. both deck piles play a shuffle animation (one per `shuffle` event);
  2. the coin flips and lands on the winner's face (one face "Bạn", the other "Claude");
     the result is read from the `coin_toss` event, never computed;
  3. **human won:** two buttons `Đi trước` / `Đi sau`, sending the matching legal `order:*`
     action once; arrows move between them, Enter picks; Esc and a click outside do nothing;
     `duelKeysEnabled` is off while it is open (same model as `DecisionDialog`);
     **Claude won:** the text `Claude đang chọn…` until the `order` event arrives, then
     `Claude chọn đi trước` / `đi sau` for a beat;
  4. the overlay closes and the opening `draw` events play as flights from each deck pile into
     the hands, one card at a time, alternating seats, first player first.
- **Shuffle on the table:** every `shuffle` event, at setup or mid-match, is a board effect
  (`boardEffects.ts`, new kind `shuffle`, owner me/them) that plays the shuffle animation on that
  seat's deck pile (`PileZone`) in `EffectsLayer`. Mid-match it plays after the step's summon
  flight; during Claude's replay it plays with Claude's step like any other effect.
- **Draw pacing:** the deal arrives in one step; `EffectsLayer` staggers the `draw` flights of a
  step (fixed delay per card, constant in `consts`) instead of starting them together. Applies
  to any step with several draws.
- **Reduced motion:** shuffle and flip become `fadeIn`; the result and the choice show at once;
  draws appear without flights. The choice is never skipped.
- **Log / describeEvent:** `shuffle` "Xào bài", `coin_toss` "<who> thắng tung đồng xu",
  `order` "<who> chọn đi trước/đi sau"; phase label `setup` "Chuẩn bị" (`PHASE_LABEL` only, not
  the `PhaseBar` list).
- **Reload mid-setup:** the snapshot shows the overlay at its decision step (no replay of the
  flip); the human can still choose.
- Storybook: stories for the overlay (human wins, Claude deciding, Claude chose, reduced motion)
  and a `Pages/DuelPage` story starting from setup; fixtures in `fixtures/scenarios.ts` updated.
  Keyframes in the theme (`theme/index.ts`).

## Tests

- Engine: setup state after `New` (phase, turn 0, empty hands, events in order); only the winner
  has legal actions, exactly the two `order:*`; `order:first` and `order:second` set `current`,
  deal 3 each and enter turn 1; same seed gives the same winner as the old first player; the
  other seat gets `ErrNotYourTurn`; views during setup leak nothing. `summon_card` from the deck
  emits `shuffle` after `summon`; from the hand it does not; a seed still replays the same deck.
- Existing tests: about 35 `engine.New` call sites in 17 test files expect a dealt game. Each
  package gets a small test helper that plays `order:first` for the toss winner, which yields
  exactly the old game (same first player, same hands). Seed pickers (`humanFirstSeed`,
  `newDefault`, `secretGame`) keep working through it. Tests asserting log sequence numbers are
  updated to the new event list.
- MCP: the agent wins the toss and plays `order:second`; the leak check during setup.
- UI: vitest for the overlay states, `describeEvent` and the `shuffle` board effect; a
  `Pages/DuelPage` story for Dragon Egg hatching from the deck (summon, then shuffle); `make build-storybook` renders the new
  stories.

## Docs

`docs/HowToPlay.md` and `HowToPlayDialog` (Thiết lập: tung xu, người thắng chọn đi trước hoặc đi
sau, rồi mỗi người rút 3 lá), `docs/TECHNICAL_OVERVIEW.md` (phase list, events),
`CLAUDE.md` (phase state machine note; the `summon_card` bullet says a deck take emits `shuffle`), `TODO.md` entry `RUL-008`.

## Calls made by Claude (owner can override)

- The toss plays automatically when the match opens; the human does not press a "Tung xu"
  button (the result is fixed by the seed either way).
- Turn number 0 during setup.
- Deal alternates seats, first player first.
- The winner chooses only first/second; no time limit on the choice.
- The same RNG draw that picked the first player now picks the toss winner.

## Left to the builder

Animation timings, coin artwork, exact overlay layout, the stagger constant, helper names.
