# Bay (flying) and Celestial Dragonkin (`RUL-013`) — design

Date: 2026-11-27. Owner answers 2026-11-27: name **Celestial Dragonkin**; build the card with the rule.

## Intent

Thiên long nhân (`EFX-032`) attacks the opponent's HP even while they have monsters. The engine lets a
monster attack directly only when the defender's field is empty.

## Rules

- **Card data:** `flying: true` (monster cards only; never a token, spell or trap; a load error
  elsewhere), engine-owned like `taunt` and `undying`; omitted in JSON when false.
- **Keyword:** live keyword `flying`, label **Bay**, its own colour token `keyword.flying`; not a
  trigger and not in-text (a card-data rule like `taunt`). Explain: a Bay monster may attack the
  opponent's HP directly even while they have monsters, but never past Khiêu khích.
- **Attack listing (`attackActions`):** for an attack-stance unit that can attack, when the defender's
  field is **not** empty and the defender has **no** taunt monster, a Bay unit gets
  `attack:<i>:direct` **in addition to** its monster targets (listed after them). While the defender
  has a taunt monster, a Bay unit may attack only taunt monsters, like any attacker (`RUL-006`). An
  empty field is unchanged (direct only).
- The direct attack resolves through the existing direct-attack path (damage = effective ATK; `after_attack`,
  Thu hồi as today; Tiêu diệt never fires). A trap window opens as for any declared attack; Ancient Oath's
  gate needs a target, so it does not fire on a direct attack.

## The card

| id | no | name / name_vi | stats | rarity | faction | cost | data |
|---|---|---|---|---|---|---|---|
| `celestial_dragonkin` | 39 | Celestial Dragonkin / Thiên Long Nhân | 3/3 | rare | dragon | Hiện diện (Phe Rồng) | `flying: true`, no effects, no script |

Printings `normal`, `foil`; image added when the owner sends art. Number 39 is the next free number on
main; another branch (`five-ready-cards`) also adds cards, so the number is fixed at rebase.

## Agent and UI

- Prompt: Bay explained (direct attack past monsters, not past Khiêu khích; `legal` lists it); the card line.
- UI: the `Bay` chip in `flagLines` after Khiêu khích; theme token; keyword fixture and the rules-guide story
  list; HowToPlay (md + dialog). The UI reads `legal`; no targeting code.

## Left to the builder

Test names, the colour value, explain wording within the meaning above.
