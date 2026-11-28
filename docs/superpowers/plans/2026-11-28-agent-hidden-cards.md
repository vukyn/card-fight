# The agent's hidden cards and hand indexes — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Mask the agent's hidden card names in everything the human reads (`AGT-010`), and let the agent's `play` name the hand card it means (`AGT-011`).

**Architecture:**
- `internal/match` gains one mask, `MaskHidden`, that reads the agent's view under the match lock. `playLocked` stores reasons through it.
- `internal/agent` masks each stream item before `PublishAgent`.
- `internal/mcpserver` decorates the agent's `legal` with the hand card and guards `play` with an optional `card`.

**Tech Stack:** Go only. No UI change.

**Spec:** `docs/superpowers/specs/2026-11-28-agent-hidden-cards-design.md`

## Global Constraints

- **Hidden names:** while the game is not over, the names of the agent's hand cards and of its face-down Phép/Bẫy cards (`View(Agent)`: `me.hand`, `me.spells[i].face_down`), minus every name public on the table. Public means both fields, both graveyards, face-up spell zones and both environments.
- **What gets masked:**
  - every case-insensitive occurrence of a hidden full name;
  - every whole-word, case-insensitive occurrence of a **distinctive word** of a hidden name. A word is a run of letters (`\p{L}+`) that has at least 4 letters, is not in the stoplist `Dragon`, `Goblin`, `Forest`, `Knight`, `Rồng`, `Rừng`, `Hiệp`, and is not a word of any public name.
- **Replacement text:** `[lá ẩn]`.
- **After game over**, the text is returned unchanged.
- **A `play` reason** is masked against the state after the action is applied.
- **A stream item** is masked when it is published. `agent-stream.jsonl` keeps the raw line.
- **The human's `legal`** never changes; only the agent's MCP outputs gain `card` / `name`.
- Run Go tests with `go test ./cmd/... ./internal/...`. Never use `./...`.
- When a script edits a file, write with `write_bytes`. The repo is `eol=lf`.

## Review Focus

1. **A second copy in hand while one copy is public:** the name is not masked, since the human can see it. Test in Task 1.
2. **Generic words** ("Goblin") stay readable while distinctive ones ("Archer") are masked. Test in Task 1.
3. **A `set:` reason** naming the trap it sets is masked; a `summon:` reason naming the summoned card is not. Test in Task 1.
4. **A `tool_use` input** keeps its `action_id` and other fields; only `reason` is masked. Test in Task 2.
5. **The `card` guard on an action with no hand index** (`end_turn`, `attack:*`) is ignored. Test in Task 3.

---

### Task 1: `match.MaskHidden` and masked reasons

**Files:**
- Create: `internal/match/mask.go`
- Modify: `internal/match/match.go` (`playLocked`: `es[0].Reason = m.maskLocked(reason)` after `Apply`)
- Test: `internal/match/mask_test.go`

**Interfaces:**
- Produces:
  - `func (m *Match) MaskHidden(text string) string`, which takes `m.mu`;
  - `func (m *Match) maskLocked(text string) string`, which expects the lock held;
  - the constant `HiddenMark = "[lá ẩn]"`.

- [ ] **Step 1: Write the failing tests.** Add a helper `maskMatch(t)`.
  - **Setup:** a match whose agent seat is current. Its hand holds Elf Archer, Vine Trap (`Type: engine.CardTypeTrap`), Wolf Pup and Goblin Warrior. The human's field holds a Goblin Warrior.
  - **Seed search:** loop the seeds as `internal/chat`'s `newMatch` does, with a ruleset of `StartHand` 5, `MaxField` 3, `SpellSlots` 3, `DeckSize` 8 and `StartHP` 30, until the agent is current and holds those four. Place the human's Goblin Warrior by playing `summon:*` for the human in its turn, or choose the decks so the human summons it first.

  Tests:
  - `TestMaskHiddenHandNamesAndWords`: `MaskHidden("giữ Elf Archer, rồi Archer đánh")` returns `"giữ [lá ẩn], rồi [lá ẩn] đánh"`. Mixed case ("elf archer") is masked too.
  - `TestMaskHiddenKeepsPublicAndGeneric` (Review Focus 1, 2):
    - "Goblin Warrior" is not masked: a copy is on the human's field.
    - "Goblin" alone is not masked: it is in the stoplist.
    - "Wolf Pup" is masked. "Wolf" and "Pup" are masked only when they are distinctive (4+ letters: "Wolf" yes, "Pup" no). Assert `"Wolf"` → `[lá ẩn]` and `"Pup"` unchanged.
  - `TestMaskHiddenFaceDown` (Review Focus 3):
    - The agent plays `set:<idx of Vine Trap>` with reason "úp Vine Trap chờ Warrior". The stored entry's `Reason` is "úp [lá ẩn] chờ Warrior", and so is the first entry of `History(m.Human, 0)`.
    - The agent then plays `summon:<idx of Elf Archer>:0:attack` with reason "Elf Archer ra sân". That reason is stored unmasked: Elf Archer is public once summoned.
  - `TestMaskHiddenOffAfterGameOver`: once the game is over (use `driveToLethal` or play to game over), `MaskHidden` returns its input unchanged.
