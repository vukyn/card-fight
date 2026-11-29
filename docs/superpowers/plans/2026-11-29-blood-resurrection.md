# Blood Resurrection Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship `EFX-055` card 6, Blood Resurrection (no 61): a Main-1-only instant that revives up to 2 graveyard monsters for 5 HP each and skips the turn's battle phase.

**Architecture:** Lua API v32 adds `ctx.phase()`, `ctx.skip_battle()`, `pay_hp` in a cast's `on_choice`, and `grave_cards{}` (all monsters, with `no_special_summon`). The engine keeps a per-turn "no battle" flag that removes `to_battle` from `LegalActions`. The card itself is data + one script, modelled on Dragon Tomb.

**Tech Stack:** Go (engine, gopher-lua sandbox), YAML card data, React/TS UI (log line only).

**Spec:** `docs/superpowers/specs/2026-11-29-blood-resurrection-design.md`

## Global Constraints

- Lua API version comment/doc goes to **v32**; every new call is listed in `internal/effects/sandbox.go`'s version comment block.
- `ctx.skip_battle()`: only `on_cast` (hook `hookCast`), zero arguments; script error elsewhere (including `on_choice` of a cast).
- `ctx.phase()`: read-only, zero arguments, every hook; returns the `engine.Phase` string.
- `pay_hp` is allowed in `on_activate`, `on_cast`, and now `on_choice` with trigger `cast` only. Checked in both the sandbox and `effectAPI.PayHP`.
- `grave_cards{}` (empty table) = every monster in the owner's graveyard, one per distinct id, oldest first; every entry carries `no_special_summon` (boolean). Filtered forms unchanged.
- Event `battle_skip`: `{player = owner, card = source}`, public, no other fields.
- Card: id `blood_resurrection`, no `61`, `name: Blood Resurrection`, `name_vi: Huyết Tế Hồi Sinh`, `type: spell`, `spell: instant`, `rarity: epic`, no faction, printings `normal`, `foil`, `fullart` without `image:` (art comes later), effect trigger `cast`, text exactly: `Chỉ dùng trong Main 1. Trả 5 HP: Triệu hồi ĐB 1 quái từ mộ của bạn; sau đó có thể trả thêm 5 HP để Triệu hồi ĐB thêm 1 quái. Lượt này bạn không được vào Battle phase.`
- `data/limits.yaml`: `blood_resurrection: 1 # Huyết Tế Hồi Sinh: at most 1 copy (owner, 2026-11-29, EFX-055)`.
- Tests: `go test ./cmd/... ./internal/... -race` (never `./...`); `gofmt -l internal cmd` empty.
- Never stage `agent/lessons.md`, `.superpowers/`, `.env`. Stage explicit paths. Commit trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. A cast in Main 1 followed by `to_battle`: must not be legal for the rest of that turn, and must be legal again next turn.
2. The opponent's turn after a skip: their `to_battle` is unaffected (flag resets at every turn start).
3. Knight Commander (`no_special_summon`) alone in the graveyard: the gate stays closed; with another monster, it is never offered.
4. HP exactly 10 at cast: first revive pays to 5, the second step does not open (needs HP > 5).
5. The field fills between steps (or only one slot free): the second step does not open / drops.

---

### Task 1: Engine and sandbox, Lua API v32

**Files:**
- Modify: `internal/engine/effects.go` (`EffectAPI` interface: `Phase() Phase`, `SkipBattle() error`; `effectAPI.PayHP` permission; `GraveCards` for a zero `Presence`), `internal/engine/game.go` or wherever `Game` fields live (`noBattle bool`), `internal/engine/phase.go` (`drawPhase` resets it), `internal/engine/actions.go` (`to_battle` only while `!g.noBattle`), `internal/engine/types.go` (`EvBattleSkip EventType = "battle_skip"`)
- Modify: `internal/effects/sandbox.go` (`phase`, `skip_battle`, `pay_hp` permission, `grave_cards` empty table + `no_special_summon`, version comment v32)
- Test: `internal/engine/battle_skip_test.go`, `internal/effects/v32_api_test.go`; update any test that asserts `grave_cards{}` is an error (`TestGraveCardsArgsValidated`) or that `pay_hp` raises in a cast choice (`TestPayHPRaisesInCastChoice`, `TestPayHPRefusedInCastChoice`): those now allow it; keep a non-cast choice (e.g. `per_turn` choice) refusing.

