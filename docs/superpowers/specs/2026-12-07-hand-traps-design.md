# Hand traps, Night Owl and Lookout Tower (`RUL-030`, `EFX-082`)

Date 2026-12-07. Lua API v63.

Renumbered to v64 at rebase: main took Lua API v63 (`EFX-080`) and MYT 99-101; the cards are MYT 102-105.

## Owner answers (2026-12-07)

- **Events:** a hand window opens when the opponent activates an effect, which is every chain link. That holds in every turn.
- **Price:** the card goes from the hand to the graveyard. Each player uses at most one "Từ tay" card per turn.
- **Hiding:** the window opens always (A).
- **Scope:** the rule, two new mercenaries (Moth Spirit, Hush Crow), Night Owl, and Lookout Tower (closes `EFX-082`).
- **Night Owl:** its activation is tied to the window: "khi đối thủ kích hoạt hiệu ứng".

The art is drawn by the owner from the prompts given 2026-12-07.

## Intent

Today only a set trap answers on the opponent's turn. Yu-Gi-Oh's hand traps (Ash, Droll, Maxx "C") answer from the hand. `CRD-028` planned cards for those roles, and Omen Comet waits on the rule.

## The rule

### Trigger `from_hand`

`from_hand` = "Từ tay" / "From hand" is a monster-only trigger, with keyword colour token `keyword.from_hand`. A monster that lists it may still be summoned normally.

### The window

The chain window (`window: "chain"`, private, decider = the side that does not control the top link) opens when `push` adds a link and either holds:
1. the answerer has a set `opp_effect` trap whose gate is open, as today;
2. the answerer's hand is not empty **and** the answerer has not used a "Từ tay" card this turn.

Both facts in rule 2 are public: the hand count is public, and a used hand trap was revealed. So whether the window opens says nothing about the hand.

The window's options are:
- `trap:<zone>`, as today;
- `hand:<idx>` for each hand card that lists `from_hand`, is handled by a script, and whose `can_trigger` passes (`ctx.event.link`, as `opp_effect`); label = card name, `card` = its id;
- `skip`.

A window holding only `skip` is still opened.

### Answering `hand:<idx>`

The answer runs in this order:
1. **Cost.** The card leaves the hand for the graveyard. Its Xuống mộ fires as for any card reaching the graveyard.
2. **Event.** A public event `hand_trap` {player, card} is emitted.
3. **Mark.** `Game.handTrapUsed[p]` is set; it resets at every turn start, for both players.
4. **Link.** A new link (kind `hand`, card = the hand card, trigger `from_hand`) is pushed. The other side may answer it, as any link.

