# WEB-024: a decision option shows the card it names

Owner approval 2026-11-30 (in chat: "có gán, duyệt"). Short design: the approach and the design below were
approved as proposed, with the board-unit picks included.

## Why

Raised by the owner 2026-11-29: "khi chọn bài trong danh sách thì hiện cả ảnh bài luôn, hiện tại chỉ có tên nên hơi
khó hình dung". A decision option is `{id, label}`; the card it names is buried in the script's id, so the dialog can
only print a name.

## Goals

- An option that names a card (hand, deck, graveyard, revealed top, own/opponent's face-up spell, a monster on the
  board) carries that card's catalog id, and `DecisionDialog` shows the card.
- No hidden information leaks: a card the other seat may not see never reaches it through this field.

## Non-goals

- Translating option labels (`WEB-025`); the agent's choice text is unchanged (it still picks by label).
- Showing the exact printing (fullart / manga) of the copy: the catalog art of the card id is enough.
- Engine-built trap options (`trap:<zone>`): the dialog already shows their card from the decider's own zones.

## Approaches

1. **(chosen) An optional `card` field on the option, set by the script** — `{id, label, card}`. Explicit, validated,
   one field for every script.
2. Parse the card out of the option id in the UI — rejected: every script spells ids differently (`card:<id>`, a bare
   id, `hand:`/`deck:`, `top:<pos>`, `slot:<n>`).
3. Match the label to a card name — rejected: names collide and labels carry suffixes (" từ tay", " (ô 2)").

## Design

**Engine (`internal/engine`)**
- `ChoiceOption` gains `Card string` with `json:"card,omitempty"`.
- `ValidateOptions` checks a non-empty `Card` is a well-formed id (same charset and length rule as option ids).
- `viewDecision` already empties the options of a private decision for the seat that does not decide, so `card`
  follows the options; `TestPrivateDecisionNoHandLeak` (`internal/mcpserver/decision_test.go`) asserts no card id of
  the decider's hand reaches the other seat through it.
- Engine-built `slot:<n>` options (`trap.go`, a trap's board pick) set `Card` to the unit's id.

**Lua (`internal/effects`)**
- `readOptions` reads an optional string `card`; a non-string is an error naming the option.
- The runner rejects a `card` that is neither a card in the loaded pool (`meta`) nor a token id; the decision is
  dropped like any invalid option list (logged).
- Lua API version bumps by one (next free number on main at merge time; v40 if nothing else lands first).

**Scripts** — every `choice_options` whose option names a card sets `card`:
- hand / deck / graveyard / revealed picks: `c.id` (Goblin Queen, Goblin Village, Grave Calling, Wayfinding, Dragon
  Tomb, Guanyin, Lucky Rummage, Blood Resurrection, Goblin Rally, Jade Emperor, Fortune Reading, Squire, and any other
  the survey finds);
- board-unit picks (`slot:N`, `sac:N`): `unit.id` (Binding Roots, Declaration of War, Dragon Heart, Five Elements
  Mountain, Golden Bamboo, Goblin Elder, Goblin Village, Taishang Laojun, Treant, …);
- spell-zone picks (Gust, Goblin Village): `spell.id` **only when `face_down` is false**. A face-down card's option
  never carries `card` — the script can read the id, the player must not. A test pins this.

**UI (`ui/src/components/duel/DecisionDialog.tsx`)**
- `ChoiceOption` type gains `card?: string`.
- The left `CardDetail` shows the focused option's card when it has one (looked up in `catalog`), else the source
  card as today; trap and chain windows keep their own lookup.
- Each option row with a `card` shows a small art thumbnail before the label.
- Stories: a hand pick with faces, a mixed list (cards + Bỏ qua), a face-down spell pick without a face.

## Left to the builder

- Thumbnail size and the exact CardDetail swap behaviour on mouse hover vs keyboard focus (focus is required;
  hover is optional).
- Agent prompt: no change needed unless a test or doc lists the option fields.
