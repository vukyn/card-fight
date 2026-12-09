# Barren Waste Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the environment key `lock: larger_side` (the side with strictly more monsters cannot attack; the environment is destroyed at any turn end with equal counts), then ship Barren Waste (MYT 118) and close `EFX-083` and `CRD-028`.

**Architecture:** Card data only. `EnvStats.Lock` is read live by `attacksLocked(p)` (`internal/engine/field_spells.go`), which `attackActions` and the view already call; a new End-phase step after the continuous upkeep destroys every locking environment through `destroySpellZoneDetail(owner, -1, "even")` when the counts are equal. No script, no Lua API change.

**Tech Stack:** Go 1.27.4 (engine, cards), React 19 + Chakra v3 UI.

**Spec:** `docs/superpowers/specs/2026-12-09-barren-waste-design.md`

## Global Constraints

- YAML `environment: {lock: larger_side}` → `envYAML.Lock *string` → `engine.EnvStats.Lock string` (`json:"lock,omitempty"`), constant `engine.EnvLockLargerSide = "larger_side"`. Any other value is a load error naming `environment.lock`. An environment with `lock` and no `atk` / `def` / `effects` loads; the other aura-only keys without `atk` / `def` still fail.
- `attacksLocked(p)`: existing continuous check **or** (`g.envs[0]` or `g.envs[1]` has `Environment.Lock == EnvLockLargerSide` **and** `unitCount(p) > unitCount(other(p))`). Symmetric (binds the owner). `unitCount` counts every non-nil unit (tokens, face-down, any stance). Never stored.
- End-phase order in `enterPhase` (`phase.go`): `… continuousUpkeep, stepCheckpoint, envLockCheck (new), waterRecede, endPhase`. `envLockCheck`: no-op when `g.over`; if `unitCount(0) == unitCount(1)` (0-0 included), destroy the current player's locking environment, then the opponent's, with `destroySpellZoneDetail(owner, -1, "even")`. Not a link: no chain window, no `EvEffect`. Runs on entering End only, every turn, both players.
- Card `barren_waste`: MYT **118** (last; nothing renumbers), `type: spell`, `spell: environment`, `rarity: rare`, no `faction`, `environment: {lock: larger_side}`, texts verbatim from the spec, printings normal + foil with `image: barren_waste.webp`. Not in any deck in `data/decks`.
- The image `data/cards/images/barren_waste.webp` already exists (owner, 2026-12-09): **never modify it**; it is committed with its art record (Task 4).
- Agent-text golden: regenerate (`UPDATE_GOLDEN=1 go test ./internal/cards/ -run TestAgentTextUnchanged`), owner approved 2026-12-09.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd` (empty), `cd ui && npx tsc -b && npx eslint .` (exactly 2 known errors CardArt.tsx, ShopPage.tsx; 1 known warning GameLog.tsx), `npx vitest run --project unit`, `make build`, TODO audit `python3 "$HOME/Library/Application Support/orca/claude-profiles/f9473053-361e-40e9-ad68-237e149105e2/home/skills/writing-todo/todo.py" audit TODO.md` → 0 errors.
- Stage explicit paths only; never `git add -A`; never touch `agent/lessons*`.

## Review Focus

1. Mid-Battle flips: after p's monster dies in a battle (counts become equal), p's next `legal` lists attacks again; after an opponent's monster leaves (p now ahead), p's remaining attacks vanish — test in Task 1 (`TestEnvLockReadLive`).
2. Symmetry and the owner: the owner with more monsters is locked by their own Barren Waste; `View(p).Me.AttacksLocked` and `View(other).Opponent.AttacksLocked` agree — Task 1.
3. Turn-end timing: a `turn_end` link (monster or continuous spell) that destroys or summons a monster changes the count **before** the check — Task 1 (`TestEnvLockCheckAfterTurnEndLinks`); the check also runs on the opponent's turn and on the turn the card was cast.
4. Forest Labyrinth unchanged: the continuous lock still binds only the opponent, Pending still grants nothing (`chain_test.go`, `continuous_test.go` pass untouched).
5. Loader: `lock` alone loads; `lock: smaller_side` / `lock: ""` fail; `environment: {faction: goblin}` alone still fails — Task 1.

---

### Task 1: Engine and loader — `EnvStats.Lock`, live lock, turn-end destroy

**Files:**
- Modify: `internal/engine/types.go` (`EnvStats.Lock`, `EnvLockLargerSide`), `internal/engine/game.go` (`unitCount` beside `fieldEmpty`), `internal/engine/field_spells.go` (`attacksLocked`, `envLockCheck`), `internal/engine/phase.go` (the step), `internal/engine/view.go` (`AttacksLocked` comment only), `internal/cards/cards.go` (`envYAML.Lock`, `parseFieldSpell` environment branch)
- Test: `internal/engine/env_lock_test.go`, `internal/cards/env_lock_test.go`

**Interfaces:**
- Produces: `engine.EnvStats.Lock string`; `engine.EnvLockLargerSide = "larger_side"`; `(*Game).unitCount(p PlayerID) int`; `(*Game).envLockCheck()`; destroy event detail `"even"`.

- [ ] **Step 1: Failing tests** `internal/engine/env_lock_test.go` (synthetic env card `Spell: SpellEnvironment, Environment: EnvStats{Lock: EnvLockLargerSide}` placed in a zone; `enginetest.Start`):
  - `TestEnvLockLargerSide`: env in p0's zone; p0 2 units, p1 1 → `attacksLocked(0)` true, `actionIDs(g, 0, "attack:")` empty, `attacksLocked(1)` false; counts 1-1 → neither locked; p1 ahead → only p1 locked (owner unbound when behind).
  - `TestEnvLockCountsTokensAndFaceDown`: a token and a face-down unit each count toward the larger side.
  - `TestEnvLockInEitherZone`: env in p1's zone locks p0 when p0 is ahead (symmetric); one env in each zone locks the same as one.
  - `TestEnvLockView`: `View(0).Me.AttacksLocked` and `View(1).Opponent.AttacksLocked` true together.
  - `TestEnvLockReadLive`: in Battle, p0 ahead 2-1 and locked; remove p0's unit (destroy) → `attack:` actions reappear without a phase change; re-add → gone.
  - `TestEnvLockDestroyedAtEqualTurnEnd`: counts 1-1 at p0's End → `destroy` event zone `env` detail `"even"`, card in owner's graveyard, `g.envs[owner] == nil`; same on p1's turn for p0's env; 0-0 also destroys; 2-1 at End → stays.
  - `TestEnvLockCheckOrder`: both zones hold the env, counts equal → two destroy events, current player's first.
  - `TestEnvLockCheckAfterTurnEndLinks`: a fake-effects `turn_end` monster whose hook destroys an opponent unit making 2-1 → 1-1 → the env is destroyed at that End (and the reverse case keeps it).
  - `TestEnvLockNoChainWindow`: the destroy opens no decision / chain link (`g.decision == nil`, no `EvEffect` for the env).
  - `TestEnvLockAfterGameOver`: `g.over` → no destroy.
- [ ] **Step 2: Failing tests** `internal/cards/env_lock_test.go`:
  - `TestEnvironmentLockOnlyLoads`: `environment: {lock: larger_side}` + `text`, no effects → `Environment == EnvStats{Lock: "larger_side"}`.
  - `TestEnvironmentLockUnknownFails`: `lock: smaller_side` and `lock: ""` → error containing `environment.lock`.
  - `TestEnvironmentFilterOnlyStillFails`: `environment: {faction: goblin}` without atk/def/effects → still the existing "needs atk and/or def" error (`TestEnvironmentWithoutAuraOrEffectsFails` stays green).
- [ ] **Step 3: Run** `go test ./internal/engine ./internal/cards -run 'EnvLock|EnvironmentLock|EnvironmentFilterOnly'` — FAIL (undefined).
- [ ] **Step 4: Implement** per Global Constraints.
- [ ] **Step 5: Run** `go test ./internal/engine ./internal/cards ./internal/effects -race` — PASS; `gofmt -l internal cmd` empty.
- [ ] **Step 6: Commit**
  ```bash
  git add internal/engine/types.go internal/engine/game.go internal/engine/field_spells.go internal/engine/phase.go internal/engine/view.go internal/engine/env_lock_test.go internal/cards/cards.go internal/cards/env_lock_test.go
  git commit -m "feat(engine): environment lock on the larger side (EFX-083)"
  ```

### Task 2: Card — Barren Waste (MYT 118), pins, agent prompt

**Files:**
- Modify: `data/cards/myt.yaml` (card after `bottomless_well`, before `tokens:`), `internal/cards/cards_test.go` (`TestShippedDataLoads` pool 194 → 195, comment names `EFX-083`), `internal/cards/numbering_test.go` (pin `"barren_waste": {"MYT", 118}`), `internal/cards/testdata/agent_text.golden.json` (regenerated), `docs/factions/shared.md` (`make faction-docs` block), `internal/agent/claude.md.tmpl` (Barren Waste line after Forest Labyrinth), `internal/agent/workdir_test.go` (assert the line)
- Test: `internal/effects/barren_waste_test.go`

- [ ] **Step 1: Failing test** `internal/effects/barren_waste_test.go` (shipped pool, real engine game, `mustApply`; shape of `bottomless_well_test.go`):
  - `TestBarrenWasteData`: name, `name_vi` "Đồng Hoang", MYT 118, rare, no faction, `Spell == environment`, `Environment == EnvStats{Lock: "larger_side"}`, no effects, `text` and `text_en` as the spec, not in any shipped deck.
  - `TestBarrenWastePlayed`: cast from hand → in the env zone; with the caster ahead 2-1 the caster has no `attack:`; the opponent ahead next turn has none either.
  - `TestBarrenWasteDiesOnEqualTurnEnd`: cast at 1-1 → destroyed at that same End (`"even"`), in the graveyard.
- [ ] **Step 2: Run** `go test ./internal/effects -run BarrenWaste` — FAIL.
- [ ] **Step 3: Add** the YAML card; move the pins; `make faction-docs`; `UPDATE_GOLDEN=1 go test ./internal/cards/ -run TestAgentTextUnchanged`; the prompt line (English: while it stands, the side with more monsters has `attacks_locked`, its owner included; equal counts at any turn end destroy it; lift the lock by matching the count) + `workdir_test.go` substring check (`"Barren Waste"`, `"more monsters"`).
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` and `gofmt -l internal cmd` — PASS / empty. (The image already exists on disk, so the printing loads with art; it is committed in Task 4.)
- [ ] **Step 5: Commit**
  ```bash
  git add data/cards/myt.yaml internal/cards/cards_test.go internal/cards/numbering_test.go internal/cards/testdata/agent_text.golden.json internal/effects/barren_waste_test.go docs/factions/shared.md internal/agent/claude.md.tmpl internal/agent/workdir_test.go
  git commit -m "feat(cards): Barren Waste, MYT 118 (EFX-083, CRD-028)"
  ```

