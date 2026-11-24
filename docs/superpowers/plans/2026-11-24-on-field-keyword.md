# Trên sân Keyword Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A continuous "Trên sân" (`on_field`) effect: a Lua hook returns an ATK bonus that the engine adds live while the unit is on its owner's field. Goblin King ships with "+1 ATK per other Goblin on your field".

**Architecture:** `engine` gains an optional `FieldEffects` interface (`OnField`), a read-only `hookField` API kind with `CountOwnField`, and a game-level effective ATK (`card.atk + ATKBonus + aura`, max 99) used by battle and views (`atk_aura`). `internal/effects` loads `on_field` hooks and binds `ctx.count_own_field`. The UI and agent read `atk_aura`.

**Tech Stack:** Go, gopher-lua, YAML, React/TypeScript (Chakra theme tokens).

**Spec:** `docs/superpowers/specs/2026-11-24-on-field-keyword-design.md`

## Global Constraints

- Tests: `go test ./cmd/... ./internal/... -race` (never `./...`); `make test-web`; `cd ui && npx tsc -b`. Known Windows-only failures on main, ignore: `TestChatArgsSandboxed`, `TestChatLogFilePerms`, `TestWSChatRoundTrip`.
- Keyword: id `on_field`, label `Trên sân`, colour token `keyword.on_field`, explain exactly: `Hiệu ứng liên tục: chỉ có tác dụng khi quái này ở trên field của bạn. Hiệu ứng đếm lá thì tính cả chính quái này, trừ khi ghi "ngoại trừ bản thân".`
- Goblin King text exactly: `+1 ATK cho mỗi "Goblin" trên field của bạn (ngoại trừ bản thân).`; trigger `on_field`; script `goblin_king.lua`.
- `on_field` returns an integer 0-99; anything else, an error or the deadline = 0, logged with the card id.
- `count_own_field` only in `on_field`; exactly one of `name`/`contains` (1-40 chars), optional boolean `exclude_self` (default false); owner's field only, monsters and tokens, either stance; matching = `engine.Presence.Matches`.
- Effective ATK = `min(card.atk + ATKBonus + aura, 99)`; aura 0 for tokens, unhandled cards, other triggers.
- No event when the aura changes. View field `atk_aura`, omitted when 0.
- Commits end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. A Goblin destroyed in the same action as the King's battle (e.g. by the opponent's earlier attack this turn): the King's ATK in its own attack reflects the field at battle time. — Task 2 `TestAuraFollowsFieldWithinTurn`.
2. Defender King in attack stance uses its aura when compared. — Task 2 `TestBattleUsesAura` (both sides).
3. King + `ATKBonus` + aura near 99 stays at 99. — Task 2 `TestAuraCapped`.
4. A script that errors every call must not break views or battle (aura 0). — Task 3 `TestOnFieldErrorCountsZero`.
5. The agent's MCP view shows `atk_aura` for both sides. — Task 4 `TestMCPViewCarriesAura`.

---

### Task 1: Keyword and trigger

**Files:** `internal/engine/types.go` (const), `internal/cards/cards.go`, `internal/cards/keywords.go`, `internal/cards/keywords_test.go`, `ui/src/theme/index.ts`, `ui/src/fixtures/keywords.ts`

**Produces:** `engine.TriggerOnField = "on_field"`; `cards.TriggerOnField = engine.TriggerOnField`, appended to `cards.Triggers`; keyword `on_field` appended after `from_graveyard`.

- [ ] **Step 1:** In `keywords_test.go` append `"on_field"` to both `want` lists and add a check that the `on_field` keyword has label `Trên sân`, colour `keyword.on_field` and the exact explain. Run `go test ./internal/cards/` — expect FAIL.
- [ ] **Step 2:** Add the consts, the `Triggers` entry and the keyword. Theme: `on_field: { text: { value: "#7a4a00" }, textOnDark: { value: "#f6c453" } }` beside `per_turn`. Fixture: an `on_field` entry like `per_turn`'s.
- [ ] **Step 3:** Run `go test ./internal/cards/ ./internal/server/ ./internal/agent/` and `make test-web` — expect PASS (fix any keyword-count assertion the new entry trips, e.g. server keyword list tests, by adding `on_field`).
- [ ] **Step 4:** Commit `feat(cards): Trên sân keyword (EFX-007)`.

### Task 2: Engine aura

**Files:** `internal/engine/effects.go`, `internal/engine/types.go`, `internal/engine/battle.go`, `internal/engine/view.go`, create `internal/engine/aura_test.go`, `internal/effects/effects_test.go` (`recAPI` stub)

