# Hand traps, Night Owl and Lookout Tower (`RUL-030`, `EFX-082`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a "Từ tay" chain answer from the hand, the opponent-special-summon trigger, and the four cards (Lua API v63).

**Architecture:**
- `push` (internal/engine/chain.go) gains the hand rule and `hand:<idx>` options.
- A new link kind `hand` resolves through a `HandTrapEffects` interface, whose result extends `ChainTrapResult`.
- The special-summon count lives on `Game` per turn, and feeds both Night Owl's watcher and the continuous-spell trigger.
- `internal/match` and the UI auto-skip skip-only chain windows.

**Tech Stack:** Go 1.27.4, gopher-lua, YAML, React 19 + Chakra v3.

**Spec:** `docs/superpowers/specs/2026-12-07-hand-traps-design.md`

## Global Constraints

- **Lua API v63.** Renumber at rebase if main took it.
- Renumbered to v64 at rebase: main took Lua API v63 (`EFX-080`) and MYT 99-101; the cards are MYT 102-105, and the sandbox test file is `internal/effects/v64_api_test.go`.
- **Trigger ids:** `from_hand` ("Từ tay" / "From hand", monsters only) and `opp_special_summon` ("Khi đối thủ Triệu hồi ĐB" / "When the opponent Special Summons", continuous spells only). Each gets a keyword plus a GLOSSARY twin plus a theme token.
- **Window rule:** it opens when there is a firable set trap, OR when the answerer's hand is non-empty and the answerer has not used a hand trap this turn. Options are `trap:<z>`, `hand:<idx>` and `skip`.
- **Answering `hand:<idx>`:** the card goes to the graveyard, `hand_trap` is emitted, the mark is set (reset at every turn start for both players), and a link of kind `hand` is pushed.
- **Result keys:** `negate`, `opp_draw`, `ward`, `deck_lock = true`, `summon_draw = 1..2`.
- **Deck lock:** it blocks effect draws, `search` and `take_revealed` for the locked side this turn. It never blocks the draw phase, and a blocked draw never loses.
- **Cards:** MYT 102-105, faction-less, rare: `moth_spirit` 0/2, `hush_crow` 1/1, `night_owl` 1/1, and `lookout_tower` (continuous spell, `turns: 3`). Images come from the owner (`data/cards/images/<id>.webp`, art records exist).
- **Gates:**
  - `go test ./cmd/... ./internal/... -race` (never `./...`) and `gofmt -l internal cmd`;
  - `cd ui && npx tsc -b && npx eslint .` (2 known errors);
  - vitest unit, then storybook (kill ports 6006/6007);
  - `make build`;
  - the TODO audit.
- **Agent golden:** regenerate only in Task 4 (owner-approved).
- **Commits:** stage explicit paths with `git add`; never `.superpowers/` or `agent/lessons.md`. Trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

The spec's five items. Task 1 tests items 1, 2 and 5; Task 2 tests items 3 and 4; Task 3 adds the card-level tests.

---

### Task 1: The hand window

**Files:**
- `internal/engine/chain.go`, `types.go` (`TriggerFromHand`, link kind, `EvHandTrap`, `HandTrapEffects`, `Game.handTrapUsed`);
- `internal/engine/phase.go` (reset the mark);
- `internal/effects` (load `from_hand`; hooks `can_trigger` / `on_trigger` for it; v63 comment);
- `internal/cards` (trigger validation, keyword, GLOSSARY);
- `internal/match` (auto-skip a skip-only chain window for the agent seat).

**Tests:** `internal/engine/hand_trap_test.go`, `internal/effects/v63_api_test.go`, `internal/match/hand_trap_autoskip_test.go`, `internal/mcpserver/hand_trap_test.go` (no leak).

