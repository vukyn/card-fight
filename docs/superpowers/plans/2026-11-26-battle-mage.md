# Battle Mage Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Battle Mage gets "Mỗi lượt: gây 2 sát thương cho đối phương; lượt đó quái này không được tấn công." It is built on a new `ctx.damage(n)` and `ctx.end_attacks()`, and `ctx.attacked` becomes readable in `can_activate`.

**Architecture:**
- **Engine:** `EffectAPI.Damage(n) int` through `g.damage`, with the `damage` event carrying the source card; `EffectAPI.EndAttacks() error`; `Attacked()` allowed in the gate.
- **Lua:** the sandbox exposes the new calls.
- **Card:** a Lua `per_turn` script.
- **UI:** a log line for effect damage.

**Tech Stack:** Go 1.27.4, gopher-lua, React 19 + Chakra v3 + Storybook.

**Spec:** `docs/superpowers/specs/2026-11-26-battle-mage-design.md`

## Global Constraints

- **Card text,** verbatim; effect body, no prefix: `gây 2 sát thương cho đối phương; lượt đó quái này không được tấn công.`
- **`ctx.damage(n)`:**
  - target: the opponent only;
  - `n`: integer 1-9, anything else is a script error;
  - path: through `g.damage`, so `damage`, `hp_zero` and game over work as in battle;
  - event: the `damage` event gets a `card` (the source); battle damage stays without one;
  - returns: the damage dealt;
  - after game over: nothing happens, returns 0;
  - allowed in: `on_activate`, `on_choice`, `on_destroyed`, `on_graveyard`, `on_kill`, `on_turn_end`;
  - a script error in: `on_field`, `on_attack`, `can_activate`, `choice_options`.
- **`ctx.end_attacks()`:**
  - effect: `Unit.Attacked = true` and `Unit.ExtraAttacks = 0` on the source unit;
  - allowed only in `on_activate` as `per_turn`; a script error elsewhere.
- **`ctx.attacked`:** also set in `can_activate`.
- **Battle Mage script:**
  - `can_activate`: `not ctx.attacked`, in either stance and on any turn, turn 1 included;
  - `on_activate`: `damage(2)`, then `end_attacks()`.
- **Lua API version:** the next one after `main`'s at merge time. Write v11 now; rename on merge if needed.
- **Gates:**
  - `go test ./cmd/... ./internal/... -race` (never `./...`);
  - `gofmt -l internal cmd` prints nothing;
  - `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`;
  - `make build`.
- **Git:**
  - stage explicit paths only;
  - never stage `.superpowers/` or `agent/lessons.md`;
  - commit trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

- **Lethal:** at opponent HP 2 the activation ends the game (`hp_zero`, the human's or Claude's win), and `end_attacks` after game over raises no error.
- **Already attacked:** after the Mage attacks, `activate:field:<slot>` is not legal.
- **Attack after activation:** no `attack:<slot>:*` for the Mage. The Dark Knight-style extra attacks are cleared too.
- **Defense stance and turn 1:** the activation is legal.
- **Damage event:** the event with `card` reaches both views, and the agent sees it.

---

### Task 1: Engine + Lua `damage`, `end_attacks`, `attacked` in the gate

**Files:**
- `internal/engine/effects.go`: `Damage`, `EndAttacks`, the `Attacked` gate change.
- `internal/engine/battle.go`: if `damage` needs a card parameter, add a variant and keep the battle calls unchanged.
- `internal/effects/sandbox.go`: `ctx.damage`, `ctx.end_attacks`, `ctx.attacked` in the gate, and the API note.
- Every `EffectAPI` fake.
- **Tests:** `internal/engine/effect_damage_test.go` and `internal/effects/effect_damage_test.go`.

- [ ] **Failing tests:**
  - `TestEffectDamageHitsOpponent`;
  - `TestEffectDamageLethalEndsGame`;
  - `TestEffectDamageEventCarriesCard`;
  - `TestEffectDamageAfterGameOverZero`;
  - `TestEffectDamageAllowedHooks`;
  - `TestEffectDamageRaisesReadOnly`;
  - `TestEffectDamageArgsValidated`, asserting the specific error text;
  - `TestEndAttacksBlocksAttackAndExtra`;
  - `TestEndAttacksOnlyPerTurnActivate`;
  - `TestAttackedReadableInGate`.
- [ ] **Implement.**
- [ ] **Mutation-prove** the two permission tests. Edit back by hand; never `git checkout`.
- [ ] **Gates green.** Commit `feat(effects): ctx.damage, ctx.end_attacks, attacked in the gate`.

### Task 2: Battle Mage + UI log line

**Files:**
- `data/cards/basic.yaml` (`battle_mage` effects);
- new `data/cards/effects/battle_mage.lua`;
- `ui/src/fixtures/cards.ts` if it mirrors texts;
- `internal/effects/battle_mage_test.go`;
- `ui/src/types` (`damage` event `card?`), `ui/src/utils/describeEvent.ts` + test, and a story with effect damage.

- [ ] **Failing tests:**
  - `TestBattleMageDeals2AndCannotAttack`;
  - `TestBattleMageGateAfterAttack`;
  - `TestBattleMageDefenseStanceAndTurn1`;
  - `TestBattleMageLethal`;
  - `TestBattleMageTextMatchesData`;
  - `describeEvent`: an effect-damage line for both seats, with the battle line unchanged;
  - a story (`Pages/DuelPage` `BattleMageDamage` or a `GameLog` story) asserting the log line.
- [ ] **Implement.**
- [ ] **Gates green.** Commit `feat(cards): Battle Mage deals 2 instead of attacking (EFX-028)`.

### Task 3: Agent prompt + docs

**Files:**
- `internal/agent/claude.md.tmpl` + `TestPromptBattleMage`;
- an `internal/mcpserver` test: the agent sees the effect damage with `card`;
- `CLAUDE.md`: the API bullets, the cards paragraph, the guard test names;
- `docs/TECHNICAL_OVERVIEW.md`;
- `docs/HowToPlay.md` + `HowToPlayDialog.tsx`;
- `TODO.md` + `docs/decisions.md`: close `EFX-028` in the repo's format.

- [ ] **Tests first.** Commit A: `feat(agent): Battle Mage in the prompt`. Commit B: `docs: Battle Mage (EFX-028)`.
- [ ] **All gates green,** including the TODO checker.
