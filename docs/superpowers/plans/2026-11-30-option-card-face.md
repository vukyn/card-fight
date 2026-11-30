# WEB-024 Option Card Face Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A decision option that names a card carries the card's id, and `DecisionDialog` shows that card.

**Architecture:** `engine.ChoiceOption` gains an optional `Card`. Scripts set it with `{id, label, card}`, and the effects runner checks it against the loaded pool. Private decisions already empty their options for the other seat, so the field is hidden with them. The dialog's left `CardDetail` follows the focused option's card, and each row with a card shows a thumbnail.

**Tech Stack:** Go 1.27.4, gopher-lua, React 19 + Chakra v3, Storybook, vitest.

**Spec:** `docs/superpowers/specs/2026-11-30-option-card-face-design.md`

## Global Constraints

- **JSON:** `ChoiceOption.Card` is `json:"card,omitempty"`. An option without a card serialises exactly as today.
- **Card id format:** same charset `[a-z0-9_:-]` and max length (`maxOptionID` = 32) as option ids.
- **Pool:** a `card` that names neither a card in the loaded pool (`meta`) nor a token id is invalid. The offer is then dropped and logged, like any invalid option list.
- **Face-down cards:** a face-down spell/trap option never carries `card`.
- **Lua API:** bumps to v41 (EFX-056 took v40). If main moves past v40 before merge, take the next free number and update every mention.
- **Unchanged:** the agent prompt, `agent_text.golden.json` and the `legal` text. Never regenerate the golden.
- **Staging:** explicit paths, never `git add -A`. Commits stay on branch `feat/web-024`.
- **Copy:** Vietnamese UI copy; English identifiers.

## Review Focus

1. **Private step:** an opponent's private hand pick must not leak `card` through `get_state`, `legal_actions`, `get_history` or the WS view. Pinned by the extended `TestPrivateDecisionNoHandLeak`.
2. **Gust / Goblin Village and face-down traps:** the option must have no `card`, and the opponent's trap id must not appear in the view. Pinned by a new test in Task 3.
3. **Unknown or misspelled card id from a script:** the decision is dropped and logged, not shown with a broken image. Pinned in Task 2.
4. **Option without `card` in a list that has cards (`skip`):** the detail pane falls back to the source card, and no empty thumbnail box is drawn. Pinned by a story in Task 4.
5. **Trap and chain windows:** they keep their own detail lookup by zone and are unaffected by option cards. The existing `TrapWindow` / `ChainWindow` stories must still pass.

---

### Task 1: Engine field, validation, engine-built slot options, no-leak guard

**Files:**
- Modify: `internal/engine/types.go:464` (`ChoiceOption`), `internal/engine/decision.go:70` (`ValidateOptions`), `internal/engine/trap.go:267` (slot options set `Card: u.Card.ID`).
- Test: `internal/engine/decision_test.go` (or the file holding the `ValidateOptions` tests; find with grep), `internal/mcpserver/decision_test.go` (`TestPrivateDecisionNoHandLeak`).

**Interfaces:**
- Produces: `engine.ChoiceOption{ID, Label, Card string}`. `Card` is the JSON key `card`, omitted when empty.

- [ ] **Step 1: Write the failing tests.**
  - `TestValidateOptionsCard`:
    - accepts `{ID:"card:x", Label:"X", Card:"goblin_warrior"}` and an empty `Card`;
    - rejects `Card:"Bad Id"` (charset) and a 33-char card id with `ErrBadOptions`.
  - `TestChoiceOptionCardOmitEmpty`: the JSON of `{ID:"skip",Label:"Bỏ qua"}` has no `"card"` key.
  - The JSON of a carded option has `"card":"goblin_warrior"`.
  - The `trap.go` slot pick carries `Card` = the unit's card id. Use the existing test that opens that decision (grep `slot:%d` callers' tests in `internal/engine`).
  - Extend `TestPrivateDecisionNoHandLeak`: while the private step is open, no result contains `"card":"goblin_` (the soldier ids). The Queen script sets `card` in Task 3; this assertion must then still pass. Add it now and confirm it passes trivially.
