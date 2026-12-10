# English UI, PR 2: the duel table (WEB-026)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Translate everything the duel table shows: board, pills, notes, spoken labels, the log, the decision and match dialogs, the side panels and the rules lines on cards. Reword the Sacrifice `explain_en` with a one-line golden change. Then close `WEB-026`.

**Architecture:** PR 1's machinery, unchanged: one i18next instance (`ui/src/i18n`), `vi.ts` the source, `en.ts` the typed twin, and `resources.test.ts` the guard. This PR adds the key groups `duel`, `log`, `rules` and `pills`. Pure helpers take a trailing optional `t: TFunction`, defaulting to the instance's `t` at call time, so tests can pass `i18n.getFixedT("en")`. Components call `useTranslation()`. The log becomes a pure function of the event and a `LogContext`; its sentences are whole keys with segment slots. A new guard test fails on any Vietnamese literal left outside `ui/src/i18n`.

**Tech Stack:** React 19 + Chakra v3 + Vite + Storybook 10 + vitest 4; i18next 27.2.11 + react-i18next 18.0.3 (pinned in PR 1); Go 1.27.4 (`internal/cards` only).

**Spec:** `docs/superpowers/specs/2026-12-09-english-ui-design.md`, sections "PR 2: the duel table", "English terms", "Language may change anywhere", Constraints and Non-goals. PR 1's plan, `docs/superpowers/plans/2026-12-09-english-ui-chrome.md`, has the patterns.

## Global Constraints

- **`vi.ts` stays word for word.** Every Vietnamese string moves into `vi.ts` unchanged. No existing vi test or story changes its expected text. Only these existing assertions change:
  - `describeEvent` calls that pass labels or keywords take the new context object (Task 5). Their expected text does not change.
  - The two `rulesLines.test.ts` cases built on `english` keyword lists pass `"en"` explicitly (Task 2).
  - `DecisionDialog` `EnglishMode` (Task 6, owner question Q2).
  - **The one deliberate vi edit:** the settings hint `settings.cardLang.hint` loses "Nút bấm và câu log vẫn là tiếng Việt." (Task 8).
- **Which setting each piece of text follows.** This is the rule that every task applies:
  - **Chrome follows `uiLang`** through `t`. Chrome means sentences, labels, aria labels, keyboard hints, pills, notes, spoken labels, log sentences, dialog titles and countdowns.
  - **Card text follows `cardTextLang`**, as it does since `WEB-025`. Card text means rules lines and their cost connectives, effect lines, option labels (`label_en`), and keyword, faction, tag, counter and condition labels.
  - **Card names follow `cardNameLang`.**
  - **A served term inside a chrome sentence is never re-typed.** It comes from the catalogue the page already localized (keyword `label`, faction, counter), so it follows `cardTextLang` (owner question Q1).
- **English terms** come from the spec's glossary table. Keyword, faction and counter words are always the served `label_en`, never a literal in `en.ts`.
- **Plurals:** `vi` has `_other` only; `en` has `_one` + `_other`. The param is named `count` **only** on plural keys. Every other number gets a named param (`amount`, `turn`, `slot`, `seconds`, `level`).
- **English log lines are in the past tense** ("Claude drew Slime", "You summoned Slime to slot 2"). The past tense has no subject-verb agreement, so one key serves both `who` values. When word order or case differs by side (`của bạn` / `của Claude` → "Your X" / "Claude's X"), write two whole-sentence keys (`…Mine` / `…Claude`). Never glue fragments together in code.
- **Agent text is unchanged** except one line: the Sacrifice `explain_en` example (Task 1). The golden diff is exactly that one line. The Vietnamese `Explain` is unchanged.
- **The wire is unchanged.** `[lá ẩn]` (`match.HiddenMark`) and `[Claude đang chọn ở bước mở màn]` (`match.OpeningSealText`) stay Vietnamese on the wire. Only the UI's English render replaces them (Task 7). No Go file outside `internal/cards` (Task 1) changes.
- **Not translated (non-goals):**
  - the banter chat's messages (`AGT-008`; ChatPanel chrome is translated);
  - the agent's own text and reasons (except the two marks above);
  - the WebSocket `{"type":"error"}` frames (English developer text; owner question Q4);
  - raw event `detail` ids printed in the log (e.g. `(attack)`, already English ids in both languages);
  - HowToPlay (`WEB-032`), series names, and `ui/src/fixtures` card data.
- **Never touched:** `docs/frontend-structure.md`, `docs/chakra-v3.md` (shared across repos), `agent/lessons*`, `components/help/*`, `docs/HowToPlay.md`.
- Dark-only theme. Chakra v3 syntax only. Track B: stories render the real components. English stories use `beforeEach: uiLangStory("en")` (it restores `vi`).
- **Gates:**
  - `go test ./cmd/... ./internal/... -race` (never `./...`) and `gofmt -l internal cmd` (empty).
  - `cd ui && npx tsc -b && npx eslint .`: exactly 2 known errors (CardArt.tsx, ShopPage.tsx) and 1 known warning (GameLog.tsx); no new one.
  - `npx vitest run --project unit`.
  - `npx vitest run --project storybook`, then `lsof -ti :6006,:6007 | xargs kill -9`.
  - `make build`.
  - `python3 "$HOME/Library/Application Support/orca/claude-profiles/f9473053-361e-40e9-ad68-237e149105e2/home/skills/writing-todo/todo.py" audit TODO.md` → 0 errors.
