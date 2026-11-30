# Thu hồi by effect, to hand or deck (`EFX-060`, `EFX-073`)

Date: 2026-11-30. Status: approved by the owner ("duyệt").

## Intent

Only Thu hồi after attacking (Shadow Assassin) and Goblin Trap can send a monster back to a hand;
nothing sends one into a deck. Two approved Tây Du cards need both: Princess Iron Fan (Mỗi lượt,
send an opponent's monster to its owner's hand) and Purple-Gold Gourd (a trap that sends the
attacker into its owner's deck). The owner agreed (2026-11-30) that **Thu hồi** becomes one
general term: *a monster leaves the field to its owner's hand (random position), or, when the
text says "về deck", into its owner's deck, which is shuffled; it is not a destroy.*

## Goals

1. One engine path `recall(p, slot, to)` with `to` = `hand` | `deck`.
2. Lua API v42: `ctx.recall(player, slot, to)` and two new `attacked` trap result keys.
3. Thu hồi as a general keyword, coloured in effect text; Shadow Assassin's chip reads
   "Sau khi tấn công: Thu hồi".
4. Ship Princess Iron Fan (MYT 36) and Purple-Gold Gourd (MYT 37) with the owner's art.

## Non-goals

Sóng Thần (needs `RUL-020`); Golden & Silver Horn Kings (needs `EFX-058`); Bình Hồ Lô's
"draw 1" clause is built but matches nothing until that card ships.

## Approaches

- **A (chosen):** the trap's draw is a result key (`draw = 1..2`) the engine applies; trap hooks
  stay read-only.
- B: let trap hooks call `ctx.draw`. Rejected: breaks the read-only rule every trap follows.

## Design

### Engine: `recall(p, slot, to)`

- Goes through `leaveField` (equips detach to the graveyard, as on every leave). Not a destroy:
  no Bị phá, no Xuống mộ, no `destroy` event; Bất tử, Arcane Ward and turn wards do not stop it.
- `hand`: the existing `returnToHand` (random position `g.rng.IntN(len(hand)+1)`, event `return`
  with `hand_idx`, owner-only in `ViewEvents`).
- `deck`: the card is added to its owner's deck, the deck is shuffled with `g.rng`; events
  `return` {player = owner, card, slot, detail `"deck"`} then `shuffle` {player = owner}.
- A **token** goes nowhere: event `return` with `detail` `"token"`, nothing added.
- After game over it does nothing. Unit state (bonuses, counters, mods, locks) is lost.
- The existing Shadow Assassin recall and Goblin Trap `return` go through the same function
  (`to = hand`); their behaviour is unchanged (pinned by their current tests).

### Lua API v42

- `ctx.recall(player, slot, to)`: `player` 0/1, `slot` a 0-based occupied slot, `to` `"hand"` or
  `"deck"`. Allowed only in `on_choice` with `ctx.trigger` `per_turn` or `cast`; a script error
  elsewhere, for a bad argument or an empty slot (nothing moves).
- `attacked` trap `on_trigger` result gains:
  - `attacker = "hand" | "deck"`: Thu hồi the attacker (if still the same unit in its slot and
    the game goes on); the attack is not resumed. Invalid (whole result counts `{}`, logged) with
    `cancel`, a non-empty `redirect`, a non-zero `attacker_atk`, `target_def`, `destroy` or `ward`.
  - `draw = n` (integer 1..2): the trap's owner draws `n` after the result is applied, through the
    normal draw (an empty deck draws nothing, never loses). Valid alone or with any valid result.
- Order on the answer: `trap` → `effect` → `on_trigger` → the trap leaves its zone (as today) →
  `attacker` recall → `draw` → the attack resumes only if the attacker is still there.
- A negated trap (chain) applies neither key.

### Keyword

- `recall` ("Thu hồi") explain becomes the general meaning (VI + EN, `GLOSSARY.md` twin), and it
  is coloured in effect bodies (`effectTerms`) like the in-text terms, while staying a card-data
  rule for Shadow Assassin (`recall: true`).
- Shadow Assassin's chip (`flagLines`, `ui/src/utils/rulesLines.ts`) reads
  "Sau khi tấn công: Thu hồi" (EN "After attacking: Recall").
- Rules text in `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).

### UI

- Log lines (`describeEvent`): `return` with `detail` `deck` → "<card> bị Thu hồi về deck";
  `token` → "<card> bị Thu hồi và biến mất"; the hand case keeps its current line.
- `boardEffects`: a `deck` return flies to the owner's deck pile; a token return has no flight.

### Cards (`data/cards/myt.yaml`, Phe Tây Du)

| no | id | name / name_vi | type | data | effect |
|---|---|---|---|---|---|
| 36 | `princess_iron_fan` | Princess Iron Fan / Thiết Phiến Công Chúa | monster, rare, 3/3 | `normal` + `foil` | `per_turn`: "Thu hồi 1 quái đối thủ (Quạt Ba Tiêu)." `can_activate` needs an opponent unit; public step `slot:<n>` "<name> (ô n+1)" over every opponent unit (tokens included), no skip; then `ctx.recall(opp, slot, "hand")`. |
| 37 | `purple_gold_gourd` | Purple-Gold Gourd / Bình Hồ Lô | trap, epic | `normal` + `foil` + `fullart` | `attacked`: "Thu hồi quái tấn công về deck của chủ nó. Có Kim Giác Ngân Giác trên sân: rút 1 lá." No gate; `on_trigger` returns `{attacker = "deck"}`, plus `draw = 1` when `own_field()` holds "Golden & Silver Horn Kings". |

Art: owner-made, saved at the scratchpad and converted `cwebp -q 88 -crop 0 0 896 1040` to
`data/cards/images/<id>.webp`, prompt records in `data/cards/art/<id>.md` (prompts as given
2026-11-30). Bull Demon King's grant now reaches Princess Iron Fan.

### Agent and docs

Prompt (`claude.md.tmpl`): Thu hồi general meaning, Princess Iron Fan, the gourd's window;
`TestPromptRecall`. CLAUDE.md (v42 bullet, Bất tử and Thu hồi section), TECHNICAL_OVERVIEW,
card-design register, TODO (`EFX-060`, `EFX-073` done; `CRD-013` count 25), decisions record.

## Builder calls

A token recalled vanishes (event detail `token`); `ctx.recall` may target either side; `draw` is
capped at 2; the Princess step has no skip (an activation is a choice already).

## Art prompts

Princess Iron Fan (`princess_iron_fan`), reference image `red_boy.webp`:

```
Fantasy trading card illustration of "Princess Iron Fan", the fierce demon princess from the classic Chinese tale Journey to the West, wife of the Bull Demon King and mother of the fire child. A proud, elegant woman with long black hair in an ornate high bun pinned with golden hairpins and a red jewel, sharp determined eyes, wearing flowing layered robes of deep crimson and dark plum embroidered with gold flame patterns, a golden belt and fully covering sleeves. She swings a giant palm-leaf fan of dark green with a gold-bound handle, and a roaring spiral gale bursts from it, sweeping sand, leaves and sparks across the scene and blowing everything away from her. She stands on a rocky ledge before a cave mouth on a burning red mountain, her robes and hair whipping in the wind under a smoky orange sky. Commanding, fierce, graceful mood, fully clothed, dignified, not cartoonish. Character centered, full body, filling most of the frame. Painterly fantasy trading card illustration, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

Purple-Gold Gourd (`purple_gold_gourd`), reference image `sun_wukong.webp`:

```
Fantasy trading card illustration of "Purple-Gold Gourd", a magical treasure gourd of the demon kings from the classic Chinese tale Journey to the West. A large calabash gourd of deep purple lacquer banded and capped with ornate gold, a red silk tassel tied at its neck, floating tilted in mid-air with its stopper open. A powerful swirling vortex of violet and golden light pours into its mouth, pulling in streaks of wind, dust and a faint glowing silhouette of an armoured warrior being drawn inside. Background: a dark mountain cave lit by the gourd's glow, drifting clouds and sparks. No other person. Mysterious, powerful, inescapable mood. Object centered, filling most of the frame. Painterly fantasy trading card illustration, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```