### Task 3: UI, docs, records

**Files:**
- Modify: `ui/src/types/game.ts` (`environment.lock?: "larger_side"`), `ui/src/utils/spell.ts` (`sideLockName` also reads both env zones) + `ui/src/utils/spell.test.ts`, `ui/src/utils/describeEvent.ts` (destroy `"even"`) + `ui/src/utils/describeEvent.test.ts`, `docs/HowToPlay.md` + `ui/src/components/help/HowToPlayDialog.tsx` (one line each after Forest Labyrinth, same text) + its story if it pins line counts, `docs/mechanics.md` (environment data `lock`; § Side lock: the second source; End-phase order with `envLockCheck`), `docs/ui-keys.md` if it lists `environment` fields of `/api/cards`, `docs/card-design.md` (register row → `shipped (EFX-083, MYT 118)`), `docs/factions/shared.md` (hand-written § "3. Khoá": row `cần` → `✓ shipped (MYT 118)`, replace "2 cards left · …" with "1 card · rare · environment · ✓ today: all shipped", keep the Royal Edict / Silencing Seal facts), `docs/decisions.md` (`## EFX-083` and `## CRD-028` records), `TODO.md`
- Test: the two vitest files above

- [ ] **Step 1: Failing tests:**
  - `spell.test.ts`: `sideLockName` returns "Barren Waste" when `locked.attacks_locked` and either side's `env` has `environment.lock === "larger_side"` and no continuous lock; the continuous spell still wins when both exist; undefined without `attacks_locked`.
  - `describeEvent.test.ts`: `{type: "destroy", card: barren, zone: "env", detail: "even"}` → "Barren Waste bị phá: số quái hai bên bằng nhau" (own and Claude's).
- [ ] **Step 2: Run** `cd ui && npx vitest run --project unit` — FAIL.
- [ ] **Step 3: Implement** the UI and write the docs:
  - `docs/decisions.md` `EFX-083`: what was there, owner decisions 1-6 (2026-12-09), the turn-end placement as the controller's ruling with its reason, the card, the event detail, tests.
  - `docs/decisions.md` `CRD-028`: the 30 shipped cards and their codes, Barren Waste last; the roles with no card (protect / bait the answer, and the rest of the table) **not pursued** by the owner's choice 2026-12-09.
  - `TODO.md` per the writing-todo convention in that file: `EFX-083` and `CRD-028` index rows → `done` with a one-line summary and close date; delete both entries from § Not done; update the § Done "card pool" paragraph count from `TestShippedDataLoads` (195) and the mercenary note; check no open entry still says Barren Waste is waiting.
  - TODO audit → 0 errors.
- [ ] **Step 4: Run** every gate in Global Constraints.
- [ ] **Step 5: Commit**
  ```bash
  git add ui/src/types/game.ts ui/src/utils/spell.ts ui/src/utils/spell.test.ts ui/src/utils/describeEvent.ts ui/src/utils/describeEvent.test.ts ui/src/components/help/HowToPlayDialog.tsx docs/HowToPlay.md docs/mechanics.md docs/card-design.md docs/factions/shared.md docs/decisions.md TODO.md
  # plus docs/ui-keys.md and HowToPlayDialog.stories.tsx only if changed
  git commit -m "docs: Barren Waste, close EFX-083 and CRD-028"
  ```

### Task 4: Art record and image

**Files:**
- Create: `data/cards/art/barren_waste.md` (shape of `data/cards/art/lookout_tower.md`)
- Add (untracked today, do not modify): `data/cards/images/barren_waste.webp`

- [ ] **Step 1: Write the record:**
  - Header `# Đồng Hoang (`barren_waste`, `MYT-118`)`; a paragraph: Barren Waste / Đồng Hoang, lá Phép Môi trường không phe, độ hiếm Hiếm, the Vietnamese text, one sentence of scene; "Khi vẽ lại, giữ các đặc điểm" bullets (đồng bằng nứt nẻ bạc màu nắng; hai toán quân nhỏ đứng đối diện, không bên nào tiến được; bão bụi và một cây chết đơn độc).
  - `## `barren_waste.webp``: **Bản in dùng ảnh này:** `normal`, `foil`; **Công cụ:** Gemini; **Trạng thái:** đã vẽ; **Ngày vẽ:** 2026-12-09; **Ảnh tham chiếu:** một ảnh lá MYT có sẵn (đính kèm khi tạo, để giữ phong cách); **Chuyển đổi:** `cwebp -q 88 -crop 0 0 864 1000`. Ảnh gốc 864×1152; cắt bỏ 152px phía dưới để bỏ dấu ✦ của Gemini.
  - The prompt block:
    ```
    Fantasy trading card illustration of an environment spell card: "Barren Waste", a vast cracked, sun-bleached barren plain under a pale scorching sky. Two small warbands stand facing each other across the dry earth, banners limp, weapons lowered, neither able to advance. Dust storms roll between them, and a lone dead tree stands twisted in the middle ground. Faded ochre and bone-white palette, heat haze, long hard shadows. Desolate, tense, stalemate mood. Wide landscape scene filling the whole frame. Painterly fantasy trading card illustration, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
    ```
  - **Ghi chú:** Vẽ cùng `EFX-083` / `CRD-028`. `## Đã thay` → Chưa có.
- [ ] **Step 2: Run** `go test ./internal/cards ./internal/server -race` — PASS (no "declares image" log line for `barren_waste`).
- [ ] **Step 3: Commit**
  ```bash
  git add data/cards/art/barren_waste.md data/cards/images/barren_waste.webp
  git commit -m "feat(cards): Barren Waste art (EFX-083)"
  ```
