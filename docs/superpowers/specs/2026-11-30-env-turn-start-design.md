# Environment turn-start effects and Flaming Mountains (`EFX-071`)

Approved by the owner 2026-11-30.

## Intent

Only monsters have Đầu lượt (`EFX-050`). Hoả Diệm Sơn (`CRD-013`, Tây Du) is an environment that burns the
opponent at the start of **their** turn. Give environments a turn-start trigger, for either turn, and ship the card.

## Approaches

1. **Two triggers (chosen).** An environment may list `turn_start` "Đầu lượt" (its owner's turn start) and a new
   `opp_turn_start` "Đầu lượt của đối thủ" (the opponent's turn start, environments only, hook `on_opp_turn_start`).
   The printed text matches a keyword, so it is coloured and explained like every other trigger.
2. Only `opp_turn_start`: smaller, but the item asks for both turns and `turn_start` on an environment costs one line.
3. One trigger that fires at both turn starts with a `ctx.turn_player` to branch: no new keyword, but "Đầu lượt của
   đối thủ" in the text would not be a keyword and every script would have to filter.

## Rules

- **Card data.** An environment's `effects` may list `per_turn`, `turn_start` and `opp_turn_start` (each at most once).
  `opp_turn_start` on any other card is a load error.
- **When.** At the current player's turn start, after the draw and before Main 1, `turnStart` raises in this order:
  the current player's monsters with `turn_start` (slot order, as today), then the current player's environment if it
  lists `turn_start`, then the opponent's environment if it lists `opp_turn_start`. Each is a trigger link like a
  monster's Đầu lượt; on resolve it is skipped when that environment zone no longer holds the same card or the game is
  over, else it emits `effect` (`detail` = the trigger, `zone` `env`) and runs the hook.
- **Powers.** Đầu lượt's: `draw`, `summon_token`, `heal`, `damage` and the read-only getters; `offer` raises. An
  environment has no unit, so `add_atk`, `add_def` and the one-argument `add_counter` raise there (engine and sandbox).
  `owner` is the environment's owner: in `opp_turn_start`, `ctx.damage` hits the player whose turn starts, through the
  normal damage path (a damage ward stops it; it can end the game).
- **Lua.** `on_opp_turn_start(ctx)` runs with `ctx.trigger == "opp_turn_start"` and Đầu lượt's permissions (the runner
  builds its ctx as `on_turn_start`, the `on_equip_destroyed` precedent). Lua API v44 (v43 went to AGT-016 first).
- **Keyword.** `opp_turn_start` "Đầu lượt của đối thủ" / "Start of Opponent's Turn", its own colour token. The
  `turn_start` explain mentions an environment.

## Flaming Mountains

`flaming_mountains`, MYT no 38, name_vi Hoả Diệm Sơn, epic environment, Phe Tây Du, `environment: {atk: 1, faction:
tay_du}`; text "Mọi quái Phe Tây Du trên sân +1 ATK. Đầu lượt của đối thủ: gây 1 sát thương cho đối thủ."; one effect
`opp_turn_start` "Gây 1 sát thương cho đối thủ." (`ctx.damage(1)`; builder's call: the approved "mất 1 HP" reads as
damage, the Goblin Drummer wording). Art on `normal` + `foil` + `fullart`, record in `data/cards/art/`.

## Left to the builder

Test names, the colour value, the log line (the generic `effect` line is enough), prompt wording.