**Interfaces (produces):**
- `type FieldEffects interface { OnField(api EffectAPI, owner PlayerID, card Card) int }` — optional; the engine type-asserts `g.effects`. (Ruling vs spec: optional interface instead of adding to `Effects`, so the 7 existing test fakes need no stub; same behaviour.)
- `hookField` hookKind: read-only. `Draw` returns 0, `SummonToken` errors (`ErrBadToken` "not allowed in on_field"), `Offer`/`AddATK`/`SummonCard` already refuse.
- `EffectAPI.CountOwnField(name, contains string, excludeSelf bool) int` — 0 outside `hookField`; counts `g.fields[a.owner]` units whose `Card.Name` matches `Presence{Name: name, Contains: contains}`, skipping slot `a.slot` when `excludeSelf`.
- `func (g *Game) atkAura(p PlayerID, slot int) int` and `func (g *Game) effectiveATK(p PlayerID, slot int) int` = `min(u.EffectiveATK()+g.atkAura(p, slot), MaxATK)`; aura clamped to 0..MaxATK.
- `Unit.ATKAura int \`json:"atk_aura,omitempty"\`` — set only on view copies (comment says so).

- [ ] **Step 1: Failing tests** in `aura_test.go` with `kingFake` (Handles `"king"`; implements `FieldEffects`, returning `api.CountOwnField("", "Goblin", true)`; plus no-op `Effects` methods). Helper: a king unit `Card{ID: "king", Name: "Goblin King", ATK: 8, DEF: 6, Trigger: "on_field"}`, goblin units named `Goblin Scout`. Tests:
  - `TestAuraCountsOwnGoblins`: king + 2 goblins on human's field, 1 goblin on agent's → `g.effectiveATK(human, 0) == 10`; `View(human).Me.Field[0].ATKAura == 2`, and `View(agent).Opponent.Field[0].ATKAura == 2`.
  - `TestAuraExcludeSelfFlag`: a fake returning `CountOwnField("", "Goblin", false)` gives 3 for king + 2 goblins.
  - `TestAuraZeroForTokenAndOtherTrigger`: a token named "Goblin King" with trigger on_field, and a king with trigger `kill` → aura 0.
  - `TestBattleUsesAura`: human king (8) + 2 goblins attacks agent's 9/0 attack-stance unit → agent's unit destroyed, agent HP −1; and agent 9/0 attacking a lone human king with 2 goblins (attack stance) → attacker destroyed.
  - `TestAuraFollowsFieldWithinTurn`: after one goblin is destroyed (agent attacks it), `effectiveATK(human, kingSlot)` drops by 1 with no `buff` event in the log.
  - `TestAuraCapped`: king ATK 95, `ATKBonus` 3, 5 goblins → 99.
  - `TestFieldHookReadOnly`: `effectAPI{hook: hookField}` → `Draw` 0 and no draw event, `SummonToken` error, `CountOwnField` works; `CountOwnField` from `hookChoice` → 0.
  - Run `go test ./internal/engine/ -run 'Aura|FieldHook'` — expect build FAIL.
