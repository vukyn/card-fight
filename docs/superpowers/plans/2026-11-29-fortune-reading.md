# Fortune Reading Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship `EFX-055` card 11, Fortune Reading (no 62): reveal the top 3 deck cards to both players, optionally take one, shuffle.

**Architecture:** Lua API v33 adds `deck_count`, `reveal_top`, `revealed`, `take_revealed`; the engine keeps one active reveal (owner, source card, positions), ends it when the effect's decision chain closes (shuffle + clear), and exposes it in both views as `SideView.revealed`. The UI draws an overlay from that view field.

**Tech Stack:** Go engine + gopher-lua sandbox, YAML data, React 19 + Chakra v3 UI with Storybook.

**Spec:** `docs/superpowers/specs/2026-11-29-fortune-reading-design.md`

## Global Constraints

- Lua API comment/docs go to **v33**; list the four calls in the `internal/effects/sandbox.go` version block, in order after v32.
- `reveal_top(n)`: `on_cast` only, integer 1-5, `n <= deck size`; one active reveal per game; events `reveal` `{player, card, detail: "<pos>"}` top first, public.
- `revealed()`: choice hooks of a decision whose source card is the revealing card; `{pos, id, name}`; nil elsewhere.
- `take_revealed(pos)`: `on_choice` with trigger `cast`, active reveal, valid untaken pos; card to the END of the hand; event `search` `{player, card}`; at most one take.
- Reveal end: effect done (no decision offered, or its decision chain closed for any reason incl. drop/timeout/game over) → shuffle whole deck with `g.rng` + `shuffle` event (not after game over) → clear.
- View: `SideView.revealed` `[{pos, card}]`, `json:"revealed,omitempty"`, same in both seats.
- Card: id `fortune_reading`, no `62`, `name: Fortune Reading`, `name_vi: Bói Vận Mệnh`, `type: spell`, `spell: instant`, `rarity: common`, no faction, printings `normal`, `foil`, `fullart` without `image:`, trigger `cast`, text exactly: `Lật 3 lá trên cùng deck của bạn cho cả hai bên xem. Bạn có thể chọn 1 lá trong đó đưa lên tay; xào các lá còn lại vào deck.`
- Options: `top:<pos>` labelled with the card name, then `skip` "Bỏ qua".
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`); `gofmt -l internal cmd` empty; UI `npx tsc -b`, `npx vitest run --project unit`, storybook project for touched stories; eslint only the pre-existing errors (`CardArt.tsx:20`, `ShopPage.tsx:147`); kill ports 6006/6007 after storybook runs.
- Stage explicit paths; never `agent/lessons.md`, `.superpowers/`, `.env`. Trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. Skip, human timeout (picks `skip`) and an option list dropped as empty all still shuffle and clear the reveal.
2. Deck of exactly 3: take one → deck of 2, shuffled; the game never deck-outs from the reveal itself.
3. Two copies of one card among the three: both offered; taking one leaves the other in the deck.
4. Determinism: the shuffle uses `g.rng` once per reveal end; a seed still replays.
5. The overlay shows for the opponent of the caster (human watching the agent cast) and disappears after the answer.

---

### Task 1: Engine and sandbox, Lua API v33

**Files:** `internal/engine/` (new `reveal.go` for state + API methods; `effects.go` `EffectAPI` interface; `view.go` `SideView.Revealed`; `types.go` `EvReveal`; the decision lifecycle in `decision.go` / the cast path for the reveal end), `internal/effects/sandbox.go`. Tests: `internal/engine/reveal_test.go`, `internal/effects/v33_api_test.go`.

**Interfaces (produces):** `EffectAPI.DeckCount() int`, `RevealTop(n int) error`, `Revealed() []RevealedCard` (`RevealedCard{Pos int; Card Card}`), `TakeRevealed(pos int) error`; sentinel `ErrBadReveal`; view type `[]RevealedCard` with JSON `{pos, card}`.

- [ ] Engine tests first: reveal marks top 3 and emits 3 `reveal` events top first; views of both seats carry `revealed`; `TakeRevealed` moves the card to the hand end with `search`; the decision closing (answer, skip, empty-option drop) shuffles once (`shuffle` event) and clears `revealed`; a cast that reveals but offers nothing ends the reveal after the cast; game over clears without shuffle; second `RevealTop` while active refused; `n` > deck refused; `TakeRevealed` twice refused; `DeckCount` correct; permission refusals for wrong hooks/triggers; `Revealed()` nil for a decision of another source card.
- [ ] Sandbox tests: argument validation and hook permissions for the four calls; `deck_count` in `can_cast`.
- [ ] Implement; run `go test ./internal/engine/ ./internal/effects/ -race`; gofmt.
- [ ] Commit `feat(effects): Lua API v33 deck reveal`.

### Task 2: The card

**Files:** `data/cards/effects/fortune_reading.lua`, `data/cards/basic.yaml` (no 62 after Blood Resurrection, before `tokens:`), `internal/cards/cards_test.go` (pool pin → `TestBasicPoolHasSixtyTwoCardsNormalFirst`, `TestShippedDataLoads` count 62), `internal/effects/fortune_reading_test.go`, an MCP test in `internal/mcpserver/` that the agent can cast it and answer `choose:top:<pos>` and that the human view shows `revealed` during the agent's decision.

- [ ] Tests first (`TestFortuneReadingData` exact fields/text; gate false at deck 2, true at 3; take path: hand +1 with the picked card, deck −1, shuffled; skip path: hand unchanged, deck size unchanged, shuffled; duplicates offered twice; deck of exactly 3; options order and labels).
- [ ] Implement data + script; run `go test ./cmd/... ./internal/... -race`.
- [ ] Commit `feat(cards): Fortune Reading (EFX-055 card 11)`.

### Task 3: UI overlay and log

**Files:** `ui/src/types` (SideView `revealed?: {pos:number; card: Card}[]`), a new overlay component under `ui/src/components/duel/` with a story (states: caster is you, caster is Claude, two copies, reduced motion), wired in the duel table/page; `describeEvent` `reveal` line + vitest; `internal/chat` `eventVerbs` `EvReveal` + test case.

- [ ] Story + vitest first; implement; DuelPage story `FortuneReadingReveal` (Claude casts, overlay visible, then gone after the answer step).
- [ ] Gates: tsc, vitest unit, storybook for touched stories (kill 6006/6007), eslint no new errors, Go tests for chat.
- [ ] Commit `feat(ui): reveal overlay for Fortune Reading`.

### Task 4: Prompt, rules text, docs

**Files:** `internal/agent/claude.md.tmpl` + `TestPromptFortuneReading`; `docs/HowToPlay.md` + `HowToPlayDialog.tsx` (same line); `CLAUDE.md` (Narrow API v32 → v33 with the four calls; `SideView.revealed`; a Fortune Reading paragraph with guards; pool pin name); `docs/TECHNICAL_OVERVIEW.md` (v33 bullet); `TODO.md` (`EFX-055` row 11 shipped 2026-11-29 as Fortune Reading no 62, index/entry counts: 3, 4, 5, 9 remain; build order line); `docs/decisions.md` under `EFX-055` (owner decisions above).

- [ ] Prompt test first; implement; gates incl. TODO audit (0 errors, no new warnings).
- [ ] Commit `docs: Fortune Reading rules, prompt and API v33`.
