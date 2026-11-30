# Agent in English Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The agent reads and writes English only. Option labels get `label_en`, the engine card copy is English, and the prompt and strategy are English. The UI keeps Vietnamese for the player (`AGT-016`, closes `EFX-074`).

**Architecture:** Additive English twins at each layer: `ChoiceOption.LabelEN`, `Event.LabelEN`, English engine card text from the existing `loc`, English counter labels in views. The MCP layer serves the agent English labels. The UI picks by locale.

**Tech Stack:** Go 1.27 (engine, effects, cards, mcpserver, agent), gopher-lua scripts, React 19 + Chakra v3 UI (vitest, Storybook).

**Spec:** `docs/superpowers/specs/2026-11-30-agent-english-design.md`

## Global Constraints

- Lua API **v43**: `choice_options` entries `{id, label, label_en, card?}`. `label_en` is required and has the same rules as `label` (1-60 characters).
- Engine-built English labels, verbatim:
  - "Skip" (VI "Bỏ qua")
  - "Slot n" ("Ô n")
  - "Attack" ("Tấn công")
  - "Defense" ("Phòng thủ")
  - "<name> (slot n)" ("<name> (ô n)")
- The agent seat never receives Vietnamese text from the game: options, decision events, card text, counter labels, prompt, strategy, tool descriptions and review prompt are English. **Exception:** text the agent itself wrote earlier, and `agent/lessons.md` content.
- The human seat's UI shows Vietnamese everywhere it did before, when the text language is Vietnamese.
- `HiddenMark` "[lá ẩn]" and the banter chat stay Vietnamese.
- Never touch `agent/lessons.md`. Never `go test ./...`; use `go test ./cmd/... ./internal/... -race`. `gofmt -l internal cmd` must be empty.
- UI gates: `cd ui && npx tsc -b && npx eslint .` (2 known errors: `CardArt.tsx`, `ShopPage.tsx`), `npx vitest run --project unit`, then `--project storybook`, then kill ports 6006 and 6007.
- `agent_text.golden.json` regeneration (`UPDATE_GOLDEN=1 go test ./internal/cards -run TestAgentTextUnchanged`) is owner-approved here. Its diff may change only effect `text` / card `text` values and counter labels.

## Review Focus

1. A script whose label is built in a helper or a local variable (Gust, Goblin Village style) must also build `label_en`. The scan test must not be fooled by an alias.
2. The agent's MCP results (views, `legal`, `wait_for_my_turn` events, `History`) contain no Vietnamese letters. Add a test that runs a real match through several decisions and scans every agent-facing JSON for the Vietnamese-only letters (ă â đ ê ô ơ ư and their accented forms). It allows only `[lá ẩn]` and text the agent wrote.
3. The Vietnamese UI still shows Vietnamese for the same match: hand, field, detail, log, decision options, counters.
4. The "(của bạn)" side swap in `describeEvent` works for English labels too.
5. A private decision's `label_en` must never reach the non-decider (options are already empty there; the events carry only the chosen label).

---

### Task 1: `label_en` through engine, sandbox and MCP

**Files:** `internal/engine/types.go` (`ChoiceOption.LabelEN`, `Event.LabelEN`), `internal/engine/decision.go` (the answer event carries both), the engine-built option sites (`placement.go`, `trap.go`, `chain.go`, `summon_trap.go`, `battle_destroy_trap.go`, `skipLabel` plus an English twin), `internal/engine` `ValidateOptions`, `internal/effects/effects.go` `readOptions` (read `label_en`; required), `internal/effects/sandbox.go` (v43 comment), `internal/mcpserver` (agent-facing marshalling swaps `label` to the English one and drops `label_en` for options and decision events).

During this task `label_en` may be missing on shipped scripts. Make the Lua requirement a load-time flag that Task 2 turns on. Simpler alternative: accept an empty `label_en` in `readOptions` for now, with the MCP falling back to `label`. Task 2 then makes it required.

- [ ] **Tests first:**
  - `TestChoiceOptionLabelEN` (validation 1-60 when set);
  - engine-built options have both labels (placement, trap, redirect, chain, summon trap, battle destroy);
  - the answer event carries `label_en`;
  - `TestReadOptionsLabelEN`;
  - mcpserver `TestAgentSeesEnglishOptionLabels` (an engine placement decision reaches the agent as "Slot 2" / "Attack", while the human WS still has "Ô 2");
  - Review Focus 5.