**Interfaces:**
- Produces: `EffectAPI.Phase() Phase`, `EffectAPI.SkipBattle() error` (error after nothing? no: after game over it returns nil and does nothing; wrong hook returns an error wrapping a sentinel such as `ErrBadSkipBattle`), Lua `ctx.phase()`, `ctx.skip_battle()`, `grave_cards{}` entries `{id, name, no_special_summon}`.

- [ ] **Step 1: Engine tests** (`internal/engine/battle_skip_test.go`):
  - `TestSkipBattleRemovesToBattleThisTurn`: in Main 1, `SkipBattle()` from a cast hook → `to_battle` absent from `LegalActions`, `end_turn` present; one `battle_skip` event with player and card.
  - `TestSkipBattleResetsNextTurn`: after `end_turn`, the opponent's Main 1 lists `to_battle` (turn > 1), and on the caster's next turn it is back.
  - `TestSkipBattleRefusedOutsideCast`: from a choice / activate hook returns an error and changes nothing.
  - `TestPhaseReadsCurrentPhase`: `Phase()` returns `main1` in Main 1 and `main2` in Main 2.
  - `TestPayHPInCastChoice` (replaces the refusal test): `PayHP(5)` in a `hookChoice` with trigger cast pays and emits `cost` `detail` `hp`; in a `per_turn` choice it is refused.
  - `TestGraveCardsZeroPresenceListsAllMonsters`: spells/traps excluded, distinct ids, oldest first.
- [ ] **Step 2: Run, see them fail** — `go test ./internal/engine/ -run 'SkipBattle|PhaseReads|PayHPInCastChoice|GraveCardsZero'`.
- [ ] **Step 3: Implement the engine side.** Follow how existing tests reach a hook (look at `cast_test.go` / `deck_spells_test.go` helpers). `GraveCards`: a zero `Presence` means "every monster" (use `c.IsMonster()`), keep `Presence.Matches` unchanged.
- [ ] **Step 4: Sandbox tests** (`internal/effects/v32_api_test.go`), using the harness other `*_api_test.go` files use:
  - `TestPhaseEveryHook` (`can_cast` included), `TestPhaseArgsValidated` (any argument raises).
  - `TestSkipBattleOnlyInOnCast` (raises in `on_choice` of a cast, `can_cast`, `on_activate`), `TestSkipBattleArgsValidated`.
  - `TestPayHPInCastChoiceSandbox` (allowed), and still raising in a `per_turn` choice.
  - `TestGraveCardsEmptyTable` (lists all monsters, entries carry `no_special_summon` true for Knight Commander, false otherwise); unknown keys still raise.
- [ ] **Step 5: Implement the sandbox side**; update the v32 comment block in `sandbox.go`.
- [ ] **Step 6: Run** `go test ./internal/engine/ ./internal/effects/ -race` → PASS; `gofmt -l internal cmd` empty.
- [ ] **Step 7: Commit** `feat(effects): Lua API v32 phase, skip_battle, cast-choice pay_hp`.

### Task 2: The card

**Files:**
- Create: `data/cards/effects/blood_resurrection.lua`
- Modify: `data/cards/basic.yaml` (card no 61 after Wayfinding, before `tokens:`), `data/limits.yaml`, `internal/cards/cards_test.go` (rename `TestBasicPoolHasSixtyCardsNormalFirst` → `TestBasicPoolHasSixtyOneCardsNormalFirst`, count 61), any other test pinning the pool size, rarity counts or card prices (`TestShippedCardPrices`; grep for `60`), and the shipped-limits test if one pins the list.
- Test: `internal/effects/blood_resurrection_test.go`

**Interfaces:**
- Consumes: Task 1's `ctx.phase()`, `ctx.skip_battle()`, `pay_hp` in a cast choice, `grave_cards{}` with `no_special_summon`.

Script shape (steps per the spec): `can_cast` = `phase()=="main1"`, `owner_hp()>5`, free slot (`#own_field() < max_field()`), a revivable monster. `on_cast` = `skip_battle()` then `offer{ step = "card1" }`. Steps `card1` (no skip), `place1:<id>`, `card2` (+ `skip` "Bỏ qua"), `place2:<id>`; options ids `attack:<slot>` / `defense:<slot>` labelled "Tấn công, ô N" / "Phòng thủ, ô N"; on a place answer `pay_hp(5)` then `summon_card("grave", id, slot, stance)`; after `place1`, offer `card2` only when `owner_hp() > 5`, a free slot remains and a revivable monster remains. All decisions public. Step ids must fit 32 chars (`place1:` + 23-char id max = 30).

