# Elite Swordsman and Dark Knight (EFX-018, EFX-019) — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Elite Swordsman brings back a Squire when destroyed and gives +1 ATK to its owner's other monsters; Dark Knight weakens the monster it attacks by −2/−2 for that battle and can pay 2 HP for one extra attack.

**Architecture:** Four engine mechanisms (graveyard summon source, aura to other units, `attack` trigger with a battle-time target modifier, extra attacks + HP payment from an effect), exposed as Lua API v7; two card scripts on top; agent prompt, UI, docs.

**Tech Stack:** Go 1.27.4 (engine, gopher-lua sandbox, MCP), React 19 + Chakra v3 + Storybook/vitest UI.

**Spec:** `docs/superpowers/specs/2026-11-25-elite-knight-design.md`

## Global Constraints

- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd` empty, `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`, `make build`.
- Stage explicit paths only (never `git add -A`); never commit anything under `.superpowers/`; never touch `agent/lessons.md`. Commit trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Texts exactly: Elite `destroyed` `Triệu hồi ĐB 1 Squire từ tay, mộ hoặc deck.`; Elite `on_field` `+1 ATK cho mọi quái khác của bạn.`; Knight `attack` `quái bị tấn công −2 ATK / −2 DEF trong trận đó.`; Knight `per_turn` `trả 2 HP: được tấn công thêm 1 lần.`
- Keyword `attack`: label "Khi tấn công", colour token `keyword.attack`, explain `Kích hoạt khi quái này tấn công một quái của đối phương, trước khi tính trận.`
- Zone `grave` = owner's discard, first match = oldest; summon event `from: "grave"`.
- Aura: `atk_aura` = own self bonus + sum of `others` from every other own unit with an `on_field` effect; tokens receive, never give; same caps as today.
- Attack modifier: integers −9..0 for `target_atk` / `target_def`; applied to the target's effective ATK/DEF during the difference only, floor 0; none on direct attacks or when the target self-destructed on `targeted`; nothing stored; battle event carries `mod` (`"-2/-2"`).
- Extra attacks: `Unit.ExtraAttacks` (`extra_attacks`, omitted when 0); attack legal when not attacked or `ExtraAttacks > 0` (consumed on that attack); reset at the owner's turn start.
- `pay_hp(n)`: 1-99, `on_activate` only, legal only when owner HP > n, emits `cost`; `grant_extra_attack()`: `on_activate` as `per_turn` only; `owner_hp()`: any hook including `can_activate`.
- Elite steps: `source` (private: `hand` / `Từ tay`, `grave` / `Từ mộ`, `deck` / `Từ deck` for zones holding `squire`, `skip` / `Bỏ qua`; always opens while a slot is free; drops when no slot) -> `slot:<zone>` (`Ô <n+1>`) -> `stance:<zone>:<n>` (`attack` / `Tấn công`, `defense` / `Phòng thủ`).

## Review Focus

1. Two Elites on one field: each gets +1 from the other, none from itself. -> Task 2 `TestAuraOthersTwoSources`.
2. Dark Knight attacks a 6/4 defender in Defense: it fights as DEF 2 (8 vs 2 -> destroyed); against an Attack-stance 6/4 the difference uses ATK 4. -> Task 3 tests.
3. Dark Knight with an extra attack attacks twice; a third attack is illegal; next turn back to one. -> Task 4 `TestExtraAttackConsumed`.
4. Dark Knight at HP 2: activation not listed; at HP 3 it is, and paying leaves HP 1 (never 0). -> Task 6.
5. The Elite's source step names no hand/deck Squire to the agent; `Từ mộ` alone is fine because the graveyard is public, but it is still inside the private step. -> Task 7.

---

### Task 1: Engine — graveyard summon source

**Files:** `internal/engine/effects.go` (Zone `ZoneGrave`, `SummonCard`, `HasCard`), `internal/engine/types.go` (`Event.From` comment); Test: create `internal/engine/grave_summon_test.go`.
- [ ] Failing tests: `TestSummonCardFromGraveTakesOldest` (two Squires in discard -> the oldest leaves, `summon` `from: "grave"`, no shuffle, discard shrinks); `TestHasCardGraveOnlyInPrivateChoice`; `TestSummonCardGraveMissingErrors`. Then implement, gates, commit `feat(engine): summon from the graveyard`.

### Task 2: Engine — aura to other units

**Files:** `internal/engine/effects.go` (`FieldEffects` returns `FieldBonus{Self, Others int}`; view/battle aura sum), `internal/effects/effects.go` + `sandbox.go` (Runner adapts: number -> Self; table `{self, others}`), Test: `internal/engine/aura_test.go` (+ effects test).
- [ ] Failing tests: `TestAuraOthersTwoSources`; `TestAuraOthersExcludesSelf`; `TestAuraOthersReachesTokens`; `TestAuraOthersCap` (sum capped so effective ATK ≤ 99); `TestOnFieldTableReturn` (Lua `{self=1, others=2}` ok; bad shapes -> 0 + log). Goblin King unchanged (`TestGoblinKing*` still pass). Commit `feat(engine): Trên sân aura for other monsters`.

### Task 3: Engine — `attack` trigger and battle modifier

**Files:** `internal/engine/battle.go`, `internal/engine/effects.go` (`Effects.OnAttack(api, owner, card) AttackMod`), `internal/engine/types.go` (`TriggerAttack`, `Event.Mod string json:"mod,omitempty"`), `internal/cards/cards.go` (Triggers), `internal/cards/keywords.go` (+ test), `internal/effects/effects.go` (hook `on_attack`, Runner `OnAttack`, read-only, validation per constraints); Tests: `internal/engine/attack_mod_test.go`, effects test.
- [ ] Failing tests: `TestAttackModDefenseTarget` (8 vs 6/4 defense -> DEF 2, destroyed); `TestAttackModAttackTarget` (8 vs 6/4 attack -> ATK 4, diff 4 HP to owner, target destroyed); `TestAttackModFloorsAtZero`; `TestAttackModIncludesBonusAndAura` (target with atk_aura +1: effective 7 -> 5); `TestAttackModNoneOnDirect`; `TestAttackModNoneWhenTargetedSelfDestructs`; `TestAttackModNotStored` (after battle the survivor's view stats unchanged); `effect` event detail `attack` before the battle and battle event `mod` `-2/-2`; Lua `on_attack` bad returns -> no modifier + log; keyword test pins `attack`. Commit `feat(engine): Khi tấn công trigger`.

### Task 4: Engine — extra attacks and HP payment

**Files:** `internal/engine/types.go` (`Unit.ExtraAttacks`), `internal/engine/actions.go` (attack legality), `internal/engine/phase.go` (reset), `internal/engine/effects.go` (`PayHP`, `GrantExtraAttack`, `OwnerHP` incl. gate api), `internal/effects/sandbox.go` (`pay_hp`, `grant_extra_attack`, `owner_hp`); Tests: `internal/engine/extra_attack_test.go`, effects test.
- [ ] Failing tests: `TestExtraAttackConsumed` (grant -> attack twice, third illegal, view `extra_attacks` 1 then omitted); `TestExtraAttackResetsAtTurnStart`; `TestPayHPRefusedAtOrBelow` (HP 2, pay 2 -> error, nothing paid; HP 3 -> HP 1, `cost` event); `TestGrantExtraAttackOnlyPerTurn`; Lua arg/permission errors for the three calls; `owner_hp` readable in `can_activate`. Commit `feat(engine): extra attacks and HP payment from effects`.

### Task 5: Cards — Elite Swordsman

**Files:** create `data/cards/effects/elite_swordsman.lua`, `internal/effects/elite_test.go`; modify `data/cards/basic.yaml` (texts verbatim), `internal/cards/cards_test.go` if it pins shipped effects.
- [ ] Failing tests (real data): `TestEliteTexts`; `TestEliteRevivesFromGrave` (Squire in discard only -> private options `grave` + `skip`; flow summons it from the graveyard, `from: "grave"`); `TestEliteRevivesFromHand` / `FromDeck`; `TestEliteSkip`; `TestEliteNoFreeSlotNoOffer`; `TestEliteAuraOthers` (own other monsters +1 in views and battle, the Elite itself +0, opponent units +0). Commit `feat(cards): Elite Swordsman (EFX-018)`.

### Task 6: Cards — Dark Knight

**Files:** create `data/cards/effects/dark_knight.lua`, `internal/effects/dark_knight_test.go`; modify `data/cards/basic.yaml`.
- [ ] Failing tests (real data): `TestDarkKnightTexts`; `TestDarkKnightWeakensTarget` (vs a 6/4 defender: destroyed; battle `mod` `-2/-2`; survivor stats restored); `TestDarkKnightGate` (HP 2: no `activate:field`; HP 3: present); `TestDarkKnightExtraAttack` (activate -> HP −2, `cost` event, attacks twice in Battle); `TestDarkKnightOncePerTurn`. Commit `feat(cards): Dark Knight (EFX-019)`.

### Task 7: Agent side

**Files:** `internal/agent/claude.md.tmpl`, `internal/agent/workdir_test.go`, `internal/mcpserver/` new test file.
- [ ] Failing tests: prompt contains `Khi tấn công`, `extra_attacks`, `Elite Swordsman`, `Dark Knight`, `Từ mộ`, `mọi quái khác`; MCP: agent view shows `extra_attacks` on a human unit; while the human Elite `source` step is open with Squires in hand and deck, no agent result names `Squire` / `squire` beyond public card text and the public graveyard. Commit `feat(agent): Elite Swordsman and Dark Knight in the prompt`.

### Task 8: UI

**Files:** `ui/src/types/game.ts` (`extra_attacks?`, event `mod?`, `from: "grave"`), board unit + detail (`+1 lượt đánh` pill via the counter-pill placement: never over ATK/DEF), `ui/src/utils/describeEvent.ts` (+ test: battle with `mod` -> "… đánh với −2/−2", summon `from: "grave"` -> "từ mộ"), fly-from-graveyard animation source for `from: "grave"` (reuse the deck fly path, origin = graveyard pile), theme `keyword.attack` (contrast checked), fixtures (keywords + card effects keyed maps; never insert rows), `HowToPlayDialog.tsx` (both cards, aura to others, Khi tấn công, extra attack).
- [ ] Failing tests: describeEvent lines; story with a unit holding `extra_attacks` asserting the pill does not intersect ATK/DEF; HowToPlay story pins the new keyword list. Commit `feat(ui): Khi tấn công, extra attacks, summon from the graveyard`.

### Task 9: Docs

**Files:** `CLAUDE.md` (API v7, triggers + keyword list fourteen, aura others, battle modifier, extra attacks, grave zone, guard tests), `docs/HowToPlay.md` (mirror the dialog), `docs/TECHNICAL_OVERVIEW.md` (views/events/API), `TODO.md` (close `EFX-018`, `EFX-019`: index `done`, entries to Done naming spec + plan).
- [ ] Edit, run all gates, commit `docs: Elite Swordsman, Dark Knight, Khi tấn công`.
