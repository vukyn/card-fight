# A trigger on healing, and Sylvan Sovereign (EFX-045)

Status: approved by the owner 2026-11-27 ("Sylvan Sovereign, duyệt").

## Intent

`ctx.heal` emits a `heal` event but nothing reacts to it. Thần rừng (`EFX-034`): "mỗi khi bạn hồi máu,
đối thủ mất số HP bằng số HP bạn vừa hồi" needs a trigger on its owner's healing. Owner decision: damage
equal to the HP healed, no cap. This change adds the trigger **and ships the card**.

## Goals

1. **Trigger** `heal`, keyword label **"Khi hồi máu"**, its own colour token `keyword.heal`, explain
   "Mỗi khi bạn hồi máu (hồi được ít nhất 1 HP) trong lúc quái này ở trên field của bạn." Monsters
   only (a load error on a spell, as for other monster triggers). Live keyword; `/api/keywords`, the
   rules guide and the agent prompt pick it up.
2. **Engine.** Right after a heal with `gained > 0` (inside `effectAPI.Heal`, after the `heal` event),
   for each of the healed player's field units in slot order whose card lists `heal` and whose script
   is loaded (tokens never): emit `effect` (`detail` `heal`) and run `on_heal(ctx, amount)` with
   `amount` = HP gained. Stop as soon as the game is over. Several such units each fire (they add up).
   A heal of 0 fires nothing. Through an optional interface (like `CastGate`) so existing fakes need no
   change.
3. **Lua API v19.** Hook `on_heal(ctx, amount)` (`amount` an integer >= 1). Allowed inside it:
   `ctx.damage` and the read-only calls `owner_hp`, `max_hp`, `max_field`, `hand_count`,
   `spell_cards`, `counter`. Refused (script error): `heal`, `offer`, `draw`, `summon_*`,
   `add_atk`, `add_counter`, `pay_hp`, `sacrifice*`, `destroy_spell`, `discard`. No loop is possible.
   Engine enforces the same.
4. **Card Sylvan Sovereign** (`sylvan_sovereign`, no 37, `name_vi` "Thần Rừng", 7/7, rarity
   legendary, `faction: forest`, `cost: {sacrifice: 2}`, effect `heal` with text
   "đối thủ mất số HP bằng số HP bạn vừa hồi.", script `sylvan_sovereign.lua` = `ctx.damage(amount)`
   capped by the damage range per call (damage takes 1-9 per call: loop calls of at most 9 until
   `amount` is dealt or the game is over), printings `normal`, `foil`, no image yet.
5. Docs: agent prompt, `docs/HowToPlay.md` + `HowToPlayDialog`, `CLAUDE.md`, `TECHNICAL_OVERVIEW`
   (v19), `TODO.md` closes `EFX-045` and marks Thần rừng shipped in `EFX-034`, `docs/decisions.md`.

## Non-goals

- Triggers on the opponent's healing. Art (owner redraws; prompt given in chat).

## Approaches

- **Chosen:** fire synchronously inside `Heal`, as a sacrifice fires Xuống mộ inside `on_choice`.
- Queue the trigger until the action resolves: rejected, the damage would land after unrelated
  events and the order would be harder to read in the log.

## Left to the builder

- Interface name, test names, the exact colour value (distinct from neighbours, readable on light
  and dark faces).
