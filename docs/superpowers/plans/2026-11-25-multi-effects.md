# N effects per card (`EFX-017`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A card declares 1..N effects (`effects: {script, list: [{trigger, text}]}`), one Lua script per card with one hook per listed trigger; the five shipped cards move to the new shape with unchanged behaviour.

**Architecture:**
- `cards` parses `effects`, `engine.Card` carries `Effects []Effect` + `HasTrigger`, every engine gate uses `HasTrigger`.
- `effects.Runner` loads one script per card with a hook per listed trigger and gives every hook `ctx.trigger`; API permissions key on that trigger. The engine passes the trigger to `OnActivate`, `ChoiceOptions`, `OnChoice` and keeps it on queued/open decisions.
- Server, views, agent/chat prompts and the UI read `effects` instead of `trigger`/`text`.

**Tech Stack:** Go 1.27.4, gopher-lua, React 19 + Chakra UI v3 + Storybook/vitest.

**Spec:** `docs/superpowers/specs/2026-11-25-multi-effects-design.md` (read it, including "Calls made by the controller": they are binding).

## Global Constraints

- YAML: `effects: { script: <bare .lua>, list: [ { trigger, text }, … ] }`; `list` 1..N, no cap; a trigger at most once per card; `script` required; the old `effect:` key is gone (strict decoding rejects it). Tokens have no `effects`.
- Triggers: `destroyed`, `graveyard`, `kill`, `per_turn`, `from_graveyard`, `on_field`. Hooks: `on_destroyed`, `on_graveyard`, `on_kill`, `on_activate` (both `per_turn` and `from_graveyard`), `on_field`.
- Script load: every listed trigger's hook defined; no hook of an unlisted trigger; `choice_options`/`on_choice` still a pair. "More than one trigger hook" is no longer an error by itself.
- `engine.Card`: `Effects []Effect \`json:"effects,omitempty"\``, `type Effect struct { Trigger string \`json:"trigger"\`; Text string \`json:"text"\` }`, `func (c Card) HasTrigger(t string) bool`. `Card.Trigger` and `Card.Text` are removed.
- `ctx.trigger` (string) in every hook, including `on_field` and the choice hooks (the trigger that offered).
- API permissions by trigger: `add_atk` only for `kill` / `per_turn`; `offer` only for `destroyed`, `graveyard`, `per_turn`, `from_graveyard`; `summon_card` only in `on_choice`; `has_card` not in `on_field`; `count_own_field` only in `on_field`; choice hooks read-only/act as today.
- `view.decision` gains `trigger` (`json:"trigger,omitempty"`); `DecisionDialog` shows the keyword label next to the card name.
- `Effects.Handles(cardID)` stays per card; gates are `c.HasTrigger(X) && Handles(c.ID)`. Firing order unchanged; each firing emits one `effect` event with `detail` = trigger.
- No compatibility with old JSON. One PR. Never `go test ./...` (use `go test ./cmd/... ./internal/... -race`); `gofmt -l internal cmd` empty. Stage explicit paths, never `agent/lessons.md`. macOS `sed -i ''`.
- UI: each effect is its own " · " part of `RulesText` in list order, after taunt, cost, self-destruct; `HowToPlayDialog` and `docs/HowToPlay.md` say the same.

## Review Focus

1. **A card with `per_turn` + `from_graveyard`** shares `on_activate`: activating from the field runs it with `ctx.trigger == "per_turn"` (add_atk allowed), from the graveyard with `"from_graveyard"` (add_atk a script error). Test in Task 2.
2. **Two offering effects on one event** (`destroyed` + `graveyard`, both `offer()`): two decisions open in that order, each `choice_options`/`on_choice` sees its own `ctx.trigger`, and `view.decision.trigger` differs. Test in Task 2.
3. **Old `effect:` key in YAML** fails at load with a clear error (strict decode), not silently ignored. Test in Task 1.
4. **A card whose list has `kill` but whose script only defines `on_destroyed`** stops startup naming the card and the missing hook. Test in Task 1.
5. **Catalog / pack / log / graveyard UI of a card with 2+ effects** shows every effect, not only the first. Story/test in Task 4.

---

### Task 1: Card shape, engine card, loader, shipped data