- [ ] **Step 2: Implement** the interface, hook kind, API method, `atkAura`/`effectiveATK`, `ATKAura`. Battle (`battle.go`): direct damage, attacker value and attack-stance defender value use `g.effectiveATK` (read the defender's value before anything is destroyed). `side()` in `view.go` sets `c.ATKAura = g.atkAura(p, i)`. `recAPI` gets `CountOwnField` returning a new field `count int`. Keep `Unit.EffectiveATK` (base + `ATKBonus`) for `AddATK`; update its comment.
- [ ] **Step 3:** Run `go test ./cmd/... ./internal/... -race` — expect PASS (known 3 aside).
- [ ] **Step 4:** Commit `feat(engine): Trên sân ATK aura (EFX-007)`.

### Task 3: Lua `on_field` hook and `ctx.count_own_field`

**Files:** `internal/effects/effects.go`, `internal/effects/sandbox.go`, create `internal/effects/onfield_test.go`

**Consumes:** `engine.FieldEffects`, `EffectAPI.CountOwnField`, `cards.TriggerOnField`.
**Produces:** `(*Runner).OnField(api, owner, card) int`; hook name `on_field` in `knownHooks`/`triggerHookNames`, `triggerHooks[cards.TriggerOnField] = "on_field"`.

- [ ] **Step 1: Failing tests** (probe scripts via `writeScript`/`Load` with a meta whose trigger is `on_field`):
  - `TestOnFieldReturnsBonus`: `return ctx.count_own_field({ contains = "Goblin", exclude_self = true })` with `recAPI{count: 2}` → 2, and `recAPI` recorded args `("", "Goblin", true)` (add a `countArgs []string` field formatted `"<name>|<contains>|<excl>"`).
  - `TestOnFieldErrorCountsZero` (table, each → 0 and a log naming the card id): `error("x")`, returns `"2"`, returns `1.5`, returns `-1`, returns `100`, returns nothing, infinite loop (deadline).
  - `TestOnFieldReadOnly`: `ctx.draw(ctx.owner, 1)`, `ctx.offer()`, `ctx.summon_token(...)`, `ctx.add_atk(1)`, `ctx.summon_card(...)` inside `on_field` each log an error and return 0.
  - `TestCountOwnFieldArgsValidated`: no args; both `name` and `contains`; neither; `contains = ""`; 41-char name; `exclude_self = 1`; called in `on_choice` → script error naming `count_own_field`.
  - `TestOnFieldLoadRules`: trigger `on_field` with a script defining `on_destroyed` → load error naming `on_field`; a script with `on_field` for trigger `destroyed` → load error.
  - Run `go test ./internal/effects/ -run 'OnField|CountOwnField'` — expect FAIL.
- [ ] **Step 2: Implement** hook registration, `OnField` (call with 1 return value; integer 0-99 else error; error → `logErr`, return 0), and `count_own_field` in `newCtx` (raise unless `hook == hookField`, validate the table, call `api.CountOwnField`). Make `draw` raise in `on_field` too (as in `choice_options`); `summon_token` raises via the engine error.
- [ ] **Step 3:** Run `go test ./cmd/... ./internal/... -race` — expect PASS.
- [ ] **Step 4:** Commit `feat(effects): on_field hook and ctx.count_own_field (EFX-007)`.

### Task 4: Goblin King, UI, agent, docs

**Files:** `data/cards/basic.yaml`, create `data/cards/effects/goblin_king.lua` (spec script, verbatim), create `internal/effects/goblinking_test.go`, `internal/mcpserver/` test file, `ui/src/types/game.ts`, create `ui/src/utils/unitBonus.ts` (+ test), `ui/src/components/board/FieldZone.tsx`, `ui/src/components/duel/DuelTable.tsx`, `internal/agent/claude.md.tmpl`, `internal/agent/workdir_test.go`, `CLAUDE.md`, `docs/HowToPlay.md`, `ui/src/components/help/HowToPlayDialog.tsx`, `docs/TECHNICAL_OVERVIEW.md`, `TODO.md`

- [ ] **Step 1: Failing tests:**
  - `TestGoblinKingTextMatchesBehaviour` (real data): text and trigger exact; `r.OnField(&recAPI{count: 3}, 0, king) == 3` with recorded args `"|Goblin|true"`.
  - `TestGoblinKingInGame` (real engine + runner): seat 0 field Goblin Queen + Goblin Scout + Goblin King via a deck and summons, or build with `engine` test exports if simpler → King's view `atk_aura == 2`, effective ATK 10.
  - `TestMCPViewCarriesAura` in mcpserver: a match where the human's King stands with a Goblin → the agent's `get_state` result JSON contains `"atk_aura":1`.
  - `unitBonus.test.ts`: `unitBonus({atk_bonus: 2, atk_aura: 3}) === 5`, `unitBonus({}) === 0`.
  - Prompt test: `TestPromptExplainsDecisions` (or the ATK test) also requires `atk_aura` and `ngoại trừ bản thân`.
  - Run them — expect FAIL.
- [ ] **Step 2: Implement:** YAML block + script. UI: `atk_aura?: number` on `Unit`; `unitBonus(unit)`; replace each `unit.atk_bonus` read in `FieldZone.tsx` and `DuelTable.tsx` with `unitBonus(unit)` (the pill and the detail show the sum). Prompt line 80-81: effective ATK = `card.atk` + `atk_bonus` + `atk_aura`, max 99; `atk_aura` is a "Trên sân" bonus that follows the field, no event; and the convention sentence.
- [ ] **Step 3: Docs:** CLAUDE.md (eleven keywords incl. `on_field` = "Trên sân" (amber); Lua API v4: `on_field` hook, `count_own_field`, read-only, 0 on error; effective ATK formula in the Tiêu diệt paragraph; the owner convention; guard test names); HowToPlay.md + dialog (keyword, convention, Goblin King example); TECHNICAL_OVERVIEW (v4, hook, `atk_aura`); TODO `EFX-007` index row + Done entry.
- [ ] **Step 4:** Run `go test ./cmd/... ./internal/... -race`, `make test-web`, `cd ui && npx tsc -b` — expect PASS.
- [ ] **Step 5:** Commit `feat(cards): Goblin King gains ATK per Goblin on your field (EFX-007)`.
