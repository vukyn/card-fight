# Trap cards, first cut (`RUL-012`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Set Lá Bẫy face down, open a private response window when the opponent declares an attack, ship Ancient Oath.

**Architecture:** A trap is a card `type: trap` in a Phép/Bẫy zone (`SpellSlot.FaceDown`, `SetTurn`). `Apply` of an attack first lists firable traps; if any, it stores a `pendingAttack`, emits `declare` and sets a private engine-built `Decision` (`Window: "trap"`); `answer` runs the trap through the optional `engine.TrapEffects` and resumes the attack with `AttackMod.AttackerATK`. `internal/match` arms a 45 s auto-skip for the human's window.

**Tech Stack:** Go 1.27 engine + gopher-lua effects, `internal/match` timers, React 19 + Chakra v3 UI, Storybook.

**Spec:** `docs/superpowers/specs/2026-11-27-trap-cards-design.md`

## Global Constraints

- Card YAML: `type: trap`, exactly one effect, trigger `attacked`; keyword `attacked` label "Khi bị tấn công", defined only in `internal/cards/keywords.go`.
- Action id `set:<hand>` (type `set`), lowest free zone; option ids `trap:<zone>` and `skip`, `skip` label "Bỏ qua".
- Events: `set` {player, card, zone}, `declare` {player, card, slot, target, target slot or detail `direct`}, `trap` {player, card, zone}; `attack` gains `attacker_mod` (omitted when 0).
- `Decision.Window` JSON `window` (omitted when empty), value `"trap"`; decision card = blank trap card `{type: "trap"}`.
- A face-down card's id/name never reaches the other seat: views, `ViewEvents`, decision, MCP, `ctx.spell_cards()` (blank for both sides there).
- A trap never fires in its set turn (`SetTurn != turn`).
- `on_trigger` returns `{attacker_atk = n}`, n in -9..0 (`MinAttackMod`); floor 0; that battle only; direct attacks too.
- Human trap window timeout 45 s (`TrapWindowTimeout`), seat 0 only, through `Apply`, reason `timeout`; WS `decision_deadline` unix ms.
- Lua API comment bumps to v17; never open new libraries.
- Ancient Oath: id `ancient_oath`, no 34, rare, faction `dragon`, name `Ancient Oath`, name_vi `Lời Thề Cổ Xưa`, text `Nếu mục tiêu là quái Phe Rồng của bạn, quái tấn công −3 ATK trong trận đó.`, printings `normal`, `foil` with `image: ancient_oath.webp`.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd`, `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`, `make build`. (`eslint` has one known failure on main at `ui/src/components/card/CardArt.tsx:20`; anything else is new.)
- Comments generic; no secrets; never commit `.superpowers/` or `agent/lessons.md`; stage explicit paths.

## Review Focus

1. A face-down trap of the human leaking to the agent through any MCP tool result (view.spells, new_events `set`, the window decision card or label, Gust's options built from `spell_cards`). Test in Task 5.
2. The window opening in the set turn, or after game over, or for a trap whose `can_trigger` errors. Tests in Task 3 / 4.
3. The auto-skip firing on a later window or after the human answered (stale timer). Test in Task 6.
4. An attack resumed twice or with `ExtraAttacks` decremented twice (window answered, then resume). Test in Task 3.
5. The UI opening the trap dialog before the agent's attack replay has shown the `declare` (replay queue). Story in Task 7.

---

### Task 1: Trap card type in the loader and the engine types

**Files:**
- Modify: `internal/engine/types.go` (consts, `Card` helpers), every `IsSpell()` call site that means "not a monster" (grep), `internal/cards/cards.go` (`checkCardKind`, trigger rules), `internal/cards/keywords.go`, `ui/src/theme/index.ts` (token `keyword.attacked` + `.text` / `.textOnDark`, trap tone)
- Test: `internal/cards/cards_test.go`, `internal/cards/keywords_test.go`, `internal/engine/` (summon/presence skip test)

**Interfaces:**
- Produces: `engine.CardTypeTrap = "trap"`, `engine.TriggerAttacked`/`cards.TriggerAttacked = "attacked"`, `(Card) IsTrap() bool`, `(Card) IsMonster() bool` (Type `""` or `"monster"`).

- [ ] **Step 1: Failing tests**
  - `TestTrapLoaded`: a fixture `type: trap` with `effects: {script, list: [{trigger: attacked, text}]}` loads; `IsTrap()` true, `IsMonster()` false.
  - `TestTrapValidated` table: trap with ATK, with `spell:`, with no effects, with trigger `cast`, with two effects, a token `type: trap`, a monster with trigger `attacked`, a spell with trigger `attacked` → each a load error naming the card.
  - `TestTrapNeverSummoned` (engine): a trap in hand yields no `summon:*`, does not satisfy Hiện diện / `count_own_field` / `hand_cards{faction}` / `has_card` / `summon_card` (mirror `TestSpellNeverSummoned`).
  - `keywords_test`: `attacked` live, label "Khi bị tấn công", colour `keyword.attacked`; eighteen live keywords.
- [ ] **Step 2: Run, see them fail** — `go test ./internal/cards/ ./internal/engine/ -run 'Trap|Keyword' -race`.
- [ ] **Step 3: Implement** — accept `type: trap` in `checkCardKind` reusing the spell's monster-key rejection; trap needs a script and exactly `[attacked]`; `attacked` only on traps. Replace "not a monster" uses of `IsSpell()` with `!IsMonster()` (keep `IsSpell()` where it means castable). Keyword explain: a trap set face down fires when the opponent attacks you; one trap per attack; not in the turn it was set.
- [ ] **Step 4: Run, pass**; `gofmt -l internal cmd` empty.
- [ ] **Step 5: Commit** `feat(cards): trap card type and the attacked trigger (RUL-012)`.

### Task 2: Set action and hidden face-down zones

**Files:**
- Modify: `internal/engine/types.go` (`SpellSlot.FaceDown bool json:"face_down,omitempty"`, `SetTurn int json:"-"`, `ActSet`, `EvSet`), `internal/engine/actions.go` (`mainActions`, `Apply`), new `internal/engine/trap.go`, `internal/engine/view.go` (`side`, `ViewEvents`, `stripSide`), `internal/engine/effects.go` (`SpellRef.FaceDown`, `SpellCards`)
- Test: new `internal/engine/trap_test.go`

**Interfaces:**
- Consumes: Task 1 helpers.
- Produces: `func (g *Game) setActions(p PlayerID) []Action`, `func (g *Game) setTrap(p PlayerID, handIdx int)`, `blankTrap() Card` (returns `Card{Type: CardTypeTrap}`), `SpellRef{Player, Zone, ID, Name, FaceDown}`.

- [ ] **Step 1: Failing tests** in `trap_test.go`
  - `TestSetLegalOnlyInMain`: `set:<h>` listed in Main 1 / Main 2 of the owner for a trap in hand, not in Battle/End, not for the opponent, not while a decision is open, not with all `SpellSlots` zones full, never for a spell or monster.
  - `TestSetTakesLowestFreeZone`: zones 0 and 2 filled → set lands in 1; event `set` {player, card, zone "1"}; `SetTurn == turn`; hand shrinks.
  - `TestFaceDownHiddenFromOpponent`: owner's `View` zone has the card + `face_down`; the opponent's has `Card{Type:"trap"}` with empty ID/Name/Printing + `face_down`; the opponent's `ViewEvents` copy of `set` has the blank card, the owner's the real one.
  - `TestSpellCardsBlankFaceDown`: `SpellCards()` gives `ID ""`, `Name ""`, `FaceDown true` for a face-down trap on either side; spells unchanged.
  - `TestDestroyFaceDownRevealsInDestroyEvent`: `DestroySpell` on a face-down zone emits `destroy` with the real card and moves it to the graveyard.
  - `TestTrapUntouchedByLeaveField`: a monster leaving does not move a set trap (`EquipTo: -1`).
- [ ] **Step 2: Run, fail** — `go test ./internal/engine/ -run 'Set|FaceDown|SpellCardsBlank|TrapUntouched' -race`.
- [ ] **Step 3: Implement** as specified; `set` events go through `ViewEvents` blanking for the non-owner.
- [ ] **Step 4: Run all engine tests, pass.**
- [ ] **Step 5: Commit** `feat(engine): set a trap face down, hidden from the opponent (RUL-012)`.

### Task 3: The response window and the attacker mod

**Files:**
- Modify: `internal/engine/trap.go`, `internal/engine/battle.go` (`resolveAttack`: attacker mod at the direct-damage line and the battle `diff` line; `attack` event `AttackerMod`), `internal/engine/actions.go` (attack case, `Apply` tail), `internal/engine/decision.go` (`answer` branch, `viewDecision`), `internal/engine/effects.go` (`AttackMod.AttackerATK`, `TrapEffects`, `AttackInfo`, hook kinds `hookTrap`, `hookTrapGate`), `internal/engine/types.go` (`Decision.Window`, `Event.AttackerMod int json:"attacker_mod,omitempty"`, `EvDeclare`, `EvTrap`)
- Test: `internal/engine/trap_test.go` with a `trapFake` implementing `Effects` + `TrapEffects`

**Interfaces:**
- Produces:
  ```go
  type AttackSide struct { Slot int; ID, Name, Faction string; ATK int }
  type AttackInfo struct { Attacker AttackSide; Target *AttackSide }
  type TrapEffects interface {
      CanTrigger(api EffectAPI, owner PlayerID, card Card, ev AttackInfo) bool
      OnTrigger(api EffectAPI, owner PlayerID, card Card, ev AttackInfo) AttackMod
  }
  ```
  `pendingAttack{player PlayerID; ai, ti int; direct bool; atk, def *Unit; info AttackInfo}`; `func (g *Game) firableTraps(defender PlayerID, info AttackInfo) []int` (zones, ascending); `func (g *Game) answerTrap(id string)`.

- [ ] **Step 1: Failing tests**
  - `TestTrapWindowOpensOnAttack`: defender has a trap set last turn, fake gate true → after `attack:<i>:<j>`: events end with `declare` then `decision` open; `Decision{Decider: defender, Window: "trap", Private: true, Trigger: "attacked"}`, card blank, options `[trap:<z> (name), skip (Bỏ qua)]`; attacker has no legal action; `Attacked` still false.
  - `TestTrapWindowNotInSetTurn`: same trap with `SetTurn == turn` → no window, battle resolves.
  - `TestTrapWindowNeedsGate`: gate false (and a fake whose gate panics-free returns false) → no window; a game without `TrapEffects` → no window.
  - `TestTrapWindowDirectAttack`: direct attack → `AttackInfo.Target == nil`, window opens when gate true; detail `direct` on `declare`.
  - `TestTrapFireLowersAttacker`: answer `trap:<z>` with fake mod `-3` → events `trap` (real card, zone), `effect` (detail `attacked`), then `attack` with `attacker_mod -3`; battle uses `max(atk-3,0)`; zone empty, card in owner's graveyard, no `destroy`/`discard`; mod not stored (next attack full ATK).
  - `TestTrapFireDirectDamageLowered`: direct attack, mod -3 → damage `max(atk-3,0)`.
  - `TestTrapSkipResolvesNormally`: answer `skip` → battle as without traps; trap stays set.
  - `TestTrapModClamped`: fake returns -12 → clamped to -9.
  - `TestTrapResumeOnce`: after the answer, `Attacked` true once and `ExtraAttacks` decremented at most once (unit with an extra attack).
  - `TestTrapWindowHiddenFromAttacker`: attacker's view decision has empty options and blank card; the attacker's `ViewEvents` of the open/answer `decision` events carry the blank card; the `skip` answer label is "Bỏ qua".
  - `TestTrapNoWindowAfterGameOver`: no window when the game is over.
- [ ] **Step 2: Run, fail** — `go test ./internal/engine/ -run Trap -race`.
- [ ] **Step 3: Implement** — window check before `resolveAttack` mutates anything; engine builds the options (no Lua `choice_options`); `answer` routes to `answerTrap` while `pendingAttack != nil`; resume calls `resolveAttack` with the mod after the resume guard (same `*Unit`s, not over); clear `pendingAttack` before resolving.
- [ ] **Step 4: Run all engine tests, pass.**
- [ ] **Step 5: Commit** `feat(engine): trap response window on a declared attack (RUL-012)`.

### Task 4: Lua runner v17 — `can_trigger`, `on_trigger`, `ctx.event`

**Files:**
- Modify: `internal/effects/effects.go` (hook consts, `knownHooks`, `triggerHooks`, `matchTriggers`, `checkHooks`, runner `CanTrigger` / `OnTrigger`), `internal/effects/sandbox.go` (v17 comment, `newCtx` permissions, `ctx.event`, `spell_cards` `face_down`, result parser for `{attacker_atk}`), `data/cards/effects/gust.lua` (label "Lá úp (ô N)" for `face_down`)
- Test: new `internal/effects/trap_test.go`, `internal/effects/field_spells_cards_test.go` (Gust face-down case)

**Interfaces:**
- Consumes: Task 3 `TrapEffects`, `AttackInfo`, `AttackMod.AttackerATK`.
- Produces: `*Runner` satisfies `engine.TrapEffects`.

- [ ] **Step 1: Failing tests**
  - `TestTrapHooksLoad`: a script with `on_trigger` (+ optional `can_trigger`) for a trap loads; `can_trigger` without an `attacked` effect, `on_trigger` missing for `attacked` → load errors naming the file.
  - `TestCtxEventOnlyInTrapHooks`: `ctx.event` fields match the `AttackInfo` (target nil for direct); nil in other hooks.
  - `TestTrapHooksReadOnly`: `draw`, `offer`, `summon_token`, `heal`, `damage`, `pay_hp`, `destroy_spell` raise in both; `owner_hp`, `max_hp`, `max_field`, `spell_cards`, `hand_count` answer.
  - `TestOnTriggerResult`: `{attacker_atk=-3}` → -3; missing → 0; non-table / positive / other key → no mod, logged.
  - `TestCanTriggerErrorIsFalse`.
  - `TestSpellCardsFaceDownField`; `TestGustLabelsFaceDown`: Gust's options for a face-down zone read "Lá úp (ô N)" with no card name.
- [ ] **Step 2: Run, fail** — `go test ./internal/effects/ -run 'Trap|CtxEvent|OnTrigger|CanTrigger|FaceDown|Gust' -race`.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run effects + engine tests, pass.**
- [ ] **Step 5: Commit** `feat(effects): Lua API v17 trap hooks and ctx.event (RUL-012)`.

### Task 5: Ancient Oath, agent prompt and MCP

**Files:**
- Modify: `data/cards/basic.yaml` (card no 34), new `data/cards/effects/ancient_oath.lua`, `internal/cards/cards_test.go` (33 → 34, rename `TestBasicPoolHasThirtyThreeCardsNormalFirst` → `...ThirtyFour...`), `internal/mcpserver/tools.go` (action-id list, `play` description), `internal/agent/claude.md.tmpl` (Main 1/Main 2 lists, Lá Bẫy section, legal ids)
- Commit with them: `data/cards/images/ancient_oath.webp`, `data/cards/art/ancient_oath.md` (already in the worktree, untracked)
- Test: new `internal/effects/ancient_oath_test.go`, new `internal/mcpserver/trap_test.go`, `internal/agent/workdir_test.go` (`TestPromptTraps`), `TestPlayDescriptionMentionsSet`

- [ ] **Step 1: Failing tests**
  - `TestAncientOathTextMatchesData` (id, name, name_vi, no 34, rarity rare, faction dragon, type trap, trigger `attacked`, text, printings with image).
  - `TestAncientOathFiresForDragonTarget` (shipped scripts, `spellDuel`-style): set, next turn opponent attacks a Rồng → window; fire → attacker fights at −3 ATK (a battle it would win it loses/ties as computed).
  - `TestAncientOathNoWindowNonDragonOrDirect`.
  - `TestAncientOathNotInSetTurn`.
  - `TestTrapFaceDownNoLeakToAgent` (`internal/mcpserver`): the human sets Ancient Oath; every agent tool result (`get_state`, `legal_actions`, `wait_for_my_turn`, `play` events) never contains `ancient_oath` or `Ancient Oath` until it fires; the window decision the agent sees while the human decides has no options and a blank card.
  - `TestAgentAnswersTrapWindowThroughMCP`: the agent's trap, the human attacks → `wait_for_my_turn` returns the decision with `trap:<z>` / `skip`; `play choose:trap:<z>` resolves.
  - `TestPromptTraps`: prompt names `set:<hand>`, "Lá Bẫy", "Khi bị tấn công", `choose:trap:<ô>`, "không kích hoạt trong lượt úp"; `TestPromptFieldSpells` still passes.
- [ ] **Step 2: Run, fail.**
- [ ] **Step 3: Implement** the card, script (`can_trigger`: target non-nil with faction `dragon`; `on_trigger`: `{ attacker_atk = -3 }`), MCP text and prompt.
- [ ] **Step 4: Run `go test ./cmd/... ./internal/... -race`, pass.**
- [ ] **Step 5: Commit** `feat(cards): Ancient Oath, the first trap; agent learns traps (RUL-012)`.

### Task 6: 45 s auto-skip for the human trap window

**Files:**
- Modify: `internal/match/match.go` (timer arm/disarm after every state change, injectable `afterFunc`), `internal/server/ws.go` (state message `decision_deadline`)
- Test: `internal/match/trap_timeout_test.go`, `internal/server` ws state test

**Interfaces:**
- Produces: `match.TrapWindowTimeout = 45 * time.Second`; `Match` field `afterFunc func(time.Duration, func()) stopper` (default `time.AfterFunc`); `(m *Match) DecisionDeadline(p engine.PlayerID) time.Time` (zero when none).

- [ ] **Step 1: Failing tests** (fake clock via `afterFunc`)
  - `TestTrapWindowAutoSkips`: human window opens → fire the fake timer → log has `choose:skip` for seat 0 with reason `timeout`, attack resolved.
  - `TestTrapTimerDisarmedOnAnswer`: human answers, then the old timer fires → nothing played.
  - `TestTrapTimerNotForAgent`: agent window arms nothing.
  - `TestTrapTimerStaleWindow`: window 1 answered, window 2 opens, timer 1 fires → window 2 untouched.
  - `TestTrapTimerNotForOtherDecisions`: a normal human decision (no `window`) arms nothing.
  - ws: state carries `decision_deadline` only while the human's trap window is open.
- [ ] **Step 2: Run, fail.**
- [ ] **Step 3: Implement** — key the timer to the window (entry count at open); fire takes `m.mu`, re-checks, applies through the shared play path, broadcasts; disarm on close/game over.
- [ ] **Step 4: Run all Go tests, pass.**
- [ ] **Step 5: Commit** `feat(match): auto-skip the human trap window after 45 s (RUL-012)`.

### Task 7: UI

**Files:**
- Modify: `ui/src/types/game.ts` (`"set"` action, `face_down`, events `set`/`declare`/`trap`, `attacker_mod`, `Decision.window`, state `decision_deadline`), `ui/src/utils/actionLabel.ts` ("Úp"), `ui/src/utils/cursor.ts` (hand menu set entry), `ui/src/components/board/SpellZone.tsx` (face-down strip), `ui/src/utils/boardEffects.ts` + `components/duel/EffectsLayer.tsx` (`set` flight, face down for the opponent), `ui/src/utils/describeEvent.ts`, `ui/src/utils/replay.ts` (`AGENT_MOVES` += `set`), `ui/src/components/duel/DecisionDialog.tsx` (trap window title, declare summary, countdown), `ui/src/pages/DuelPage.tsx` (hint "Claude đang cân nhắc phản hồi…", pass deadline)
- Test: vitest for `describeEvent`, `actionLabel`, `boardEffects`, cursor set entry; stories `Board/SpellZone` `FaceDownOwn` / `FaceDownOpponent`, `Duel/DecisionDialog` `TrapWindow` (countdown), `Pages/DuelPage` `TrapSetAndFire` (agent attack replay shows `declare` before the dialog opens), `Duel/EffectsLayer` `TrapSet`

- [ ] **Step 1: Failing vitest cases** — `describeEvent` lines for `set` (opponent: "Claude úp một lá"), `declare`, `trap` ("kích hoạt bẫy Ancient Oath"), attack with `attacker_mod -3`; `actionLabel(set) === "Úp"`; `boardEffects` builds a `set` flight with `faceDown` for the opponent.
- [ ] **Step 2: Run, fail** — `cd ui && npx vitest run --project unit`.
- [ ] **Step 3: Implement**; the dialog countdown reads `decision_deadline` (no countdown when absent); a face-down own strip shows the name with an "úp" marker, the opponent's the back and "Lá úp"; no card name for the opponent anywhere.
- [ ] **Step 4: Gates** — `npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`.
- [ ] **Step 5: Commit** `feat(ui): set traps, face-down zones, trap response window (RUL-012)`.

### Task 8: Docs and TODO

**Files:**
- Modify: `CLAUDE.md` (Lua API v17 line, a **Trap cards** invariant paragraph with guards, keyword count, card no 34), `docs/HowToPlay.md` + `ui/src/components/help/HowToPlayDialog.tsx` (Lá Bẫy section), `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` (`RUL-012` done, index row; `EFX-032` Lời thề row shipped; `EFX-040` note that trap windows already time out), `docs/decisions.md` (`RUL-012` record with the owner decisions and rulings)

- [ ] **Step 1: Write the docs.**
- [ ] **Step 2: Verify** — TODO audit `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md` clean; `cd ui && npx tsc -b && npx vitest run --project unit`.
- [ ] **Step 3: Commit** `docs: trap cards (RUL-012)`.
