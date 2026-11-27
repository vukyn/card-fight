# Equip trigger and Seed of Life — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let an equip run `on_equip_destroyed` when its monster is destroyed, and ship Seed of Life (no 51).

**Architecture:**
- **Keyword:** a new live keyword `equip_destroyed`, equips only.
- **Engine:** `destroy` passes a callback to `leaveField`, which runs each attached equip's effect before that equip goes to the graveyard. The call goes through the optional `engine.EquipEffects`.
- **Lua:** the runner maps the trigger to `on_equip_destroyed`, with `on_destroyed`'s permissions.

**Tech Stack:** Go (cards loader, engine, gopher-lua runner, prompt template), React 19 + Chakra v3 + Vitest/Storybook.

**Spec:** `docs/superpowers/specs/2026-11-28-equip-trigger-design.md`

## Global Constraints

- **Trigger:** id `equip_destroyed`; label `Khi quái được gắn bị phá`; colour token `keyword.equip_destroyed`; Lua hook `on_equip_destroyed`.
- **Fires only from `g.destroy`,** while the game is not over.
- **Order:**
  1. the monster's `destroy` event;
  2. for each firing equip, in ascending zone order: `effect` (`detail` `equip_destroyed`, `zone`), then its hook, then the equip's `destroy` event;
  3. the monster's Bị phá, then Xuống mộ.
- **Permissions** equal `on_destroyed`'s: `offer`, `draw`, `summon_token`, `heal`, `damage`, and the getters.
- **Card:**
  - `seed_of_life`, no 51, `Seed of Life` / `name_vi: Hạt Giống Sự Sống`, rare, faction forest, `type: spell`, `spell: equip`, `equip: { faction: forest }`;
  - `text: "Chỉ gắn cho quái Phe Rừng. Khi quái được gắn bị phá: hồi 4 HP."`;
  - effect `{trigger: equip_destroyed, text: "hồi 4 HP."}`, script `seed_of_life.lua`;
  - printings `normal` and `foil`, both with `seed_of_life.webp`. The image and `data/cards/art/seed_of_life.md` are already in the worktree; add them in Task 4's commit.
- Run Go tests with `go test ./cmd/... ./internal/...`. Never use `./...`.
- When a script edits a file, write with `write_bytes`. The repo is `eol=lf`.

## Review Focus

1. **A Bất tử save** keeps the monster and fires nothing: no effect event, no heal. Test in Task 2.
2. **Hiến tế, Thu hồi and Goblin Trap's return** fire nothing. Goblin Trap's *destroy* branch does fire. Test in Task 2.
3. **Lethal battle damage:** no hook runs. The equip still goes to the graveyard. Test in Task 2.
4. **Gust destroys only the equip** while the monster lives: nothing fires. Test in Task 4.
5. **Two equips with the trigger** on one monster: both fire, in zone order, each before its own `destroy` event. Test in Task 2.

---

### Task 1: Keyword and card data

**Files:**
- Modify: `internal/engine/types.go`: add `TriggerEquipDestroyed = "equip_destroyed"` beside `TriggerHeal`.
- Modify: `internal/cards/cards.go`:
  - add `TriggerEquipDestroyed` and append it to `Triggers`;
  - in `parseFieldSpell`, let an equip carry effects;
  - make the equip-grant rule apply only without effects;
  - restrict the trigger to equips.
- Modify: `internal/cards/keywords.go`: add the keyword (live, colour `keyword.equip_destroyed`, explain per the spec).
- Test: `internal/cards/equip_trigger_test.go` (new), plus any keyword-count pins in `internal/cards/keywords_test.go`.

**Interfaces:**
- Produces: `engine.TriggerEquipDestroyed`, `cards.TriggerEquipDestroyed`, and the keyword in `cards.LiveKeywords()`.

