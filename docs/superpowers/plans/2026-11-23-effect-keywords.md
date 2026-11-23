# Effect keywords and the "Xuống mộ" trigger (`EFX-003`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Effect triggers become data (`destroyed` = Bị phá, `graveyard` = Xuống mộ). A new `on_graveyard` Lua hook fires on battle loss and End phase discard. The End phase pauses for decisions. Five keyword definitions live once in Go and feed coloured, tooltipped effect text, the rules guide and the agent prompt.

**Architecture:**
- `internal/cards` parses `effect.trigger` and owns the keyword definitions.
- `internal/effects` gains the `on_graveyard` hook and checks it against the trigger.
- `internal/engine` fires the hook that matches `Card.Trigger`, and gets a general End phase pause.
- The server exposes the live keywords. The agent template renders them.
- The UI renders effect text through one `EffectText` component (keyword chip + tooltip + body).

**Tech Stack:** Go 1.27.4, gopher-lua, gopkg.in/yaml.v3, React 19 + Chakra UI v3 + Storybook/vitest.

**Spec:** `docs/superpowers/specs/2026-11-23-effect-keywords-design.md` (read it first). Its sibling `2026-11-22-summon-costs-design.md` (`RUL-005`) builds on this later; do not implement it here.

## Global Constraints

- Keyword ids and labels:
  - `destroyed` = "Bị phá"
  - `graveyard` = "Xuống mộ"
  - `sacrifice` = "Hiến tế"
  - `blood` = "Trả máu"
  - `self_destruct` = "Tự huỷ"
- Live in this work: `destroyed`, `graveyard` only.
- Colours:
  - `sacrifice` yellow and `blood` red (owner);
  - `destroyed` orange, `graveyard` purple, `self_destruct` grey (proposed; the designer may adjust).
  - Each must stay readable on the parchment face and on dark panels.
- An effect has exactly one trigger. Tokens never fire any trigger.
- Who fires what:
  - battle loss fires `destroyed`, then `graveyard`;
  - End phase discard fires `graveyard` only.
- The UI and MCP never evaluate rules; the engine stays the only rules authority.
- Never run `go test ./...` (the `ui/node_modules` Go package). Use `go test ./cmd/... ./internal/...`.
- Lua sandbox: adding `on_graveyard` is owner-approved. No other widening.
- Display copy is Vietnamese; identifiers are English.

## Review Focus

