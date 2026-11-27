# On-summon trigger and Baby Goblin (`EFX-039`) — design

Date: 2026-11-27. Status: approved by the owner (answers 2026-11-27: "1. ok 2. tuỳ chọn 3. ok").

## Intent

Baby Goblin (`EFX-033`) needs a card to react when it is normal-summoned. The engine has no such
trigger. `EFX-043` already marks a normal summon (`Event.Normal` on the `summon` event of `summon:*`).

## Owner decisions (2026-11-27)

1. Only the on-summon trigger is built now. The phase-start trigger (no card needs it) moves to a new
   open code, `EFX-050`.
2. Baby Goblin's effect is optional (it offers `Bỏ qua`).
3. The trigger label is **"Khi được Triệu hồi thường"**.

## Rules

- **Trigger `summoned`**, keyword label "Khi được Triệu hồi thường" (live, not in-text, its own colour
  token `keyword.summoned`), hook **`on_summoned(ctx)`**. Monsters only (a load error on a spell, a
  trap or a token).
- **When:** only for a **Triệu hồi thường** (`summon:*`) of a card with the trigger and a loaded
  script. Never for Triệu hồi ĐB (`summon_card`, `summon_self`), a token, or any effect placement — so
  a Baby Goblin brought in by another Baby Goblin does not chain.
- **Order:** the existing summon apply order is unchanged (hand → HP paid → sacrificed leave → `summon`
  → sacrificed to the graveyard with their Xuống mộ); **then** the summoned card's `effect` event
  (`detail` `summoned`) and `on_summoned`. It runs only while the game is not over and the same unit is
  still in its slot.
- **Lua permissions** in `on_summoned` (like `on_destroyed`): `offer` (queues a decision opened after
  the action, as today), `draw`, `summon_token`, `heal`, `damage`, and the read-only getters. Not
  `add_atk`, `add_counter`, `pay_hp`, `sacrifice*`, `summon_card` / `summon_self` (those stay in
  `on_choice`). An offer from `on_summoned` carries no source unit (controller ruling), so
  `ctx.self_slot`, `counter` and `sacrifice_self` are unavailable in its choice hooks.
- **Engine side:** a new optional interface `engine.SummonEffects{ OnSummoned(api EffectAPI, owner
  PlayerID, card Card) }` asserted like `CastGate` (no new method on `engine.Effects`); hook kind
  `hookSummoned`. Lua API comment → v19 (EFX-044 took v18).

## The card

| id | no | name / name_vi | stats | rarity | faction | effect |
|---|---|---|---|---|---|---|
| `baby_goblin` | 36 | Baby Goblin / Goblin Con | 1/1 | common | goblin | Khi được Triệu hồi thường: "Triệu hồi ĐB 1 Baby Goblin khác từ tay hoặc deck." |

Script: Dragon Egg's three private steps with `baby_goblin`: `on_summoned` offers a private `source`
step while a slot is free (even with no Baby Goblin in hand or deck, so opening it tells the opponent
nothing); `choice_options` re-checks free slots and lists "Từ tay" / "Từ deck" (each only when
`has_card` says so) plus `skip` "Bỏ qua"; then `slot:<zone>` ("Ô N") and `stance:<zone>:<slot>`
("Tấn công" / "Phòng thủ"); `summon_card` places it (a deck take reshuffles). Printings `normal`,
`foil`, no image yet (art later). Number 36 is the next free number on main; if `EFX-044`'s Goblin
Village (also 36) merges first, Baby Goblin becomes 37 at rebase.

## Agent and UI

- Keyword reaches the UI and the prompt through `/api/keywords` / the keyword list; the UI needs the
  theme token, the keyword fixture and the rules-guide story list. The prompt gets one line on Baby
  Goblin and on the trigger (only a Triệu hồi thường fires it).
- Rules text in `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).

## Left to the builder

Test names, file layout, the exact explain wording of the keyword (must say: only a Triệu hồi
thường from the hand fires it, never Triệu hồi ĐB or a token).