- [ ] **Step 1: Write the failing tests.** Use `fieldSpell("equip", data, extra)` and `tokenDir`.
  - `TestEquipWithTriggerLoaded`: `equip: {faction: forest}` plus `effects: {script: x.lua, list: [{trigger: equip_destroyed, text: "hồi 4 HP."}]}` loads.
    - `Effects == [{equip_destroyed, "hồi 4 HP."}]`;
    - `Equip.Faction == "forest"` and `Equip.ATK == 0`.
  - `TestEquipTriggerValidated`: each of these is a load error naming card `x`:
    - an equip with no effect and no grant;
    - an equip with an effect whose trigger is `destroyed`;
    - an equip with two effects;
    - `equip_destroyed` on a monster;
    - `equip_destroyed` on an instant spell;
    - `equip_destroyed` on an environment.
  - `TestEquipDestroyedKeywordLive`: `LiveKeywords()` holds `{ID: "equip_destroyed", Label: "Khi quái được gắn bị phá", Color: "keyword.equip_destroyed"}`, and it is not `InText`.
- [ ] **Step 2: Run them to see them fail.**
  Run: `go test ./internal/cards/ -run 'EquipWithTrigger|EquipTrigger|EquipDestroyedKeyword'`
  Expected: FAIL.
- [ ] **Step 3: Implement.** Error texts follow the existing equip/environment ones.
- [ ] **Step 4: Run.**
  Run: `go test ./internal/cards/ ./internal/server/`
  Expected: PASS. The server keyword pins may count keywords; bump them.
- [ ] **Step 5: Commit** — `feat(cards): equip_destroyed trigger on equips (EFX-048)`

---

### Task 2: Engine — fire the equip's hook from `destroy`

**Files:**
- Modify: `internal/engine/effects.go`:
  - `EquipEffects` interface, documented beside `HealEffects`;
  - the API kind for the hook: reuse `hookDestroyed` with `trigger: TriggerEquipDestroyed`, or add a kind with identical permissions.
- Modify: `internal/engine/field_spells.go`: `leaveField(p PlayerID, slot int, announce func(), onEquip func(z int, equip Card)) *Unit`, called with `nil` from every caller except `destroy`.
- Modify: `internal/engine/battle.go` (`destroy`), `actions.go`, `summon_trap.go`: update the `leaveField` callers.
- Test: `internal/engine/equip_trigger_test.go` (new). Build an `equipFake` from the `castFake` pattern that implements `EquipEffects` and records each call, plus the `Event` log index at the time.

**Interfaces:**
- Consumes: `TriggerEquipDestroyed` (Task 1).
- Produces: `type EquipEffects interface { OnEquipDestroyed(api EffectAPI, owner PlayerID, equip Card) }`.

- [ ] **Step 1: Write the failing tests.**
  - **Setup:** `effectDuel` with seat 1's unit in slot 0, carrying an equip in zone 0. The equip is a `Card` with `Spell: SpellEquip` and `Effects: [{equip_destroyed, ...}]`, handled by the fake.
  - `TestEquipTriggerFiresOnBattleDestroy`: on `attack:0:0` destroying the unit, the event order is:
    1. `destroy` (the unit);
    2. `effect` (the equip, `detail` `equip_destroyed`, `zone` `"0"`);
    3. the fake's call;
    4. `destroy` (the equip, `zone` `"0"`).

    Then assert:
    - the API's owner is 1;
    - `api.Heal(4)` works in the hook (the fake calls it) and emits `heal`.
  - `TestEquipTriggerNotOnUndyingSave`: an undying unit is saved, so there is no call and no `effect` event.
  - `TestEquipTriggerNotOnSacrificeOrReturn`: none of these calls the hook:
    - a summon that sacrifices the equipped unit;
    - `returnToHand` (direct call);
    - `sacrificeUnit` via `ctx.sacrifice_self` (an effect API call).
  - `TestEquipTriggerSelfDestructAndGoblinTrapDestroy`: an `after_attack` self-destruct fires the hook once. For the Goblin Trap destroy branch, call `g.destroy` on a summoned unit (as `summon_trap.go` does): it fires once.
  - `TestEquipTriggerNotAfterGameOver`: battle damage ends the game, and the defender dies in the same battle. There is no call, and the equip is still in the graveyard.
  - `TestTwoEquipTriggersInZoneOrder`: equips in zones 0 and 2 on the same unit. The order is effect(0), call(0), destroy(0), effect(2), call(2), destroy(2).
