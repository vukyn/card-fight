# Dragon Egg Hatch Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Dragon Egg gets "Bị phá: Triệu hồi Dragon Whelp từ tay hoặc deck.", through two new
owner-only Lua calls; effect-summoned units (cards and tokens) may attack the turn they appear.

**Architecture:** The engine's `EffectAPI` gains `HasCard` and `SummonCard` (owner's own hand/deck
only); `internal/effects` binds them as `ctx.has_card` / `ctx.summon_card`; `dragon_egg.lua` is a
Slime-style decision script. Token and card effect summons share one placement rule:
`Attacked=false, StanceChanged=true`.

**Tech Stack:** Go (engine, gopher-lua sandbox), YAML card data, Lua script, React help dialog text.

**Spec:** `docs/superpowers/specs/2026-11-24-dragon-egg-hatch-design.md`

## Global Constraints

- Tests: `go test ./cmd/... ./internal/... -race` (never `./...`). UI text change: `make test-web`.
- Card text exactly: `Triệu hồi Dragon Whelp từ tay hoặc deck.`; trigger `destroyed`; script `dragon_egg.lua`.
- Option labels exactly `Từ tay, Tấn công, ô N` / `Từ tay, Phòng thủ, ô N` / `Từ deck, …` / `Bỏ qua`; ids `<zone>:<stance>:<slot>` and `skip`.
- Zones are exactly `"hand"` and `"deck"`; both calls act only on `ctx.owner`.
- `summon_card` only in `on_choice`; `has_card` in every hook.
- Deck take is followed by a shuffle with `g.rng` (seed replays the match). No `crypto/rand`.
- Effect summon ignores `Cost` (sacrifice, HP, presence) and does not set `g.summoned`.
- Effect-summoned unit: `SummonedTurn: g.turn, Attacked: false, StanceChanged: true`.
- Do not touch `data/decks/*.yaml`.
- Persisted text (comments, docs, commits) in normal prose; commits end with
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. Whelp summoned during its owner's own Battle phase (Egg destroyed by a self-destruct or an attack in the owner's turn) must be able to attack in that same battle, and must not get `stance:` in Main 2. — Task 1 owner-turn subtest.
2. Taking from the deck must not leak deck order: the next draw after a deck take comes from a reshuffled deck, and two games with the same seed and actions give identical logs. — Task 4 replay test.
3. Several Whelps in hand: exactly one leaves the hand (the lowest index), `hand_count` drops by 1. — Task 2 `TestSummonCardTakesFirstMatch`.
4. Field full except the Egg's freed slot: options list only that slot. — Task 4 options test with `recAPI{free: []int{2}}`.
5. `summon_card` with a token id or a card absent from the zone must move nothing and log a script error, and the decision still closes. — Task 2 + Task 3 error tests.

---

### Task 1: Effect-summoned tokens may attack the turn they appear

**Files:**
- Modify: `internal/engine/effects.go:151` (token unit flags) and the `SummonToken` doc comment (line ~40)
- Modify: `internal/engine/decision_test.go:326` `TestTokenCannotActTheTurnItAppears`
- Modify: `internal/effects/choice_test.go:87` (`TestSlimeOffersAndSummons` flag assertion)
- Modify: `internal/agent/claude.md.tmpl:47`, `internal/agent/workdir_test.go:200-220`
- Modify: `docs/HowToPlay.md:95`, `ui/src/components/help/HowToPlayDialog.tsx:602`, `CLAUDE.md` (token sentence under `summon_token`)

**Interfaces:**
- Produces: `func (g *Game) placeEffectUnit(p PlayerID, slot int, stance Stance, c Card)` in `internal/engine/effects.go` — sets the field slot to `&Unit{Card: c, Stance: stance, SummonedTurn: g.turn, StanceChanged: true}` and emits the `summon` event (`Slot`, `Detail: string(stance)`). Task 2 reuses it.