- [ ] **Write the tests first.**
  - Window:
    - it opens for a non-empty hand with no hand trap;
    - it stays closed for an empty hand;
    - it stays closed with the mark used and no set trap;
    - a `hand:` option appears only for a passing `from_hand` card.
  - Answer:
    - the answer spends the card to the graveyard (Xuống mộ fires), emits `hand_trap`, sets the mark and pushes the link;
    - the other side can answer it;
    - `negate` negates the link below.
  - Mark: it blocks a second use the same turn and resets next turn.
  - No leak: the opponent sees `options: []`.
  - Agent auto-skip: it answers a skip-only window and leaves a window with a `hand:` option alone.
  - Load: `from_hand` on a spell is a load error.
- [ ] Implement.
- [ ] Commit `feat(engine): hand traps answer a chain from the hand (RUL-030)`.

### Task 2: Deck lock, summon draw, opponent special summons

**Files:**
- `internal/engine` (`deck_lock` and `summon_draw` result handling; the per-turn special-summon count at every special-summon landing path; trigger `opp_special_summon` for continuous spells, with `ctx.event` = `{count, card, opp_turn}`);
- `internal/effects` (result parsing, the hook, the event table);
- `internal/cards` (trigger validation, keyword).

**Tests:** `internal/engine/deck_lock_test.go`, `internal/engine/opp_special_summon_test.go`, plus v63 sandbox cases.

- [ ] **Write the tests first.**
  - Deck lock:
    - effect draws, search and `take_revealed` are blocked;
    - the draw phase is not;
    - a blocked draw on an empty deck does not lose;
    - the lock ends at the next turn start.
  - Summon draw:
    - it counts tokens, `summon_card` placements, trap summons and `summon_opp`;
    - it stops at n;
    - it ends at turn end.
  - Count: a Triệu hồi thường does not count.
  - The trigger fires once per Special Summon with the right `count`.
- [ ] Implement.
- [ ] Commit `feat(engine): deck lock, summon draw and the opponent special-summon trigger (RUL-030, EFX-082)`.

### Task 3: The four cards and the UI

**Files:**
- `data/cards/myt.yaml`;
- `data/cards/effects/{moth_spirit,hush_crow,night_owl,lookout_tower}.lua`;
- `docs/factions/shared.md` (`make faction-docs`; Planned rows);
- UI: `DecisionDialog` hand options with the card face; the chain-window auto-skip in the duel page; `describeEvent` for `hand_trap` / `deck_lock`; keyword fixtures;
- the stories `Duel/DecisionDialog` `HandTrapWindow` and the skip-only auto-skip;
- the pool / number pins.

**Tests:** `internal/effects/hand_trap_cards_test.go` and the vitest cases.

- [ ] **Write the tests first.**
  - Moth Spirit negates an opponent spell cast, and not a monster effect.
  - Hush Crow blocks the opponent's search that resolves under it (the search link it answered included).
  - Night Owl:
    - it is not offered on its owner's turn;
    - it draws on the opponent's Special Summons, at most 2.
  - Lookout Tower draws on the first opponent Special Summon of each opponent turn only, and expires after 3 turns.
  - UI: the dialog shows the hand options, and a skip-only window auto-answers.
- [ ] Implement.
- [ ] Commit `feat(cards): Moth Spirit, Hush Crow, Night Owl, Lookout Tower (RUL-030, EFX-082)`.

### Task 4: Prompt, golden and docs

**Files:**
- `internal/agent/claude.md.tmpl` (+ `TestPromptHandTraps`);
- the agent golden;
- `docs/mechanics.md` § chains, `docs/lua-api.md`;
- `CLAUDE.md`, only if an invariant line changes (the hidden-information bullet on windows);
- `docs/decisions.md`;
- `TODO.md` (close `RUL-030` and `EFX-082`; update `CRD-028`);
- `docs/card-design.md`;
- `docs/HowToPlay.md` + `HowToPlayDialog.tsx`;
- `docs/TECHNICAL_OVERVIEW.md`, if it lists the windows.

- [ ] Prompt assert first; then the docs; then all gates.
- [ ] Commit `docs: hand traps, Night Owl and Lookout Tower (RUL-030, EFX-082)`.
