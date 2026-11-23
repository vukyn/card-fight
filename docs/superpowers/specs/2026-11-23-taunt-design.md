# Card Fight: the Khiêu khích keyword (`RUL-006`)

Date: 2026-11-23. Short design for a small change. The owner approved it in conversation and asked for it to be built after `RUL-005` (#34) merged.

## Purpose

The owner wants a keyword **Khiêu khích** (taunt): while the opponent has a monster with Khiêu khích on the field, you may only choose such monsters as attack targets.

## Rules

- A card's YAML may say `taunt: true`. Tokens cannot have it, because the token data has no such key.
- While the defending side has one or more Khiêu khích monsters on the field, in either stance, the attack targets are only those monsters. With several, any of them may be chosen.
- Direct attacks are unaffected. A direct attack exists only when the defender's field is empty, so no Khiêu khích monster can be there.
- It combines with `RUL-005`. A monster that has both Khiêu khích and `self_destruct: [targeted]` forces the attack onto itself, then self-destructs before battle and absorbs the attack. This is intended.
- No shipped card gets Khiêu khích here. The owner assigns it later, like summon prices.

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. An engine rule declared in card data** (`taunt: true`; `attackActions` filters targets) | One small engine change, and the legal list stays the single authority. The UI target step and the agent follow it automatically. | ✅ |
| B. A Lua effect | Lua has no trigger at target selection, so the sandbox would have to be widened (an owner decision). It is more code for a static rule. | |

## What changes

- **`internal/cards` / `internal/engine`:**
  - YAML `taunt` (bool, cards only) becomes `engine.Card.Taunt` (`json:"taunt,omitempty"`).
  - `attackActions` lists only Khiêu khích targets while any exist on the defender's field.
- **Keyword:**
  - id `taunt`, label "Khiêu khích", colour token `keyword.taunt` (blue, proposed);
  - explain: "Khi quái này còn trên field, đối phương chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công.";
  - live.
- **Agent:** the prompt, the `play` tool description and `strategy.md` state the rule.
- **UI:**
  - `RulesText` shows a "Khiêu khích" chip line, first, before the cost, with its tooltip.
  - `rulesLines` gains that line.
  - Target selection needs no change, because it reads `legal`.
- **Guide and docs:**
  - `HowToPlayDialog` battle rules and `docs/HowToPlay.md` say the same rule.
  - Also update `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, and `TODO.md` (`RUL-006`).