- [ ] **Step 1: Rewrite the test** as `TestTokenAttacksButKeepsStanceTheTurnItAppears`:
  - "summoned on the opponent's turn": unchanged (next own turn: `stance:0` and `attack:0:` legal).
  - "summoned on its owner's turn": after `choose:attack:0`, assert `hasPrefixID(g, agent, "attack:0:")` is **true**; apply `end_battle`; assert `hasPrefixID(g, agent, "stance:0")` is **false**; after both `end_turn`s, `stance:0` is legal again.
- [ ] **Step 2: Run** `go test ./internal/engine/ -run TestTokenAttacksButKeepsStance` — expect FAIL ("token cannot attack…").
- [ ] **Step 3: Implement** `placeEffectUnit`; `SummonToken` calls it after validation. Update the `SummonToken` doc comment: "may attack but cannot change stance in the turn it appears".
- [ ] **Step 4: Fix** `TestSlimeOffersAndSummons`: want `!u.Attacked && u.StanceChanged` (message "token in %s that may attack but keeps its stance").
- [ ] **Step 5: Update the rule text** everywhere it is stated:
  - `claude.md.tmpl:47`: `Slime con (ATK 1 / DEF 1, không có hiệu ứng) tấn công được ngay trong lượt nó xuất hiện nhưng không đổi stance được trong lượt đó`; the test string becomes `"tấn công được ngay trong lượt nó xuất hiện"` and its comment says so.
  - `HowToPlay.md:95` and `HowToPlayDialog.tsx:602`: "Slime con không có hiệu ứng, tấn công được ngay trong lượt nó xuất hiện nhưng không đổi thế được trong lượt đó, …" (rest unchanged).
  - `CLAUDE.md` `summon_token` bullet: "…and the token may attack but cannot change stance in the turn it appears."
- [ ] **Step 6: Run** `go test ./cmd/... ./internal/... -race` and `make test-web` — expect PASS.
- [ ] **Step 7: Commit** `feat(engine): effect-summoned tokens may attack the turn they appear (EFX-006)`.

### Task 2: Engine `HasCard` / `SummonCard`

**Files:**
- Modify: `internal/engine/effects.go` (interface, `effectAPI` methods, `ErrBadSummon`, `Zone`)
- Modify: `internal/effects/effects_test.go:21-44` (`recAPI` gains the two methods)
- Create: `internal/engine/summoncard_test.go`

**Interfaces:**
- Consumes: `placeEffectUnit` (Task 1).
- Produces, in package `engine`:
  - `type Zone string`; `const ZoneHand Zone = "hand"; ZoneDeck Zone = "deck"`
  - `var ErrBadSummon = errors.New("bad card summon")`
  - `EffectAPI.HasCard(zone Zone, id string) bool` — owner's zone; false for an unknown zone.
  - `EffectAPI.SummonCard(zone Zone, id string, slot int, stance Stance) error` — errors wrap `ErrBadSummon`.
  - `recAPI` (effects tests) gets `has map[string]bool` keyed `"hand:<id>"`/`"deck:<id>"`, and records `SummonCard` calls in `summons []string` formatted `"<zone>:<id>:<slot>:<stance>"`, returning `summonErr`.

- [ ] **Step 1: Write failing tests** in `summoncard_test.go` with an `eggFake` `Effects` (handles id `"egg"`; `OnDestroyed` offers; `ChoiceOptions` returns `hand:attack:<s>` / `deck:attack:<s>` for each free slot when `HasCard(zone, "whelp")`, plus `skip`; `OnChoice` parses the id, calls `SummonCard`, stores the error). Use `setup(t)`, `setField`, a 0/6 egg in attack stance attacked by a 5/5 unit. Tests:
  - `TestSummonCardFromHand`: owner hand `[x, whelp, whelp]`; after `choose:hand:attack:0`: slot 0 holds the whelp in attack, hand is `[x, whelp]` (index 1 removed), `g.summoned` unchanged, a `summon` event with slot 0 and `Detail "attack"`, unit `Attacked false, StanceChanged true, SummonedTurn g.turn`.
  - `TestSummonCardTakesFirstMatch`: deck `[a, whelp, b, whelp]`; deck take leaves 3 cards containing exactly one whelp, `a` and `b`.
  - `TestSummonCardFromDeckShuffles`: two games same seed, same actions → identical `g.decks[owner]`; and with a 20-card deck the post-take order differs from "original minus the taken card" for at least one of seeds 1..5.
  - `TestSummonCardIgnoresCost`: whelp with `Cost{Sacrifice: 2, HP: 5}` and a presence cost summons with HP unchanged and no `sacrifice`/`cost` events.
  - `TestSummonCardErrors` (table, each asserting `errors.Is(err, ErrBadSummon)` and field/hand/deck unchanged): card not in zone; zone `"grave"`; slot occupied; slot 3; stance `"sideways"`; token id `slime_token`; game over; called from `ChoiceOptions` (hookOptions).
  - `TestHasCardOwnerOnly`: whelp only in the opponent's hand → `HasCard(ZoneHand, "whelp")` false, no decision opens.
