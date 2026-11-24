# Dragon Egg hatches: summon a card from hand or deck (EFX-006)

Date: 2026-11-24. Status: approved by the owner 2026-11-24.

## Intent

Dragon Egg (`dragon_egg`, 0/6, rare) gets its first effect: **"Bị phá: Triệu hồi Dragon Whelp từ
tay hoặc deck."** When the Egg is destroyed on the field, its owner may put a Dragon Whelp
(`dragon_whelp`, 7/5) from their hand or their deck onto the field. The owner asked for it on
2026-11-24. It is the first effect that summons a real card (not a token), so the Lua API widens;
the owner decided that by asking for the card.

The same request changes one existing rule: **anything an effect summons (a card or a token) may
attack in the turn it appears, but may not change stance in that turn.** Today a token can do
neither.

## Goals

- Dragon Egg has trigger `destroyed` (Bị phá) and a script `dragon_egg.lua`.
- The owner chooses, in one decision (like Slime): the source (hand / deck), the stance and the
  slot, or `Bỏ qua`.
- The Lua API gains two owner-only calls that can find and summon a named card from the owner's
  hand or deck.
- Effect-summoned units (cards and tokens) may attack in their first turn; neither may change
  stance in it.

## Non-goals

- No change to `data/decks/aggro.yaml` or `balanced.yaml`: the owner rebuilds them later.
- No general "search the deck" / "add to hand" effects; only summon.
- No UI work beyond what the existing decision dialog, log and keyword text already do.
- The Egg does not hatch when discarded or sacrificed (that is why the trigger is `destroyed`,
  not `graveyard`).

## Anti-goals

- A script must not learn more than the rule needs: no hand list, no deck order, no counts of the
  opponent's cards. A script cannot look at or take from the opponent's hand or deck.
- A seed must still replay a match exactly.

## Approaches

1. **Widen the Lua API with two narrow calls; Dragon Egg is a script like Slime. (picked)**
   Keeps every effect in a script, reusable for later "summon X from hand/deck" cards.
2. Hard-code the Egg in Go. Dropped: breaks "effects live in scripts" (`EFX-001`).
3. One call that takes the card from the hand first, else the deck, with no source choice.
   Hides the source in the options, but the owner picked a choice of source (option A on
   2026-11-24), and the source shows anyway once the card arrives (`hand_count`/`deck_count`).

## Design

### Card data

`data/cards/*.yaml`, `dragon_egg`:

```yaml
effect:
  trigger: destroyed
  script: dragon_egg.lua
  text: "Triệu hồi Dragon Whelp từ tay hoặc deck."
```

### Lua API (v3)

Both calls act only on `ctx.owner`'s own zones; there is no player argument.

- `ctx.has_card(zone, id)`: `zone` is `"hand"` or `"deck"`, `id` a card id string. Returns true
  when at least one card with that id is in that zone. Allowed in every hook, `choice_options`
  included (it is read-only). Any other argument is a script error.
- `ctx.summon_card(zone, id, slot, stance)`: takes the **first** card with that id from the zone
  (hand: lowest index; deck: nearest the top), places it in the owner's empty `slot` in `stance`
  (`attack`/`defense`). Allowed only in `on_choice` (a script error in every other hook). A
  missing card, a full or out-of-range slot, a bad stance, an unknown zone, a token id, or game
  over is a script error, and nothing moves.
  - After taking from the deck, the engine **shuffles that deck** with the match RNG
    (`g.rng`), so the seed still replays the match.
  - It **ignores every cost** of the card (Hiến tế, HP, Hiện diện) and does **not** use the
    turn's summon.
  - The unit keeps its printing (as in a hand summon).
  - Events: one `summon` event (player = owner, card, slot, `detail` = stance), same shape as a
    hand summon. Hidden-info filters stay as they are: the card is public once on the field.

### Effect-summoned units (cards and tokens)

`SummonedTurn` = this turn, `Attacked` = false, `StanceChanged` = true. So the unit may attack in
the turn it appears (if in attack stance and its owner is in Battle), but may not change stance in
that turn. This replaces the token rule "cannot attack or change stance in the turn it appears".
Most effect summons happen in the opponent's turn (the Egg is destroyed by an attack), where
attacking is moot; it matters for summons in the owner's own turn.

### `dragon_egg.lua`

```lua
function on_destroyed(ctx)
  ctx.offer()
end

function choice_options(ctx)
  local opts = {}
  local slots = ctx.free_slots(ctx.owner)
  for _, zone in ipairs({ "hand", "deck" }) do
    if ctx.has_card(zone, "dragon_whelp") then
      local from = zone == "hand" and "Từ tay" or "Từ deck"
      for _, slot in ipairs(slots) do
        table.insert(opts, { id = zone .. ":attack:" .. slot,  label = from .. ", Tấn công, ô " .. (slot + 1) })
        table.insert(opts, { id = zone .. ":defense:" .. slot, label = from .. ", Phòng thủ, ô " .. (slot + 1) })
      end
    end
  end
  if #opts > 0 then table.insert(opts, { id = "skip", label = "Bỏ qua" }) end
  return opts
end

function on_choice(ctx, id)
  if id == "skip" then return end
  local zone, stance, slot = id:match("^(%a+):(%a+):(%d+)$")
  ctx.summon_card(zone, "dragon_whelp", tonumber(slot), stance)
end
```

At most 2 zones x 3 slots x 2 stances + skip = 13 options (limit 16). The Egg's own slot is free
when the decision opens (it opens after the action resolves). No Whelp anywhere, or no free slot:
no options, no decision.

### Hidden information

The decision is public (`EFX-002`), so a "Từ tay" option tells the opponent the owner holds a
Dragon Whelp. Accepted by the owner: the source shows anyway once the Whelp arrives. This is a
named exception to "decisions carry only public data"; `TestDecisionNoHandLeak` keeps guarding
everything else (adjust it only if this card breaks its setup). The decision never names the
opponent's cards, and the script never sees the hand list or deck order.

## Docs to update

- `CLAUDE.md`: sandbox API (`has_card`, `summon_card`, v3), token rule ("may attack, may not
  change stance in the turn it appears"), the guard tests.
- `docs/HowToPlay.md` and the rules guide (`HowToPlayDialog`): Slime con may now attack in its
  first turn; Dragon Egg's effect; effect-summoned cards ignore costs and the turn's summon.
- `TODO.md`: `EFX-006` raised and closed; `docs/TECHNICAL_OVERVIEW.md` if it lists the API.
- Agent prompt / `strategy.md` only if they state the token rule.

## Left to the builder

- Exact Go names (`EffectAPI.HasCard`, `SummonCard`) and where the shared "place an
  effect-summoned unit" code lives.
- Test list: API argument validation, first-match pick, deck shuffle determinism, cost and
  summon-count ignored, attack allowed / stance change refused in the first turn (cards and
  tokens), Egg end to end (hand, deck, skip, no Whelp, full field), no opponent-zone access.