**Files:**
- Modify: `internal/cards/cards.go` (`Effect` ~line 73 → `effectsYAML{Script string; List []effectYAML}`, validation ~257-275, `CardMeta.Effect` → `CardMeta.Effects *EffectsMeta` or equivalent holding `Script` + triggers), `internal/cards/cards_test.go`
- Modify: `internal/engine/types.go:25-28` (`Card.Effects`, `Effect`, `HasTrigger`), `internal/engine/actions.go:124`, `internal/engine/battle.go:61,72,83`, `internal/engine/effects.go:256` (gates → `HasTrigger`), engine tests that build cards with `Trigger:`/`Text:`
- Modify: `internal/effects/effects.go` (load: `matchTrigger` → check the hook set against the list; `definedTriggerHooks` no longer errors on >1; `script.trigger` → the card's trigger list), `internal/effects/*_test.go` and `testdata/` scripts/YAML as needed
- Modify: `internal/server/cards.go:37,71-74` (`trigger`/`text` → `effects`; `script` from the new meta), its tests
- Modify: `data/cards/basic.yaml` (5 cards → one-entry `effects`)
- Any other Go file `go build ./...` flags (`internal/agent`, `internal/mcpserver`, `internal/chat` compile only here; their prompt text is Task 3)

**Interfaces:**
- Produces: `engine.Effect{Trigger, Text}`, `engine.Card.Effects`, `Card.HasTrigger(t) bool`; `cards.CardMeta` exposing the script name and list; JSON `effects: [{trigger, text}]` on `/api/cards` and in views.
- Task 2 relies on the runner knowing each card's trigger list.

- [ ] **Step 1: Failing loader tests** (`internal/cards/cards_test.go`): `TestEffectsListParsed` (one entry and three entries `destroyed`, `graveyard`, `kill` → `Card.Effects` in list order, texts kept); `TestEffectsInvalid` table: duplicate trigger, unknown trigger, empty list, missing script, bad script name, empty text, old `effect:` key — each a load error naming the card (the old key may name only the file/field, as strict decode does). Update `TestLegendaryDragonData`-style shipped-data tests to the new shape.
- [ ] **Step 2: Failing engine/effects tests:** `TestHasTrigger` (engine); in `internal/effects`: `TestLoadMultiHookScript` (a card listing `destroyed`+`kill` with a script defining both hooks loads), `TestLoadMissingListedHook` (list has `kill`, script has only `on_destroyed` → error names card and `on_kill`), `TestLoadUnlistedHook` (script defines `on_graveyard` not listed → error), `TestLoadActivateShared` (list `per_turn`+`from_graveyard`, one `on_activate` → loads).
- [ ] **Step 3: Run** `go test ./internal/cards/ ./internal/engine/ ./internal/effects/ -race` — Expected: FAIL (compile or assertions).
- [ ] **Step 4: Implement** the shape, `HasTrigger`, gates, loader rules, server item, data move. Keep each engine gate's order and behaviour; only the trigger test changes.
- [ ] **Step 5: Regression run** `go test ./cmd/... ./internal/... -race`, `gofmt -l internal cmd` — Expected: PASS, nothing listed. Existing behaviour tests for the five cards pass unchanged in meaning.
- [ ] **Step 6: Commit** explicit paths, `feat(cards): effects list per card (EFX-017)`.

### Task 2: `ctx.trigger`, trigger-keyed permissions, decisions carry the trigger

**Files:**
- Modify: `internal/engine/effects.go` (`Effects` interface: `OnActivate(api, owner, card, trigger string)`, `ChoiceOptions(api, owner, card, trigger string)`, `OnChoice(api, owner, card, trigger, id string)`; the queued/open decision stores the trigger that offered), `internal/engine/types.go` (`Decision.Trigger string \`json:"trigger,omitempty"\``), `internal/engine/actions.go` (activate passes `per_turn` / `from_graveyard`), engine fakes in tests
- Modify: `internal/effects/sandbox.go` (`newCtx` takes the trigger; sets `ctx.trigger`; gates keyed on trigger + hook kind per Global Constraints), `internal/effects/effects.go` (each `On*` passes its trigger; `OnActivate` uses the given trigger instead of `s.trigger`)
- Test: `internal/effects/effects_test.go`, `internal/engine/multi_effects_test.go` (new)

**Interfaces:**
- Consumes: Task 1 types.
- Produces: the `Effects` signatures above; `Decision.Trigger` in views.

- [ ] **Step 1: Failing tests:**
  - `TestCtxTriggerEveryHook` (effects): a script recording `ctx.trigger` sees `destroyed`, `graveyard`, `kill`, `on_field`, `per_turn`, `from_graveyard` in the matching calls.
  - `TestAddAtkByTrigger`: shared `on_activate` → `add_atk` works for `per_turn`, raises for `from_graveyard` (Review Focus 1).
  - Existing guards (`TestOfferOutsideOnDestroyedErrors`, `TestOnFieldReadOnly`, …) still pass.
  - `TestMultiEffectsFireInOrder` (engine, real runner or fake): a field card with `destroyed`, `graveyard`, `kill`; attacks and kills → one `effect` event `kill`; later destroyed → `effect` `destroyed` then `effect` `graveyard`, in that order.
  - `TestTwoOffersCarryTheirTrigger` (Review Focus 2): `destroyed` + `graveyard` both `offer()` → two decisions in that order; `view.decision.trigger` is `destroyed` then `graveyard`; `choice_options`/`on_choice` see the same trigger.
- [ ] **Step 2: Run** `go test ./internal/effects/ ./internal/engine/ -race` — Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race`, gofmt — Expected: PASS.
- [ ] **Step 5: Commit** `feat(effects): ctx.trigger and per-trigger decisions (EFX-017)`.

### Task 3: Agent and chat prompts, docs

**Files:**
- Modify: `internal/agent/claude.md.tmpl` (cards carry `effects: [{trigger, text}]`, a card may have several; `view.decision.trigger`), `internal/mcpserver/tools.go` (`play` description: "Each card's effects list names its keywords" instead of "Each card's trigger…"), `internal/chat/prompt.go` if it prints a card's trigger/text, `agent/strategy.md` only if it names `trigger`
- Modify: `docs/HowToPlay.md` (a card may have several effects, each starting with its keyword), `CLAUDE.md` (Lua sandbox section: hooks per listed trigger, `ctx.trigger`, permission by trigger, load errors; effect keywords: `effects` instead of `effect.trigger`/`text`; `/api/cards` fields; layout line `data/cards/effects` named by `effects.script`), `docs/TECHNICAL_OVERVIEW.md`, `data/cards/effects/README*` if present, `TODO.md` (`EFX-017` done row + Done entry linking spec and plan, dated 2026-11-25)
- Test: `internal/agent/*_test.go`, `internal/mcpserver/*_test.go`, `internal/chat/*_test.go` text pins

- [ ] **Step 1: Update/extend** text-pin tests (red first) for the new prompt wording.
- [ ] **Step 2: Implement** the text and docs. Grep the repo (excluding `ui/node_modules`, `docs/superpowers/`) for `effect.trigger`, `effect.script`, `effect.text`, `"a card has one trigger"`, `one trigger` and fix every live mention.
- [ ] **Step 3: Run** `go test ./cmd/... ./internal/... -race` — Expected: PASS.
- [ ] **Step 4: Commit** `docs: N effects per card in prompts and docs (EFX-017)`.

### Task 4: UI

**Files:**
- Modify: `ui/src/types/game.ts` (`Card.effects?: { trigger: string; text: string }[]`, drop `trigger`/`text`; `Decision.trigger?: string`), `ui/src/utils/rulesLines.ts` (+test), `ui/src/components/card/RulesText.tsx`, `ui/src/components/card/EffectText.tsx` (render one effect), `ui/src/utils/effectLine.ts`, `ui/src/utils/describeEvent.ts`, `ui/src/utils/catalog.ts`, `ui/src/utils/agentModel.ts`, `ui/src/components/catalog/cardOf.ts`, `ui/src/components/shop/PackOpening.tsx`, `ui/src/components/panel/{GameLog,AgentPanel,ChatPanel}.tsx`, `ui/src/components/board/PlayerStrip.tsx`, `ui/src/components/duel/{DuelTable,DecisionDialog}.tsx`, `ui/src/components/help/{HowToPlayDialog.tsx,examples.ts}`, `ui/src/fixtures/cards.ts`, and every story/test the type change breaks (`tsc -b` lists them)
- Stories: `RulesText.stories.tsx` `ThreeEffects`; a `DecisionDialog` story showing the keyword label

**Interfaces:**
- Consumes: JSON from Tasks 1-2.
- Produces: `rulesLines(card, keywords)` returns one line per effect after taunt/cost/self-destruct.

- [ ] **Step 1: Failing unit tests:** `rulesLines` of a card with effects `[destroyed "rút 1 lá.", graveyard "x.", kill "+1 ATK."]` → last three lines `Bị phá: rút 1 lá.`, `Xuống mộ: x.`, `Tiêu diệt: +1 ATK.` (labels from the keywords fixture); `hasRules` true for an effects-only card; catalog search (if it searches effect text) matches the second effect's text. Run `cd ui && npx vitest run --project unit` — FAIL.
- [ ] **Step 2: Implement** the type change and every reader (`npx tsc -b` drives the list). `DecisionDialog` title: card name + keyword label of `decision.trigger` when present.
- [ ] **Step 3: Stories** with play assertions: `Card/RulesText` `ThreeEffects` (text equals `Bị phá: rút 1 lá. · Xuống mộ: x. · Tiêu diệt: +1 ATK.`, three `[data-keyword]`); a catalog or card-detail story of a two-effect card showing both (Review Focus 5); `DecisionDialog` story with `trigger` showing the label.
- [ ] **Step 4: Run** `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook` — all pass.
- [ ] **Step 5: Commit** `feat(ui): render every effect of a card (EFX-017)`.