- [ ] **Step 2: Run** `go test ./internal/engine/ -run 'SummonCard|HasCard'` — expect build failure (undefined `ZoneHand`).
- [ ] **Step 3: Implement** both methods on `effectAPI`. `SummonCard` checks in order: hook is `hookChoice` (else error "only allowed in on_choice"), not over, zone valid, slot in range and empty, stance valid, id not ending in `tokenIDSuffix`, card present; then removes the first match (hand: lowest index; deck: lowest index = top), shuffles the deck with `g.rng.Shuffle` when the zone is deck, and calls `placeEffectUnit`. Add both methods to the interface doc with the spec's rules. Add stubs to `recAPI`.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` — expect PASS.
- [ ] **Step 5: Commit** `feat(engine): HasCard and SummonCard effect API (EFX-006)`.

### Task 3: Lua bindings `ctx.has_card` / `ctx.summon_card`

**Files:**
- Modify: `internal/effects/sandbox.go` `newCtx` (after `summon_token`)
- Modify: `internal/effects/choice_test.go` (new tests)

**Interfaces:**
- Consumes: `engine.Zone`, `EffectAPI.HasCard`, `EffectAPI.SummonCard` (Task 2).
- Produces: Lua `ctx.has_card(zone, id) -> boolean`, `ctx.summon_card(zone, id, slot, stance)`.

- [ ] **Step 1: Write failing tests** using `choiceScript` and `recAPI`:
  - `TestHasCardBinding`: `recAPI{has: {"hand:dragon_whelp": true}}`; a `choice_options` that returns `go` only when `ctx.has_card("hand","dragon_whelp") and not ctx.has_card("deck","dragon_whelp")` yields one option, no log.
  - `TestSummonCardBinding`: `on_choice` calling `ctx.summon_card("deck", "dragon_whelp", 1, "defense")` records `"deck:dragon_whelp:1:defense"`.
  - `TestSummonCardArgsValidated` (table; each logs an error naming the card id and records no summon): 3 args; zone `"grave"`; zone `5`; id `7`; slot `-1`; slot `1.5`; stance `"x"`; called in `on_destroyed`; called in `choice_options`.
  - `TestHasCardArgsValidated`: 1 arg; zone `"grave"`; id not a string → script error logged.
  - `TestSummonCardEngineErrorRaises`: `recAPI{summonErr: engine.ErrBadSummon}` → error logged with `summon_card:` prefix.