- [ ] **Step 2:** `go test ./internal/engine/ ./internal/mcpserver/ -run 'ValidateOptions|ChoiceOption|PrivateDecisionNoHandLeak'`. Expect FAIL (field missing).
- [ ] **Step 3: Implement.** Reuse `validOptionID` for the card check when non-empty.
- [ ] **Step 4:** Run the same command and expect PASS. Then run `go test ./internal/engine/ ./internal/mcpserver/`.
- [ ] **Step 5:** Commit: `feat(engine): optional card on a decision option (WEB-024)`.

### Task 2: Lua reads `card`, pool check, API v41

**Files:**
- Modify: `internal/effects/effects.go`:
  - `readOptions` (~l.950): optional `card`; a non-string is an error naming the option.
  - `Runner`: a known-id set built in `Load` from `meta` keys plus `tokens` keys.
  - Where `ValidateOptions` is called (~l.875): reject an unknown `card`, with the error naming the option and the id.
- Modify: `internal/effects/sandbox.go` (the API version comment block, v41 line).
- Test: new `internal/effects/v41_api_test.go`.

**Interfaces:**
- Consumes: `engine.ChoiceOption.Card` (Task 1).
- Produces: a script may return `{id=..., label=..., card=<card or token id>}`.

- [ ] **Step 1: Write failing tests**, using the existing `runHook` / runner test helpers in the package (see `private_test.go`):
  - `TestOptionCardRead`: `choice_options` returning `{id="a",label="A",card="goblin_warrior"}` yields `Card == "goblin_warrior"`.
  - `TestOptionCardNonString`: `card = 3` drops the offer and the log names the option.
  - `TestOptionCardUnknownDropped`: `card = "no_such_card"` drops the offer and logs it.
  - `TestOptionCardTokenAccepted`: a token id is accepted.
- [ ] **Step 2:** `go test ./internal/effects/ -run OptionCard`. Expect FAIL.
- [ ] **Step 3: Implement.** Keep `readOptions` pure. Do the pool check in the runner, next to `ValidateOptions`, so the error path, log and drop stay the same.
- [ ] **Step 4:** `go test ./internal/effects/`. Expect PASS.
- [ ] **Step 5:** Commit: `feat(effects): scripts may name an option's card (Lua API v41, WEB-024)`.

### Task 3: Every script that names a card sets `card`

**Files:**
- Modify the scripts in `data/cards/effects/`. Find them with `grep -n "label *=" data/cards/effects/*.lua`; every option whose label is a card's or a unit's name gets `card`.
  - **Hand / deck / grave / revealed picks:** `card = c.id` (or `card.id`, `goblin.id`, `target.id`). Scripts: goblin_queen, goblin_village, grave_calling, wayfinding, dragon_tomb, guanyin, lucky_rummage, blood_resurrection, goblin_rally, jade_emperor, fortune_reading, and squire (`t.id`).
  - **Board units:** `card = unit.id`. Scripts: binding_roots, declaration_of_war, dragon_heart, five_elements_mountain, golden_bamboo, goblin_elder, goblin_village (`sac:`), taishang_laojun, treant, and any other `slot:` option over `own_field()` / `opp_field()` (e.g. fifty_mountains_fifty_sea, if it names units).
  - **Spell zones:** gust and goblin_village set `card = spell.id` **only when `not spell.face_down`**.
  - Read each script's own `id` source. A table without `id` (check what `revealed()` / `own_field()` return) means the field must come from where the id really is.
- Test: new `internal/effects/option_card_test.go`.

**Interfaces:**
- Consumes: Task 2's `card` key.

- [ ] **Step 1: Write failing tests.**
  - `TestOptionsNameTheirCard`: table-driven over the card scripts. Reuse each card's existing test setup helper where one exists (e.g. the Goblin Queen, Grave Calling and Binding Roots tests). Open the decision and assert every non-`skip` option has `Card` equal to the card its id names.
  - At least one case per family:
    - hand: Goblin Queen;
    - deck: Wayfinding;
    - grave: Dragon Tomb;
    - revealed: Fortune Reading;
    - board: Binding Roots and Taishang Laojun;
    - spell zone: Gust face-up.
  - `TestGustFaceDownOptionHasNoCard`: a face-down opponent trap's option has an empty `Card`, and the opponent's view of the decision contains no trap id.
  - `TestEveryNamedOptionHasCard` (guard): a static scan of `data/cards/effects/*.lua`. Every line building an option whose label uses `.name` must also contain `card =`. Allow-list only the face-down branch.
