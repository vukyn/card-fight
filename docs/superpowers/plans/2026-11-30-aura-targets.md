# Aura targets (`EFX-056`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Targeted Trên sân grants (ATK / Bất tử), a token filter for `count_own_field`, an equip name bonus, and six MYT cards that use them (Lua API v40).

**Architecture:** `on_field` returns an optional `grants` list; Go matches each grant's target (`AuraTarget`) against the other own units in `atkAura` and `effectiveUndying`, so there is still one Lua call per aura source. The equip bonus is card data read in `spellBonus`.

**Tech Stack:** Go 1.27.4, gopher-lua, YAML card data.

**Spec:** `docs/superpowers/specs/2026-11-30-aura-targets-design.md`

## Global Constraints

- Go tests: `go test ./cmd/... ./internal/... -race` (never `./...`).
- Grants: 1..4 entries; `to` exactly one of `faction` / `token = true` / `names` (1..6 names, each 1-40 chars) / `name`; `atk` 1..`engine.MaxATK`, `undying` 1..`engine.MaxUndying`; at least one of them; no other key. Invalid anything = whole `on_field` result counts 0 (logged, rate-limited).
- A grant never applies to its own source; grants from all sources add up; ATK clamp 0..99 and Bất tử cap 9 unchanged.
- `{self}` alone or `{others}` alone (no `grants`) stays invalid; with `grants`, missing `self` / `others` = 0.
- `count_own_field`: exactly one of `name` / `contains` / `faction` / `token` (`token` must be `true`).
- Equip `bonus: { name, atk }`: both required, `atk` 1..9, `name` 1-40 chars; equip still needs its base grant.
- `on_field` stays read-only and never reads hidden info.
- Lua API version comment becomes v40 (`internal/effects/sandbox.go` header comment, CLAUDE.md, TECHNICAL_OVERVIEW).
- Cards MYT 30-35 exactly as the spec's table; monsters `normal` + `foil` (Bull Demon King, legendary: `normal` + `foil` + `fullart`), the equip `normal` + `foil` + `fullart`; no art files, no limits entry.
- Every legendary card has a `fullart` printing (owner 2026-11-30), same image as its `normal`.
- Commit trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`; stage explicit paths only; never commit `agent/lessons.md` or `.superpowers/`.

## Review Focus

1. A grant source that is a **token** (tokens never give an aura today): grants from a token must give nothing — pinned in Task 1 (`TestGrantFromTokenIgnored`).
2. Opponent's units must never receive a grant — Task 1 (`TestGrantOwnSideOnly`).
3. `names` matching a token by name (a grant `names = {"Lac Viet Child"}` reaches that token), while `faction` never matches a token — Task 1 (`TestGrantTargets`).
4. View and battle agreeing on ATK and Bất tử with grants (view `atk_aura` / `undying_bonus` == what battle uses) — Task 1 (`TestGrantViewMatchesBattle`).
5. A `grants` entry with `atk = 0` or a non-integer, an empty `grants = {}`, or 5 entries must count 0, not partially apply — Task 2 (`TestFieldGrantsInvalid`).

---

### Task 1: Engine grants

**Files:**
- Modify: `internal/engine/effects.go` (`FieldBonus`, `atkAura`), `internal/engine/field_spells.go` (`effectiveUndying`), `internal/engine/types.go` (new types beside `Presence`)
- Test: `internal/engine/aura_grants_test.go` (new; reuse `aura_test.go`'s fake pattern and `auraGame`)

**Interfaces:**
- Produces:
  - `type AuraTarget struct { Presence; Token bool; Names []string }` and `func (t AuraTarget) Matches(c Card) bool` — `Token`: `c.Token`; `Names`: `c.Name` equals any (tokens included); otherwise `Presence.Matches` (`Name` exact, `Faction`).
  - `type AuraGrant struct { To AuraTarget; ATK, Undying int }`
  - `FieldBonus` gains `Grants []AuraGrant`.
  - `func (g *Game) grantsFor(p PlayerID, slot int) (atk, undying int)` — sum over other aura sources on p's field.

- [ ] **Step 1: Write failing tests** in `aura_grants_test.go` with a fake whose `OnField` returns a configured `FieldBonus`:
  - `TestGrantTargets`: grant `{Faction: "tay_du"}` +2 reaches a Tây Du unit, not a no-faction unit, not a token; `{Token: true}` +1 reaches only tokens; `{Names: ["Sun Wukong","Lac Viet Child"]}` +2 reaches a "Sun Wukong" unit and a token named "Lac Viet Child"; source itself gets nothing from its own grant even when it matches.
  - `TestGrantsAddUp`: two sources each +2 to the same target → +4; plus `others` +1 → +5.
  - `TestGrantATKClamp`: target ATK 95 + grant 9 → effective 99.
  - `TestGrantUndyingInBattle`: grant `undying 1` to a target with printed 0: attacked and losing, it survives once (`protect` event), destroyed on the second battle that turn.
  - `TestGrantStopsWhenSourceLeaves`: remove source; target ATK and `effectiveUndying` drop; `UndyingUsed` kept.
  - `TestGrantFromTokenIgnored`, `TestGrantOwnSideOnly`, `TestGrantViewMatchesBattle` (view `atk + atk_bonus + atk_aura` == `effectiveATK`; `undying + undying_bonus` == `effectiveUndying`).
- [ ] **Step 2: Run** `go test ./internal/engine/ -run 'Grant' -race` → FAIL (undefined `AuraGrant`).
- [ ] **Step 3: Implement** the types, `grantsFor`, and call it from `atkAura` (inside the existing per-source loop, before the clamp) and `effectiveUndying` (before the cap). `fieldBonus` already skips tokens and no-effect units.
- [ ] **Step 4: Run** `go test ./internal/engine/ -race` → PASS (all old aura tests unchanged).
- [ ] **Step 5: Commit** `feat(engine): targeted Trên sân grants (EFX-056)`.

### Task 2: Lua `grants` and `count_own_field{token}`

**Files:**
- Modify: `internal/effects/sandbox.go` (`fieldResult`, `filterArg` caller for `count_own_field`, API header comment → v40), `internal/effects/effects.go` (`OnField` doc comment)
- Test: `internal/effects/aura_grants_test.go` (new)

**Interfaces:**
- Consumes: `engine.AuraGrant`, `engine.AuraTarget` (Task 1).
- Produces: `EffectAPI.CountOwnTokens() int` (`internal/engine/effects.go`): the owner's tokens on the field, either stance. `engine.Presence` stays unchanged (costs share it).

- [ ] **Step 1: Failing tests:**
  - `TestFieldGrantsParsed`: script returns the spec's example table → `FieldBonus{Grants: [...]}` exactly (names order kept, `self` 0).
  - `TestFieldGrantsInvalid` (table-driven, each → zero `FieldBonus` + one log line): `grants = {}`; 5 entries; entry missing `to`; `to` with two keys; `to = {token = false}`; `names = {}`; 7 names; a 41-char name; unknown faction; `atk = 0`; `atk = 1.5`; `undying = 10`; entry with neither `atk` nor `undying`; unknown entry key; unknown top-level key beside `grants`; `{ self = 1 }` alone; `{ others = 1 }` alone.
  - `TestFieldOldShapesUnchanged`: integer and `{self, others}` still parse.
  - `TestCountOwnFieldToken`: 2 own tokens + 1 monster → 2; `{token = true, faction = "x"}` errors; `{token = 1}` errors.
- [ ] **Step 2: Run** `go test ./internal/effects/ -run 'FieldGrants|FieldOld|CountOwnFieldToken' -race` → FAIL.
- [ ] **Step 3: Implement** `fieldResult` branch on `grants` (validate fully, else return the error); `count_own_field` accepts `token` as the fourth exclusive key → `api.CountOwnTokens()`; add `CountOwnTokens` to `EffectAPI` + `effectAPI` (tokens on owner's field, either stance) and to every test fake that implements `EffectAPI` (compile will list them).
- [ ] **Step 4: Run** `go test ./internal/... -race` → PASS.
- [ ] **Step 5: Commit** `feat(effects): on_field grants and token count, Lua API v40 (EFX-056)`.

### Task 3: Equip name bonus

**Files:**
- Modify: `internal/engine/types.go` (`EquipStats.Bonus *EquipBonus`, `type EquipBonus struct { Name string; ATK int }` with json `bonus,omitempty` / `name` / `atk`), `internal/engine/field_spells.go` (`spellBonus`), `internal/cards/cards.go` (equip YAML parse + validation near line 795)
- Test: `internal/cards/equip_bonus_test.go`, `internal/engine/equip_bonus_test.go` (new)

- [ ] **Step 1: Failing tests:**
  - cards `TestEquipBonusLoaded`: `bonus: {name: "Sun Wukong", atk: 2}` with `atk: 2` loads; errors for `atk: 0`, `atk: 10`, missing `name`, missing `atk`, 41-char name, `bonus` alone with no base grant (message mentions the base grant rule).
  - engine `TestEquipBonusByName`: equip atk 2 + bonus Sun Wukong 2 → "Sun Wukong" unit +4, "Zhu Bajie" unit +2; view `atk_aura` matches battle.
- [ ] **Step 2: Run** both → FAIL.
- [ ] **Step 3: Implement.** `/api/cards` serves `equip` already: confirm `bonus` reaches JSON (`TestAPICardsEquipData` stays green).
- [ ] **Step 4: Run** `go test ./internal/... -race` → PASS.
- [ ] **Step 5: Commit** `feat(cards): equip name bonus (EFX-056)`.

### Task 4: Six cards

**Files:**
- Modify: `data/cards/myt.yaml` (MYT 30-35), `internal/cards/cards_test.go:76` (94 → 100, comment `+ MYT 35 (… EFX-056)`), `internal/cards/tay_du_test.go` (add rows 30-33), the Lạc Hồng pin file if one lists MYT ids (grep `saint_giong` in `internal/cards/*_test.go`), `internal/cards/testdata/agent_text.golden.json` (regenerate `UPDATE_GOLDEN=1`, owner-approved for this item; diff only the six cards), `docs/factions/*.md` (`make faction-docs`)
- Create: `data/cards/effects/{tang_sanzang,bull_demon_king,lac_lord,bo_chinh}.lua`
- Test: `internal/effects/aura_cards_test.go`, `internal/mcpserver/aura_cards_test.go` (new)

Card data, scripts and texts: the spec's table, verbatim. Effect text strings (`effects.list[].text`, Vietnamese body only):
- Tang Sanzang `on_field`: "Tôn Ngộ Không, Trư Bát Giới, Sa Tăng của bạn +2 ATK."
- Bull Demon King `kill`: "+1 ATK."; `on_field`: "Thiết Phiến Công Chúa và Hồng Hài Nhi của bạn +2 ATK."
- Lac Lord `on_field`: "+1 ATK cho mỗi token trên sân của bạn."
- Bo Chinh `on_field`: "Token của bạn +1 ATK."
- Ruyi `text:` "Chỉ gắn cho quái Phe Tây Du: +2 ATK; gắn cho Tôn Ngộ Không thì +4 ATK."
- English twins (`loc` / `GLOSSARY.md` conventions as the wave used; follow `internal/cards/english_test.go` failures).

- [ ] **Step 1: Failing tests** (`aura_cards_test.go`, shipped pool + real scripts):
  - `TestAuraCardsTextMatchesData`.
  - `TestTangSanzangBuffsDisciples`: Sun Wukong +2, Zhu Bajie +2, Sha Wujing +2, Heavenly Soldier +0, Tang itself +0.
  - `TestWhiteDragonHorseNeedsTangSanzang`: `summon:*` of the horse absent from `LegalActions` without Tang on the field, present with it.
  - `TestBullDemonKingAuraAndKill`: Red Boy +2; after a kill its own `atk_bonus` 1.
  - `TestRuyiOnSunWukong`: +4 on Sun Wukong, +2 on another Tây Du, not castable on a non-Tây Du unit.
  - `TestLacLordCountsTokens`: 0 tokens → 2 ATK; 2 tokens → 4.
  - `TestBoChinhBuffsTokens`: token +1, own monster +0, Bo Chinh +0.
  - mcpserver `TestAuraGrantInAgentView`: agent view shows Sun Wukong `atk_aura` 2 with Tang on the field.
- [ ] **Step 2: Run** → FAIL (unknown card ids).
- [ ] **Step 3: Add data + scripts**, regenerate golden + faction docs.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` → PASS.
- [ ] **Step 5: Commit** `feat(cards): Tang Sanzang, White Dragon Horse, Bull Demon King, Ruyi, Lac Lord, Bo Chinh (EFX-056)`.

### Task 5: Agent prompt and docs

**Files:**
- Modify: `internal/agent/claude.md.tmpl` (one paragraph near line 135 on `atk_aura` / `undying_bonus` now including targeted grants and the equip name bonus), the agent prompt test file (add `TestPromptAuraGrants` asserting the paragraph names Tang Sanzang and Ruyi), `CLAUDE.md` (API bullet `on_field` + `count_own_field` + equip `bonus`, header "v40"), `docs/TECHNICAL_OVERVIEW.md` (one bullet), `docs/card-design.md` register, `TODO.md` (`EFX-056` → done and moved out of Not done; `CRD-010` 10→12 shipped, `CRD-013` 19→23 shipped and Bạch Long Mã note dropped; `EFX-057`/other mentions untouched), `docs/decisions.md` (`## \`EFX-056\`` record: spec link, builder calls from the spec, test names).
- [ ] **Step 1: Failing test** `TestPromptAuraGrants` → FAIL.
- [ ] **Step 2: Edit the template and docs.**
- [ ] **Step 3: Run** `go test ./cmd/... ./internal/... -race` and `python3 <writing-todo>/todo.py audit TODO.md` → PASS / no errors.
- [ ] **Step 4: Commit** `docs: EFX-056 aura targets shipped`.

### Task 6: Fullart for every legendary

Owner request 2026-11-30: "bổ sung thêm fullart cho các lá huyền thoại đã có và sắp làm".

**Files:**
- Modify: `data/cards/basic.yaml` (`sylvan_sovereign`), `data/cards/myt.yaml` (`saint_giong`, `sun_wukong`, `jade_emperor`): add `- style: fullart` with the same `image:` as `normal`, placed after `foil` (before `manga` if any), as `knight_commander` does. `docs/card-design.md` checklist: one line "a legendary always has a `fullart` printing". Any pin that lists these cards' printings (`internal/cards/tay_du_test.go` row printings for `sun_wukong` / `jade_emperor`, other tests the suite names), `docs/factions/*.md` via `make faction-docs` if the generated block changes.
- Test: `internal/cards/legendary_fullart_test.go` (new)

- [ ] **Step 1: Failing test** `TestLegendaryHasFullart`: load the shipped pool (`data/cards`); every card with rarity `legendary` has a printing with style `fullart`; the failure message lists the ids missing it.
- [ ] **Step 2: Run** `go test ./internal/cards/ -run TestLegendaryHasFullart -race` → FAIL listing `sylvan_sovereign`, `saint_giong`, `sun_wukong`, `jade_emperor` (and `bull_demon_king` if Task 4 shipped it without fullart).
- [ ] **Step 3: Add the printings and the checklist line.**
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` → PASS.
- [ ] **Step 5: Commit** `feat(cards): fullart printing for every legendary`.
