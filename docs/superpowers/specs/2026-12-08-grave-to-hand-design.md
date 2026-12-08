# Graveyard to hand: `ctx.grave_to_hand` and six recycling cards (EFX-092)

Owner-approved 2026-12-08 (the `CRD-034` list, then this design "duyệt theo đề xuất").

## Why

`CRD-034`: most decks cannot get anything back from the graveyard, and no effect returns a card to the hand. The
owner fixed ten recycling cards; six of them need a graveyard → hand call (and Gleaning needs `grave_to_deck` in a
spell). This item adds the call and ships those six cards.

## Goals

### Engine and Lua API (v71)

- **`ctx.grave_to_hand(id)`**, one non-empty string:
  - takes the **oldest** card with that id from the **owner's own** graveyard — a monster, spell or trap; never a
    token or a created card;
  - keeps the Dưới mộ marks aligned (`dropGraveMark`);
  - inserts it at `g.rng.IntN(len(hand)+1)` (no deck shuffle);
  - emits the public event `grave_to_hand` {player, card, hand_idx}: both seats see the card, only the owner sees
    `hand_idx` (the `search` rule in `ViewEvents`);
  - allowed in `on_choice` with `ctx.trigger` `cast`, `destroyed`, `graveyard`, `summoned`, `per_turn` (the
    `search` set, `engine.SearchTrigger`) and in `on_ally_destroyed`; a script error anywhere else;
  - in `on_ally_destroyed` it takes the **newest** copy of that id instead (the card that just arrived);
  - a missing card, a token or created card, a bad argument: script error, nothing moves (`ErrBadDeckMove`);
  - after game over: nothing;
  - Hush Crow's `deck_lock` does **not** block it (the lock is deck → hand);
  - not a draw: no `draws: true` label on a line that only returns from the graveyard.
- **`ctx.grave_cards`** gains `kind` (`monster` default | `spell` | `trap` | `card`), combinable with one of the
  existing filters, like `deck_cards`. `grave_cards{}` keeps meaning every monster. Unknown kind: script error.
  Faction / name filters on `spell` match by name only where a spell has no faction (Presence rules unchanged).
- **`ctx.grave_to_deck`** is also allowed in `on_choice` with `ctx.trigger == "cast"` (behaviour unchanged).
- **`ctx.event.destroyed`** in `on_ally_destroyed` gains `owner` (0/1): the player whose graveyard the card went to
  (a foreign unit goes home, `RUL-021`).
- **UI:** `describeEvent` log line and a `boardEffects` effect for `grave_to_hand`, shaped like `grave_to_deck`;
  `internal/chat/prompt.go` describes it like `grave_to_deck`.

### Cards

Texts verbatim from `docs/factions/*.md` § Planned cards (`CRD-034`).

| card | id | no | kind · rarity | script |
| --- | --- | --- | --- | --- |
| Hatchery Keeper / Người Giữ Tổ Rồng | `hatchery_keeper` | BAS 12 | monster common 1/4, dragon | `summoned` offer, public, only when a Dragon Egg or Dragon Whelp is in the graveyard; options = those present; no skip |
| Acorn Keeper / Sóc Giữ Hạt | `acorn_keeper` | BAS 40 | monster common 1/3, forest | `destroyed` offer, public; options = Forest monsters in the graveyard except `acorn_keeper`; no skip |
| Scavenge / Hôi Của | `scavenge` | BAS 24 | instant spell common, goblin | `can_cast`: a Goblin monster in the graveyard; two public steps, the second with skip |
| Gleaning / Mót Lúa | `gleaning` | BAS 74 | instant spell rare, no faction | `can_cast`: ≥3 monsters in the graveyard (copies count); three public steps (`grave_to_deck`), then `draw(owner, 2)`; line labelled `draws: true` |
| Turtle Claw / Móng Thần Kim Quy | `turtle_claw` | MYT 37 | instant spell rare, lac_hong | `can_cast`: a Divine Crossbow or a Lạc Hồng monster in the graveyard; with a Crossbow it is taken (no choice); otherwise one public step over Lạc Hồng monsters |
| Book of Life and Death / Sổ Sinh Tử | `book_of_life_and_death` | MYT 70 | continuous spell epic, tay_du, `turns: 3` | `can_cast`: an own Tây Du monster on the field; `on_ally_destroyed`: when `destroyed.faction == "tay_du"` and `destroyed.owner == ctx.owner` and the id is in the graveyard, `grave_to_hand(id)` |

- Printings: normal + foil for each (no fullart; none is legendary). Art: one image per card from the owner, with a
  record in `data/cards/art/<id>.md`.
- A token never triggers Book of Life and Death (no faction).

### Numbering (owner, 2026-12-08: "đánh số lại, chen vào giữa")

Card numbers keep the `CRD-032` order (factions in `engine.Factions` order, faction-less last), so each new card
is **inserted at the end of its faction's block** and every later card of the series moves up:

- BAS: Hatchery Keeper 12 (after the Rồng block), Scavenge 24 (Goblin), Acorn Keeper 40 (Rừng), Gleaning 74
  (faction-less, last); 59 shipped BAS cards move (e.g. Knight Commander 45 → 48, Single Banner 70 → 73).
- MYT: Turtle Claw 37 (after Lạc Hồng), Book of Life and Death 70 (after Tây Du); 78 shipped MYT cards move
  (e.g. Sun Wukong 37 → 38, Bottomless Well 114 → 116).
- Ids, art files and collections (keyed by card id) do not change. Live references to numbers move with them
  (YAML `no:`, test pins, `docs/factions/*.md` by `make faction-docs`, `docs/card-design.md`, `docs/mechanics.md`,
  `docs/lua-api.md`, `docs/TECHNICAL_OVERVIEW.md`, `docs/card-watchlist.md`, open `TODO.md` entries). Records keep
  the old numbers (`docs/decisions.md`, `docs/superpowers/`, art records' headers), as after `CRD-032`; the new
  `EFX-092` record says so.
- The four other planned `CRD-034` cards (`CRD-037`, `EFX-093`) get their numbers the same way when they are built;
  their planned rows stop naming a number.

## Non-goals

- `EFX-093` (Oath of Two Blades, `special_by_tag`) and `CRD-037` (the three cards today's engine builds).
- No per-turn limit on Book of Life and Death (no zone counter).
- No change to `has_card`, `deck_lock`, or the `draws` labelling rule.

## Constraints

- Hidden information: the graveyard is public, so every graveyard pick is a public step; the hand index of the
  returned card never reaches the other seat (view, MCP, log).
- Deterministic: the only random draw is the hand insert index from `g.rng`.
- Gates: `go test ./cmd/... ./internal/... -race`, `gofmt -l internal cmd`, `cd ui && npx tsc -b && npx eslint .`
  (2 known errors CardArt.tsx, ShopPage.tsx; 1 known warning GameLog.tsx), vitest unit + storybook, `make build`.
- Agent-text golden regenerated (owner approved 2026-12-08).

## Approaches

- **A new call (chosen)** beside `grave_to_deck` / `search`, with the same hook set as `search`: one engine path,
  scripts stay small.
- A trap-result or card-data key ("return to hand"): rejected, the six cards need it at five different moments.
- Reusing `summon_card("grave")` and a Thu hồi: rejected, it would summon, fire summon windows and cost a slot.

## Left to the builder

- Step and option id shapes (`card:<id>`, `skip`), Vietnamese / English labels.
- Exact file split of the engine method (`deck_spells.go` beside `GraveToDeck` is the natural place).