- [ ] **Implement, run** `go test ./cmd/... ./internal/... -race`, **commit** `feat(engine): English twin for option labels (AGT-016)`.

### Task 2: Every shipped script gets `label_en`; make it required

**Files:** the 33 `data/cards/effects/*.lua` that define `choice_options`. `internal/effects` (requirement on; scan test `TestEveryOptionHasLabelEN`). Existing card tests that assert labels.

- [ ] Add `label_en` to every option table, with the English names already in the label. Translate the Vietnamese wording; keep ids unchanged. Use `data/cards/GLOSSARY.md` for terms.
- [ ] Write the scan test first. It walks every script, finds each table with `label =`, and requires `label_en` in the same table, including helper-built tables (Review Focus 1).
- [ ] Turn the requirement on: a missing or empty `label_en` is a script error.
- [ ] Run the tests and commit `feat(cards): English option labels in every script (AGT-016)`.

### Task 3: English engine card copy and counter labels

**Files:** `internal/cards/cards.go` (`Effect.Text` / `Card.Text` from the English twin, with refs resolved to English names; `loc` unchanged), `internal/engine/types.go:~404` (`UnitCounter.Label = k.LabelEN`), `internal/chat` (check: if the banter prompt reads `Effect.Text`, map it back to Vietnamese through `loc` or leave it as is; say which in the report), tests that assert Vietnamese card text from the engine copy, and the golden.

- [ ] **Tests first:**
  - `TestEngineCopyIsEnglish`: every loaded card's `Effect.Text` / `Card.Text` equals its `loc` EN with refs resolved;
  - the counter view label is English.
- [ ] **Regenerate the golden.** Check by hand, and paste a summary in the report, that the diff changes only `text` values and counter labels.
- [ ] **Run and commit** `feat(cards): engine card copy in English (AGT-016)`.

### Task 4: English prompt, strategy, tool descriptions, review prompt

**Files:** `internal/agent/claude.md.tmpl` (full English rewrite, same rules and content, keywords and factions through `LabelEN` / `ExplainEN`, plus an explicit instruction: "write every reason, all visible text and your lessons in English"), `internal/agent/workdir.go` and `launcher.go` (placeholders and the review prompt in English), `agent/strategy.md` (translated), `internal/mcpserver/tools.go` (descriptions without Vietnamese terms), `internal/agent/*_test.go` (update the pinned phrases to English; keep each test's intent).

- [ ] **Tests first:**
  - `TestPromptIsEnglish`: the rendered prompt, with real strategy and an empty lessons file, has no Vietnamese-only letters;
  - `TestToolDescriptionsEnglish`;
  - update every `TestPrompt*` expectation;
  - keep `TestPromptTayDu`'s "no Vietnamese card names" check.
- [ ] Do not touch `agent/lessons.md`.
- [ ] **Run and commit** `feat(agent): English prompt and strategy (AGT-016)`.

### Task 5: UI picks labels by locale; agent-facing Vietnamese scan; docs

**Files:**
- `ui/src`:
  - `ChoiceOption` / decision-event types gain `label_en`;
  - `DecisionDialog` (label and countdown pick by `textLang`);
  - `describeEvent` (`mergeOptionLabels`, the "(của bạn)" / "(yours)" swap, decision answer lines);
  - `localize.ts` (counter label VI lookup by id from `/api/counters` when the language is Vietnamese).
- Vitest cases and the stories `Duel/DecisionDialog` (an English-mode variant).
- Go: `TestAgentFacingTextHasNoVietnamese` in `internal/mcpserver` (Review Focus 2).
- Docs:
  - `CLAUDE.md`: the `WEB-025` "agent text is unchanged" lines become the new rule. Lua API v43, the `choice_options` bullet, Hidden information, keywords: label for UI, `LabelEN` for the agent.
  - `docs/TECHNICAL_OVERVIEW.md`.
  - `docs/card-design.md`: the new-card checklist requires `label_en`.
  - `TODO.md`: close `AGT-016` done; close `EFX-074` as superseded by `AGT-016`.
  - `docs/decisions.md`: the `AGT-016` record with owner decisions 1-3.

- [ ] Run the UI gates and the Go gates, then the TODO audit: `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md` must report 0 errors.
- [ ] Commit `feat(ui): option labels by language; docs (AGT-016)`.
