# Goblin Queen, Hiến tế by name, private step decisions — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Goblin Queen summons a Goblin soldier from the hand once per turn through private, step-by-step decisions; Hiến tế can require a name; Dragon Egg moves to the same private step pattern (EFX-008, RUL-009, EFX-010).

**Architecture:** The engine learns two things about decisions: an offer made while answering is the next step (front of the queue), and a decision may be private (options hidden from the other seat). Scripts carry their own step state in a step string; a new read-only `hand_ids` and the existing `has_card` only work inside private choice hooks. Hiến tế gets an optional name filter on the sacrifice set.

**Tech Stack:** Go 1.27.4 (engine, gopher-lua sandbox, MCP), React 19 + Chakra v3 + Storybook/vitest UI.

**Spec:** `docs/superpowers/specs/2026-11-25-goblin-queen-design.md`

## Global Constraints

- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd` empty, `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`, `make build`.
- Stage explicit paths only (never `git add -A`); never commit anything under `.superpowers/`; never touch `agent/lessons.md`. Commit trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Queen text exactly: `Triệu hồi ĐB 1 "Goblin" (trừ King, Queen) từ tay.` (trigger `per_turn`, script `goblin_queen.lua`).
- Queen cost exactly: `cost: { sacrifice: 1, sacrifice_match: { contains: "Goblin" } }`; shown `Hiến tế (1 "Goblin")`; a `name` filter shows `Hiến tế (1 đúng tên "X")`.
- Queen soldiers: `hand_ids{ contains = "Goblin", except = { "Goblin King", "Goblin Queen" } }`.
- Steps: first step (card / source) private with `skip` / `Bỏ qua`; slot and stance steps public, no skip. Option ids/labels: `card:<id>` / card name; `hand` / `Từ tay`, `deck` / `Từ deck`; `skip` / `Bỏ qua`; `slot:<n>` / `Ô <n+1>`; `attack` / `Tấn công`, `defense` / `Phòng thủ`. Step strings: Queen `card` -> `slot:<id>` -> `stance:<id>:<n>`; Egg `source` -> `slot:<zone>` -> `stance:<zone>:<n>`.
- The first step opens whenever the owner has a free slot, even with nothing to pick (then only `Bỏ qua`); no free slot -> no offer.
- A private decision shows `options: []` (never `null`) to the non-decider, on WS and MCP. `Decision.Step` never serialises.
- The answer `decision` event carries `label` = the chosen option's label.
- `hand_ids` and `has_card` raise a script error outside `choice_options` / `on_choice` of a private decision; the engine side also answers nil / false there.
- `offer{step=…}`: step 0-32 chars of `[a-z0-9_:-]`; `except` at most 8 names, each 1-40 chars; `name`/`contains` exactly one, 1-40 chars.
- Lua API becomes **v5**; Slime is unchanged.

## Review Focus

1. A follow-up step while another offer is queued (Egg and Slime destroyed in one battle): the Egg's next step must open before the Slime's decision. -> Task 1 test `TestFollowUpOfferOpensFirst`.
2. The agent's JSON while the human decides privately: `options` is `[]`, not `null`, and names no hand card. -> Task 1 (`TestPrivateDecisionHiddenFromOpponent`), Task 5 (`TestPrivateDecisionNoHandLeak`).
3. The opponent's log line for a private answer reads the label, never a raw id like `card:goblin_warrior`. -> Task 6 `describeEvent` test.
4. A sacrifice filter with a matching **token** on the field and a non-matching monster: only the token's set is legal. -> Task 3 `TestSacrificeMatchTokens`.
5. The Queen with no soldier in hand still opens the card step (only `Bỏ qua`), and with no free slot opens nothing but the activation is spent. -> Task 4 `TestGoblinQueenNoSoldier`, `TestGoblinQueenNoFreeSlot`.

---

### Task 1: Engine — step offers, private decisions, answer label, hand reads

**Files:**
- Modify: `internal/engine/effects.go` (EffectAPI, effectAPI), `internal/engine/decision.go`, `internal/engine/types.go` (Decision, Event), `internal/engine/view.go`
- Modify (signature fallout only): every engine test fake that calls `Offer()`; `internal/effects/*.go` call sites (`api.Offer()` -> `api.Offer("", false)` for now)
- Test: create `internal/engine/private_test.go`

**Interfaces:**
- Produces:
  - `EffectAPI.Offer(step string, private bool)` — allowed in OnDestroyed, OnGraveyard, OnActivate **and OnChoice**; elsewhere does nothing.
  - `EffectAPI.Step() string` — the step of the decision being asked/answered (`""` outside choice hooks).
  - `EffectAPI.Private() bool` — true only in choice hooks of a private decision.
  - `EffectAPI.HandIDs(match Presence, except []string) []string` — distinct ids in the owner's hand whose `Name` matches and is not in `except` (exact), in first-appearance order; nil unless `Private()`.
  - `Decision.Private bool` (`json:"private,omitempty"`), `Decision.Step string` (`json:"-"`); `offer` gains `step`, `private`.
  - `Event.Label string` (`json:"label,omitempty"`), set on the answer event only.
  - `(*Game).viewDecision(seat PlayerID) *Decision` — options `[]ChoiceOption{}` when private and `seat != Decider`.

- [ ] **Step 1: Write failing tests** in `private_test.go` using a fake Effects (pattern: `decision_test.go`):
  - `TestFollowUpOfferOpensFirst`: two offers queued (card A, card B); answering A's decision calls `Offer("next", false)` inside OnChoice; the next open decision is A's with `Step == "next"`, then B's.
  - `TestPrivateDecisionHiddenFromOpponent`: private decision for seat 0 with 2 options: `View(0).Decision.Options` has 2, `View(1).Decision.Options` is non-nil and empty, `json.Marshal(View(1))` contains `"options":[]` and not `"step"`; `View(1).Decision.Private == true`.
  - `TestAnswerEventCarriesLabel`: answering `choose:x` (label `"Ex"`) emits a `decision` event with `Detail == "x"`, `Label == "Ex"`; the open event has no label.
  - `TestHandReadsOnlyInPrivateChoice`: hand `[goblin_scout, goblin_king, goblin_scout, slime]`; in a private ChoiceOptions `HandIDs(Presence{Contains:"Goblin"}, []string{"Goblin King"})` == `["goblin_scout"]` and `in a public ChoiceOptions and in OnActivate `HandIDs` returns nil. (`HasCard` is restricted in Task 4, together with the Dragon Egg rewrite that depends on it.)
- [ ] **Step 2: Run** `go test ./internal/engine/ -run 'FollowUp|Private|AnswerEvent|HandReads'` — expect compile failure / FAIL.
- [ ] **Step 3: Implement.** `effectAPI` gains `step string`, `private bool`, set from the offer in `openNextDecision` and from the decision in `answer`. In `answer`, offers made during OnChoice are collected and placed, in call order, ahead of `g.offers`. Update every `Offer()` caller and fake.
- [ ] **Step 4: Run** `go test ./internal/engine/ ./internal/effects/ ./internal/match/ ./internal/mcpserver/ -race` — PASS.
- [ ] **Step 5: Commit** `feat(engine): step offers and private decisions`.

### Task 2: Sandbox — Lua API v5

**Files:**
- Modify: `internal/effects/sandbox.go`, `internal/effects/effects.go`
- Test: create `internal/effects/private_test.go` (fake `EffectAPI`: extend the existing `recAPI` with `step`, `private`, `hand` fields)

**Interfaces:**
- Consumes: Task 1 `Offer(step, private)`, `Step()`, `Private()`, `HandIDs`.
- Produces (Lua): `ctx.offer()` / `ctx.offer{ step = "<s>", private = <bool> }`; `ctx.step` (string, in `choice_options` and `on_choice`; absent elsewhere); `ctx.hand_ids{ name|contains = "<s>", except = {…} }` -> Lua array of id strings.

- [ ] **Step 1: Write failing tests:**
  - `TestOfferTableValidated`: `offer{step="Bad Step"}`, `offer{step=string.rep("a",33)}`, `offer{private="yes"}`, `offer(1)`, `offer({}, 2)` -> script errors; `offer{step="slot:goblin_scout", private=true}` records step and private on the fake.
  - `TestOfferAllowedInOnChoice`: `on_choice` of a `per_turn` card calls `offer{step="x"}` without error.
  - `TestStepVisibleInChoiceHooks`: with fake `step = "slot:goblin_scout"`, `choice_options` returns `{ {id="s", label=ctx.step} }` -> label `slot:goblin_scout`.
  - `TestHandIDsArgsValidated`: both `name` and `contains`, neither, empty, 41 chars, `except` with 9 names, a non-string in `except` -> errors.
  - `TestHandIDsRaiseOutsidePrivateChoice`: `hand_ids` raises in `on_destroyed`, `on_activate`, `on_field`, and in `choice_options` / `on_choice` when the fake is not private; works when private.
- [ ] **Step 2: Run** `go test ./internal/effects/ -run 'OfferTable|OfferAllowedInOnChoice|StepVisible|HandIDs'` — FAIL.
- [ ] **Step 3: Implement** in `newCtx`; `offer` permission keeps `offerTriggers` and adds `hookChoice`. `has_card` is not changed in this task.
- [ ] **Step 4: Run** `go test ./internal/effects/ -race` — PASS.
- [ ] **Step 5: Commit** `feat(effects): Lua API v5 — offer steps, private hand reads`.

### Task 3: RUL-009 — Hiến tế by name

**Files:**
- Modify: `internal/cards/cards.go` (`costYAML.SacrificeMatch *presenceYAML \`yaml:"sacrifice_match"\``, validation), `internal/engine/types.go` (`Cost.SacrificeMatch *Presence \`json:"sacrifice_match,omitempty"\``), `internal/engine/actions.go` (sacrifice sets), `internal/cards/keywords.go` (sacrifice explain)
- Test: `internal/cards/cards_test.go`, create `internal/engine/sacrifice_match_test.go`, `internal/cards/keywords_test.go` if it pins the explain

**Interfaces:**
- Produces: `Cost.SacrificeMatch *Presence`; JSON `cost.sacrifice_match: {name|contains}` on `/api/cards` and views.

- [ ] **Step 1: Write failing tests:**
  - Cards: `sacrifice_match` without `sacrifice` -> load error naming the card; both / neither of name+contains -> error; 41 chars -> error; valid `{contains: "Goblin"}` -> `Cost.SacrificeMatch == &Presence{Contains:"Goblin"}`.
  - `TestSacrificeMatchOnlyMatchingSets`: field `[Goblin Scout, Slime, Goblin Warrior]`, hand a card with `Sacrifice:1, SacrificeMatch:{Contains:"Goblin"}`: every legal summon's `Sacrifice` is `[0]` or `[2]`, never `[1]`.
  - `TestSacrificeMatchNoneOnField`: field `[Slime]` -> no legal summon for that card.
  - `TestSacrificeMatchTokens`: field `[Goblin token (name "Goblin con", Token), Slime]` -> only `[0]` sets.
  - `TestSacrificeMatchWithPresence`: card with `Presence{Contains:"Goblin"}` + `Sacrifice:1` + `SacrificeMatch{Contains:"Goblin"}`, field `[Goblin Scout, Goblin Warrior]` -> legal sets `[0]` and `[1]` (each leaves one Goblin); field `[Goblin Scout]` only -> none.
- [ ] **Step 2: Run** `go test ./internal/cards/ ./internal/engine/ -run 'SacrificeMatch|Cost'` — FAIL.
- [ ] **Step 3: Implement.** In `actions.go` drop any `combinations(occupied, …)` set holding a slot whose name fails `SacrificeMatch`. Sacrifice explain becomes: `Muốn summon lá này, phải đưa X quái của bạn trên field vào mộ. Có ghi tên thì chỉ quái mang tên đó mới được hiến tế, ví dụ Hiến tế (1 "Goblin").` (update the test if it pins the old text).
- [ ] **Step 4: Run** `go test ./internal/cards/ ./internal/engine/ ./internal/server/ -race` — PASS.
- [ ] **Step 5: Commit** `feat(rules): Hiến tế by name (RUL-009)`.

### Task 4: Cards — Goblin Queen and Dragon Egg steps

**Files:**
- Create: `data/cards/effects/goblin_queen.lua`, `internal/effects/goblinqueen_test.go`
- Modify: `internal/engine/effects.go` (`HasCard` false unless `Private()`), `internal/effects/sandbox.go` (`has_card` raises outside private choice hooks), `data/cards/basic.yaml` (goblin_queen effects + cost), `data/cards/effects/dragon_egg.lua`, `internal/effects/dragonegg_test.go` (replace `TestDragonEggOptions` / `TestDragonEggOptionsFitTheLimit` with step tests), `internal/cards/cards_test.go` if it pins shipped effects / prices (`TestShippedEffectTriggers`, `TestShippedCardPrices`)

**Interfaces:**
- Consumes: Tasks 1-3. Use the real loaders and a real engine game as the existing `dragonegg_test.go` / `choice_test.go` helpers do (`loadReal`, `mustApply`, `actionIDs`).

- [ ] **Step 1: Write failing tests** (real data, real engine):
  - `TestGoblinQueenTextAndCost`: effects `[{per_turn, <Queen text>}]`, cost `Sacrifice 1, SacrificeMatch{Contains:"Goblin"}`.
  - `TestGoblinQueenFlow`: Queen on field, hand `[goblin_scout, goblin_king, goblin_warrior, goblin_queen, slime]`, slots 1,2 free: `activate:field:<q>` -> decision private, options (decider view) exactly `card:goblin_scout` `Goblin Scout`, `card:goblin_warrior` `Goblin Warrior`, `skip` `Bỏ qua`; `choose:card:goblin_warrior` -> options `slot:1` `Ô 2`, `slot:2` `Ô 3` (public); `choose:slot:2` -> `attack`, `defense`; `choose:defense` -> Warrior in slot 2, defense, turn summon still available (a normal `summon:` is legal), hand no longer holds it.
  - `TestGoblinQueenNoSoldier`: hand `[goblin_king, slime]` -> decision opens with only `skip`.
  - `TestGoblinQueenNoFreeSlot`: full field -> no decision; `activate:field` no longer legal this turn.
  - `TestGoblinQueenOncePerTurn`: after the flow, no `activate:field:<q>` in legal until the owner's next turn.
  - `TestDragonEggSteps`: Egg destroyed with Whelp in hand and deck, slots free: private `hand` `Từ tay`, `deck` `Từ deck`, `skip`; `choose:deck` -> `slot:<n>` options; then stance; Whelp lands from deck with `from: "deck"` and a `shuffle`.
  - `TestHasCardOnlyInPrivateChoice` (engine, in `private_test.go`): `HasCard` true in a private ChoiceOptions, false in a public one and in OnActivate. `TestHasCardRaisesOutsidePrivateChoice` (sandbox): raises in `on_destroyed`, `on_activate`, `on_field` and non-private choice hooks. Update `TestHasCardArgsValidated` / `TestHasCardOwnerOnly` to run in a private choice hook.
  - `TestDragonEggNoWhelpStillAsks`: no Whelp anywhere, slot free -> decision with only `skip`; no free slot -> none.
- [ ] **Step 2: Run** `go test ./internal/effects/ -run 'GoblinQueen|DragonEgg'` — FAIL.
- [ ] **Step 3: Implement** the two scripts per the Global Constraints step strings; Queen YAML per constraints (keep printings).
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` — PASS.
- [ ] **Step 5: Commit** `feat(cards): Goblin Queen summons soldiers; Dragon Egg in private steps (EFX-008, EFX-010)`.

### Task 5: Agent side — no-leak guard and prompt

**Files:**
- Modify: `internal/mcpserver/decision_test.go` (add `TestPrivateDecisionNoHandLeak`), `internal/agent/claude.md.tmpl`, `internal/agent/workdir_test.go`

- [ ] **Step 1: Write failing tests:**
  - `TestPrivateDecisionNoHandLeak`: human (seat 0) Queen card step open with `goblin_scout` and `goblin_warrior` in hand: every agent MCP tool result (state, wait, legal — the same set `TestDecisionNoHandLeak` walks) contains neither `Goblin Scout` nor `Goblin Warrior` nor `goblin_scout` / `goblin_warrior`, and `"options":[]`. After `choose:card:goblin_scout` and the remaining steps, results name `Goblin Scout` only.
  - Prompt test wants: `"private"`, `"từng bước"`, `"Goblin Queen"`, `Hiến tế (1 "Goblin")`; and the prompt no longer contains `đối thủ biết tay và deck`.
- [ ] **Step 2: Run** `go test ./internal/mcpserver/ ./internal/agent/ -run 'PrivateDecision|Prompt|Workdir'` — FAIL on the prompt.
- [ ] **Step 3: Edit the prompt:** decisions may come in steps (each a new `decision`); `decision.private` = options hidden from the other side; when the opponent decides privately, wait as today; Goblin Queen line (once per turn, Main 1/2, three steps, soldiers only, its own cost `Hiến tế (1 "Goblin")`); Hiến tế by name in the cost section; Dragon Egg paragraph rewritten to the three steps and the hidden source step.
- [ ] **Step 4: Run** `go test ./internal/mcpserver/ ./internal/agent/ -race` — PASS.
- [ ] **Step 5: Commit** `feat(agent): private decisions in the prompt, no-leak guard`.

### Task 6: UI

**Files:**
- Modify: `ui/src/types/game.ts` (`Decision.private?: boolean`, `GameEvent.label?: string`), `ui/src/types/card.ts` or wherever `Card.cost` is typed (`sacrifice_match?: { name?: string; contains?: string }`), `ui/src/utils/describeEvent.ts` (+ test), `ui/src/utils/rulesLines.ts` (+ test), `ui/src/fixtures/cards.ts` (goblin_queen effect + cost; append-only rules for rows), `ui/src/components/help/HowToPlayDialog.tsx` (+ stories if they pin text), `ui/src/components/duel/DecisionDialog.stories.tsx`

- [ ] **Step 1: Write failing tests:**
  - `describeEvent`: an answer event `{type:"decision", detail:"card:goblin_warrior", label:"Goblin Warrior"}` with no known labels renders `… chọn: Goblin Warrior`; without `label` and unknown id the raw id stays (current behaviour).
  - `rulesLines` / `costParts`: `{sacrifice:1, sacrifice_match:{contains:"Goblin"}}` -> `Hiến tế (1 "Goblin")`; `{sacrifice:1, sacrifice_match:{name:"X"}}` -> `Hiến tế (1 đúng tên "X")`; plain `{sacrifice:2}` -> `Hiến tế (2)`.
  - Story `Components/Duel/DecisionDialog/GoblinQueenCardStep`: options `Goblin Scout`, `Goblin Warrior`, `Bỏ qua` render as buttons; Enter picks the focused one (follow the file's existing play pattern).
- [ ] **Step 2: Run** `cd ui && npx vitest run --project unit src/utils` — FAIL.
- [ ] **Step 3: Implement.** `describeEvent` prefers `e.label` over the label map. Rules dialog: Goblin Queen and Hiến tế by name (same facts as `docs/HowToPlay.md`, Task 7), Dragon Egg bullet rewritten to steps and the private source.
- [ ] **Step 4: Run** `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook` — PASS.
- [ ] **Step 5: Commit** `feat(ui): private decisions, Hiến tế by name`.

### Task 7: Docs

**Files:** `CLAUDE.md`, `docs/HowToPlay.md`, `docs/TECHNICAL_OVERVIEW.md` (only lines about decisions / the Lua API / cost JSON), `TODO.md`

- [ ] **Step 1:** `CLAUDE.md`: **Hidden information** — replace the `EFX-006` exception with the private-decision rule (who sees what, `options: []`, answer `label`, the no-leak test name); sandbox section — API **v5** (`offer` table form and `on_choice`, `ctx.step`, `hand_ids`, `has_card` private-only), remove `TestDragonEggOptionsFitTheLimit`, add the new guard test names; summon costs — `sacrifice_match`; shipped prices — Goblin Queen `Hiến tế (1 "Goblin")`.
- [ ] **Step 2:** `docs/HowToPlay.md`: Goblin Queen, Hiến tế by name, Dragon Egg steps (mirror the dialog text from Task 6).
- [ ] **Step 3:** `TODO.md`: close `EFX-008`, `RUL-009`, `EFX-010` (index rows `done`, entries moved to *Done* with a closing line naming spec + plan).
- [ ] **Step 4:** Run all Global Constraints gates — PASS.
- [ ] **Step 5: Commit** `docs: Goblin Queen, Hiến tế by name, private decisions`.