On resolve, the link emits `effect` (`detail` `from_hand`) and runs `on_trigger(ctx)`. The result shape is that of an `opp_effect` trap: `negate`, `opp_draw`, `ward`, plus two new keys:
- **`deck_lock = true`:** until the end of this turn, the opponent of the hand trap's owner adds no card from the deck to the hand by an effect. While it holds:
  - `draw` (and Nullify's `opp_draw`), `search` and `take_revealed` do nothing for that player and return 0 / no error;
  - a blocked draw never loses;
  - the turn's own draw phase is not an effect, so it is not blocked;
  - the lock emits a public event `deck_lock` {player = the locked side}.
- **`summon_draw = n` (1..2):** for the rest of this turn, each time the opponent of the owner Special Summons a monster, tokens included, the owner draws 1, at most n in total. An empty deck loses, as every effect draw does (`RUL-032`).

A negated hand link does nothing. Its cost and its mark stay spent.

### The opponent's special summons (`EFX-082`)

The engine counts each player's Special Summons per turn. A "Special Summon" here is every summon that is not a Triệu hồi thường:
- `summon_card` / `summon_self` placements;
- summon-trap summons;
- tokens;
- `summon_opp`.

A continuous spell may list the new trigger `opp_special_summon` = "Khi đối thủ Triệu hồi ĐB" / "When the opponent Special Summons" (continuous spells only). Each time the zone owner's opponent Special Summons a monster, it is raised as a link for the zone (no source unit). `ctx.event` carries:
- `count`: the opponent's Special Summons so far this turn, this one included;
- `card` = `{id, name, faction}`;
- `opp_turn`: a boolean, true when it is the opponent's turn.

It has `on_turn_start`'s powers (`draw`, `heal`, `damage`, getters).

### Auto-skip

A window with only `skip` is answered at once:
- **Agent seat:** `internal/match` plays `choose:skip` for it, without waking the agent.
- **Human seat:** the UI sends `choose:skip` at once when a chain window offers only `skip`.

The opponent may notice the delay when Claude has a real choice. The owner accepted that.

## Cards (MYT 102-105, faction-less, art from the owner)

| card | data | script |
| --- | --- | --- |
| Moth Spirit / Hồn Bướm Đêm (`moth_spirit`, 102, rare 0/2) | effect `from_hand` | `can_trigger`: `ctx.event.link.card.type == "spell"`; `on_trigger`: `{ negate = true }` |
| Hush Crow / Quạ Câm (`hush_crow`, 103, rare 1/1) | effect `from_hand` | `on_trigger`: `{ deck_lock = true }` |
| Night Owl / Cú Mèo Canh Đêm (`night_owl`, 104, rare 1/1) | effect `from_hand` | `can_trigger`: it is the opponent's turn (`ctx.phase` / turn owner read); `on_trigger`: `{ summon_draw = 2 }` |
| Lookout Tower / Chòi Canh (`lookout_tower`, 105, rare continuous spell, `turns: 3`) | effect `opp_special_summon` | `on_opp_special_summon`: if `ctx.event.opp_turn` and `ctx.event.count == 1`, then `draw(owner, 1)` |

Texts:
- **Moth Spirit:** "Từ tay, khi đối thủ dùng 1 lá Phép: bỏ lá này vào mộ, vô hiệu lá Phép đó."
- **Hush Crow:** "Từ tay, khi đối thủ kích hoạt hiệu ứng: bỏ lá này vào mộ; đến hết lượt, đối thủ không thêm được lá nào từ deck lên tay bằng hiệu ứng."
- **Night Owl:** "Trong lượt đối thủ, khi đối thủ kích hoạt hiệu ứng: từ tay, bỏ lá này vào mộ; đến hết lượt, mỗi khi đối thủ Triệu hồi ĐB 1 quái, bạn rút 1 lá (tối đa 2)."
- **Lookout Tower:** "Tồn tại 3 lượt. Mỗi lượt đối thủ: lần đầu đối thủ Triệu hồi ĐB, bạn rút 1 lá."

Each gets an English twin. The shipped wording in `docs/factions/shared.md` updates for Night Owl. Write the card text without a leading keyword label if the loader refuses one.

## Agent, UI, docs

- **Prompt:** the hand window (`choose:hand:<idx>`, once per turn, the card goes to the graveyard), the two result keys, and the four cards. The agent golden is regenerated (owner-approved).
- **UI:**
  - `DecisionDialog` lists the hand options with the card face;
  - the chain-window auto-skip;
  - log lines for `hand_trap` and `deck_lock`;
  - the keyword chips;
  - HowToPlay + `HowToPlayDialog`.
- **Docs:**
  - `docs/mechanics.md` § chains, and `docs/lua-api.md` (v63);
  - `docs/decisions.md`;
  - TODO closes `RUL-030` and `EFX-082`, and updates `CRD-028` and Omen Comet's line (still `EFX-078`, `EFX-079`);
  - `docs/card-design.md` register;
  - `docs/factions/shared.md`.

## Review focus

1. **No leak.** With an empty hand, no window opens. With a used mark, the window opens only for a set trap, as before. The opponent's view of an open window carries no options. Opening never depends on the hand's content.
2. **Once per turn.** The mark blocks a second `hand:` the same turn, and resets next turn for both players.
3. **Deck lock.** Draw-phase draws still work under the lock. A blocked effect draw from an empty deck does not lose.
4. **Night Owl.** It counts tokens and stops at 2. Lookout Tower draws only on the first opponent Special Summon of each opponent turn, and stops after its 3 turns.
5. **Auto-skip.** It never answers a window that holds a real option, for either seat.
