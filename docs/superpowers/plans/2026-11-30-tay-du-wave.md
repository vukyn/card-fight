# First Tây Du wave (CRD-016) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship faction `tay_du`, 19 Tây Du cards (MYT 11–29) and 3 tokens, with scripts, pins, docs and one UI fix.

**Architecture:** Data in `data/cards/myt.yaml`, one Lua script per card copied from a shipped precedent (the spec's
table names each), no engine or Lua API change (stays v37). One UI helper draws an environment's ATK bonus when
the environment also has an effect.

**Tech Stack:** Go 1.27.4, gopher-lua, YAML, React 19 + Chakra v3 + vitest + Storybook.

**Spec:** `docs/superpowers/specs/2026-11-30-tay-du-wave-design.md` (read it first: the card table, rulings 1–7
and the builder's calls are binding).

## Global Constraints

- Work in `/Users/vuky10/vukyn/repo/pet-platform/card-fight-crd016`, branch `feat/crd-016`. Stage explicit paths, never `git add -A`. Commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Faction: id `tay_du`, label `Tây Du`, `LabelEN` `Journey West`, theme `faction.tay_du` red ochre (cà sa, `#f87171`–`#fb923c` range).
- MYT numbers 11–29 in the spec table's order; cards appended to `myt.yaml` in number order, tokens in its `tokens:` section.
- Printings: monsters `normal` + `foil`; spells, traps, environments `normal` + `foil` + `fullart`; tokens `normal` + `fullart`. `image: <id>.webp` on every printing (the files exist).
- Every card and token has `name_vi`; every `text` has a `text_en` using `data/cards/GLOSSARY.md` EN labels verbatim; a card named in a text is `{card:<id>}`.
- A body never starts with a keyword label plus ":"; effect text ≤ 200 runes.
- Golden `internal/cards/testdata/agent_text.golden.json`: regenerate only with `UPDATE_GOLDEN=1 go test ./internal/cards -run TestAgentTextUnchanged`; `git diff -U0 -- internal/cards/testdata/agent_text.golden.json | grep -c '^-[^-]'` must print `0`. Otherwise stop and report.
- No `data/limits.yaml` entry for any Tây Du card.
- Never run a smoke test that starts a match (it spends the owner's `claude` quota).
- Tests: `go test ./cmd/... ./internal/...` (never `./...`); UI `make test-web`, `make build-storybook`.

## Review Focus

1. Sa Tăng is itself the attacked monster and the only Sa Tăng: Flowing Sand River's window must not open (Task 5).
2. Jade Emperor summoned with no Erlang Shen / Nezha in hand or deck but a free slot: the private step still opens with only `skip`; with no free slot it opens nothing (Task 4).
3. Heavenly Palace or Sun Wukong with a full field: `activate:env` / `activate:field` is not legal, so no use is spent (Tasks 3, 6).
4. Peach of Immortality at full HP: not castable without Sun Wukong; castable with him, heals 0 (no `heal` event) and draws 2 (Task 3).
5. A token is the attacked monster: 72 Transformations does not fire; Guanyin is not activatable when the graveyard holds only non-Tây Du monsters (Tasks 4, 5).

---

### Task 1: Faction `tay_du`

**Files:**
- Modify: `internal/engine/types.go` (`Factions`, append `{"tay_du", "Tây Du", "Journey West"}`)
- Modify: `data/cards/GLOSSARY.md` (Factions table row `tay_du` | Tây Du | Journey West)
- Modify: `ui/src/theme/index.ts` (`faction.tay_du` with `text` + `textOnDark`, shaped like `faction.lac_hong`)
- Modify pins: `internal/cards/factions_test.go` (`TestLiveFactions`: 6 factions), `internal/server/factions_test.go`, `ui/src/fixtures/factions.ts`, `ui/src/pages/CardsPage.stories.tsx` (filter options), `internal/agent/workdir_test.go` (`TestPromptFactions` wants "Tây Du")
- Modify: `internal/cards/testdata/agent_text.golden.json` (regenerated)

**Interfaces:**
- Produces: faction id `tay_du`, usable in YAML `faction:`, `presence: {faction}`, `environment: {faction}`, Lua `grave_cards{faction=...}`.

- [ ] **Step 1:** Update the five pins above to expect `tay_du` / "Tây Du" / "Journey West".
- [ ] **Step 2:** Run `go test ./internal/cards ./internal/server ./internal/agent -run 'TestLiveFactions|TestFactionsRoute|TestPromptFactions'` — expect FAIL (6 vs 5).
- [ ] **Step 3:** Add the faction, GLOSSARY row and theme token.
- [ ] **Step 4:** Regenerate the golden; check zero removed lines (Global Constraints).
- [ ] **Step 5:** `go test ./cmd/... ./internal/...` and `make test-web` pass (`TestGlossaryMatchesGo`, `TestEveryFactionHasEnglish`, `TestFactionDocsUpToDate` included; if the last fails, run `make faction-docs` and keep the generated block in `docs/factions/tay_du.md`).
- [ ] **Step 6:** Commit `feat(cards): faction Tây Du (CRD-016)`.

### Task 2: Environment ATK line (spec ruling 1)

**Files:**
- Modify: `ui/src/utils/rulesLines.ts` (new `envBonusLine`, used in `rulesLines`)
- Modify: `ui/src/components/card/RulesText.tsx` (draw it where `equipLimitLine` is drawn)
- Test: `ui/src/utils/rulesLines.test.ts`; story `ui/src/components/card/RulesText.stories.tsx` `EnvironmentBonusWithEffect`

**Interfaces:**
- Produces: `export function envBonusLine(card: Card, factions: Faction[] | undefined): string | undefined` — returns `+${card.environment.atk} ATK cho quái Phe ${factionLabel(faction, factions)}.` (or `+N ATK cho mọi quái.` without faction) only when `card.spell === "environment"`, `card.environment?.atk` and `hasEffectBody(card)`; undefined otherwise. Vietnamese literal like `equipLimitLine` (UI sentence localization is `WEB-026`).

- [ ] **Step 1:** vitest cases: an environment `{atk: 1, faction: "tay_du"}` with a `per_turn` effect → `rulesLines` contains `+1 ATK cho quái Phe Tây Du.` before the `Mỗi lượt:` line; a passive environment (no effect) → unchanged lines, no extra line; an environment with effect and no `atk` (Goblin Village shape) → no line.
- [ ] **Step 2:** `cd ui && npx vitest run src/utils/rulesLines.test.ts` — FAIL.
- [ ] **Step 3:** Implement `envBonusLine`, push it after the equip limit in `rulesLines`; render it in `RulesText` in the same place; update the `hasEffectBody` comment (lines 84–85) that says the bonus must sit in the body.
- [ ] **Step 4:** Add the story (fixture card shaped like Heavenly Palace); `make test-web` and `make build-storybook` pass.
- [ ] **Step 5:** Commit `fix(ui): show an environment's ATK bonus beside its effect (CRD-016)`.

### Task 3: Plain cards and tokens (no decision)

Cards: `sun_wukong` (11), `zhu_bajie` (12), `sha_wujing` (13), `erlang_shen` (16), `nezha` (17), `heavenly_soldier` (20), `five_elements_mountain` (21), `peach_of_immortality` (22), `red_boy` (26), `minor_demon` (28); tokens `monkey_clone_token`, `celestial_hound_token`.

Numbers 14, 15, 18, 19, 23–25, 27, 29 come in Tasks 4–6; append in number order per task (gaps in the file are fine until then; if a loader or pin demands contiguous numbers, add Tasks 3–6's YAML together in this task and their scripts in theirs — report it).

**Files:**
- Modify: `data/cards/myt.yaml`
- Create: `data/cards/effects/{sun_wukong,zhu_bajie,sha_wujing,erlang_shen,nezha,five_elements_mountain,peach_of_immortality,red_boy,minor_demon}.lua`
- Create: `internal/cards/tay_du_test.go` (`TestTayDuWaveData`, shaped like `TestLacHongWaveData` in `internal/cards/lac_hong_test.go`)
- Modify: `internal/cards/cards_test.go` (`TestShippedDataLoads` count, `TestShippedCardPrices`, `TestShippedUndyingRecall`), `internal/cards/factions_test.go` (`TestFactionLoaded`)
- Create: `internal/effects/tay_du_test.go`
- Modify: golden (regenerated)

**Interfaces:**
- Produces: token ids `monkey_clone_token` (2/1), `celestial_hound_token` (2/1); card ids above; `internal/cards/tay_du_test.go` with a `tayDuWave` table later tasks extend.

- [ ] **Step 1: Data pins.** `TestTayDuWaveData` rows (no, rarity, atk/def, type, faction `tay_du`, printings, token list) for this task's cards; `TestShippedCardPrices`: `sacrificeOne` += `zhu_bajie`, `erlang_shen`; `sacrificeTwo` += `sun_wukong`; `priced` += `heavenly_soldier` (presence faction `tay_du`); `TestShippedUndyingRecall` += `sun_wukong: 2`; `TestFactionLoaded` += each card; `TestShippedDataLoads` count += 10. Also assert `sun_wukong` and `nezha` have `flying: true`.
- [ ] **Step 2: Effect tests** in `internal/effects/tay_du_test.go` through `loadReal` + `newGame` (`effects_test.go:461,775`) and `answerPlace` (`place_helpers_test.go:14`):
  - `TestTayDuTextMatchesData`: each card's triggers and text as the spec table (pattern `TestDefCardsTextMatchesData`).
  - `TestSunWukongPlacesMonkeyClone` (activate → place step → token on field) and `TestSunWukongFullFieldNotActivatable` (Review Focus 3).
  - `TestZhuBajieHealsOnlyWhenItDidNotAttack` (pattern `TestMaiAnTiemDrawsOnlyWhenItDidNotAttack`).
  - `TestShaWujingDrawsWhenDestroyed`, `TestMinorDemonDrawsOnGraveyard` (destroy and End-phase discard), `TestRedBoyKillDamage` (2 damage on kill; none on direct attack).
  - `TestErlangShenHoundOnNormalSummon` (token placed; none when placed by an effect) and `TestErlangShenAttackLowersDEF` (target −3 DEF that battle, floor 0).
  - `TestNezhaExtraAttackCostsTwoHP` (gate HP > 2).
  - `TestFiveElementsMountainLocks` (pattern `TestBindingRootsInGame`).
  - `TestPeachHealsWithoutWukong`, `TestPeachDrawsWithWukong`, `TestPeachGate` (Review Focus 4: full HP + no Wukong → `cast` not legal; full HP + Wukong → legal, no `heal` event, 2 drawn).
- [ ] **Step 3:** Run `go test ./internal/cards ./internal/effects` — FAIL.
- [ ] **Step 4:** Add YAML (spec table wording; `text_en` with GLOSSARY labels) and the scripts, each from the precedent named in the spec table. `five_elements_mountain.lua` is `binding_roots.lua`'s body. Sun Wukong `can_activate` = `#ctx.own_field() < ctx.max_field()`; `on_activate` = `ctx.summon_token(ctx.owner, {id = "monkey_clone_token"})`. Peach `can_cast` = `ctx.owner_hp() < ctx.max_hp()` or an own unit with `id == "sun_wukong"`.
- [ ] **Step 5:** Regenerate the golden (zero removed lines); `go test ./cmd/... ./internal/...` passes.
- [ ] **Step 6:** Commit `feat(cards): Tây Du plain cards and tokens (CRD-016)`.

### Task 4: Decision cards

Cards: `jade_emperor` (15), `taishang_laojun` (18), `guanyin` (19), `white_bone_demon` (27).

**Files:**
- Modify: `data/cards/myt.yaml`; Create: `data/cards/effects/{jade_emperor,taishang_laojun,guanyin,white_bone_demon}.lua`
- Modify: `internal/cards/tay_du_test.go`, `cards_test.go` (`sacrificeOne` += `guanyin`; `sacrificeTwo` += `jade_emperor`; count += 4), `factions_test.go`
- Modify: `internal/effects/tay_du_test.go`; Create: `internal/mcpserver/tay_du_test.go`
- Modify: golden

**Interfaces:**
- Consumes: Task 3's `erlang_shen`, `nezha`, `tayDuWave` table.

- [ ] **Step 1: Tests.**
  - `TestJadeEmperorSummonsFromHandOrDeck`: options `hand:erlang_shen` / `deck:nezha` style ids (choose the id scheme from `dragon_matriarch.lua`), `skip`; the pick places it by Triệu hồi ĐB (engine slot step); Erlang Shen placed this way places **no** hound (spec ruling 4).
  - `TestJadeEmperorNoTargetOnlySkip` and `TestJadeEmperorNoSlotNoStep` (Review Focus 2).
  - `TestTaishangLaojunSacrificesAndDraws2` (a token counts; the sacrificed Minor Demon's Xuống mộ also draws), `TestTaishangLaojunAloneNotActivatable`.
  - `TestGuanyinRevivesTayDu` (public pick, no `skip`), `TestGuanyinGateNeedsTayDuInGrave` (Review Focus 5: only a non-Tây Du monster in grave → not activatable; full field → not activatable).
  - `TestWhiteBoneDemonSummonsCopyFromDeck`, `TestWhiteBoneDemonNoCopyOnlySkip` (patterns `TestWolfPup*`).
  - MCP: `TestJadeEmperorPrivateStepNoLeak`, `TestWhiteBoneDemonPrivateStepNoLeak` (pattern `TestDragonMatriarchPrivateStepNoLeak`, `internal/mcpserver/ready_faction_test.go:113`).
- [ ] **Step 2:** Run — FAIL.
- [ ] **Step 3:** YAML + scripts (precedents per spec table; Guanyin options one per distinct id from `ctx.grave_cards{faction = "tay_du"}` minus `no_special_summon`, label = name).
- [ ] **Step 4:** Golden (zero removed); full Go suite passes.
- [ ] **Step 5:** Commit `feat(cards): Tây Du decision cards (CRD-016)`.

### Task 5: Traps

Cards: `flowing_sand_river` (14), `heavens_net` (24), `seventy_two_transformations` (25).

**Files:** `data/cards/myt.yaml`; Create `data/cards/effects/{flowing_sand_river,heavens_net,seventy_two_transformations}.lua`; Modify `internal/cards/tay_du_test.go`, `cards_test.go` (count += 3), `factions_test.go`, `internal/effects/tay_du_test.go`, golden.

- [ ] **Step 1: Tests.**
  - `TestFlowingSandRiverRedirectsToShaWujing` (monster target → Sa Tăng; a direct attack → battle with Sa Tăng), `TestFlowingSandRiverTwoShaWujingPick` (public `slot:<n>` pick), `TestFlowingSandRiverNotWhenShaIsTarget` (Review Focus 1), `TestFlowingSandRiverNoShaNoWindow`.
  - `TestHeavensNetCancelsDirectOnly` (direct attack, Bay direct attack included → `attack_cancel`, attacker stance unchanged; a monster target → no window).
  - `TestSeventyTwoCancelsForTayDu` (Tây Du target → cancel; non-Tây Du target, token target, direct attack → no window; Review Focus 5).
- [ ] **Step 2:** Run — FAIL.
- [ ] **Step 3:** YAML + scripts (spec ruling 2 and builder's calls).
- [ ] **Step 4:** Golden (zero removed); full Go suite passes.
- [ ] **Step 5:** Commit `feat(cards): Tây Du traps (CRD-016)`.

### Task 6: Environments

Cards: `heavenly_palace` (23) with token `heavenly_guard_token` (1/2), `flower_fruit_mountain` (29).

**Files:** `data/cards/myt.yaml`; Create `data/cards/effects/{heavenly_palace,flower_fruit_mountain}.lua`; Modify `internal/cards/tay_du_test.go`, `cards_test.go` (count += 2; total 92), `factions_test.go`, `internal/effects/tay_du_test.go`, golden.

- [ ] **Step 1: Tests.**
  - `TestHeavenlyPalaceAuraAndToken`: +1 ATK to own and opponent Tây Du monsters (not tokens); `activate:env` → engine slot/stance steps → `heavenly_guard_token` placed (first environment that places a token); token printing follows the environment printing (`fullart` → `fullart`).
  - `TestHeavenlyPalaceFullFieldNotActivatable` (Review Focus 3).
  - `TestFlowerFruitMountainHeals2` and its gate at full HP.
  - `TestShippedDataLoads` reads 92.
- [ ] **Step 2:** Run — FAIL.
- [ ] **Step 3:** YAML (`environment: {atk: 1, faction: tay_du}` + one `per_turn` effect + `text`) and scripts.
- [ ] **Step 4:** Golden (zero removed); `go test ./cmd/... ./internal/... -race` passes.
- [ ] **Step 5:** Commit `feat(cards): Tây Du environments (CRD-016)`.

### Task 7: Agent prompt

**Files:** `internal/agent/claude.md.tmpl`; Test `internal/agent/workdir_test.go` (`TestPromptTayDu`).

- [ ] **Step 1:** `TestPromptTayDu` asserts the prompt names Jade Emperor's private step (answered by the agent, may skip), Flowing Sand River's redirect pick, Guanyin's graveyard pick, and that a Bay card besides Celestial Dragonkin exists (no "only Bay card" wording left).
- [ ] **Step 2:** Run — FAIL. **Step 3:** Add the lines near the EFX-059 lines (`claude.md.tmpl:175-178`). **Step 4:** `go test ./internal/agent` passes. **Step 5:** Commit `feat(agent): prompt lines for the Tây Du wave (CRD-016)`.

### Task 8: Docs and bookkeeping

**Files:** `docs/factions/tay_du.md` (`make faction-docs`; delete the 19 shipped rows from the planned table, keep Bạch Long Mã and the unbuilt parts of Taishang Laojun / Heaven's Net / 72 Transformations as planned rows naming their EFX), `docs/factions/README.md` (Tây Du index row: in `engine.Factions`, wave 1 shipped), `docs/card-design.md` (register rows planned → shipped), `CLAUDE.md` (faction list adds `tay_du` Tây Du; "Celestial Dragonkin is the only Bay card" → names Sun Wukong and Nezha; MYT count), `TODO.md` (writing-todo skill: close `CRD-016` with a one-line summary; `CRD-013` counts; Bạch Long Mã noted under `EFX-056`), `docs/decisions.md` (`CRD-016` record: rulings 1–7, builder's calls), the 22 `data/cards/art/<id>.md` headers (`MYT`, số chưa gán → `MYT-0NN`; tokens unchanged).

- [ ] **Step 1:** Edit as listed; `make faction-docs`.
- [ ] **Step 2:** `go test ./cmd/... ./internal/... -race`, `make test-web`, `make build-storybook` pass; TODO audit (`writing-todo` skill's `todo.py audit TODO.md`) reports 0 errors.
- [ ] **Step 3:** Commit `docs: close CRD-016 (Tây Du wave 1)`.