- Stage explicit paths; never `git add -A`. One commit per task.

## Inventory (re-counted 2026-12-09 on `ed5de2d8`)

The count is lines with a Vietnamese diacritic, outside comments, stories, tests, `ui/src/i18n`, `components/help` and `ui/src/fixtures`. The total is 469 lines in 47 files, or 343 lines once the fixtures are left out. Every file the spec lists is confirmed:

| file | lines | file | lines |
|---|---|---|---|
| `utils/describeEvent.ts` | 85 | `utils/rulesLines.ts` | 42 |
| `components/duel/DuelTable.tsx` | 47 | `utils/actionLabel.ts` | 21 |
| `components/board/FieldZone.tsx` | 17 | `components/panel/ChatPanel.tsx` | 11 |
| `pages/DuelPage.tsx` | 11 | `components/panel/AgentPanel.tsx` | 10 |
| `components/duel/DecisionDialog.tsx` | 9 | `components/board/PlayerStrip.tsx` | 9 |
| `components/duel/CoinToss.tsx` | 8 | `components/board/SpellZone.tsx` | 8 |
| `components/board/CounterPills.tsx` | 6 | `components/duel/{GraveyardDialog,OpeningDialog}.tsx` | 5 each |
| `utils/{cardLabel,equips}.ts`, `components/board/PileZone.tsx` | 4 each | `components/board/{EnvZone,Hand}.tsx`, `components/duel/ChainStrip.tsx`, `utils/spell.ts` | 3 each |
| `components/board/{ActionMenu,FieldRow,SpellRow,WaterLevel}.tsx`, `components/duel/RevealOverlay.tsx`, `components/panel/GameLog.tsx` | 2 each | `components/board/PhaseBar.tsx`, `components/card/StatValue.tsx`, `components/panel/{CardDetail,SidePanel}.tsx`, `consts/{phases,counters}.ts`, `utils/{battleDestroy,negation,unitMods}.ts` | 1 each |

**Missed by the spec:**
- **Strings with no diacritic.** `"xong"` and `"(xong)"` in `AgentPanel.tsx` and `DuelTable.tsx`, `"Chat"`, `"Log"`, and `"Ván này chưa xong"` (which has one). A reviewer reads each touched file whole; the guard catches only diacritics.
- **`components/card/RulesText.tsx`.** It has no Vietnamese literal of its own, but it must pass the text language to `rulesLines` (Task 2).
- **`components/panel/ReasonBubble.tsx`.** It renders agent reasons that can hold `[lá ẩn]` (Task 7).
- **Not Vietnamese, or on purpose:**
  - `utils/catalog.ts:34` is the `đ`→`d` search fold, not text.
  - `SettingsForm.tsx:36` `"Tiếng Việt"` is the language's own name, kept on purpose.
  - `consts/counters.ts` `COUNTER_LABEL` is the vi fallback of the server's counter labels, which `localizeCounter` already overrides with `label_en`.
- **`DecisionDialog` and `OpeningDialog` already switch on `cardTextLang`.** That switch covers the countdowns and the "Claude's card" line. It moves to `uiLang` (Task 6).
- **WEB-029..031 added no Vietnamese** to the duel table (catalog, thumbs and lazyPage are clean).

**Server-originated text the duel table shows:**
- **Event `detail` values are ids** (`attack`, `direct`, `upkeep` …). None is Vietnamese.
- **Decision `label` / `label_en`:** text language, unchanged.
- **`HiddenMark` and `OpeningSealText`:** rendered in `en` (Task 7).
- **WebSocket error frames:** English developer text; left as is (Q4).
- **Chat replies:** Vietnamese by design.

## Review Focus

1. **Stale text after a switch mid-match.** A `useMemo` / `useCallback` that produces text must list `i18n.language` in its dependencies. Examples are DuelTable's `cardAt` notes, the menu labels, `GameLog`'s lines and the hint bar. A component that shows helper text but does not call `useTranslation()` keeps the old language. Each task's English story ends with a live switch (`updateSettings({ uiLang: "vi" })`), which checks this.
2. **Mixed settings.** With `uiLang: "en"` and `cardTextLang: "vi"`, the chrome is English and the rules lines, options and keyword labels stay Vietnamese. With the reverse, cost lines read `Sacrifice (1 Goblin)` inside a Vietnamese table. Tasks 2 and 6 test both mixes.
3. **Hidden information.** The `[hidden card]` render is a display-only replacement. The masked text in state and on the wire never changes, the replacement never applies to chat, and `OpeningSealText` is replaced only on exact equality. Task 7 pins the two Vietnamese marks to the Go source, so a server rename fails a UI test.
4. **Plurals and English grammar.** Check `_one` (`1 turn left`, `Hand: 1 card`, `+1 attack`), and that a `count` param appears only on plural keys. English log lines take a past-tense verb that agrees with both subjects. `segments.map(s => s.text).join("") === text` holds in both languages.
5. **The golden.** `git diff -U0 internal/cards/testdata/agent_text.golden.json` must show exactly one `-` line and one `+` line: the `sacrifice` `explain` (Task 1).