- [ ] **Step 2:** `go test ./internal/effects/ -run 'OptionsNameTheirCard|GustFaceDown|EveryNamedOption'`. Expect FAIL.
- [ ] **Step 3: Edit the scripts.** Update a script's header comment only where it lists the option shape.
- [ ] **Step 4: Run the full suite** with `go test ./cmd/... ./internal/... -race`. Expect PASS, including `TestPrivateDecisionNoHandLeak` (Task 1's assertion now bites) and `TestAgentTextUnchanged`.
- [ ] **Step 5:** Commit: `feat(cards): decision options name their card (WEB-024)`.

### Task 4: DecisionDialog shows the option's card

**Files:**
- Modify:
  - `ui/src/types/game.ts:189` (`card?: string`);
  - `ui/src/components/duel/DecisionDialog.tsx`.
- Stories: `ui/src/components/duel/DecisionDialog.stories.tsx`.
  - Update `GoblinQueenCardStep` so its options carry `card`.
  - Add `OptionCardsFollowFocus`: a hand pick with faces plus Bỏ qua.
  - Add `BoardUnitPick`: `slot:` options with cards.
  - Add `FaceDownOptionNoThumb`: a Gust list where one option has no card.

**Interfaces:**
- Consumes: the `options[].card` JSON field.

**Behaviour:**
- `detailCard`:
  - trap/chain windows: unchanged;
  - otherwise, the focused option's card (from `catalog[option.card]`, built into a `Card` the way `cardArt` / `CardDetail` need it; follow how the catalog page builds a `Card` from `CardInfo`, e.g. `cardOf`) when it has one;
  - else `shown.card`.
- Before any focus, the first option with a card.
- Each option `Button` with a card shows a small art thumbnail before the label, via the existing art helper (`cardArt`, `alt=""`, aria-hidden). An option without one shows no placeholder box.
- Hover may also update the detail; keyboard focus must.

- [ ] **Step 1: Write the stories with `play` assertions.**
  - `OptionCardsFollowFocus`:
    - the detail shows the first option's card name on open;
    - ArrowDown moves the detail to the second card;
    - on Bỏ qua the detail shows the source card.
  - `FaceDownOptionNoThumb`: the face-down row has no `img`.
  - `BoardUnitPick`: the thumbnails render.
- [ ] **Step 2:** Run `make build-storybook`. Expect the new plays to FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** Run `make test-web` and `make build-storybook`. Expect PASS, including the old `TrapWindow` / `ChainWindow` / `PlaceWindow`.
- [ ] **Step 5:** Commit: `feat(ui): decision options show their card (WEB-024)`.

### Task 5: Docs and TODO

**Files:**
- `CLAUDE.md`:
  - the "Narrow API (v39)" heading becomes v41, plus one bullet: the optional `card` on an option, pool-checked, never on a face-down card;
  - the `choice_options` bullet becomes `{id, label, card?}`.
- `docs/TECHNICAL_OVERVIEW.md`: one line on WEB-024 / v41.
- `docs/decisions.md`: a `WEB-024` record with:
  - the owner approval of 2026-11-30;
  - the approaches;
  - the guards (test names from Tasks 1-4).
- `TODO.md`: close `WEB-024` per the writing-todo rules (index row plus a one-line done entry). Update the `WEB-025` related note if it says the card is buried in the id.

- [ ] **Step 1:** Edit.
- [ ] **Step 2:** Run the `todo-audit` skill checks (0 errors) and `go test ./internal/cards/ -run 'FactionDocs|AgentText'`.
- [ ] **Step 3:** Commit: `docs: WEB-024 option card face`.