- [ ] **Step 1: Tests** (`internal/effects/blood_resurrection_test.go`, harness like `dragon_tomb_test.go`):
  - `TestBloodResurrectionData`: name, `name_vi`, no 61, epic, no faction, instant, exact text, limit 1.
  - `TestBloodResurrectionGate`: not castable in Main 2; not castable at HP 5; not castable with a full field; not castable with an empty graveyard or only Knight Commander there; castable in Main 1 otherwise.
  - `TestBloodResurrectionRevivesTwo`: HP 30, two monsters in grave → after both steps HP 20, both on the field from grave (`summon` `from: "grave"`), `to_battle` not legal, `battle_skip` event present.
  - `TestBloodResurrectionSkipSecond`: `skip` on `card2` → one revive, HP 25.
  - `TestBloodResurrectionHP10NoSecondStep`: HP 10 → one revive, HP 5, no `card2` decision.
  - `TestBloodResurrectionOneSlotNoSecondStep`: one free slot → no `card2`.
  - `TestBloodResurrectionNeverOffersNoSpecialSummon`: Knight Commander + another monster in grave → options exclude `knight_commander`.
  - `TestBloodResurrectionBattleBackNextTurn`: the caster's next turn lists `to_battle` again.
- [ ] **Step 2: Run, see fail.**
- [ ] **Step 3: Add card data, limit, script; fix pool/price pins.**
- [ ] **Step 4: Run** `go test ./internal/... -race` (cmd too) → PASS.
- [ ] **Step 5: Commit** `feat(cards): Blood Resurrection (EFX-055 card 6)`.

### Task 3: UI log line, agent prompt, rules text, docs

**Files:**
- Modify: `ui/src/utils/describeEvent.ts` (or wherever `describeEvent` lives) + its vitest: `battle_skip` → "<who> bỏ Battle phase lượt này (<card>)" in the existing who/card style; the event type union in `ui/src/types` if events are typed.
- Modify: `internal/chat` event describer if it switches on event types (add `battle_skip`, test like `TestDescribeTrapEvents`).
- Modify: `internal/agent/claude.md.tmpl` (one card line, Vietnamese, in the card list near Dragon Tomb: Main 1 only, `to_battle` disappears from `legal` after the cast, public steps, 5 HP per revive, second optional) + `internal/agent/workdir_test.go` `TestPromptBloodResurrection`.
- Modify: `docs/HowToPlay.md` and `ui/src/components/help/HowToPlayDialog.tsx` (find the actual path): one identical line for the card where Dragon Tomb / other faction-less cards are listed.
- Modify: `CLAUDE.md` (Narrow API heading v31 → v32; add the v32 items in the API list: `ctx.phase()`, `ctx.skip_battle()`, `pay_hp` in a cast choice, `grave_cards{}`; amend the `pay_hp` line "never `on_choice`, even of a cast" and the `grave_cards` line "an empty table … is a script error"; add a short **Blood Resurrection** paragraph with guards; update the pool pin name), `docs/TECHNICAL_OVERVIEW.md` (API version / card count if stated), `TODO.md` (`EFX-055` index row and entry: card 6 shipped as Blood Resurrection no 61; table row 6 **shipped 2026-11-29**; remove the ⚠️ Main 2 paragraph, replaced by "owner 2026-11-29: Main 1 only"), `docs/decisions.md` under `EFX-055` (owner decisions: Main 1 only, any monster, up to 2, 5 HP each at placement, first no skip, epic, limit 1, name).
- [ ] **Step 1: vitest + Go tests first** (`describeEvent` case, `TestPromptBloodResurrection`, chat case if applicable); run, fail.
- [ ] **Step 2: Implement.**
- [ ] **Step 3: Gates:** `go test ./cmd/... ./internal/... -race`; `gofmt -l internal cmd`; `cd ui && npx tsc -b && npx vitest run --project unit` (eslint has one known pre-existing error at `ui/src/components/card/CardArt.tsx:20`; nothing new); TODO audit `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md` clean.
- [ ] **Step 4: Commit** `docs: Blood Resurrection rules, prompt and log line`.
