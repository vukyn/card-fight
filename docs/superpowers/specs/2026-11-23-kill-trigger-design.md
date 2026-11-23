# Card Fight: the Tiêu diệt trigger and Legendary Dragon (`EFX-004`)

Date: 2026-11-23. Short design. The owner approved it in conversation, and ordered: this first, then activated effects ("Dưới mộ", "Mỗi lượt") as a separate piece of work.

## Purpose

The owner wants Legendary Dragon to cost **Hiến tế (2)** and to grow: "each time it destroys a monster, +1 ATK". That needs a new trigger keyword **Tiêu diệt**, and the first way to change a monster's stats on the field.

## Rules (owner-approved)

- **Tiêu diệt** fires when this monster **attacks** and the battle destroys the defending monster while this monster survives.
  - It does not fire on a direct attack, on a tie where both monsters are destroyed, or when this monster is defending.
  - Destroying a token counts.
- **Order inside one attack:**
  1. the battle resolves;
  2. the destroyed defender fires Bị phá, then Xuống mộ;
  3. the attacker fires Tiêu diệt;
  4. then `after_attack` self-destruct is checked (`RUL-005`).
- **ATK bonus:**
  - A field monster can carry a bonus. Its effective ATK is base ATK + bonus, capped at 99, and every battle uses the effective ATK.
  - The bonus belongs to the unit on the field. It is lost when the monster leaves the field, so the card in the graveyard has its base ATK.
- **Legendary Dragon:** `cost: {sacrifice: 2}`, and the effect "**Tiêu diệt:** +1 ATK."

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. A Lua trigger `on_kill` plus `ctx.add_atk(n)`; the engine stores the bonus on the unit** | It is a card effect, so it goes where card effects go (Lua). The new API is narrow: it only raises the source unit's ATK. This is a sandbox widening, which the owner approved. | ✅ |
| B. An engine keyword rule ("gains +1 ATK per kill") | No Lua change, but it hard-codes one card's effect into the engine, and the next "on kill" effect needs engine code again. | |

## What changes

- **Data:** `effect.trigger` accepts `kill`. A card with trigger `kill` must define the hook `on_kill`, using the same load checks as the other triggers.
- **Lua:**
  - Hook `on_kill(ctx)` gets the same `ctx` as the other triggers.
  - New `ctx.add_atk(n)` takes an integer 1-9. It is allowed only in `on_kill` (a script error elsewhere). It raises this unit's ATK bonus, with effective ATK capped at 99. It does nothing if the unit is gone.
- **Engine:**
  - `Unit.ATKBonus` (`json:"atk_bonus,omitempty"`).
  - Battle math uses the effective ATK.
  - `Effects.OnKill(api, owner, card)`, with the source slot known to the effect API.
  - A new event `buff` (Player owner, Card, Slot, Amount = ATK gained).
- **Keyword:** `kill` "Tiêu diệt", colour token `keyword.kill` (deep pink, proposed), live. Explain: "Kích hoạt khi quái này tấn công và phá được một quái của đối phương."
- **Agent:** the prompt explains Tiêu diệt and `atk_bonus` in the view (effective ATK = `card.atk` + `atk_bonus`). The `play` description and the chat event labels also change.
- **UI:**
  - A field card shows its effective ATK with a visible "+N" mark. The card detail shows e.g. "ATK 11 (9+2)".
  - The log has a line for the `buff` event.
  - `RulesText` shows the Tiêu diệt chip, through the keyword system.
- **Guide and docs:**
  - The trigger table gains the row "tấn công và phá được quái → Tiêu diệt".
  - The keywords list grows to seven.
  - Update `docs/HowToPlay.md`, `CLAUDE.md` (the Lua API), `docs/TECHNICAL_OVERVIEW.md`, and `TODO.md` (`EFX-004`).
