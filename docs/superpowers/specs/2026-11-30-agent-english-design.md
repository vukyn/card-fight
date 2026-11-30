# The agent reads and writes English only (`AGT-016`, closes `EFX-074`)

## Intent

The player chooses the language for themselves (`WEB-025`). The agent did not get that choice.
It reads English card names inside Vietnamese effect text, Vietnamese keyword labels, a
Vietnamese prompt and strategy, and Vietnamese decision option labels. The owner wants the
agent in **English only, reading and writing**, with Vietnamese kept for the human player.

## Owner decisions (2026-11-30)

1. **Option labels** get an English twin: `label_en` beside `label`, both in a script's
   `choice_options` and in the labels the engine builds. The agent reads the English one;
   `DecisionDialog` shows the one for the player's language. This settles `EFX-074`'s language
   problem, so `EFX-074` closes as superseded.
2. **The engine copy of a card is English.** `engine.Card`'s `Effect.Text` and `Card.Text`
   come from the English twin (`text_en`, already required for every card by
   `internal/cards/english_test.go`). Unit views carry counter labels in English. Keyword and
   faction `Label` in Go stay Vietnamese, because the UI's `/api/keywords` and `/api/factions`
   serve them; the prompt uses `LabelEN` / `ExplainEN`.
3. **The player reads the agent's own words in English**: play `reason`s, panel text and
   lessons. These stay Vietnamese:
   - the hidden-card mark `[lá ẩn]`;
   - the banter chat, which is a separate Claude talking to the player;
   - all UI chrome.

## What changes, by layer

- **Lua API v43:** `choice_options` entries are `{id, label, label_en, card?}`. `label_en`
  has the same rules as `label` (1-60 characters) and is **required**: a missing or empty one
  is the same script error as a missing `label`. Every shipped script (33 files) gets one.
  Labels built from card names use the English name in both, e.g. `label = "Goblin Queen (ô 1)"`,
  `label_en = "Goblin Queen (slot 1)"`.
- **Engine:**
  - `ChoiceOption.LabelEN` (`json:"label_en"`), checked by `ValidateOptions`.
  - Engine-built options carry both: "Bỏ qua"/"Skip", "Ô n"/"Slot n", "Tấn công"/"Attack",
    "Phòng thủ"/"Defense", "<name> (ô n)"/"<name> (slot n)"; a trap's name is the same in both.
  - The decision answer event carries `label_en` next to `label` (`Event.LabelEN`).
- **What the agent sees** (`internal/mcpserver`): every option and every decision event goes out
  with `label` set to the English label, and no `label_en` field. The human seat's WebSocket
  gets both fields unchanged.
- **Cards** (`internal/cards`):
  - `Effect.Text` and `Card.Text` in the engine copy are the English twin, with `{card:id}`
    resolved to English names.
  - `loc` keeps both languages for the UI, which already localises every card from `loc`
    (`ui/src/utils/localize.ts`).
  - `UnitCounter.Label` in views is `LabelEN`.
  - `agent_text.golden.json` is regenerated on purpose (owner decision 2). The diff must change
    only `text` fields and the counter labels.
- **Prompt and its inputs** (`internal/agent`):
  - `claude.md.tmpl` is rewritten in English, using `LabelEN` / `ExplainEN` for keywords and
    factions (and conditions).
  - `agent/strategy.md` is translated to English.
  - The empty-section placeholders and the post-game review prompt are in English.
  - The prompt tells the agent to write every `reason`, its visible text and its lessons in
    English.
  - The MCP tool descriptions drop their Vietnamese terms.
  - `agent/lessons.md` is **not** touched: it is model-written runtime state, and the next
    review rewrites it in English.
- **UI** (`ui/src`):
  - `DecisionDialog` shows `label_en` when the text language is English; the countdown's
    "first option" name follows suit.
  - `describeEvent`'s option-label merging and its "(của bạn)" side swap also work with the
    English labels ("(yours)").
  - Counter labels arrive in English, so the Vietnamese UI looks them up by id in
    `/api/counters`.
  - The human's log keeps describing the agent's English reasons as they are.

## Non-goals

- Translating UI chrome, log sentences or HowToPlay (`WEB-026`).
- Any change to the banter chat. Its prompt stays Vietnamese; it will quote English agent
  reasons, which is fine.
- Rewriting `agent/lessons.md` by hand.

## Risks and guards

- **Hidden information:** `label_en` must name the same thing as `label`. A private option
  never gains information: the agent seat already sees the same options, and the opponent sees
  none. `TestPrivateDecisionNoHandLeak` and friends stay green.
- **Masking** (`AGT-010`/`AGT-017`) still works. English names are masked by the English pass,
  and Vietnamese names stay masked for whatever the agent still writes in Vietnamese.
- **The golden diff** is reviewed by hand. Expected: every `text` becomes its English twin and
  each counter `label` becomes English; nothing else moves.
- **A scan test** fails when a shipped `choice_options` table has a `label` without a
  `label_en`. A runtime test runs every script's options through the sandbox (the existing card
  tests) with the requirement on.