- [ ] **Step 2: Run** `go test ./internal/effects/ -run 'HasCard|SummonCard'` — expect FAIL.
- [ ] **Step 3: Implement** both bindings with `argCount`, `intArg(L, "summon_card", 3, "slot", 0, maxSlot)`, string checks like `summon_token`, a zone check (`hand`/`deck`, else `RaiseError`), `summon_card` raising unless `hook == hookChoice`, and `RaiseError("summon_card: %v", err)` on an engine error.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` — expect PASS.
- [ ] **Step 5: Commit** `feat(effects): ctx.has_card and ctx.summon_card (EFX-006)`.

### Task 4: Dragon Egg card, script and docs

**Files:**
- Create: `data/cards/effects/dragon_egg.lua` (the script in the spec, verbatim)
- Modify: the card YAML holding `dragon_egg` (`effect:` block from the spec)
- Modify: `internal/effects/choice_test.go` (Egg tests)
- Modify: `CLAUDE.md`, `docs/HowToPlay.md`, `ui/src/components/help/HowToPlayDialog.tsx`, `TODO.md`, `docs/TECHNICAL_OVERVIEW.md` (only if it lists the Lua API)

**Interfaces:**
- Consumes: everything above; helpers `loadReal`, `newGame`, `duel`, `mustApply`, `recAPI`, `actionIDs`.

- [ ] **Step 1: Write failing tests**:
  - `const eggText = "Triệu hồi Dragon Whelp từ tay hoặc deck."`; `TestDragonEggTextMatchesBehaviour`: `pool["dragon_egg"].Text == eggText`, `Trigger == "destroyed"`.
  - `TestDragonEggOptions` (direct `r.ChoiceOptions` with `recAPI`): whelp in hand and deck, free `[0,1,2]` → 13 options, first `{hand:attack:0, "Từ tay, Tấn công, ô 1"}`, last `{skip, "Bỏ qua"}`; deck only, free `[2]` → `deck:attack:2`, `deck:defense:2`, `skip`; no whelp → none; no free slot → none.
  - `TestDragonEggHatchesFromDeck` (real engine): `d0` = 28 `dragon_egg` + 2 `dragon_whelp`, seat 1 `deckOf(ogre)`. Do not use `duel` (hand index 0 may be a whelp): seat 0 summons the hand index of an egg (`summon:<i>:0:attack`) and ends its turn; seat 1 summons the Ogre, goes to battle, `attack:0:0` (Ogre 5 kills the 0-ATK Egg). Read `g.View(0).Me.Hand`: legal ids must contain `choose:deck:attack:0` and contain `choose:hand:attack:0` iff the hand holds a whelp. Apply `choose:deck:attack:1`: slot 1 is `dragon_whelp` in attack, `deck_count` dropped by 1, hand unchanged, decision closed, no log.
  - `TestDragonEggSkip`: `choose:skip` leaves the field empty and play resumes.
  - `TestDragonEggDiscardDoesNotHatch`: an Egg discarded at End phase (hand over `MaxHand`) emits no `effect` event (trigger is `destroyed`).
  - `TestDragonEggReplayDeterministic`: the `HatchesFromDeck` setup played twice with `choose:deck:defense:1`, then seat 1 `end_turn` (seat 0 draws from the reshuffled deck); `g.Log()` equal.
- [ ] **Step 2: Run** `go test ./internal/effects/ -run DragonEgg` — expect FAIL (no effect on `dragon_egg`).
- [ ] **Step 3: Add** the YAML `effect:` block and `dragon_egg.lua`.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` — expect PASS (startup `effects.Load` also validates the script).
- [ ] **Step 5: Docs**:
  - `CLAUDE.md` Lua API list: `ctx.has_card(zone, id)` and `ctx.summon_card(zone, id, slot, stance)` with the spec's rules (owner only, `summon_card` only in `on_choice`, first match, deck reshuffled with the match RNG, ignores cost and the turn's summon, may attack but not change stance that turn); rename "Narrow API (v2)" to "(v3)"; add the new guard test names; note the decision-reveals-hand exception under **Hidden information**.
  - `docs/HowToPlay.md` + `HowToPlayDialog.tsx`: one paragraph after Slime: Dragon Egg's effect, the choice "Từ tay/Từ deck", that the opponent sees the options, that the summon ignores costs and does not use the turn's summon, and may attack that turn but not change stance.
  - `TODO.md`: index row `EFX-006 | done | Dragon Egg: summon a card from hand or deck (ctx.has_card / ctx.summon_card); effect-summoned units may attack the turn they appear`, and a *Done* entry naming the spec and plan.
- [ ] **Step 6: Run** `go test ./cmd/... ./internal/... -race` and `make test-web` — expect PASS.
- [ ] **Step 7: Commit** `feat(cards): Dragon Egg hatches a Dragon Whelp from hand or deck (EFX-006)`.
