# Graveyard to Hand Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `ctx.grave_to_hand`, a `kind` key for `grave_cards`, `grave_to_deck` in a cast and `owner` in `ctx.event.destroyed` (Lua API v71), then ship the six recycling cards that wait on them.

**Architecture:** One engine method beside `GraveToDeck` (`internal/engine/deck_spells.go`) moves a card from the owner's graveyard to a random hand position and emits a public `grave_to_hand` event whose `hand_idx` only the owner sees. The sandbox registers it with the `search` hook set plus `on_ally_destroyed`. Cards are YAML + Lua only.

**Tech Stack:** Go 1.27.4 (engine, effects, cards), gopher-lua, React 19 + Chakra v3 UI.

**Spec:** `docs/superpowers/specs/2026-12-08-grave-to-hand-design.md`

## Global Constraints

- Lua API **v71** (`docs/lua-api.md` header, a changelog paragraph in `internal/effects/sandbox.go` above the v70 one).
- `grave_to_hand(id)`: oldest copy in the owner's graveyard (newest in `on_ally_destroyed`); any kind; never `Token` or `Created`; `dropGraveMark`; insert at `g.rng.IntN(len(hand)+1)`; event `grave_to_hand` {Player, Card, HandIdx}, `HandIdx` stripped for the other seat like `EvSearch` (`view.go` `ViewEvents`); allowed: `hookChoice` with `SearchTrigger(trigger)` true, or `trigger == TriggerAllyDestroyed`; error `ErrBadDeckMove` otherwise / on a missing card; no-op after game over; never blocked by `deckLocked`.
- `grave_cards{kind = monster|spell|trap|card, <one filter>?}`; no `kind` = monster (unchanged); unknown kind or two filters: script error.
- `grave_to_deck` allowed when `trigger == TriggerPerTurn || trigger == TriggerCast` (on_choice only).
- `ctx.event.destroyed.owner`: the graveyard owner (`homeOf`), added as `AttackSide.Owner int` (set only by `destroy`; other AttackSide uses leave it 0 and never read it).
- Cards (ids and texts verbatim from `docs/factions/*.md` § Planned cards): `hatchery_keeper` BAS 12, `scavenge` BAS 24, `acorn_keeper` BAS 40, `gleaning` BAS 74, `turtle_claw` MYT 37, `book_of_life_and_death` MYT 70. Every later card of the series moves up (spec § Numbering: inserted at the end of its faction's block, `CRD-032` order kept; 59 BAS and 78 MYT cards move). YAML stays in number order. Printings normal + foil. Gleaning's line has `draws: true`; no other new line does.
- Records keep old numbers (`docs/decisions.md`, `docs/superpowers/`, art record headers); art images and records for the six cards are already committed.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd`, `cd ui && npx tsc -b && npx eslint .` (exactly 2 known errors CardArt.tsx, ShopPage.tsx; 1 known warning GameLog.tsx), `npx vitest run --project unit`, `--project storybook` (kill ports 6006/6007 after), `make build`.
- Agent-text golden: regenerate (`UPDATE_GOLDEN=1 go test ./internal/cards -run TestAgentTextUnchanged`), owner approved 2026-12-08. Stage explicit paths; never touch `agent/lessons*`; never `git add -A`.

## Review Focus

1. The returned card's hand index reaching the opponent (view event, MCP history, chat prompt) — test in Task 1 (`ViewEvents` for the other seat has no `hand_idx`).
2. `grave_to_hand` under the opponent's Hush Crow `deck_lock` — must still move the card; test in Task 1.
3. Book of Life and Death when a stolen opponent unit (foreign, `RUL-021`) is destroyed on your field, or when two copies of the id lie in your graveyard — nothing moves for the foreign one; the newest copy moves otherwise; test in Task 3.
4. Scavenge with only one Goblin, Gleaning with exactly 3 monsters including two copies of one id — the step lists must not offer a card already taken; tests in Task 3.
5. Turtle Claw with a Divine Crossbow **and** Lạc Hồng monsters: the Crossbow is taken, no step opens; with neither, the spell is not castable; test in Task 3.

---

### Task 1: Engine — `GraveToHand`, `GraveCards` kind, cast `GraveToDeck`, destroyed owner

**Files:**
- Modify: `internal/engine/deck_spells.go` (`GraveToHand` beside `GraveToDeck`; `GraveToDeck` trigger check), `internal/engine/effects.go` (`EffectAPI` methods, `GraveCards` signature, `AttackSide.Owner`), `internal/engine/types.go` (`EvGraveToHand`), `internal/engine/view.go` (hand index stripped), `internal/engine/battle.go` (`destroy` passes `Owner: home`)
- Test: `internal/engine/grave_to_hand_test.go`; update callers of `GraveCards` in engine fakes

**Interfaces:**
- Produces: `EffectAPI.GraveToHand(id string) error`; `EffectAPI.GraveCards(kind string, match Presence) []Card` (kind `""`/`"monster"`, `"spell"`, `"trap"`, `"card"`); `EvGraveToHand EventType = "grave_to_hand"`; `AttackSide.Owner int`.

- [ ] **Step 1: Failing tests** `grave_to_hand_test.go`:
  - `TestGraveToHandOldestCopy`: two copies in the graveyard → the first is taken, `len(discard)` −1, the card in hand, one `grave_to_hand` event, no `shuffle`.
  - `TestGraveToHandSpell`: a spell in the graveyard is taken; a token / created card is `ErrBadDeckMove`, nothing moves.
  - `TestGraveToHandHooks`: allowed in `hookChoice` with `cast`, `destroyed`, `graveyard`, `summoned`, `per_turn`, and with trigger `ally_destroyed`; `ErrBadDeckMove` in `hookChoice` with `attack` and in `hookCast`.
  - `TestGraveToHandAllyDestroyedNewest`: under `ally_destroyed` the newest copy is taken.
  - `TestGraveToHandHiddenIndex`: `ViewEvents` for the owner has `HandIdx`, for the other seat it is nil, card visible to both.
  - `TestGraveToHandIgnoresDeckLock`: with `deckLocked(owner)` true the card still moves.
  - `TestGraveToHandMarksAligned`: a Dưới mộ mark on a later graveyard card still points at that card after the move.
  - `TestGraveCardsKind`: `"spell"` lists spells only, `"card"` everything but tokens, `""` monsters (unchanged).
  - `TestGraveToDeckInCast`: `hookChoice` + `cast` now succeeds; `attack` still fails.
  - `TestAllyDestroyedOwnerIsHome`: a foreign unit destroyed on p's field gives `AttackSide.Owner == other(p)`.
- [ ] **Step 2: Run** `go test ./internal/engine -run 'GraveToHand|GraveCardsKind|GraveToDeckInCast|AllyDestroyedOwner'` — FAIL (undefined).
- [ ] **Step 3: Implement** the above; update every fake `EffectAPI` / `GraveCards` caller so `go vet ./internal/...` compiles.
- [ ] **Step 4: Run** `go test ./internal/engine ./internal/match -race` — PASS.
- [ ] **Step 5: Commit** `feat(engine): graveyard to hand (EFX-092)` with explicit paths.

### Task 2: Effects — Lua API v71

**Files:**
- Modify: `internal/effects/sandbox.go` (`grave_to_hand` registration with the allowed set, `grave_to_deck` allowed set, `grave_cards` `kind` parsing, `ctx.event.destroyed.owner`, v71 paragraph), `internal/effects/effects.go` if the ally-destroyed event table is built there
- Test: `internal/effects/v71_api_test.go`

**Interfaces:**
- Consumes: Task 1's `GraveToHand`, `GraveCards(kind, match)`, `AttackSide.Owner`.
- Produces: Lua `ctx.grave_to_hand(id)`, `ctx.grave_cards{kind=…}`, `ctx.event.destroyed.owner`.

- [ ] **Step 1: Failing tests** `v71_api_test.go` (small inline scripts through the runner + a real engine game):
  - `grave_to_hand` in a cast `on_choice` moves a graveyard card; in `on_cast` it is a script error naming the allowed hooks; an empty id or a number is a script error.
  - `grave_cards{kind="spell"}` lists a spell; `grave_cards{kind="weird"}` and `grave_cards{kind="spell", name="X", faction="goblin"}` are script errors; `grave_cards{}` still monsters only.
  - `grave_to_deck` in a cast `on_choice` works.
  - an `on_ally_destroyed` script reads `ctx.event.destroyed.owner` and may call `grave_to_hand`.
- [ ] **Step 2: Run** `go test ./internal/effects -run V71` — FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test ./internal/effects ./internal/cards -race` — PASS.
- [ ] **Step 5: Commit** `feat(effects): grave_to_hand and grave_cards kind (Lua API v71)`.

### Task 3: Cards — six recycling cards

**Files:**
- Modify: `data/cards/basic.yaml` (four cards inserted in number order, every later `no:` +1/+2/+3/+4), `data/cards/myt.yaml` (two cards, later `no:` +1/+2), number references in `docs/card-design.md`, `docs/mechanics.md`, `docs/lua-api.md`, `docs/TECHNICAL_OVERVIEW.md`, `docs/card-watchlist.md`, open `TODO.md` entries and `docs/factions/*.md` hand-written sections (planned rows of `CRD-037` / `EFX-093` cards drop their number), pins in `internal/cards` / `internal/effects` (`TestShippedDataLoads` pool count +6, faction / price / rarity pins), `internal/cards/testdata/agent_text.golden.json` (regenerated), `docs/factions/*.md` (`make faction-docs`; delete the shipped rows from § Planned cards)
- Create: `data/cards/effects/{hatchery_keeper,acorn_keeper,scavenge,gleaning,turtle_claw,book_of_life_and_death}.lua`; `data/cards/art/<id>.md` + `data/cards/images/<id>.webp` when the owner's images arrive (`cwebp -q 88 -crop 0 0 896 1040` for 896×1200, `-crop 0 0 864 1000` for 864×1152)
- Test: `internal/effects/recycling_cards_test.go`

- [ ] **Step 0: Renumber** with a script (map old → new per series from the YAML order with the six cards inserted), applied to `no:` and to every live `BAS n` / `MYT n` / `BAS-0nn` reference listed above; a test pins the new numbers of the six cards and of two moved cards per series (Knight Commander 48, Single Banner 73, Sun Wukong 38, Bottomless Well 116), and that each series' numbers are 1..N in faction order.
- [ ] **Step 1: Failing test** `recycling_cards_test.go` (real scripts, engine game, `mustApply`):
  - Hatchery Keeper Normal Summoned with Dragon Egg + Dragon Whelp in the graveyard → one public step with both, no skip; pick Whelp → in hand; with neither → no decision.
  - Acorn Keeper destroyed with another Forest monster and an Acorn Keeper in the graveyard → only the other is offered.
  - Scavenge: not castable without a Goblin in the graveyard; with one Goblin → step 1 lists it, step 2 opens only if one remains; with two → both taken via two steps, step 2 has skip.
  - Gleaning: not castable with 2 monsters; with 3 (two copies of one id) → three steps each listing what remains, deck +3 shuffled, hand +2; under the owner's `deck_lock` the 3 go to the deck and nothing is drawn.
  - Turtle Claw: Crossbow + Lạc Hồng monster → Crossbow to hand, no step; only a Lạc Hồng monster → one step; neither → not castable.
  - Book of Life and Death: own Tây Du monster destroyed → back in hand; a Tây Du token or a non-Tây-Du unit → nothing; a foreign Tây Du unit (opponent's card) destroyed on your field → nothing; lasts 3 turns; not castable without an own Tây Du monster on the field.
- [ ] **Step 2: Run** `go test ./internal/effects -run Recycling` — FAIL.
- [ ] **Step 3: Add** card data (texts verbatim), scripts, pins; `make faction-docs`; regenerate the golden; art records once images are in.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` and `gofmt -l internal cmd` — PASS / empty.
- [ ] **Step 5: Commit** `feat(cards): six recycling cards (CRD-034, EFX-092)`.

### Task 4: UI, docs, records

**Files:**
- Modify: `ui/src/utils/describeEvent.ts` (+ test), `ui/src/utils/boardEffects.ts` (+ test), `internal/chat/prompt.go` (+ test), `docs/lua-api.md` (v71 header; `grave_to_hand`, `grave_cards` kind, `grave_to_deck` hooks, `destroyed.owner`), `docs/mechanics.md` (graveyard → hand, not a draw, `deck_lock` does not block it), `docs/TECHNICAL_OVERVIEW.md` if it lists events, `docs/card-design.md` register (planned → shipped), `docs/decisions.md` (`EFX-092` record), `TODO.md` (close `EFX-092`, `CRD-034` row/entry: 6 of 10 shipped), `internal/agent/claude.md.tmpl` only if it lists graveyard moves

- [ ] **Step 1: Failing tests:** `describeEvent.test.ts` line for `grave_to_hand` (own: with the card; opponent's: the card name, no position); `boardEffects.test.ts` effect for it; chat prompt test line.
- [ ] **Step 2: Run** `npx vitest run --project unit` — FAIL.
- [ ] **Step 3: Implement** UI and write the docs; TODO audit `python3 "$HOME/Library/Application Support/orca/claude-profiles/f9473053-361e-40e9-ad68-237e149105e2/home/skills/writing-todo/todo.py" audit TODO.md` → 0 errors.
- [ ] **Step 4: Run** every gate in Global Constraints.
- [ ] **Step 5: Commit** `docs: graveyard to hand (EFX-092)` plus the UI commit.