- [ ] **Step 2: Run them to see them fail.**
  Run: `go test ./internal/engine/ -run EquipTrigger`
  Expected: compile errors (`EquipEffects` undefined), then FAIL.
- [ ] **Step 3: Implement as specified.** When `g.over` or `!g.effects.Handles(equip.ID)` or the trigger is missing, emit nothing.
- [ ] **Step 4: Run.**
  Run: `go test ./internal/engine/ ./internal/effects/`
  Expected: PASS. The effects runner does not implement the interface yet, so nothing fires in effects tests.
- [ ] **Step 5: Commit** — `feat(engine): equip trigger fires when its monster is destroyed (EFX-048)`

---

### Task 3: Lua runner — `on_equip_destroyed`

**Files:**
- Modify: `internal/effects/effects.go`:
  - `hookEquipDestroyed = "on_equip_destroyed"` in `knownHooks` and `triggerHookNames`;
  - map `cards.TriggerEquipDestroyed` to it;
  - `func (r *Runner) OnEquipDestroyed(api engine.EquipEffects...)`, mirroring `OnHeal` minus the amount;
  - `var _ engine.EquipEffects = (*Runner)(nil)`.
- Modify: `internal/effects/sandbox.go`: add `hookEquipDestroyed` everywhere `hookDestroyed` grants `offer`, `draw`, `summon_token`, `heal` or `damage`, and bump the API version comment.
- Test: `internal/effects/equip_trigger_test.go` (new, built on the `loadTriggers` / `recAPI` patterns).

**Interfaces:**
- Consumes: `engine.EquipEffects` (Task 2).
- Produces: the Lua hook `on_equip_destroyed(ctx)`.

- [ ] **Step 1: Write the failing tests.**
  - `TestOnEquipDestroyedAllowsLikeOnDestroyed`: a script calling `ctx.heal(4)`, `ctx.draw(ctx.owner, 1)`, `ctx.damage(1)` and `ctx.offer{}` in `on_equip_destroyed`. Each is recorded on `recAPI`, and the log is empty.
  - `TestOnEquipDestroyedRefusesOthers`: `ctx.add_atk(1)`, `ctx.pay_hp(1)` and `ctx.lock_attack(0)` each raise.
  - `TestOnEquipDestroyedLoadRules`: each is a load error:
    - the hook defined without the trigger;
    - the trigger listed without the hook.
- [ ] **Step 2: Run them to see them fail.**
  Run: `go test ./internal/effects/ -run OnEquipDestroyed`
  Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run.**
  Run: `go test ./internal/effects/ ./internal/engine/`
  Expected: PASS.
- [ ] **Step 5: Commit** — `feat(effects): on_equip_destroyed hook (EFX-048)`

---

### Task 4: The card Seed of Life

**Files:**
- Modify: `data/cards/basic.yaml`: append after `forest_labyrinth` (no 50).
- Create: `data/cards/effects/seed_of_life.lua`.
- Modify:
  - `internal/cards/cards_test.go`: pool 50 → 51, rename to `TestBasicPoolHasFiftyOneCardsNormalFirst`;
  - `internal/cards/factions_test.go`.
- Test: `internal/effects/seed_of_life_test.go` (new). Use `spellDuel`, `shipped` and `playHand`, with an `ogre` opponent and a forest monster for seat 0, for example `wolf_pup`.