1. **A script that defines both `on_destroyed` and `on_graveyard`.** Reject it at load, since one effect means one trigger. Test in Task 2.
2. **The End phase with a decision open, after the hand is already at the limit.** The turn must still not pass until the decision closes. Test in Task 4 (`TestEndPhaseWaitsEvenWithoutDiscard`).
3. **Game over while an End phase decision is queued** (for example the discard's draw). It must not resume the End phase or pass the turn. Test in Task 4.
4. **Keywords endpoint failing in the UI.** Effect text must still show the body, with no crash and no blank panel. Test in Task 6 (story `EffectText/NoKeywords`).
5. **Tooltip open while the player presses a duel key.** The key must act on the table, and the tooltip closes. Test in Task 6 (DuelPage story).

---

### Task 1: Trigger in card data

**Files:**
- Modify: `internal/cards/cards.go` (`Effect`, loader validation, set `engine.Card.Trigger`)
- Modify: `internal/engine/types.go` (`Card.Trigger`)
- Modify: `data/cards/basic.yaml` (Goblin Scout, Slime)
- Modify: every test fixture YAML with an `effect:` block (grep `effect:` under `internal/`)
- Test: `internal/cards/cards_test.go`

**Interfaces:**
- Produces:
  - `cards.Effect{Trigger, Script, Text string}` with `yaml:"trigger"`;
  - consts `cards.TriggerDestroyed = "destroyed"`, `cards.TriggerGraveyard = "graveyard"`;
  - `engine.Card.Trigger string` with `json:"trigger,omitempty"`, empty with no effect. `Card.Text` stays the body only.

- [ ] **Step 1: Write failing tests**
  - `TestEffectTriggerRequired`: an effect without `trigger` is a load error naming the file, the card and `trigger`.
  - `TestEffectTriggerUnknown`: `trigger: summoned` is a load error.
  - `TestEffectBodyStartsWithKeyword`: `text: "Xuống mộ: rút 1 lá."` is a load error. The check: the body may not start with any keyword label (case-insensitive) followed by `:`, nor with "Khi bị phá".
  - `TestShippedEffectTriggers`: load `data/cards`:
    - `goblin_scout` has `Trigger == "graveyard"` and `Text == "rút 1 lá."`;
    - `slime` has `Trigger == "destroyed"` and `Text == "có thể triệu hồi 1 Slime con (ATK 1 / DEF 1) vào ô trống, tư thế tùy chọn."`.
- [ ] **Step 2:** `go test ./internal/cards/` fails on the new tests.
- [ ] **Step 3:** Implement the parsing and validation. The keyword label list comes from Task 5's `cards.Keywords()`; until then, put the labels in a package-level slice that Task 5 replaces. Migrate `basic.yaml`. Add `trigger:` to every test fixture effect.
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` passes.
- [ ] **Step 5:** Commit `feat(cards): effect trigger in card data`.

### Task 2: `on_graveyard` hook in the Lua runner

**Files:**
- Modify: `internal/effects/effects.go` (hooks, `Load`, `checkHooks`, `Runner.OnGraveyard`)
- Modify: `internal/effects/ctx.go` or the file building `ctx` (whichever handles `hookDestroyed` permissions)
- Modify: `data/cards/effects/goblin_scout.lua` (`on_destroyed` becomes `on_graveyard`)
- Test: `internal/effects/effects_test.go`

**Interfaces:**
- Consumes: `cards.Effect.Trigger` (Task 1).
- Produces:
  - `(*Runner).OnGraveyard(api engine.EffectAPI, owner engine.PlayerID, card engine.Card)`;
  - the Lua hook name `on_graveyard`, with the same `ctx` and permissions as `on_destroyed` (`draw`, `offer`, `free_slots`, `summon_token`).

- [ ] **Step 1: Write failing tests**
  - `TestGraveyardHookRuns`: a script with `on_graveyard` that draws is run by `OnGraveyard`.
  - `TestTriggerHookMismatchRejected`: card trigger `graveyard` with a script that defines only `on_destroyed` gives a `Load` error naming the card, the file and both names. Also the reverse case.
  - `TestBothTriggerHooksRejected`: a script defining both `on_destroyed` and `on_graveyard` gives a load error.
  - `TestOfferAllowedInGraveyard`: `ctx.offer()` inside `on_graveyard` queues an offer, as in `on_destroyed`.
- [ ] **Step 2:** `go test ./internal/effects/` fails.
- [ ] **Step 3:** Implement:
  - `knownHooks` gains `on_graveyard`.
  - `checkHooks` reports which trigger hook the script defines.
  - `Load` compares it with the card's trigger.
  - The `offer` permission covers both trigger hooks.
  - Edit `goblin_scout.lua`.
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` passes. Task 3 adds `OnGraveyard` to the engine interface; until then the runner method exists and is unused.
- [ ] **Step 5:** Commit `feat(effects): on_graveyard hook checked against the card trigger`.

### Task 3: Engine fires the matching trigger

**Files:**
- Modify: `internal/engine/effects.go` (`Effects` interface, `hookKind`)
- Modify: `internal/engine/battle.go` (`destroy`)
- Modify: `internal/engine/actions.go` (`ActDiscard`)
- Modify: every fake `Effects` in tests (grep `OnDestroyed(` under `internal/`)
- Test: `internal/engine/effects_test.go`

**Interfaces:**
- Consumes: `Card.Trigger` (Task 1), `Runner.OnGraveyard` (Task 2).
- Produces:
  - `engine.Effects` gains `OnGraveyard(api EffectAPI, owner PlayerID, card Card)`;
  - `hookGraveyard` (may draw, summon tokens and offer);
  - the `effect` event `Detail` is `"destroyed"` or `"graveyard"`;
  - an internal helper `toGraveyard(owner PlayerID, c Card)`, which appends to the discard and fires `graveyard`. `RUL-005` reuses it for sacrifice.

- [ ] **Step 1: Write failing tests** (with a recording fake `Effects`)
  - `TestBattleLossFiresDestroyedThenGraveyard`: two cards destroyed in one battle, one with trigger `destroyed` and one with `graveyard`. Each hook is called for its own card only. The log has `destroy`, then the `effect` event with the right `Detail`.
  - `TestDiscardFiresGraveyard`: an End phase discard of a `graveyard` card calls `OnGraveyard`. A `destroyed` card discarded calls nothing.
  - `TestTokenFiresNothing`: a destroyed token calls no hook, even with `Handles` true and a `Trigger` set.
- [ ] **Step 2:** `go test ./internal/engine/` fails.
- [ ] **Step 3:** Implement:
  - `destroy` fires `OnDestroyed` only when `c.Trigger == "destroyed"` and `Handles` is true. Then a non-token card goes through `toGraveyard`, which fires `OnGraveyard` only when `c.Trigger == "graveyard"`.
  - `ActDiscard` uses `toGraveyard`.
  - Update every fake.
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` passes.
- [ ] **Step 5:** Commit `feat(engine): fire Bị phá and Xuống mộ by card trigger`.

### Task 4: General End phase pause

**Files:**
- Modify: `internal/engine/phase.go` (`endPhase`)
- Modify: `internal/engine/actions.go` (`Apply`, after `openNextDecision`)
- Modify: `internal/engine/export_test.go` (test-only helper to queue an offer)
- Test: `internal/engine/phase_test.go`

**Interfaces:**
- Produces:
  - a paused End phase: `endPhase` returns without the hand-limit check or the turn pass while `g.decision != nil || len(g.offers) > 0`;
  - `Apply` calls `g.resumeEnd()` after `openNextDecision`. While `g.phase == PhaseEnd && g.decision == nil && len(g.offers) == 0 && !g.over`, it runs `endPhase()` again, then `openNextDecision()` again, until nothing changes;
  - test helper `(*Game).QueueOfferForTest(owner PlayerID, c Card)`.

- [ ] **Step 1: Write failing tests** (fake `Effects` whose `OnGraveyard` offers, and `ChoiceOptions` returns `skip`)
  - `TestEndPhaseWaitsForDiscardDecision`: the current player discards a `graveyard` offering card. The phase stays `end` and `Actor()` is the discarder. `LegalActions` is the `choose:` list. After `choose:skip`, the hand-limit check runs and, with no discard due, the turn passes (`Turn()` +1).
  - `TestEndPhaseWaitsEvenWithoutDiscard`: the discard brings the hand to the limit and offers. The turn still does not pass until the choice.
  - `TestEndPhaseOpponentDecider`: an offer queued for the opponent at End start (via `QueueOfferForTest` before `end_turn`). After `end_turn`, `Actor()` is the opponent with `choose:` actions, and the turn passes only after their choice.
  - `TestEndPhaseSeveralDecisions`: two offers. Both are answered in order before the turn passes.
  - `TestEndPhaseGameOverStops`: the game ends while a decision is queued in the End phase. `Turn()` is unchanged, there are no `choose:` actions, and `Apply` returns `ErrGameOver`.
- [ ] **Step 2:** `go test ./internal/engine/` fails.
- [ ] **Step 3:** Implement the pause and `resumeEnd`.
- [ ] **Step 4:** `go test ./cmd/... ./internal/... -race` passes. Check `internal/match` too: `WaitForTurn` already keys on `Actor()`.
- [ ] **Step 5:** Commit `feat(engine): End phase waits for open decisions`.

### Task 5: Keyword definitions, API and agent prompt

**Files:**
- Create: `internal/cards/keywords.go`
- Modify: `internal/cards/cards.go` (body check uses `Keywords()`)
- Modify: `internal/server/server.go` (route), `internal/server/cards.go` (`trigger` on items)
- Create: `internal/server/keywords.go`
- Modify: `internal/agent/workdir.go`, `internal/agent/claude.md.tmpl`, `agent/strategy.md`
- Modify: the `play` tool description in `internal/mcpserver/tools.go`
- Test: `internal/cards/keywords_test.go`, `internal/server/keywords_test.go`, `internal/agent/workdir_test.go`

**Interfaces:**
- Produces:
  - `cards.Keyword{ID, Label, Color, Explain string; Live bool}` (JSON `id,label,color,explain`; `Live` not serialised);
  - `cards.Keywords() []Keyword`, all five in the order destroyed, graveyard, sacrifice, blood, self_destruct;
  - `cards.LiveKeywords() []Keyword`;
  - `GET /api/keywords` returns `LiveKeywords()` as a JSON array;
  - `GET /api/cards` items gain `trigger`;
  - the template data gains `Keywords`.
- Exact copy (`Explain`):
  - destroyed: "Kích hoạt khi quái này bị phá trên field."
  - graveyard: "Kích hoạt khi lá này vào mộ: bị phá, hoặc bị bỏ từ tay ở phase End."
  - sacrifice: "Muốn summon lá này, phải đưa X quái của bạn trên field vào mộ."
  - blood: "Muốn summon lá này, phải trả X HP. Không được trả khi HP còn bằng hoặc ít hơn X."
  - self_destruct: "Quái này tự vào mộ khi điều kiện xảy ra; tính là bị phá."
- `Color` values are theme token names: `keyword.destroyed`, `keyword.graveyard`, `keyword.sacrifice`, `keyword.blood`, `keyword.self_destruct`.

- [ ] **Step 1: Write failing tests**
  - `TestKeywordsOrderAndLive`: ids in order, and only the first two are live.
  - `TestKeywordsEndpoint`: `GET /api/keywords` gives 200, two entries with `label` "Bị phá" / "Xuống mộ", and no `live` field.
  - `TestCardsEndpointTrigger`: `goblin_scout` has `"trigger":"graveyard"`.
  - `TestWorkdirKeywords`: the generated `CLAUDE.md` contains "Xuống mộ" and its `Explain`, and does not contain "Hiến tế".
- [ ] **Step 2:** The tests fail.
- [ ] **Step 3:** Implement:
  - The template renders one line per live keyword as `- **<Label>** (trigger "<id>"): <Explain>`.
  - The `play` description says each card's `trigger` names its keyword.
  - `strategy.md` gains one line: discarding Goblin Scout in the End phase draws a card.
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` passes.
- [ ] **Step 5:** Commit `feat: keyword definitions for the UI and the agent`.

### Task 6: `EffectText` with keyword colours and tooltip

**Files:**
- Modify: `ui/src/types/game.ts` (`Card.trigger?`, `CardInfo` inherits it), `ui/src/types/index.ts`
- Create: `ui/src/types/keyword.ts` (`Keyword {id; label; color; explain}`)
- Create: `ui/src/apis/keywords.ts` (`getKeywords(): Promise<Keyword[]>`), and register it in `consts/endpoints.ts` and the `apis` barrel
- Modify: `ui/src/theme/index.ts` (semantic tokens `keyword.<id>.bg` / `keyword.<id>.fg`, readable on both surfaces)
- Create: `ui/src/components/card/EffectText.tsx` + `EffectText.stories.tsx`
- Modify: `ui/src/components/card/faceProps.ts` and the four faces (detail size renders `EffectText`)
- Modify: `ui/src/components/card/CardFace.tsx`, `ui/src/components/panel/CardDetail.tsx` (a `keywords` prop is threaded down)
- Test: stories with play functions; `ui/src/utils/effectLine.test.ts`

**Interfaces:**
- Consumes: `GET /api/keywords` (Task 5) and `card.trigger`.
- Produces:
  - `EffectText({ trigger?: string; text: string; keywords?: Keyword[] })`: a chip (label, colours from `keyword.<id>`) wrapped in a Chakra `Tooltip` showing `explain`, then the body. With no keyword match, or no `keywords`, only the body is drawn.
  - `effectLine(trigger, text, keywords): string`, which gives `"<Label>: <body>"` (plain text for the log), or the body alone when unmatched.
  - The faces' prop `effectText?: string` becomes `effect?: { trigger?: string; text: string }` plus `keywords?: Keyword[]`.

- [ ] **Step 1: Write failing tests**
  - `effectLine` unit tests:
    - `("graveyard","rút 1 lá.",KW)` gives `"Xuống mộ: rút 1 lá."`;
    - an unknown trigger gives the body;
    - `undefined` keywords give the body.
  - Stories `Card/EffectText`:
    - `Destroyed`, `Graveyard`: the chip text plus the body; hovering the chip shows the `explain` text.
    - `NoKeywords`: only the body, no chip, no error.
    - `KeyClosesTooltip`: after hover, a `keydown` closes the tooltip, and focus is not on the chip.
- [ ] **Step 2:** `cd ui && npx vitest run --project unit` and `--project storybook` fail on them.
- [ ] **Step 3:** Implement the component, the theme tokens and the faces change. Update existing face and detail stories that passed `effectText`.
- [ ] **Step 4:** `npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook` pass.
- [ ] **Step 5:** Commit `feat(ui): effect text with keyword chips and tooltips`.

### Task 7: Wire keywords through pages, log, guide and docs

**Files:**
- Modify: `ui/src/pages/DuelPage.tsx`, `ShopPage.tsx`, `StartPage.tsx` (fetch keywords once; pass them down)
- Modify: `ui/src/components/duel/DuelTable.tsx`, `ui/src/components/shop/PackOpening.tsx` (thread `keywords`)
- Modify: `ui/src/utils/describeEvent.ts` (effect line uses `effectLine`)
- Modify: `ui/src/components/help/HowToPlayDialog.tsx` (new "Từ khoá" tab listing live keywords with `EffectText` chips; effects tab shows Goblin Scout as Xuống mộ; a player-facing trigger table with only the rows battle loss and End phase discard), `ui/src/components/help/examples.ts` if needed
- Modify: the page and help stories, `describeEvent.test.ts`
- Modify: `docs/HowToPlay.md` (Hiệu ứng section: the two keywords, the trigger table, Goblin Scout's new effect), `CLAUDE.md` (effects API: `on_graveyard`; keyword definitions; End phase pause), `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` (`EFX-003` done, linking spec and plan)

**Interfaces:**
- Consumes: `getKeywords`, `EffectText`, `effectLine` (Task 6); `HowToPlayDialog` gains a `keywords?: Keyword[]` prop.

- [ ] **Step 1: Write failing tests**
  - `describeEvent` gives `Hiệu ứng Goblin Scout: Xuống mộ: rút 1 lá.` for an `effect` event whose card has trigger `graveyard`.
  - Story `Pages/DuelPage/KeywordTooltip`: hovering the chip in the detail panel shows the explanation. Pressing `t` with `end_turn` legal still sends it.
  - Story `Shop/PackOpening/OverviewKeyword`: the overview detail for a pulled Goblin Scout shows the Xuống mộ chip.
  - Story `Help/HowToPlayDialog/Keywords`: the "Từ khoá" tab lists exactly "Bị phá" and "Xuống mộ".
- [ ] **Step 2:** They fail.
- [ ] **Step 3:** Implement the wiring and the guide. Update `docs/HowToPlay.md` to match the guide.
- [ ] **Step 4:** Run the full gates:
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`;
  - `make build`.
- [ ] **Step 5:** Commit `feat(ui): keywords in the duel, the shop, the log and the rules guide`, then the docs as `docs: effect keywords (EFX-003)`.