---

### Task 1: The Sacrifice `explain_en` and its one-line golden

**Files:**
- Modify: `data/cards/GLOSSARY.md` (§ Keyword explanations, the `sacrifice` row, first), `internal/cards/keywords.go:33` (`ExplainEN` only), `internal/cards/testdata/agent_text.golden.json` (regenerated)
- Test: `internal/cards/keywords_test.go`

**New `ExplainEN`, exactly:** `To summon this card, you must send X of your monsters on the field to the graveyard. If a condition is stated, only matching monsters can be sacrificed, for example Sacrifice (1 Goblin) or Sacrifice (1 "X").` Only the word `faction` is removed after `Goblin`.

- [ ] **Step 1: Failing test** `TestSacrificeExplainMatchesCostLine` in `keywords_test.go`. Find the `sacrifice` keyword and assert:
  - its `ExplainEN` contains `for example Sacrifice (1 Goblin) or Sacrifice (1 "X").`;
  - its `ExplainEN` does not contain `Goblin faction`;
  - its `Explain` equals today's Vietnamese string byte for byte (copy it from line 33 into the test).
- [ ] **Step 2: Run** `go test ./internal/cards -run 'TestSacrificeExplainMatchesCostLine|TestGlossaryMatchesGo'` → the new test FAILs.
- [ ] **Step 3: Implement.** Edit the GLOSSARY row, then `keywords.go`. Then run `UPDATE_GOLDEN=1 go test ./internal/cards/ -run TestAgentTextUnchanged` (owner-approved for this one line, 2026-12-09).
- [ ] **Step 4: Verify.**
  - `git diff --stat internal/cards/testdata/agent_text.golden.json` → `1 file changed, 1 insertion(+), 1 deletion(-)`.
  - `git diff -U0` on it shows only the `sacrifice` `"explain"` line.
  - `go test ./cmd/... ./internal/... -race` passes. This covers `TestGlossaryMatchesGo` and `internal/agent`'s prompt test (`workdir_test.go:382` checks that every `ExplainEN` is in the prompt).
  - `gofmt -l internal cmd` is empty.
- [ ] **Step 5: Commit**
  ```bash
  git add data/cards/GLOSSARY.md internal/cards/keywords.go internal/cards/keywords_test.go internal/cards/testdata/agent_text.golden.json
  git commit -m "feat(cards): Sacrifice explanation reads like the English cost line (WEB-026)"
  ```

### Task 2: Stray-Vietnamese guard and the rules lines in the text language

**Files:**
- Create:
  - `ui/src/i18n/strayVietnamese.test.ts`
  - `ui/src/consts/keywordFallback.ts`: `FALLBACK_LABEL` and `FALLBACK_CONDITION` move here from `rulesLines.ts`, unchanged, as the vi fallback of server data; exported from `consts/index.ts`.
- Modify:
  - `ui/src/utils/rulesLines.ts` (+ test);
  - `ui/src/components/card/RulesText.tsx`;
  - `ui/src/i18n/{vi,en}.ts` (`rules` group);
  - `ui/src/fixtures/keywords.ts` (`label_en` on every keyword and condition, copied from `internal/cards/keywords.go`);
  - `ui/src/fixtures/factions.ts` (`label_en`, copied from the Go faction table: `grep -rn LabelEN internal/cards`).
- Stories: `ui/src/components/card/RulesText.stories.tsx`

**Interfaces:**
- Produces:
  - The rules functions take a trailing `lang: Lang = "vi"` (the card text language) and read connectives from `i18n.getFixedT(lang)`: `costParts(card, factions?, lang)`, `costSuffix(part, lang)` (replaces the `label?` inference), `flagLines(card, keywords, factions?, tags?, lang)`, `equipLimitLine(card, factions, lang)`, `equipGrantLine(card, lang)`, `envBonusLine(card, factions, lang)`, `rulesLines(card, keywords, factions?, tags?, lang)`.
  - `CostWeight` becomes `{ text: string; weight: number }`, built in `lang`.
  - The `label === "Sacrifice"` and `label === "Recall"` sniffing is deleted.
  - `RulesText` reads `useSettings().settings.cardTextLang` and passes it on.
  - Guard: `STRAY_ALLOWED` (file → reason) and `PENDING` (files not yet translated), both in `strayVietnamese.test.ts`.
- **English shapes (the spec pins these):**
  - sacrifice: `Sacrifice (1 Goblin)` (faction), `Sacrifice (1 "X")` (exact name), `Sacrifice (1 with "X" in its name)` (name part);
  - presence: `Presence (Goblin)`, `Presence ("X")`, `Presence (with "X" in its name)`;
  - the weight shape stays as today: `Sacrifice (2; a Lac Hong faction monster counts 2)`.