- [ ] **Step 1: Write the failing tests.**
  - `TestSeedOfLifeData`: no 51, the name, `name_vi`, rare, forest, `SpellEquip`, `Equip.Faction == "forest"`, the effect, the text, and `r.Handles`.
  - `TestSeedOfLifeHealsWhenWearerDies`:
    1. Seat 0 equips its Wolf Pup.
    2. Seat 0's HP is set below the maximum through play: seat 1 attacks directly once, or the test lowers `hp` through a direct attack.
    3. Seat 1's Ogre destroys the Pup.
    4. Seat 0's HP rises by `min(4, missing)`.
    5. The log holds `effect` with `equip_destroyed`, then `heal` with the card `seed_of_life`.
  - `TestSeedOfLifeNotWhenGustDestroysIt` (Review Focus 4): seat 1 destroys the equip with Gust while the Pup lives. There is no `heal`.
  - `TestSeedOfLifeOnlyOnForest`: `cast:<h>:<slot>` is listed only for a forest unit, never for a non-forest unit or a token.
- [ ] **Step 2: Run them to see them fail.**
  Run: `go test ./internal/effects/ -run SeedOfLife`
  Expected: FAIL (unknown card).
- [ ] **Step 3: Add the YAML and the script.**
- [ ] **Step 4: Run all Go tests.**
  Run: `go test ./cmd/... ./internal/...`
  Expected: PASS.
- [ ] **Step 5: Commit** — `feat(cards): Seed of Life (no 51)`

---

### Task 5: Agent prompt

**Files:**
- Modify: `internal/agent/claude.md.tmpl`. The keyword list comes from `/api/keywords` and the cards data; add a Seed of Life line next to Forest Labyrinth that names the keyword and its order.
- Test: `internal/agent/workdir_test.go` (`TestPromptEquipDestroyed`).

- [ ] **Step 1:** The test asserts the prompt contains:
  - `Seed of Life`;
  - `Khi quái được gắn bị phá`;
  - `hồi 4 HP`;
  - `Hiến tế`, with the not-fired cases named.
- [ ] **Step 2:** Run it and see it FAIL.
- [ ] **Step 3:** Add the line.
- [ ] **Step 4:** Run `go test ./internal/agent/` and expect PASS.
- [ ] **Step 5: Commit** — `feat(agent): prompt covers Seed of Life and the equip trigger`

---

### Task 6: UI

**Files:**
- Modify: `ui/src/theme/index.ts`: `keyword.equip_destroyed: { text, textOnDark }`, with a hue distinct from `destroyed`.
- Modify: `ui/src/fixtures/keywords.ts`: add the keyword.
- Check: equip faces, the detail panel and `RulesText` show the effect body for an equip with effects (`hasEffectBody` already skips `text`). Add an equip-with-effect case to the existing `RulesText` / `rulesLines` tests.
- Test: the `rulesLines` vitest case, and story `Card/CardTypeFrames` or `RulesText` with Seed of Life showing `Khi quái được gắn bị phá: hồi 4 HP.` and not the `text`.

- [ ] **Step 1:** Write the failing vitest and story assertions.
- [ ] **Step 2:** Run `cd ui && npx vitest run --project unit` and watch the new case FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** Run `cd ui && npx tsc -b && npx vitest run --project unit && npx vitest run --project storybook src/components/card src/components/help` and expect PASS.
- [ ] **Step 5: Commit** — `feat(ui): equip_destroyed keyword colour and equip effect body`

---

### Task 7: Rules text, CLAUDE.md and TODO

- `docs/HowToPlay.md` and `HowToPlayDialog`, with the same wording in both:
  - the keyword in the effects list;
  - Seed of Life in the Rừng cards.
- `CLAUDE.md`:
  - the keyword in the **Effect keywords** list (count it);
  - a Lua API entry for `on_equip_destroyed`;
  - an **Equip trigger and Seed of Life** paragraph with its guards;
  - the **Spell cards** paragraph: an equip may carry this one trigger.
- `TODO.md` and `docs/decisions.md`, following the writing-todo rules:
  - close `EFX-048`;
  - update `EFX-034` to 1 of 8 left (Bẫy dây leo), with Hạt giống sự sống shipped as Seed of Life (no 51).
- Verify with `todo.py audit` (0 errors) and the help stories.
- Commit: `docs: equip trigger, Seed of Life; close EFX-048`.