- [ ] **Step 2: Run them to see them fail.**
  Run: `go test ./internal/match/ -run MaskHidden`
  Expected: compile errors (`MaskHidden` undefined).
- [ ] **Step 3: Implement as specified.** Build the full-name and word patterns per call, from the agent's view: `regexp.QuoteMeta`, `(?i)`, and `\b` around words, since names are ASCII. Mask full names first, longest first, then words.
- [ ] **Step 4: Run.**
  Run: `go test ./internal/match/ ./internal/chat/ ./internal/mcpserver/`
  Expected: PASS. Existing tests whose reasons name hand cards may change; read each failure. A test that asserts a reason naming a card still in the agent's hand after the action is a real change: update it, and ledger a ruling.
- [ ] **Step 5: Commit** — `feat(match): mask the agent's hidden card names in reasons (AGT-010)`

---

### Task 2: Mask the agent panel, tighten the prompt

**Files:**
- Modify: `internal/agent/stream.go`: `func maskItem(it StreamItem, mask func(string) string) StreamItem`. It masks `Text` for every kind. For `tool_use` it parses `Input` as a JSON object, masks a string `reason` field, re-marshals, and keeps every other field. On a parse failure or a missing `reason` it leaves `Input` unchanged.
- Modify: `internal/agent/launcher.go` (`pump`): `m.PublishAgent("agent", maskItem(it, m.MaskHidden))`. The raw line is still written to `streamLog` first.
- Modify: `internal/agent/claude.md.tmpl`, `## Vòng lặp` step 3:
  - the 1–3 sentences before a `play` may name **only the card that same `play` uses**, never a card being set face down;
  - plans say "một lá" / "một quái";
  - names of hidden cards are masked (`[lá ẩn]`) in what the opponent sees.
- Test: `internal/agent/stream_test.go`, and `internal/agent/workdir_test.go` (`TestPromptHiddenCards`).

**Interfaces:**
- Consumes: `(*match.Match).MaskHidden` (Task 1).

- [ ] **Step 1: Write the failing tests.**
  - `TestMaskItemText`: a `text` item `"Mình úp Vine Trap"`, with a mask that replaces "Vine Trap", becomes `"Mình úp [lá ẩn]"`.
  - `TestMaskItemToolUseReason` (Review Focus 4):
    - A `tool_use` item with `Input` `{"action_id":"set:2","reason":"úp Vine Trap"}` yields an `Input` whose `reason` is masked and whose `action_id` is still `"set:2"`.
    - An `Input` that is not an object (`"x"`) is unchanged.
  - `TestPromptHiddenCards`: the prompt contains `[lá ẩn]`, `chỉ được nêu tên lá mà chính lần` (or the wording you choose; assert its key phrase) and `một lá`.
- [ ] **Step 2: Run them to see them fail.**
  Run: `go test ./internal/agent/ -run 'MaskItem|PromptHiddenCards'`
  Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run.**
  Run: `go test ./internal/agent/`
  Expected: PASS.
- [ ] **Step 5: Commit** — `feat(agent): mask hidden cards in the agent panel, tighten the prompt (AGT-010)`

---

### Task 3: Hand-card names in the agent's `legal`, and the `card` guard