- [ ] **Step 1: Failing tests.**
  - `strayVietnamese.test.ts`, `"no Vietnamese literal outside i18n"`. Walk `ui/src` with `fs`. Skip `i18n/`, `components/help/`, `fixtures/`, `*.stories.tsx`, `*.test.ts(x)` and `*.d.ts`. Strip `/* */`, `{/* */}` and `//` comments. Collect the files with a Vietnamese diacritic, using the same regex as the inventory. Assert the set equals `Object.keys(STRAY_ALLOWED)` ∪ `PENDING`.
    - `STRAY_ALLOWED` = `utils/catalog.ts` (search fold), `components/settings/SettingsForm.tsx` (language name), `consts/counters.ts` (server-label fallback), `consts/keywordFallback.ts` (server-label fallback).
    - `PENDING` = every inventory file except `rulesLines.ts`. Each later task removes its files; Task 8 deletes `PENDING`.
  - `rulesLines.test.ts`, `"English cost line shapes"`: `rulesLines(card, englishKeywords, englishFactions, undefined, "en")` gives:
    - `["Sacrifice (1 Goblin)"]` for `sacrifice_match: {faction: "goblin"}`;
    - `['Sacrifice (1 "X")']` for `{name: "X"}`;
    - `['Sacrifice (1 with "X" in its name)']` for `{contains: "X"}`;
    - and the three presence shapes above.
  - `"connectives follow lang, not the keyword label"`: Vietnamese keywords with `"en"` give English connectives around the Vietnamese labels (`Hiến tế (1 Goblin)`). English keywords with `"vi"` give `Sacrifice (1 Phe Goblin)`.
  - `"flag lines in English"`: `Normal Summon only`, `After attacking: Recall`, and `One per field` (wording per `en.ts`; assert whatever `en.ts` holds through `i18n.getFixedT("en")`, plus one literal for `Normal Summon only`).
  - `"keyword fixtures mirror the server's label_en"`: read `../../../internal/cards/keywords.go` with `fs` and parse every `ID: "…", Label: "…", LabelEN: "…"`. Each fixture keyword's `label_en` must equal the server's.
  - Story `Card/RulesText` `EnglishCostLine` (`beforeEach` sets `cardTextLang: "en"` and restores `vi`): the cost line reads `Sacrifice (1 Goblin)`. Then `updateSettings({ cardTextLang: "vi" })` → `Hiến tế (1 Phe Goblin)`.
  - Story `EnglishUiVietnameseText` (`uiLangStory("en")`, text language `vi`): the cost line stays `Hiến tế (1 Phe Goblin)`.
- [ ] **Step 2: Run** `cd ui && npx vitest run --project unit src/utils/rulesLines.test.ts src/i18n` → FAIL.
- [ ] **Step 3: Implement.** Every vi output stays byte-identical: the existing 27 `rulesLines` cases pass unchanged, except the two `english` cases, which gain `"en"`. Callers outside the card face pass their own language: `DuelTable` (the sacrifice hint) passes `uiLang` in Task 7. Until then it compiles with the default.
- [ ] **Step 4: Run** `npx tsc -b && npx eslint .`, `npx vitest run --project unit` and `npx vitest run --project storybook` (kill 6006/6007) → PASS.
- [ ] **Step 5: Commit**
  ```bash
  git add ui/src/i18n/strayVietnamese.test.ts ui/src/consts/keywordFallback.ts ui/src/consts/index.ts ui/src/utils/rulesLines.ts ui/src/utils/rulesLines.test.ts ui/src/components/card/RulesText.tsx ui/src/components/card/RulesText.stories.tsx ui/src/fixtures/keywords.ts ui/src/fixtures/factions.ts ui/src/i18n/vi.ts ui/src/i18n/en.ts
  git commit -m "feat(ui): rules lines follow the card text language; stray-Vietnamese guard (WEB-026)"
  ```

### Task 3: Notes, pills and spoken labels (helpers)

**Files:**
- Modify:
  - helpers: `ui/src/utils/{spell,equips,negation,unitMods,battleDestroy,cardLabel}.ts` (+ their tests);
  - `ui/src/consts/phases.ts`;
  - components: `ui/src/components/board/CounterPills.tsx`, `ui/src/components/card/StatValue.tsx`;
  - every caller of `NEGATED_NOTE` or `PHASE_LABEL` (`FieldZone.tsx`, `DuelTable.tsx`, `DuelPage.tsx`, `describeEvent.ts`). This is a mechanical rename only; their own strings belong to later tasks.
  - `ui/src/i18n/{vi,en}.ts` (`pills`, `duel.phase`).
- Stories: `ui/src/components/board/CounterPills.stories.tsx`

**Interfaces:**
- Produces (each with a trailing `t: TFunction` defaulting to the instance's `t`):
  - `sideLockName(locked, other, t?)` (the fallback `lá Liên tục` becomes a key);
  - `sideLockNote(locked, other, t?)`;
  - `continuousNote(slot, t?)`, whose countdown is plural: `còn {{count}} lượt` / `{{count}} turn(s) left`;
  - `attackLockNote(unit, t?)`;
  - `negatedNote(t?)`, replacing the `NEGATED_NOTE` const;
  - `modDuration(untilTurn, turn, t?)`, `modNotes(unit, turn, t?)`;
  - `battleDestroyLine(log, decider, t?)`;
  - `cardLabel(card, stance?, atkBonus?, defBonus?, t?)`;
  - `phaseLabel(id: string, t?)`, replacing `PHASE_LABEL`. Only `setup` is a key; the other phases keep their English ids and labels.
  - `CounterPills` and `StatValue` call `useTranslation()`. A counter pill's own label already follows `cardTextLang` (`localizeCounter`) and is not touched.

- [ ] **Step 1: Failing tests.** Each test file gets a `describe("English")` that uses `i18n.getFixedT("en")`:
  - `spell.test.ts`: the lock note and the `Bị trói` note in en; `continuousNote` with `turns_left` 1 → `Continuous · 1 turn left` and 2 → `2 turns left`; the fallback name in en;
  - `equips.test.ts`: `attackLockNote` for `attack_lock_while` faction / contains / name, and `attack_locked`;
  - `unitMods.test.ts`: both durations;
  - `battleDestroy.test.ts`: the line;
  - `cardLabel.test.ts`: the spoken stance and bonus;
  - `negation.test.ts`: the note.
  - In every one of these files, the existing vi cases stay as they are.
  - Story `Board/CounterPills` `English`: `Bound`, `Asleep`, `Negated`, `+1 attack`, and the merge and immune pills, each with the wording in `en.ts`. Then a live switch to vi → `Bị trói`.
- [ ] **Step 2: Run** the six unit files → FAIL.
- [ ] **Step 3: Implement.** Remove these files from `PENDING`: `spell.ts`, `equips.ts`, `negation.ts`, `unitMods.ts`, `battleDestroy.ts`, `cardLabel.ts`, `phases.ts`, `CounterPills.tsx` and `StatValue.tsx`.
- [ ] **Step 4: Run** `npx tsc -b && npx eslint .`, the unit project and the storybook project (kill 6006/6007) → PASS.
- [ ] **Step 5: Commit** the files above, plus `strayVietnamese.test.ts` and the renamed call sites, with `feat(ui): notes, pills and spoken labels in English (WEB-026)`.

### Task 4: The board and the action menu

**Files:**
- Modify:
  - `ui/src/components/board/{FieldZone,FieldRow,EnvZone,Hand,PhaseBar,PileZone,PlayerStrip,SpellRow,SpellZone,WaterLevel,ActionMenu}.tsx`;
  - `ui/src/utils/actionLabel.ts` (+ test);
  - `ui/src/i18n/{vi,en}.ts` (`duel.board`, `duel.action`).
- Stories: `ui/src/components/board/{FieldRow,Hand,PileZone,PlayerStrip,SpellZone,ActionMenu}.stories.tsx`

**Interfaces:**
- Produces:
  - `actionLabel(a, card?, keywords?, t?)` and `summonEntryLabel(a, card?, keywords?, t?)`. The cost words read `keywordLabel("sacrifice" | "blood" | "special_summon", keywords)`, because they are served terms. `Triệu hồi ĐB miễn phí` becomes a `{{specialSummon}}` template that equals today's text in vi.
  - `stancePickLabel(a, t?)`.
  - `ActionMenu` passes the keywords it is given. `DuelTable` passes its localized `keywords` in Task 7.
- **Plurals:** `Tay: {{count}} lá`, `{{name}}: {{count}} lá`, `+{{count}} lượt đánh`, the `{{count}} lượt` pill.
- Not plural: `Ô {{slot}}`, `Mực nước {{level}}/{{max}}`.

- [ ] **Step 1: Failing tests.**
  - `actionLabel.test.ts` `describe("English")`: each action type, with `Summon (Sacrifice 2 · Pay Life 1)`-style suffixes built from English fixture keywords (`localizeKeywords(KEYWORDS, "en")`). The existing vi cases are unchanged.
  - Stories, each `English` with `uiLangStory("en")`:
    - `Board/FieldRow`: a slot's accessible name reads `Slot 1, empty`;
    - `Board/Hand`: `Hand` list name;
    - `Board/PileZone`: a pile reads `Graveyard: 1 card`, then `…: 3 cards`;
    - `Board/PlayerStrip`: the hand count, turn marker and ward pills in English;
    - `Board/SpellZone`: `Face down`, `Exposed`, `1 turn`;
    - `Board/ActionMenu`: the options `Attack` / `Direct attack` and the hint `select` / `cancel`, then a live switch to vi.
- [ ] **Step 2: Run** `npx vitest run --project unit src/utils/actionLabel.test.ts`, then the storybook project → FAIL.
- [ ] **Step 3: Implement** with `useTranslation()` in every component. Remove the eleven board files and `actionLabel.ts` from `PENDING`.
- [ ] **Step 4: Run** the gates of Task 3, Step 4 → PASS.
- [ ] **Step 5: Commit** (explicit paths) with `feat(ui): board and action menu in English (WEB-026)`.

### Task 5: The game log

**Files:**
- Create: `ui/src/utils/segments.ts` (+ `segments.test.ts`)
- Modify:
  - `ui/src/utils/describeEvent.ts` (+ test);
  - `ui/src/utils/localize.ts` (export `counterLabel`, which `localizeCounter` then uses);
  - `ui/src/components/panel/GameLog.tsx` (+ stories);
  - `ui/src/components/duel/DuelTable.tsx` (only the two `describeEvent` call sites and the new `counterKinds` pass-through);
  - `ui/src/pages/DuelPage.tsx` (passes `counters` to `DuelTable` as `counterKinds`);
  - `ui/src/i18n/{vi,en}.ts` (`log`).

**Interfaces:**
- Produces:
  - `fill(text: string, slots: Record<string, Segment>): Segment[]`. It splits `text` on the slot markers `\u0001<name>\u0001`. Each marker becomes its slot's segment; every run between markers becomes a `plain` segment; empty `plain` runs are dropped.
  - `slot(name: string): string` returns the marker. Log keys hold `{{who}}`, `{{card}}`, `{{target}}`, `{{from}}` and `{{amount}}` as slots: `describeEvent` passes `slot(...)` for each segment and real values for numbers.
  - `interface LogContext { labels?: OptionLabels; keywords?: Keyword[]; counters?: CounterKindInfo[]; textLang?: Lang; t?: TFunction }`.
  - `describeEvent(e: GameEvent, you: PlayerId, ctx?: LogContext): EventLine` replaces the positional `labels, keywords, lang`.
    - Option labels, effect lines, condition labels and counter labels follow `ctx.textLang`.
    - The sentence follows `ctx.t`.
    - `GAME_OVER_DETAIL` becomes `log.gameOver.<id>`, and the phase separator uses `phaseLabel`.
  - `counterLabel(kind: string, counters: CounterKindInfo[] | undefined, lang: Lang): string` is the same rule as `localizeCounter`, extracted from it.
  - `GameLog` gains `counters?: CounterKindInfo[]` and calls `useTranslation()`. Its line memo, if any, depends on `i18n.language`.

- [ ] **Step 1: Failing tests.**
  - `segments.test.ts`:
    - `"fill keeps text and slot order"`;
    - `"adjacent slots leave no empty plain segment"`;
    - `"a key without slots is one plain segment"`.
  - `describeEvent.test.ts`:
    - All 29 existing vi cases keep their expected text. Only the call shape changes (`{ labels }`, `{ keywords }`).
    - `describe("English")` with `t = i18n.getFixedT("en")`, then:
      - `"every event type reads English"`: one event per `case` in `describeEvent` (a table of `GameEvent`s with the fields each branch reads, the `detail` variants included). For each, `text` has no Vietnamese diacritic, no `{{` and no `\u0001`, and `segments.map(s => s.text).join("") === text`.
      - Exact lines:
        - `draw` (yours) → `You drew Slime`;
        - `draw` (Claude, hidden) → `Claude drew 1 card`;
        - a foreign `summon` with slot → `Claude summoned Slime to your field in slot 2`;
        - effect `damage` → `You dealt 3 damage (Fireball)`, with the `damage` segment `3 damage`;
        - `destroy` zone, mine → `Your Trap Hole was destroyed`;
        - `decision` answer with `label_en` and `textLang: "en"` → `Claude chose: …`, with the sides swapped as today;
        - `phase_start` `setup` → `— Setup —`;
        - `game_over` `deck_out` → `Match over: deck out`.
      - `"counter line takes the served label"`: `counters: [{id:"good", label:"Thiện", label_en:"Good"}]`, `textLang: "en"` → contains `Good`; `textLang: "vi"` → `Thiện`.
      - `"mixed settings"`: English `t` with `textLang: "vi"` keeps the Vietnamese option label in an English sentence.
  - Story `Panel/GameLog` `English`: three lines in English, then a live switch to vi re-renders the same lines in Vietnamese.
- [ ] **Step 2: Run** `npx vitest run --project unit src/utils/segments.test.ts src/utils/describeEvent.test.ts` → FAIL.
- [ ] **Step 3: Implement** every branch through `t` + `fill`. The rule: one key per sentence, two keys where the side changes word order (see Global Constraints), and the English past tense. Remove `describeEvent.ts` and `GameLog.tsx` from `PENDING`. If `GameLog.tsx` still has its own text (`Log ván`), translate it here. Keep the known eslint warning; add none.
- [ ] **Step 4: Run** the gates of Task 3, Step 4 → PASS.
- [ ] **Step 5: Commit** (explicit paths) with `feat(ui): the game log in English (WEB-026)`.

### Task 6: Duel dialogs

**Files:**
- Modify: `ui/src/components/duel/{DecisionDialog,CoinToss,OpeningDialog,GraveyardDialog,ChainStrip,RevealOverlay}.tsx`, `ui/src/i18n/{vi,en}.ts` (`duel.decision`, `duel.opening`, `duel.coin`, `duel.graveyard`, `duel.chain`, `duel.reveal`)
- Stories: the six matching `*.stories.tsx`

**Interfaces:**
- Produces:
  - Every window title is a key (`duel.decision.title.{chain,thirdSummon,summon,battle,trap,place,summonSource,deflect,purge,effect}`), with `{{card}}` and `{{trigger}}` params. The trigger stays `keywordLabel(...)`, a served term.
  - **The countdowns and the `by_opponent` line move from `cardTextLang` to `uiLang`.** `Countdown` loses its `lang` / `english` prop and uses `t`, with `{{seconds}}` (not a plural) and `{{pick}}`. `pick` itself stays `optionLabel(option, cardTextLang)`. In vi, `Tự chọn "{{pick}}" sau {{seconds}}s` reads as today.
  - `Bạn` / `Claude` as a seat name is `duel.seat.you` / `duel.seat.claude`, shared with Task 7.

- [ ] **Step 1: Failing stories** (each `English` with `uiLangStory("en")`):
  - `Duel/DecisionDialog` `English`: a chain window titled `Respond to an effect` (wording per `en.ts`), with the hand hint and the countdown `Auto-skip in Ns`. A live switch to vi → `Phản hồi hiệu ứng`.
  - `Duel/DecisionDialog` `EnglishMode` (`cardTextLang: "en"`, `uiLang` `vi`): the options stay `Attack, slot 1`; the countdown now reads `Tự chọn "Attack, slot 1" sau Ns` (Q2).
  - `Duel/DecisionDialog` `EnglishUi` (`uiLang: "en"`, `cardTextLang: "vi"`): `Auto-picks "Tấn công, ô 1" in Ns`.
  - `Duel/CoinToss` `English`: `Claude won the coin toss`, `Go first` / `Go second`.
  - `Duel/OpeningDialog` `English`: `Redraw your opening hand?`, `Keep` / `Redraw`, `Auto-keeps in Ns`.
  - `Duel/GraveyardDialog` `English`: `Your graveyard`, `Graveyard is empty`, `Close`.
  - `Duel/ChainStrip` `English`: `Link 2: Claude, …`.
  - `Duel/RevealOverlay` `English`: `Claude revealed the top card of the deck`.
- [ ] **Step 2: Run** the storybook project → the new stories FAIL.
- [ ] **Step 3: Implement.** Remove the six files from `PENDING`.
- [ ] **Step 4: Run** the gates of Task 3, Step 4 → PASS.
- [ ] **Step 5: Commit** (explicit paths) with `feat(ui): duel dialogs follow the interface language (WEB-026)`.

### Task 7: The rest of the table, the page and the side panels

**Files:**
- Create: `ui/src/utils/agentText.ts` (+ `agentText.test.ts`)
- Modify:
  - `ui/src/components/duel/DuelTable.tsx` (everything left);
  - `ui/src/pages/DuelPage.tsx`;
  - `ui/src/components/panel/{AgentPanel,ChatPanel,CardDetail,SidePanel,ReasonBubble}.tsx`;
  - `ui/src/i18n/{vi,en}.ts` (`duel.table`, `duel.page`, `duel.agent`, `duel.chat`, `duel.seat`).
- Stories: `ui/src/components/duel/DuelTable.stories.tsx`, `ui/src/pages/DuelPage.stories.tsx`, `ui/src/components/panel/{AgentPanel,ChatPanel,CardDetail,ReasonBubble}.stories.tsx`

**Interfaces:**
- Produces:
  - `HIDDEN_MARK = "[lá ẩn]"` and `OPENING_SEAL_TEXT = "[Claude đang chọn ở bước mở màn]"` in `agentText.ts`. They are mirrors of `match.HiddenMark` and `match.OpeningSealText`, and the module is allowlisted in `STRAY_ALLOWED` with that reason.
  - `agentText(text: string, t?: TFunction): string`:
    - text equal to `OPENING_SEAL_TEXT` → `t("duel.agent.openingSeal")`;
    - otherwise every `HIDDEN_MARK` → `t("duel.agent.hiddenCard")`.
    - The vi values equal the wire text, so vi is the identity.
  - `agentText` is applied at render only, in four places: `AgentPanel` (`text` items, `BasicLine` reasons, `toolText`), `GameLog`'s reason line (a one-line follow-up in `GameLog.tsx`), `ReasonBubble`, and the `[Claude đang chọn…]` item. It is never applied in `ChatPanel` or `matchState`.
  - The agent status labels are one key set, `duel.agent.status.{running,stopped,done}`, used by both `AgentPanel` and `DuelTable`.
  - `DuelTable` passes `uiLang` (`i18n.language as Lang`) to `costSuffix` in the sacrifice hint, and its `keywords` to `ActionMenu`.
  - `cardAt` takes `t` and returns its notes in the UI language; the memo that calls it depends on `i18n.language`.

- [ ] **Step 1: Failing tests.**
  - `agentText.test.ts`:
    - `"vi is the identity"`;
    - `"en replaces every hidden mark"` (`Play [lá ẩn] then [lá ẩn]` → `Play [hidden card] then [hidden card]`);
    - `"en replaces the opening seal only on equality"`;
    - `"marks mirror the server"`: read `../../../internal/match/mask.go` and `match.go` with `fs`; the Go literals equal the two constants.
  - Stories (`uiLangStory("en")`):
    - `Duel/DuelTable` `English`: `Turn 3`, `Your turn` / `Claude's turn`, the key hint bar, the hand-limit and sacrifice prompts, `You won!`; then a live switch to vi → `Lượt của bạn`.
    - `Pages/DuelPage` `English`: the lost-match notice and the reconnecting banner; the new-match and concede confirms have English titles and buttons.
    - `Panel/AgentPanel` `English`: `running`, `thinking…`, `Restart agent`; an item `Gọi [lá ẩn]` renders `Gọi [hidden card]`; an item equal to the seal renders the English seal. In vi the same items render byte-identical.
    - `Panel/ChatPanel` `English`: the chrome (`Chat with Claude`, placeholder, `Send`, statuses); a chat message stays as sent.
    - `Panel/CardDetail` `English`: the empty hint.
    - `Panel/ReasonBubble` `English`: a masked reason renders `[hidden card]`.
- [ ] **Step 2: Run** `npx vitest run --project unit src/utils/agentText.test.ts`, then the storybook project → FAIL.
- [ ] **Step 3: Implement.** Remove the last files from `PENDING`: `DuelTable.tsx`, `DuelPage.tsx`, `AgentPanel.tsx`, `ChatPanel.tsx`, `CardDetail.tsx` and `SidePanel.tsx`. `PENDING` is now empty. Read every touched file whole for strings with no diacritic (`xong`, `Chat`, `Log`).
- [ ] **Step 4: Run** the gates of Task 3, Step 4 → PASS.
- [ ] **Step 5: Commit** (explicit paths) with `feat(ui): duel table, page and side panels in English (WEB-026)`.

### Task 8: Records, the settings hint and the full gate

**Files:**
- Modify:
  - `ui/src/i18n/strayVietnamese.test.ts`: delete `PENDING`. The test now asserts that the set equals `STRAY_ALLOWED`.
  - `ui/src/i18n/vi.ts`: `settings.cardLang.hint` becomes `Áp dụng ngay, kể cả giữa ván.`
  - `ui/src/i18n/en.ts`: the same hint becomes `Applies at once, even mid-match.`
  - `TODO.md`:
    - Close `WEB-026` per writing-todo § "Closing an entry", in this commit: tick it and **move it out of `## Not done`**.
    - Its index row becomes `done`, summarising the outcome: "the whole UI follows `uiLang` except HowToPlay (`WEB-032`), closed 2026-12-…".
    - Add a `## Done` paragraph for the capability: an English interface, separate from the card languages.
    - The `awk` check prints nothing.
  - `docs/decisions.md` `## WEB-026`:
    - The progress note becomes the closing record.
    - PR 2 shipped what is listed below; one line each for the owner's PR 2 decisions (this plan's Q1–Q4 answers) and the golden line.
    - The language rule: chrome → `uiLang`; card text and served terms → `cardTextLang`; names → `cardNameLang`.
    - The hidden-mark render, the past-tense log, and the guards (`strayVietnamese.test.ts`, `TestSacrificeExplainMatchesCostLine`, `agentText.test.ts`'s mirror test, the English stories).
  - `docs/ui-keys.md` `## UI language`:
    - The "Still Vietnamese" bullet becomes: HowToPlay (`WEB-032`), series names, chat replies and the WebSocket error frames.
    - Add the language rule above.
    - Add the `fill` / `slot` log pattern.
    - Add `agentText` for the two server marks.
    - Add the guard: a new Vietnamese literal outside `ui/src/i18n` fails `strayVietnamese.test.ts`.
- [ ] **Step 1:** Write the records. Run the TODO audit → 0 errors.
- [ ] **Step 2: Run every gate** in Global Constraints, in order, with `make build` last. Then check:
  - `git status --short` shows no `??` and no `agent/lessons*` change;
  - `git diff main --stat -- internal/cards/testdata` shows 1 file, `1 +-`.
- [ ] **Step 3: Commit**
  ```bash
  git add ui/src/i18n/strayVietnamese.test.ts ui/src/i18n/vi.ts ui/src/i18n/en.ts TODO.md docs/decisions.md docs/ui-keys.md
  git commit -m "docs: English UI complete, WEB-026 closed"
  ```

## Owner questions (recommended answers are what this plan implements)

- **Q1. Which language does a served term inside a chrome sentence follow?**
  - Examples: the keyword in a window title, a counter name in the log, `Hiến tế` in the action menu.
  - **Recommended:** `cardTextLang`, by reusing the already-localized catalogue. This needs one rule, it re-types nothing, and it matches the counter pills, which have followed `cardTextLang` since `WEB-025`.
  - The cost: an English UI with Vietnamese card text reads `Summon (Hiến tế 2)`.
  - The alternative is a second, `uiLang`-localized keyword list passed alongside the first through `DuelPage` → `DuelTable` → every board component.
- **Q2. Countdowns and "Claude's card: you choose."** These follow `cardTextLang` today (`EFX-074` era).
  - **Recommended:** move them to `uiLang`, because they are chrome.
  - The `EnglishMode` story's countdown expectation changes to Vietnamese; its option labels stay English.
- **Q3. Rules lines and cost connectives** (`Phe`, `tên có`) are card text.
  - **Recommended:** `cardTextLang`, not `uiLang`. The spec does not say which. `TODO.md` calls them "connectives inside English card text", and the keyword labels next to them already follow `cardTextLang`.
- **Q4. WebSocket `{"type":"error"}` frames and chat sentinels.**
  - **Recommended:** leave them unmapped. They are English developer text in both languages today, and the spec leaves the decision to PR 2.
- **Q5. `settings.uiLangHint`** ("Trang, hộp thoại và thông báo lỗi").
  - **Recommended:** leave it word for word. It is incomplete but not false.
  - The only vi edit stays the stale card-language hint sentence.