**Files:**
- Modify: `internal/mcpserver/tools.go`:
  - `type agentAction struct { engine.Action; Card string `json:"card,omitempty"`; Name string `json:"name,omitempty"` }` (the embedded `Action` fields encode inline);
  - `func withCards(v engine.PlayerView, legal []engine.Action) []agentAction`: for `HandIdx` in range of `v.Me.Hand`, it sets `Card` and `Name` from that hand card;
  - `turnOut`, `stateOut`, `legalOut` and `playOut` carry `[]agentAction`;
  - `playInput` gains `Card string `json:"card,omitempty" jsonschema:"id of the hand card this action uses (summon, cast, set, discard); play is refused if that hand index holds another card"``;
  - before `m.Play`, when `in.Card != ""`, find the legal action with `ID == in.ActionID`. If it has `HandIdx >= 0` and that hand card's id differs, return `errResult` naming:
    - the card at that index;
    - the legal action ids whose hand card is `in.Card` (`for <card>: <ids>`).
- Modify: `internal/agent/claude.md.tmpl`:
  - `legal` items carry `card` / `name` for hand actions;
  - always pass `card` with `summon:`, `cast:`, `set:` and `discard:`.
- Test: `internal/mcpserver/hand_card_test.go`, and `TestPromptHandCard` in `internal/agent/workdir_test.go`.

**Interfaces:**
- Consumes: the existing `m.View`, `m.Play`, `errResult` and `ids`.

- [ ] **Step 1: Write the failing tests.** Use the `trapGame` / `connect` helpers. The agent holds `ancient_oath` and `dragonling`.
  - `TestLegalNamesHandCard`: the agent's `legal_actions` result has a `summon:<i>:…` item with `"card":"dragonling"` and its `name`. `attack:*` / `end_turn` items carry no `card`.
  - `TestHumanLegalHasNoCardField`: `m.View(m.Human)`'s legal actions marshal without a `"card"` key, so the human's side is unchanged.
  - `TestPlayCardGuardRefusesMismatch`: `play` with `action_id` the dragonling summon and `card: "ancient_oath"` is an error. Its text contains `"ancient_oath"` and the `set:<j>` id for the Oath. Nothing was applied: the hand is unchanged.
  - `TestPlayCardGuardMatchPlays`: the same `action_id` with `card: "dragonling"` plays.
  - `TestPlayCardGuardIgnoredWithoutHandIdx` (Review Focus 5): `end_turn` with `card: "x"` plays.
  - `TestPromptHandCard`: the prompt names the `card` parameter.
  - `TestNoLeakAcrossTools` still passes. Run it.
- [ ] **Step 2: Run them to see them fail.**
  Run: `go test ./internal/mcpserver/ -run 'HandCard|CardGuard'` and `go test ./internal/agent/ -run TestPromptHandCard`
  Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run.**
  Run: `go test ./internal/mcpserver/ ./internal/agent/`
  Expected: PASS, `TestNoLeakAcrossTools` included.
- [ ] **Step 5: Commit** — `feat(mcpserver): name hand cards in legal, guard play with card (AGT-011)`

---

### Task 4: The chat sees masked reasons, docs, TODO

- **Test:** `TestChatPromptMasksAgentReason` (`internal/chat/chat_test.go`):
  - build a match whose agent holds a named card;
  - the agent plays an action whose reason names another card still in its hand;
  - `BuildPrompt(m, …)` contains `[lá ẩn]` and not that name.

  Watch it pass. It guards the wiring: the chat reads `History`, which Task 1 already masks. If it fails, fix the wiring.
- **`CLAUDE.md`**, under **Hidden information**: a paragraph on the mask.
  - Its scope: hand and face-down cards, minus public names; full names and distinctive words; `[lá ẩn]`; off after game over.
  - Where it applies: `playLocked` reasons after `Apply`, and the panel through `maskItem`. `agent-stream.jsonl` stays raw.
  - The `card` guard and the `legal` names (`AGT-011`).
  - Guards: the test names from Tasks 1-4.

  Also update the `WEB-004` gotcha line that calls the prompt rule "a request, not a guarantee": the names are now masked.
- **`TODO.md`:** close `AGT-010` and `AGT-011`. **`docs/decisions.md`:** their records, with the measured leaks and the rulings ledgered.
- **Verify:**
  - `go test ./cmd/... ./internal/...`;
  - `todo.py audit` reports 0 errors;
  - the awk check prints nothing.
- **Commit:** `docs: hidden-card mask and hand-card guard; close AGT-010, AGT-011`.
